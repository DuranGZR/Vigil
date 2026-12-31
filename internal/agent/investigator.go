package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/DuranGZR/Vigil/internal/detect"
	"github.com/DuranGZR/Vigil/internal/docker"
	"github.com/DuranGZR/Vigil/internal/llm"
	"github.com/DuranGZR/Vigil/internal/redact"
	"github.com/DuranGZR/Vigil/internal/tools"
)

const (
	defaultMaxSteps         = 4
	defaultFollowUpMaxSteps = 3
	snippetRadiusLines      = 6
	maxGitDiffHintLines     = 20
	maxGitDiffHintBytes     = 900
)

// Diagnosis holds the structured root-cause report and copy-ready AI coding Fix Prompts for an error event.
type Diagnosis struct {
	EventID             string
	Signature           string
	Summary             string
	RootCause           string
	AffectedFile        string
	AffectedLine        int
	RelatedFiles        []string
	CodeSnippet         string
	GitDiffHint         string
	Evidence            []string
	SuggestedFix        string
	Verification        string
	FixPrompt           string
	CompactPrompt       string
	StepsUsed           int
	ToolsCalled         []string
	Usage               llm.Usage
	GeneratedAt         time.Time
	Duration            time.Duration
	VerificationCommand string
	RawFallback         string
	Quality             string
}

// Config configures the read-only AI detective Investigator.
type Config struct {
	Model          string
	MaxSteps       int
	FollowUpSteps  int
	OnUsage        func(llm.Usage)
	SourcePolicy   *redact.Policy
	ContainerMount []docker.Mount
}

// Investigator orchestrates bounded read-only tool-calling diagnosis and follow-up Q&A.
type Investigator struct {
	provider llm.Provider
	registry *tools.Registry
	cfg      Config
}

// NewInvestigator constructs an Investigator backed by provider and a read-only tool registry.
func NewInvestigator(provider llm.Provider, registry *tools.Registry, cfg Config) *Investigator {
	if cfg.MaxSteps <= 0 {
		cfg.MaxSteps = defaultMaxSteps
	}
	if cfg.FollowUpSteps <= 0 {
		cfg.FollowUpSteps = defaultFollowUpMaxSteps
	}
	return &Investigator{
		provider: provider,
		registry: registry,
		cfg:      cfg,
	}
}

type diagnosisJSON struct {
	Summary             string   `json:"summary"`
	RootCause           string   `json:"root_cause"`
	AffectedFile        string   `json:"affected_file"`
	AffectedLine        int      `json:"affected_line"`
	RelatedFiles        []string `json:"related_files"`
	Evidence            []string `json:"evidence"`
	SuggestedFix        string   `json:"suggested_fix"`
	Verification        string   `json:"verification"`
	VerificationCommand string   `json:"verification_command"`
}

