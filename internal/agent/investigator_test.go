package agent

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DuranGZR/Vigil/internal/detect"
	"github.com/DuranGZR/Vigil/internal/docker"
	"github.com/DuranGZR/Vigil/internal/llm"
	"github.com/DuranGZR/Vigil/internal/redact"
	"github.com/DuranGZR/Vigil/internal/tools"
)

func TestInvestigateMultiStepToolLoopAndPromptBundle(t *testing.T) {
	root := t.TempDir()
	srcDir := filepath.Join(root, "src")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "orders.ts"), []byte("export function total(cart) {\n  return cart.subtotal - cart.discount\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	pol, err := redact.NewPolicy(root)
	if err != nil {
		t.Fatal(err)
	}
	mounts := []docker.Mount{{Source: root, Destination: "/app"}}
	reg, err := tools.NewDetectiveRegistry(tools.Options{
		SourceRoot: root,
		Mounts:     mounts,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Register a deterministic fake git_diff tool to verify GitDiffHint capture.
	reg.Register(tools.ToolDef{Name: "git_diff"}, func(context.Context, json.RawMessage) (string, error) {
		return "- if (!cart) return 0\n+ return total(cart)", nil
	})

	provider := &llm.FakeProvider{
		Steps: []llm.ScriptedStep{
			{
				Response: llm.Response{
					Message: llm.Message{
						Role: "assistant",
						ToolCalls: []llm.ToolCall{
							{
								ID:        "call_1",
								Name:      "read_file",
								Arguments: json.RawMessage(`{"path":"/app/src/orders.ts","start_line":1,"end_line":3}`),
							},
							{
								ID:        "call_2",
								Name:      "git_diff",
								Arguments: json.RawMessage(`{}`),
							},
						},
					},
					Usage: llm.Usage{TotalTokens: 100},
				},
			},
			{
				Response: llm.Response{
					Message: llm.Message{
						Role: "assistant",
						Content: `{
							"summary": "cart.discount accessed when cart is undefined",
							"root_cause": "total() dereferences cart without a null check",
							"affected_file": "src/orders.ts",
							"affected_line": 2,
							"related_files": ["src/routes/checkout.ts:19"],
							"evidence": ["Line 2 accesses cart.discount directly"],
							"suggested_fix": "Guard cart with optional chaining and default 0",
							"verification": "npm test -- orders.spec.ts"
						}`,
					},
					Usage: llm.Usage{TotalTokens: 150},
				},
			},
		},
	}

	inv := NewInvestigator(provider, reg, Config{
		Model:          "gemini-2.5-flash",
		MaxSteps:       5,
		SourcePolicy:   pol,
		ContainerMount: mounts,
	})

	ev := detect.ErrorEvent{
		ID:            "evt-1",
		Signature:     "sig123",
		ContainerName: "shop-api-1",
		Service:       "api",
		Severity:      detect.SeverityError,
		Headline:      "TypeError: Cannot read 'discount' of undefined token=supersecret123",
		ContextLines:  []string{"INFO POST /checkout", "INFO cart_id=42"},
		RawBlock:      "TypeError: Cannot read 'discount' of undefined\n    at total (/app/src/orders.ts:2:28)",
		SourceFile:    "/app/src/orders.ts",
		SourceLine:    2,
		Timestamp:     time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC),
		Count:         4,
	}

	diag, err := inv.Investigate(context.Background(), ev)
	if err != nil {
		t.Fatalf("Investigate failed: %v", err)
	}
	if diag.StepsUsed != 2 || len(diag.ToolsCalled) != 2 {
		t.Fatalf("unexpected steps/tools: steps=%d tools=%v", diag.StepsUsed, diag.ToolsCalled)
	}
	if diag.Usage.TotalTokens != 250 {
		t.Fatalf("TotalTokens = %d, want 250", diag.Usage.TotalTokens)
	}
	if !strings.Contains(diag.GitDiffHint, "if (!cart) return 0") {
		t.Fatalf("expected captured GitDiffHint, got %q", diag.GitDiffHint)
	}
	if len(diag.RelatedFiles) != 1 || diag.RelatedFiles[0] != "src/routes/checkout.ts:19" {
		t.Fatalf("unexpected RelatedFiles: %+v", diag.RelatedFiles)
	}
	if diag.Verification != "npm test -- orders.spec.ts" {
		t.Fatalf("unexpected Verification: %q", diag.Verification)
	}

	// Verify full Markdown bundle contains every section, >>> marker, and zero secrets.
	for _, want := range []string{
		"## Root Cause",
		"## Evidence",
		"## Code Context",
		">>>    2 |   return cart.subtotal - cart.discount",
		"## Recent Git Diff",
		"## Log Context & Stacktrace",
		"## Suggested Direction",
		"## Fix & Verification Instructions",
		"npm test -- orders.spec.ts",
		"src/routes/checkout.ts:19",
	} {
		if !strings.Contains(diag.FixPrompt, want) {
			t.Fatalf("FixPrompt missing %q:\n%s", want, diag.FixPrompt)
		}
	}
	if strings.Contains(diag.FixPrompt, "supersecret123") {
		t.Fatalf("FixPrompt leaked secret!")
	}
	if strings.Contains(provider.Requests[0].Messages[1].Content, "supersecret123") {
		t.Fatalf("raw secret reached LLM request!")
	}

	// Verify compact prompt is concise and includes verification.
	compact := BuildCompactPrompt(ev, diag, PromptBundleOptions{RepeatCount: 4, IsSpike: true, Stats: &docker.ContainerStats{CPUPercent: 10, MemPercent: 50, MemLimitBytes: 100}})
	if !strings.Contains(compact, "src/orders.ts:2") || !strings.Contains(compact, "×4, spike") || !strings.Contains(compact, "npm test -- orders.spec.ts") {
		t.Fatalf("unexpected compact prompt:\n%s", compact)
	}
	if strings.Count(compact, "\n") > 5 {
		t.Fatalf("compact prompt should stay short, got:\n%s", compact)
	}
}

func TestInvestigateMaxStepsSynthesisAndFallbackFixPrompt(t *testing.T) {
	provider := &llm.FakeProvider{
		Steps: []llm.ScriptedStep{
			{
				Response: llm.Response{
					Message: llm.Message{
						Role:      "assistant",
						ToolCalls: []llm.ToolCall{{ID: "c1", Name: "missing_tool", Arguments: json.RawMessage(`{}`)}},
					},
				},
			},
			{
				Response: llm.Response{
					Message: llm.Message{
						Role:    "assistant",
						Content: "Database connection dropped right after API startup.",
					},
				},
			},
		},
	}

	inv := NewInvestigator(provider, tools.NewRegistry(), Config{
		Model:    "gemini-2.5-flash",
		MaxSteps: 1,
	})

	ev := detect.ErrorEvent{
		ID:        "evt-2",
		Signature: "sig456",
		Service:   "api",
		Headline:  "ECONNREFUSED 5432",
		Timestamp: time.Now(),
	}

	diag, err := inv.Investigate(context.Background(), ev)
	if err != nil {
		t.Fatalf("Investigate failed: %v", err)
	}
	if diag.StepsUsed != 1 {
		t.Fatalf("StepsUsed = %d, want 1", diag.StepsUsed)
	}
	if diag.RawFallback == "" || !strings.Contains(diag.RootCause, "Database connection dropped") {
		t.Fatalf("expected prose fallback, got %+v", diag)
	}
	if !strings.Contains(diag.FixPrompt, "ECONNREFUSED 5432") || !strings.Contains(diag.FixPrompt, "## Fix & Verification Instructions") {
		t.Fatalf("expected rich deterministic FixPrompt fallback, got %q", diag.FixPrompt)
	}
}

func TestBuildFixPromptScrubsFinalOutput(t *testing.T) {
	ev := detect.ErrorEvent{
		Service:  "api",
		Headline: "auth failed",
		RawBlock: "Authorization: Bearer my-live-jwt-token-abc",
	}
	d := Diagnosis{
		Summary:   "bad token",
		RootCause: "DB_PASSWORD=supersecretpassword",
	}
	out := BuildFixPrompt(ev, d, PromptBundleOptions{RepeatCount: 2})
	if strings.Contains(out, "my-live-jwt-token-abc") || strings.Contains(out, "supersecretpassword") {
		t.Fatalf("BuildFixPrompt failed final redaction:\n%s", out)
	}
}

func TestFollowUpAnswer(t *testing.T) {
	provider := &llm.FakeProvider{
		Steps: []llm.ScriptedStep{
			{
				Response: llm.Response{
					Message: llm.Message{Role: "assistant", Content: "Add a null guard and return HTTP 400."},
					Usage:   llm.Usage{TotalTokens: 40},
				},
			},
		},
	}

	inv := NewInvestigator(provider, tools.NewRegistry(), Config{Model: "gemini-2.5-flash"})
	ans, usage, err := inv.FollowUp(context.Background(), detect.ErrorEvent{Service: "api", Headline: "boom"}, Diagnosis{Summary: "null cart"}, nil, "How should I handle empty carts?")
	if err != nil {
		t.Fatalf("FollowUp failed: %v", err)
	}
	if usage.TotalTokens != 40 || !strings.Contains(ans, "HTTP 400") {
		t.Fatalf("unexpected FollowUp result: %q (%+v)", ans, usage)
	}
}

func TestFollowUpDoesNotDuplicateTrailingUserQuestion(t *testing.T) {
	baseHistory := []llm.Message{
		{Role: "user", Content: "Q1"},
		{Role: "assistant", Content: "A1"},
	}
	withTrailing := append(append([]llm.Message(nil), baseHistory...), llm.Message{Role: "user", Content: "Q2"})

	for name, hist := range map[string][]llm.Message{
		"without_trailing": baseHistory,
		"with_trailing":    withTrailing,
	} {
		t.Run(name, func(t *testing.T) {
			provider := &llm.FakeProvider{
				Steps: []llm.ScriptedStep{
					{
						Response: llm.Response{
							Message: llm.Message{Role: "assistant", Content: "A2"},
							Usage:   llm.Usage{TotalTokens: 12},
						},
					},
				},
			}
			inv := NewInvestigator(provider, tools.NewRegistry(), Config{Model: "gemini-2.5-flash"})
			if _, _, err := inv.FollowUp(context.Background(), detect.ErrorEvent{Service: "api", Headline: "boom"}, Diagnosis{Summary: "null cart"}, hist, "Q2"); err != nil {
				t.Fatalf("FollowUp failed: %v", err)
			}
			if len(provider.Requests) != 1 {
				t.Fatalf("expected 1 LLM request, got %d", len(provider.Requests))
			}
			msgs := provider.Requests[0].Messages
			if len(msgs) != 5 {
				t.Fatalf("expected 5 messages (system, context, Q1, A1, Q2), got %d: %+v", len(msgs), msgs)
			}
			q2Count := 0
			for _, msg := range msgs {
				if msg.Role == "user" && msg.Content == "Q2" {
					q2Count++
				}
			}
			if q2Count != 1 {
				t.Fatalf("expected Q2 exactly once, got %d in %+v", q2Count, msgs)
			}
		})
	}
}

func TestIncompleteDiagnosisAndUsage(t *testing.T) {
	partial := llm.Response{Message: llm.Message{Content: "plain text"}, Usage: llm.Usage{TotalTokens: 19}}
	p := &llm.FakeProvider{Steps: []llm.ScriptedStep{{Response: partial}}}
	inv := NewInvestigator(p, nil, Config{})
	d, err := inv.Investigate(t.Context(), detect.ErrorEvent{})
	if err != nil || d.Quality != "Partial diagnosis" {
		t.Fatal(d, err)
	}
	p.Steps = []llm.ScriptedStep{{Response: llm.Response{Usage: partial.Usage, Message: llm.Message{ToolCalls: []llm.ToolCall{{Name: "missing"}}}}}, {Err: context.DeadlineExceeded}}
	d, err = inv.Investigate(t.Context(), detect.ErrorEvent{})
	if err == nil || d.Usage.TotalTokens != 19 {
		t.Fatal("lost usage")
	}
	p.Steps = []llm.ScriptedStep{{}, {}}
	if _, err = inv.Investigate(t.Context(), detect.ErrorEvent{}); err == nil {
		t.Fatal("empty response succeeded")
	}
	if _, err = inv.Investigate(t.Context(), detect.ErrorEvent{RawBlock: strings.Repeat("a", 130<<10)}); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatal(err)
	}
}

