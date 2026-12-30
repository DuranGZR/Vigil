package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/DuranGZR/Vigil/internal/redact"
)

const gitTimeout = 5 * time.Second

type gitDiffArgs struct {
	Path   string `json:"path"`
	Staged bool   `json:"staged"`
}

func registerGitTool(reg *Registry, pol *redact.Policy) {
	reg.Register(ToolDef{
		Name:        "git_diff",
		Description: "Show recent uncommitted git diff in the project root (read-only). Optionally filter to a single allowed file path or staged changes.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "Optional relative file path to diff.",
				},
				"staged": map[string]any{
					"type":        "boolean",
					"description": "Set true to inspect staged (--cached) changes.",
				},
			},
		},
	}, func(ctx context.Context, raw json.RawMessage) (string, error) {
		var args gitDiffArgs
		if len(raw) > 0 && string(raw) != "null" {
			if err := json.Unmarshal(raw, &args); err != nil {
				return "", fmt.Errorf("invalid arguments: %w", err)
			}
		}
		return runGitDiff(ctx, pol, args)
	})
}

func runGitDiff(ctx context.Context, pol *redact.Policy, args gitDiffArgs) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, gitTimeout)
	defer cancel()
	base := []string{"--literal-pathspecs", "-C", pol.RootDir(), "diff", "--relative", "--no-renames", "--no-ext-diff", "--no-textconv", "--no-color"}
	if args.Staged {
		base = append(base, "--cached")
	}
	scope := "."
	if strings.TrimSpace(args.Path) != "" {
		validated, err := pol.ValidatePath(args.Path)
		if err != nil {
			return "", err
		}
		rel, err := filepath.Rel(pol.RootDir(), validated)
		if err != nil {
			return "", err
		}
		scope = filepath.ToSlash(rel)
	}
	names, err := gitOutput(ctx, append(base, "--name-only", "-z", "--", scope), 1<<20)
	if err != nil {
		return "", err
	}
	paths := []string{}
	size := 0
	for _, name := range strings.Split(names, "\x00") {
		if name == "" {
			continue
		}
		if _, err := pol.ValidatePath(name); err != nil {
			continue
		}
		size += len(name) + 3
		if size > 12000 {
			return "", fmt.Errorf("large diff: select a single file")
		}
		paths = append(paths, name)
	}
	if len(paths) == 0 {
		return "No permitted changes found.", nil
	}
	return gitOutput(ctx, append(append(base, "--stat", "--patch", "--"), paths...), 64<<10)
}

type limitedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	n := min(len(p), b.limit-b.buf.Len())
	_, _ = b.buf.Write(p[:n])
	if n < len(p) {
		return n, fmt.Errorf("diff exceeds output limit")
	}
	return n, nil
}
func gitOutput(ctx context.Context, args []string, limit int) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	out := &limitedBuffer{limit: limit}
	cmd.Stdout = out
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if out.buf.Len() == limit {
			return "", fmt.Errorf("large Git output: narrow the file selection")
		}
		return "", fmt.Errorf("git diff unavailable: %w", err)
	}
	return out.buf.String(), nil
}