// Investigate runs a bounded read-only tool-calling loop for a detected Docker ErrorEvent.
func (inv *Investigator) Investigate(ctx context.Context, ev detect.ErrorEvent) (Diagnosis, error) {
	if inv.provider == nil {
		return Diagnosis{}, fmt.Errorf("LLM provider is not configured")
	}

	started := time.Now()
	initial := formatInitialEventPrompt(ev)
	var run investigation
	var initialCode string
	if inv.cfg.SourcePolicy != nil && ev.SourceFile != "" && ev.SourceLine > 0 {
		if snippet, err := tools.ReadSnippet(inv.cfg.SourcePolicy, inv.cfg.ContainerMount, ev.SourceFile, ev.SourceLine, snippetRadiusLines); err == nil && len(snippet) <= 4096 {
			initialCode = redact.Scrub(snippet)
			initial += "\nSource at failure:\n" + initialCode
			run.successful = true
		}
	}
	msgs := []llm.Message{{Role: "system", Content: detectiveSystemPrompt}, {Role: "user", Content: initial}}
	finalText, err := run.ask(ctx, inv, msgs, inv.cfg.MaxSteps, 10, 0.1, "Return the requested JSON diagnosis using only the available evidence.")
	if err != nil {
		return Diagnosis{Usage: run.usage}, err
	}
	diag := parseDiagnosis(ev, redact.Scrub(finalText))
	switch {
	case diag.RawFallback != "" || diag.RootCause == "" || diag.SuggestedFix == "":
		diag.Quality = "Partial diagnosis"
	case !run.successful || len(diag.Evidence) == 0:
		diag.Quality = "Possible cause · unverified"
	case len(run.tools) == 0:
		diag.Quality = "Source excerpt and model evidence available"
	default:
		diag.Quality = "Tool results and model evidence available"
	}
	diag.StepsUsed = run.steps
	diag.ToolsCalled = run.tools
	diag.GitDiffHint = run.diff
	diag.Usage = run.usage
	diag.GeneratedAt = time.Now()
	diag.Duration = diag.GeneratedAt.Sub(started)

	if diag.AffectedFile == "" && ev.SourceFile != "" {
		diag.AffectedFile = ev.SourceFile
		diag.AffectedLine = ev.SourceLine
	}

	if initialCode != "" && diag.AffectedFile == ev.SourceFile && diag.AffectedLine == ev.SourceLine {
		diag.CodeSnippet = initialCode
	} else if diag.AffectedFile != "" && inv.cfg.SourcePolicy != nil {
		if snippet, err := tools.ReadSnippet(inv.cfg.SourcePolicy, inv.cfg.ContainerMount, diag.AffectedFile, diag.AffectedLine, snippetRadiusLines); err == nil {
			diag.CodeSnippet = snippet
		}
	}

	bundleOpts := PromptBundleOptions{RepeatCount: ev.Count}
	diag.FixPrompt = BuildFixPrompt(ev, diag, bundleOpts)
	diag.CompactPrompt = BuildCompactPrompt(ev, diag, bundleOpts)

	return diag, nil
}

// FollowUp answers a developer's follow-up question about an existing Diagnosis.
func (inv *Investigator) FollowUp(ctx context.Context, ev detect.ErrorEvent, diag Diagnosis, history []llm.Message, question string) (string, llm.Usage, error) {
	if inv.provider == nil {
		return "", llm.Usage{}, fmt.Errorf("LLM provider is not configured")
	}
	q := redact.Scrub(strings.TrimSpace(question))
	if q == "" {
		return "", llm.Usage{}, fmt.Errorf("question must not be empty")
	}

	contextText := fmt.Sprintf("Incident: %s / %s\nLocation: %s:%d\nCause: %s\nFix: %s\nEvidence: %s",
		ev.Service, ev.Headline, diag.AffectedFile, diag.AffectedLine, diag.RootCause, diag.SuggestedFix, strings.Join(diag.Evidence, "\n"))
	if diag.RootCause == "" {
		contextText += "\n" + diag.Summary
	}
	if len(diag.CodeSnippet) <= 4096 {
		contextText += "\n" + diag.CodeSnippet
	}
	msgs := []llm.Message{{Role: "system", Content: followUpSystemPrompt}, {Role: "user", Content: redact.Scrub(contextText)}}
	if len(history) > 10 {
		history = history[len(history)-10:]
	}
	alreadyTrailing := false
	for i, h := range history {
		scrubbed := redact.Scrub(h.Content)
		msgs = append(msgs, llm.Message{
			Role:    h.Role,
			Content: scrubbed,
		})
		if i == len(history)-1 && h.Role == "user" && strings.TrimSpace(scrubbed) == q {
			alreadyTrailing = true
		}
	}
	if !alreadyTrailing {
		msgs = append(msgs, llm.Message{Role: "user", Content: q})
	}

	var run investigation
	answer, err := run.ask(ctx, inv, msgs, inv.cfg.FollowUpSteps, 8, 0.2, "Answer the last question from existing evidence. Clearly state any gaps.")
	return redact.Scrub(answer), run.usage, err
}

type investigation struct {
	usage      llm.Usage
	steps      int
	tools      []string
	diff       string
	successful bool
}

