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
	cmdArgs := []string{"-C", pol.RootDir(), "diff", "--no-color", "--stat", "--patch"}
	if args.Staged {
		cmdArgs = append(cmdArgs, "--cached")
	}

	if strings.TrimSpace(args.Path) != "" {
		validated, err := pol.ValidatePath(args.Path)
		if err != nil {
			return "", err
		}
		rel, err := filepath.Rel(pol.RootDir(), validated)
		if err != nil {
			return "", fmt.Errorf("relative path failed: %w", err)
		}
		cmdArgs = append(cmdArgs, "--", filepath.ToSlash(rel))
	}

	tctx, cancel := context.WithTimeout(ctx, gitTimeout)
	defer cancel()

	cmd := exec.CommandContext(tctx, "git", cmdArgs...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		errText := strings.TrimSpace(stderr.String())
		if strings.Contains(strings.ToLower(errText), "not a git repository") {
			return "Project root is not a git repository.", nil
		}
		if tctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("git diff timed out after %s", gitTimeout)
		}
		if errText != "" {
			return "", fmt.Errorf("git diff failed: %s", errText)
		}
		return "", fmt.Errorf("git diff failed: %w", err)
	}

	out := strings.TrimSpace(stdout.String())
	if out == "" {
		return "No uncommitted git changes found.", nil
	}
	return out, nil
}
