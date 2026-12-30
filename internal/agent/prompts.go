package agent

import (
	"fmt"
	"strings"

	"github.com/DuranGZR/Vigil/internal/detect"
	"github.com/DuranGZR/Vigil/internal/docker"
	"github.com/DuranGZR/Vigil/internal/redact"
)

const detectiveSystemPrompt = `You are vigil, a senior DevOps and runtime debugging detective.
A live Docker container emitted an error event. Your job is to investigate using your read-only tools before answering.

Investigation protocol:
1. Inspect the referenced source file with read_file when a file path is present.
2. If helpful, use search_code, git_diff, docker_logs (for sibling containers like db/redis/worker), or docker_inspect (for exit code/OOM/restarts/resources).
3. Gather concrete evidence instead of guessing. Do NOT invent file paths, line numbers, or code you did not read.
4. Once you have enough evidence, respond ONLY with a single JSON object (no markdown fences) matching this exact schema:
{
  "summary": "One-sentence crisp description of what broke",
  "root_cause": "Evidence-backed explanation of why it broke",
  "affected_file": "relative/path/to/file.ext or empty string",
  "affected_line": 0,
  "related_files": ["other/file.ext:line if relevant"],
  "evidence": ["bullet 1 with concrete fact", "bullet 2"],
  "suggested_fix": "Specific, minimal fix recommendation",
  "verification": "Concrete command or scenario to verify the fix works",
  "fix_prompt": "One-sentence concise task summary for an AI coding assistant"
}`

const followUpSystemPrompt = `You are vigil, a senior DevOps and runtime debugging detective.
Answer the developer's follow-up question about the active Docker error incident concisely and accurately.
Use your read-only tools if you need to check additional files, git diffs, or container logs.`

// PromptBundleOptions supplies live runtime metadata embedded into exported AI coding prompts.
type PromptBundleOptions struct {
	RepeatCount int
	IsSpike     bool
	Stats       *docker.ContainerStats
}

// BuildFixPrompt produces a rich, deterministic, evidence-backed Markdown prompt bundle
// designed to paste straight into Codex, Cursor, Antigravity, Claude Code, or OpenCode.
// All output passes through redact.Scrub as a final clipboard safety lock.
func BuildFixPrompt(ev detect.ErrorEvent, d Diagnosis, opts PromptBundleOptions) string {
	var b strings.Builder

	svc := nonEmptyStr(ev.Service, ev.ContainerName)
	b.WriteString("# Fix Docker Runtime Error (detected by vigil)\n\n")

	if svc != "" {
		fmt.Fprintf(&b, "- **Service:** `%s`\n", svc)
	}
	if ev.Severity != "" {
		fmt.Fprintf(&b, "- **Severity:** `%s`\n", ev.Severity)
	}
	repeats := opts.RepeatCount
	if repeats <= 0 {
		repeats = ev.Count
	}
	if repeats > 0 {
		occ := fmt.Sprintf("×%d", repeats)
		if opts.IsSpike {
			occ += " [SPIKE]"
		}
		fmt.Fprintf(&b, "- **Occurrences:** %s\n", occ)
	}
	if loc := formatLocation(d.AffectedFile, d.AffectedLine); loc != "" {
		fmt.Fprintf(&b, "- **Location:** `%s`\n", loc)
	}
	if len(d.RelatedFiles) > 0 {
		fmt.Fprintf(&b, "- **Related files:** %s\n", strings.Join(wrapBackticks(d.RelatedFiles), ", "))
	}
	if opts.Stats != nil && opts.Stats.MemLimitBytes > 0 {
		fmt.Fprintf(&b, "- **Resources:** cpu=%.1f%%, mem=%.0f%% (%.1f MiB / %.1f MiB), pids=%d\n",
			opts.Stats.CPUPercent,
			opts.Stats.MemPercent,
			float64(opts.Stats.MemUsedBytes)/(1024*1024),
			float64(opts.Stats.MemLimitBytes)/(1024*1024),
			opts.Stats.PIDs,
		)
	}
	summary := nonEmptyStr(d.Summary, ev.Headline)
	if d.Quality != "" {
		fmt.Fprintf(&b, "- **Assessment:** %s\n", d.Quality)
	}
	if len(d.ToolsCalled) > 0 {
		fmt.Fprintf(&b, "- **Tools requested:** %s\n", strings.Join(d.ToolsCalled, ", "))
	}
	if summary != "" {
		fmt.Fprintf(&b, "- **Error:** %s\n", summary)
	}

	if strings.TrimSpace(d.RootCause) != "" {
		b.WriteString("\n## Root Cause\n\n")
		b.WriteString(strings.TrimSpace(d.RootCause))
		b.WriteByte('\n')
	}

	if len(d.Evidence) > 0 {
		b.WriteString("\n## Evidence\n\n")
		for _, item := range d.Evidence {
			if t := strings.TrimSpace(item); t != "" {
				fmt.Fprintf(&b, "- %s\n", t)
			}
		}
	}

	if strings.TrimSpace(d.CodeSnippet) != "" {
		b.WriteString("\n## Code Context\n\n```text\n")
		b.WriteString(markOffendingLine(d.CodeSnippet, d.AffectedLine))
		b.WriteString("\n```\n")
	}

	if strings.TrimSpace(d.GitDiffHint) != "" {
		b.WriteString("\n## Recent Git Diff\n\n```diff\n")
		b.WriteString(strings.TrimSpace(d.GitDiffHint))
		b.WriteString("\n```\n")
	}

	if len(ev.ContextLines) > 0 || strings.TrimSpace(ev.RawBlock) != "" {
		b.WriteString("\n## Log Context & Stacktrace\n\n```text\n")
		if len(ev.ContextLines) > 0 {
			start := len(ev.ContextLines) - 5
			if start < 0 {
				start = 0
			}
			for _, l := range ev.ContextLines[start:] {
				b.WriteString(strings.TrimRight(l, "\r\n"))
				b.WriteByte('\n')
			}
			if strings.TrimSpace(ev.RawBlock) != "" {
				b.WriteString("---\n")
			}
		}
		if raw := strings.TrimSpace(ev.RawBlock); raw != "" {
			if len(raw) > 1200 {
				raw = raw[:1200] + "\n..."
			}
			b.WriteString(raw)
			b.WriteByte('\n')
		}
		b.WriteString("```\n")
	}

	if strings.TrimSpace(d.SuggestedFix) != "" {
		b.WriteString("\n## Suggested Direction\n\n")
		b.WriteString(strings.TrimSpace(d.SuggestedFix))
		b.WriteByte('\n')
	}

	b.WriteString("\n## Fix & Verification Instructions\n\n")
	b.WriteString("1. Implement the smallest clean fix that addresses the root cause (avoid unrelated refactors).\n")
	b.WriteString("2. Add or update a targeted test covering this exact failure case.\n")
	if v := strings.TrimSpace(d.Verification); v != "" {
		fmt.Fprintf(&b, "3. Verify: %s\n", v)
	} else {
		b.WriteString("3. Run the relevant test suite and confirm the error no longer reproduces in Docker.\n")
	}

	return redact.Scrub(b.String())
}