// A tool-free final request is reserved even when the last round spent the budget.
func (run *investigation) ask(ctx context.Context, inv *Investigator, msgs []llm.Message, rounds, remaining int, temp float64, final string) (string, error) {
	defs := inv.toolDefinitions()
	seen := make(map[string]bool)
	for {
		finish := run.steps >= rounds || remaining == 0
		if finish {
			defs = nil
			msgs = append(msgs, llm.Message{Role: "user", Content: final})
		} else {
			run.steps++
		}
		resp, err := inv.complete(ctx, llm.Request{Model: inv.cfg.Model, Messages: msgs, Tools: defs, Temperature: &temp})
		if err != nil {
			return "", err
		}
		addUsage(&run.usage, resp.Usage)
		if inv.cfg.OnUsage != nil {
			inv.cfg.OnUsage(run.usage)
		}
		if len(resp.Message.ToolCalls) == 0 || finish {
			text := strings.TrimSpace(resp.Message.Content)
			if text != "" {
				return text, nil
			}
			if finish {
				return "", fmt.Errorf("empty AI response")
			}
			remaining = 0
			continue
		}
		if len(resp.Message.ToolCalls) > remaining {
			// Avoid a partial batch with missing tool_call_id replies.
			remaining = 0
			continue
		}
		msgs = append(msgs, resp.Message)
		fresh := false
		for _, tc := range resp.Message.ToolCalls {
			remaining--
			result := "Already provided above. Use the previous result."
			key := toolKey(tc)
			if !seen[key] {
				fresh = true
				run.tools = append(run.tools, tc.Name)
				result, err = inv.executeTool(ctx, tc)
				if err != nil {
					result = "TOOL_ERROR: " + err.Error()
				} else {
					run.successful = true
					if tc.Name == "git_diff" && run.diff == "" {
						run.diff = trimGitDiffHint(result)
					}
					if tc.Name == "read_file" || tc.Name == "search_code" || tc.Name == "git_diff" {
						seen[key] = true
					}
				}
			}
			msgs = append(msgs, llm.Message{Role: "tool", ToolCallID: tc.ID, Name: tc.Name, Content: redact.Scrub(result)})
		}
		if !fresh {
			remaining = 0
		}
	}
}

func toolKey(tc llm.ToolCall) string {
	var args map[string]json.RawMessage
	if json.Unmarshal(tc.Arguments, &args) == nil {
		data, _ := json.Marshal(args)
		return tc.Name + " " + string(data)
	}
	return tc.Name + " " + string(tc.Arguments)
}

func (inv *Investigator) toolDefinitions() []llm.ToolDefinition {
	if inv.registry == nil {
		return nil
	}
	defs := inv.registry.Definitions()
	out := make([]llm.ToolDefinition, 0, len(defs))
	for _, d := range defs {
		out = append(out, llm.ToolDefinition{
			Name:        d.Name,
			Description: d.Description,
			Parameters:  d.Parameters,
		})
	}
	return out
}

func (inv *Investigator) executeTool(ctx context.Context, tc llm.ToolCall) (string, error) {
	if inv.registry == nil {
		return "", fmt.Errorf("no tools configured")
	}
	return inv.registry.Execute(ctx, tc.Name, tc.Arguments)
}

func trimGitDiffHint(raw string) string {
	t := strings.TrimSpace(raw)
	if t == "" ||
		strings.Contains(t, "No uncommitted git changes") ||
		strings.Contains(t, "not a git repository") {
		return ""
	}
	lines := strings.Split(t, "\n")
	if len(lines) > maxGitDiffHintLines {
		lines = append(lines[:maxGitDiffHintLines], "...")
	}
	out := strings.Join(lines, "\n")
	if len(out) > maxGitDiffHintBytes {
		out = out[:maxGitDiffHintBytes] + "\n..."
	}
	return out
}