func TestFollowUpFinalRoundUsesEvidenceAndCountsUsage(t *testing.T) {
	reg := tools.NewRegistry()
	reads := 0
	reg.Register(tools.ToolDef{Name: "read_file"}, func(context.Context, json.RawMessage) (string, error) { reads++; return "source details", nil })
	step := func(id, args string) llm.ScriptedStep {
		return llm.ScriptedStep{Response: llm.Response{Usage: llm.Usage{TotalTokens: 7}, Message: llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{{ID: id, Name: "read_file", Arguments: json.RawMessage(args)}}}}}
	}
	provider := &llm.FakeProvider{Steps: []llm.ScriptedStep{
		step("1", `{"path":"a","start_line":1}`), step("2", `{ "start_line": 1, "path": "a" }`),
		{Response: llm.Response{Usage: llm.Usage{TotalTokens: 3}, Message: llm.Message{Content: "129 and 139"}}},
	}}
	var progress []int
	inv := NewInvestigator(provider, reg, Config{OnUsage: func(u llm.Usage) { progress = append(progress, u.TotalTokens) }})
	ans, u, err := inv.FollowUp(t.Context(), detect.ErrorEvent{}, Diagnosis{Evidence: []string{"cart subtotal"}, CodeSnippet: "source context"}, nil, "totals?")
	if err != nil || ans != "129 and 139" || reads != 1 || u.TotalTokens != 17 || len(progress) != 3 || progress[1] != 14 {
		t.Fatalf("%v %q reads=%d usage=%v progress=%v", err, ans, reads, u, progress)
	}
	final := provider.Requests[2]
	if len(final.Tools) != 0 || !strings.Contains(final.Messages[1].Content, "cart subtotal") || !strings.Contains(final.Messages[1].Content, "source context") {
		t.Fatal("missing evidence or tool-free answer")
	}
	if final.Messages[6].ToolCallID != "2" || strings.Contains(final.Messages[6].Content, "source details") {
		t.Fatal("duplicate payload or missing tool reply")
	}
}

func TestFollowUpOneToolRoundThenAnswer(t *testing.T) {
	p := &llm.FakeProvider{Steps: []llm.ScriptedStep{
		{Response: llm.Response{Message: llm.Message{ToolCalls: []llm.ToolCall{{Name: "missing", ID: "1"}}}}},
		{Response: llm.Response{Message: llm.Message{Content: "need more evidence"}}},
	}}
	ans, _, err := NewInvestigator(p, nil, Config{FollowUpSteps: 1}).FollowUp(t.Context(), detect.ErrorEvent{}, Diagnosis{}, nil, "why?")
	if err != nil || ans != "need more evidence" || len(p.Requests[1].Tools) != 0 {
		t.Fatalf("no synthesis %s %v", ans, err)
	}
}