// BuildCompactPrompt produces a crisp 4-6 line prompt suitable for quick chat follow-ups.
// All output passes through redact.Scrub as a final clipboard safety lock.
func BuildCompactPrompt(ev detect.ErrorEvent, d Diagnosis, opts PromptBundleOptions) string {
	var b strings.Builder

	loc := formatLocation(d.AffectedFile, d.AffectedLine)
	svc := nonEmptyStr(ev.Service, ev.ContainerName)
	header := "Fix"
	if svc != "" {
		header += " `" + svc + "`"
	}
	if loc != "" {
		header += " error at `" + loc + "`"
	} else {
		header += " runtime error"
	}
	if opts.RepeatCount > 1 {
		header += fmt.Sprintf(" (×%d", opts.RepeatCount)
		if opts.IsSpike {
			header += ", spike"
		}
		header += ")"
	}
	if d.Quality != "" {
		header += " [" + d.Quality + "]"
	}
	header += ": " + nonEmptyStr(d.Summary, ev.Headline)
	b.WriteString(header)
	b.WriteByte('\n')

	if rc := strings.TrimSpace(d.RootCause); rc != "" {
		fmt.Fprintf(&b, "Cause: %s\n", rc)
	}
	if fix := strings.TrimSpace(d.SuggestedFix); fix != "" {
		fmt.Fprintf(&b, "Direction: %s\n", fix)
	}
	if v := strings.TrimSpace(d.Verification); v != "" {
		fmt.Fprintf(&b, "Verify: %s\n", v)
	} else {
		b.WriteString("Please make the smallest clean fix, add a targeted test, and verify.\n")
	}

	return redact.Scrub(strings.TrimRight(b.String(), "\n"))
}

func markOffendingLine(snippet string, targetLine int) string {
	lines := strings.Split(strings.TrimRight(snippet, "\n"), "\n")
	if targetLine <= 0 {
		return strings.Join(lines, "\n")
	}
	prefix := fmt.Sprintf("%4d |", targetLine)
	for i, l := range lines {
		if strings.HasPrefix(l, prefix) {
			lines[i] = ">>> " + l
		} else if i > 0 || !strings.HasPrefix(l, "File:") {
			lines[i] = "    " + l
		}
	}
	return strings.Join(lines, "\n")
}

func formatLocation(file string, line int) string {
	f := strings.TrimSpace(file)
	if f == "" {
		return ""
	}
	if line > 0 {
		return fmt.Sprintf("%s:%d", f, line)
	}
	return f
}

func wrapBackticks(items []string) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		t := strings.TrimSpace(it)
		if t != "" {
			out = append(out, "`"+t+"`")
		}
	}
	return out
}

func nonEmptyStr(primary, fallback string) string {
	if strings.TrimSpace(primary) != "" {
		return strings.TrimSpace(primary)
	}
	return strings.TrimSpace(fallback)
}
