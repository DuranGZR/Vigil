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
	EventID       string
	Signature     string
	Summary       string
	RootCause     string
	AffectedFile  string
	AffectedLine  int
	RelatedFiles  []string
	CodeSnippet   string
	GitDiffHint   string
	Evidence      []string
	SuggestedFix  string
	Verification  string
	FixPrompt     string
	CompactPrompt string
	StepsUsed     int
	ToolsCalled   []string
	Usage         llm.Usage
	GeneratedAt   time.Time
	RawFallback   string
	Quality       string
}

// Config configures the read-only AI detective Investigator.
type Config struct {
	Model          string
	MaxSteps       int
	FollowUpSteps  int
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
	Summary      string   `json:"summary"`
	RootCause    string   `json:"root_cause"`
	AffectedFile string   `json:"affected_file"`
	AffectedLine int      `json:"affected_line"`
	RelatedFiles []string `json:"related_files"`
	Evidence     []string `json:"evidence"`
	SuggestedFix string   `json:"suggested_fix"`
	Verification string   `json:"verification"`
	FixPrompt    string   `json:"fix_prompt"`
}

// Investigate runs a bounded read-only tool-calling loop for a detected Docker ErrorEvent.
func (inv *Investigator) Investigate(ctx context.Context, ev detect.ErrorEvent) (Diagnosis, error) {
	if inv.provider == nil {
		return Diagnosis{}, fmt.Errorf("LLM provider is not configured")
	}

	temp := 0.1
	msgs := []llm.Message{
		{Role: "system", Content: detectiveSystemPrompt},
		{Role: "user", Content: formatInitialEventPrompt(ev)},
	}
	toolDefs := inv.toolDefinitions()

	var totalUsage llm.Usage
	var toolsCalled []string
	var gitDiffHint string
	steps := 0
	var finalText string
	successful := 0

	for step := 0; step < inv.cfg.MaxSteps; step++ {
		steps++
		resp, err := inv.complete(ctx, llm.Request{
			Model:       inv.cfg.Model,
			Messages:    msgs,
			Tools:       toolDefs,
			Temperature: &temp,
		})
		if err != nil {
			return Diagnosis{Usage: totalUsage}, err
		}
		addUsage(&totalUsage, resp.Usage)

		if len(resp.Message.ToolCalls) == 0 {
			finalText = strings.TrimSpace(resp.Message.Content)
			break
		}

		// Record assistant tool request and execute each read-only tool call.
		msgs = append(msgs, resp.Message)
		for _, tc := range resp.Message.ToolCalls {
			if len(toolsCalled) >= 10 {
				return Diagnosis{Usage: totalUsage}, fmt.Errorf("tool budget exhausted")
			}
			toolsCalled = append(toolsCalled, tc.Name)
			result, execErr := inv.executeTool(ctx, tc)
			if execErr != nil {
				result = "TOOL_ERROR: " + execErr.Error()
			} else {
				successful++
			}
			if execErr == nil && tc.Name == "git_diff" && gitDiffHint == "" {
				gitDiffHint = trimGitDiffHint(result)
			}
			msgs = append(msgs, llm.Message{
				Role:       "tool",
				ToolCallID: tc.ID,
				Name:       tc.Name,
				Content:    result,
			})
		}
	}

	// If max steps ended on tool calls, ask once without tools for a concise final synthesis.
	if finalText == "" {
		msgs = append(msgs, llm.Message{
			Role:    "user",
			Content: "Stop calling tools now. Summarize your findings strictly as the requested JSON object based on the evidence gathered so far.",
		})
		resp, err := inv.complete(ctx, llm.Request{
			Model:       inv.cfg.Model,
			Messages:    msgs,
			Temperature: &temp,
		})
		if err != nil {
			return Diagnosis{Usage: totalUsage}, err
		}
		addUsage(&totalUsage, resp.Usage)
		finalText = strings.TrimSpace(resp.Message.Content)
	}

	if finalText == "" {
		return Diagnosis{Usage: totalUsage}, fmt.Errorf("empty AI response")
	}
	diag := parseDiagnosis(ev, redact.Scrub(finalText))
	switch {
	case diag.RawFallback != "" || diag.RootCause == "" || diag.SuggestedFix == "":
		diag.Quality = "Partial diagnosis"
	case successful == 0 || len(diag.Evidence) == 0:
		diag.Quality = "Possible cause · unverified"
	default:
		diag.Quality = "Tool results and model evidence available"
	}
	diag.StepsUsed = steps
	diag.ToolsCalled = toolsCalled
	diag.GitDiffHint = gitDiffHint
	diag.Usage = totalUsage
	diag.GeneratedAt = time.Now()

	if diag.AffectedFile == "" && ev.SourceFile != "" {
		diag.AffectedFile = ev.SourceFile
		diag.AffectedLine = ev.SourceLine
	}

	if diag.AffectedFile != "" && inv.cfg.SourcePolicy != nil {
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

	temp := 0.2
	msgs := make([]llm.Message, 0, len(history)+4)
	msgs = append(msgs,
		llm.Message{Role: "system", Content: followUpSystemPrompt},
		llm.Message{Role: "user", Content: fmt.Sprintf("Incident context:\n%s\n\nPrevious diagnosis:\nSummary: %s\nRoot cause: %s\nLocation: %s:%d\nSuggested fix: %s",
			formatInitialEventPrompt(ev), diag.Summary, diag.RootCause, diag.AffectedFile, diag.AffectedLine, diag.SuggestedFix)},
	)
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

	toolDefs := inv.toolDefinitions()
	var totalUsage llm.Usage
	remaining := 8
	for step := 0; step < inv.cfg.FollowUpSteps; step++ {
		resp, err := inv.complete(ctx, llm.Request{
			Model:       inv.cfg.Model,
			Messages:    msgs,
			Tools:       toolDefs,
			Temperature: &temp,
		})
		if err != nil {
			return "", totalUsage, err
		}
		addUsage(&totalUsage, resp.Usage)

		if len(resp.Message.ToolCalls) == 0 {
			answer := strings.TrimSpace(resp.Message.Content)
			if answer == "" {
				return "", totalUsage, fmt.Errorf("empty follow-up response")
			}
			return redact.Scrub(answer), totalUsage, nil
		}

		msgs = append(msgs, resp.Message)
		for _, tc := range resp.Message.ToolCalls {
			remaining--
			if remaining < 0 {
				return "", totalUsage, fmt.Errorf("follow-up tool budget exhausted")
			}
			result, execErr := inv.executeTool(ctx, tc)
			if execErr != nil {
				result = "TOOL_ERROR: " + execErr.Error()
			}
			msgs = append(msgs, llm.Message{
				Role:       "tool",
				ToolCallID: tc.ID,
				Name:       tc.Name,
				Content:    result,
			})
		}
	}

	return "", totalUsage, fmt.Errorf("follow-up incomplete: tool step limit reached")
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