func formatInitialEventPrompt(ev detect.ErrorEvent) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Container: %s (service: %s)\n", ev.ContainerName, ev.Service)
	fmt.Fprintf(&b, "Severity: %s\n", ev.Severity)
	fmt.Fprintf(&b, "Timestamp: %s\n", ev.Timestamp.Format(time.RFC3339))
	if ev.SourceFile != "" {
		fmt.Fprintf(&b, "Detected Source: %s:%d\n", ev.SourceFile, ev.SourceLine)
	}
	fmt.Fprintf(&b, "Headline: %s\n", redact.Scrub(ev.Headline))
	if len(ev.ContextLines) > 0 {
		b.WriteString("\nPreceding log lines:\n")
		for _, l := range ev.ContextLines {
			b.WriteString(redact.Scrub(l))
			b.WriteByte('\n')
		}
	}
	if strings.TrimSpace(ev.RawBlock) != "" {
		b.WriteString("\nError block:\n")
		b.WriteString(redact.Scrub(ev.RawBlock))
		b.WriteByte('\n')
	}
	return b.String()
}

func parseDiagnosis(ev detect.ErrorEvent, raw string) Diagnosis {
	diag := Diagnosis{
		EventID:   ev.ID,
		Signature: ev.Signature,
	}

	cleaned := stripJSONFences(raw)
	var parsed diagnosisJSON
	if err := json.Unmarshal([]byte(cleaned), &parsed); err == nil && (parsed.Summary != "" || parsed.RootCause != "") {
		diag.Summary = strings.TrimSpace(parsed.Summary)
		diag.RootCause = strings.TrimSpace(parsed.RootCause)
		diag.AffectedFile = strings.TrimSpace(parsed.AffectedFile)
		diag.AffectedLine = parsed.AffectedLine
		diag.RelatedFiles = parsed.RelatedFiles
		diag.Evidence = parsed.Evidence
		diag.SuggestedFix = strings.TrimSpace(parsed.SuggestedFix)
		diag.Verification = strings.TrimSpace(parsed.Verification)
		diag.VerificationCommand = strings.TrimSpace(parsed.VerificationCommand)
		if strings.ContainsAny(diag.VerificationCommand, "\r\n") {
			diag.Verification += " " + diag.VerificationCommand
			diag.VerificationCommand = ""
		}
		return diag
	}

	// Graceful fallback if the model returned free-form prose instead of JSON.
	diag.Summary = ev.Headline
	diag.RootCause = strings.TrimSpace(raw)
	diag.RawFallback = strings.TrimSpace(raw)
	return diag
}

func stripJSONFences(s string) string {
	trimmed := strings.TrimSpace(s)
	if strings.HasPrefix(trimmed, "```") {
		if idx := strings.IndexByte(trimmed, '\n'); idx >= 0 {
			trimmed = trimmed[idx+1:]
		}
		if end := strings.LastIndex(trimmed, "```"); end >= 0 {
			trimmed = trimmed[:end]
		}
	}
	trimmed = strings.TrimSpace(trimmed)
	start := strings.IndexByte(trimmed, '{')
	end := strings.LastIndexByte(trimmed, '}')
	if start >= 0 && end > start {
		return trimmed[start : end+1]
	}
	return trimmed
}

func addUsage(dst *llm.Usage, src llm.Usage) {
	dst.PromptTokens += src.PromptTokens
	dst.CompletionTokens += src.CompletionTokens
	if src.TotalTokens == 0 {
		src.TotalTokens = src.PromptTokens + src.CompletionTokens
	}
	dst.Incomplete = dst.Incomplete || src.TotalTokens == 0 || src.Incomplete
	dst.TotalTokens += src.TotalTokens
}

func (inv *Investigator) complete(ctx context.Context, req llm.Request) (llm.Response, error) {
	budget := 128 << 10
	for _, msg := range req.Messages {
		budget -= len(msg.Content) + len(msg.ExtraContent)
		for _, call := range msg.ToolCalls {
			budget -= len(call.Arguments) + len(call.ExtraContent)
		}
	}
	if budget < 0 {
		return llm.Response{}, fmt.Errorf("AI context too large; narrow the log or start a shorter conversation")
	}
	return inv.provider.Complete(ctx, req)
}
