package tools

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/DuranGZR/Vigil/internal/docker"
	"github.com/DuranGZR/Vigil/internal/redact"
)

const (
	defaultReadLines  = 60
	maxReadLines      = 120
	defaultSearchHits = 20
	maxSearchHits     = 40
	maxSearchFileSize = 1024 * 1024 // 1 MiB
)

var skippedDirs = map[string]struct{}{
	".vigil":       {},
	".git":         {},
	"node_modules": {},
	"vendor":       {},
	"dist":         {},
	"build":        {},
	"bin":          {},
	".venv":        {},
	"__pycache__":  {},
	".next":        {},
}

type readFileArgs struct {
	Path      string `json:"path"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
}

type searchCodeArgs struct {
	Query      string `json:"query"`
	MaxResults int    `json:"max_results"`
}

func registerFSTools(reg *Registry, pol *redact.Policy, mounts []docker.Mount) {
	reg.Register(ToolDef{
		Name:        "read_file",
		Description: "Read a line-numbered snippet from a source file within the project root. Sensitive files (.env*, *.pem, *.key, etc.) and path traversal are blocked.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "Relative project path or container path mapped via bind mounts.",
				},
				"start_line": map[string]any{
					"type":        "integer",
					"description": "1-based start line (optional, default 1).",
				},
				"end_line": map[string]any{
					"type":        "integer",
					"description": "1-based end line inclusive (optional, max 120 lines returned).",
				},
			},
			"required": []string{"path"},
		},
	}, func(_ context.Context, raw json.RawMessage) (string, error) {
		var args readFileArgs
		if err := json.Unmarshal(raw, &args); err != nil {
			return "", fmt.Errorf("invalid arguments: %w", err)
		}
		return readFileRange(pol, mounts, args.Path, args.StartLine, args.EndLine)
	})

	reg.Register(ToolDef{
		Name:        "search_code",
		Description: "Search for a literal text snippet across non-sensitive source files in the project root.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{
					"type":        "string",
					"description": "Case-insensitive literal text to search for.",
				},
				"max_results": map[string]any{
					"type":        "integer",
					"description": "Maximum number of matching lines to return (default 20, max 40).",
				},
			},
			"required": []string{"query"},
		},
	}, func(ctx context.Context, raw json.RawMessage) (string, error) {
		var args searchCodeArgs
		if err := json.Unmarshal(raw, &args); err != nil {
			return "", fmt.Errorf("invalid arguments: %w", err)
		}
		return searchCode(ctx, pol, args.Query, args.MaxResults)
	})
}

// ReadSnippet resolves path (including container mount paths), enforces policy, and returns
// a redacted line-numbered snippet centered around centerLine with +/- radius lines.
func ReadSnippet(pol *redact.Policy, mounts []docker.Mount, path string, centerLine int, radius int) (string, error) {
	if pol == nil {
		return "", fmt.Errorf("source policy is not configured")
	}
	if radius <= 0 {
		radius = 8
	}
	if centerLine <= 0 {
		return readFileRange(pol, mounts, path, 1, radius*2)
	}
	start := centerLine - radius
	if start < 1 {
		start = 1
	}
	end := centerLine + radius
	return readFileRange(pol, mounts, path, start, end)
}

func ResolveAllowedPath(pol *redact.Policy, mounts []docker.Mount, input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", fmt.Errorf("path must not be empty")
	}

	// First try direct validation against the host project root.
	if validated, err := pol.ValidatePath(trimmed); err == nil {
		if _, statErr := os.Stat(validated); statErr == nil {
			return validated, nil
		}
	}

	// Next attempt container-to-host mount mapping (e.g., /app/src/orders.ts -> C:\proj\src\orders.ts).
	if mapped := docker.ResolveHostPath(mounts, trimmed, pol.RootDir()); mapped != "" {
		validated, err := pol.ValidatePath(mapped)
		if err != nil {
			return "", err
		}
		return validated, nil
	}

	return pol.ValidatePath(trimmed)
}

func readFileRange(pol *redact.Policy, mounts []docker.Mount, target string, startLine, endLine int) (string, error) {
	fullPath, err := ResolveAllowedPath(pol, mounts, target)
	if err != nil {
		return "", err
	}

	f, err := os.Open(fullPath)
	if err != nil {
		return "", fmt.Errorf("open %q: %w", target, err)
	}
	defer func() { _ = f.Close() }()

	if startLine <= 0 {
		startLine = 1
	}
	if endLine <= 0 {
		endLine = startLine + defaultReadLines - 1
	}
	if endLine < startLine {
		endLine = startLine
	}
	if endLine-startLine+1 > maxReadLines {
		endLine = startLine + maxReadLines - 1
	}

	rel, relErr := filepath.Rel(pol.RootDir(), fullPath)
	displayPath := target
	if relErr == nil {
		displayPath = filepath.ToSlash(rel)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "File: %s (lines %d-%d)\n", displayPath, startLine, endLine)

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 32*1024), 512*1024)
	lineNum := 0
	found := 0
	for sc.Scan() {
		lineNum++
		if lineNum < startLine {
			continue
		}
		if lineNum > endLine {
			break
		}
		if len(sc.Bytes())+b.Len() > 32<<10 {
			b.WriteString("[file excerpt truncated]")
			break
		}
		fmt.Fprintf(&b, "%4d | %s\n", lineNum, redact.Scrub(sc.Text()))
		found++
	}
	if err := sc.Err(); err != nil {
		return "", fmt.Errorf("read %q: %w", displayPath, err)
	}
	if found == 0 {
		fmt.Fprintf(&b, "(no lines in range; file has %d lines)\n", lineNum)
	}
	return b.String(), nil
}

func searchCode(ctx context.Context, pol *redact.Policy, query string, maxResults int) (string, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return "", fmt.Errorf("query must not be empty")
	}
	if maxResults <= 0 {
		maxResults = defaultSearchHits
	}
	if maxResults > maxSearchHits {
		maxResults = maxSearchHits
	}

	lowerQuery := strings.ToLower(q)
	var hits []string

	err := filepath.WalkDir(pol.RootDir(), func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if d.IsDir() {
			if _, skip := skippedDirs[strings.ToLower(d.Name())]; skip {
				return filepath.SkipDir
			}
			return nil
		}
		if len(hits) >= maxResults {
			return filepath.SkipAll
		}
		// Enforce sensitive-file policy before opening any file.
		if _, err := pol.ValidatePath(path); err != nil {
			return nil
		}
		info, err := d.Info()
		if err != nil || !info.Mode().IsRegular() || info.Size() > maxSearchFileSize {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil || bytes.IndexByte(data, 0) >= 0 {
			return nil
		}

		rel, err := filepath.Rel(pol.RootDir(), path)
		if err != nil {
			rel = path
		}
		rel = filepath.ToSlash(rel)

		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			if strings.Contains(strings.ToLower(line), lowerQuery) {
				trimmed := strings.TrimRight(line, "\r")
				if len(trimmed) > 200 {
					trimmed = trimmed[:200] + "..."
				}
				hits = append(hits, fmt.Sprintf("%s:%d: %s", rel, i+1, trimmed))
				if len(hits) >= maxResults {
					return filepath.SkipAll
				}
			}
		}
		return nil
	})
	if err != nil && err != filepath.SkipAll {
		return "", fmt.Errorf("search failed: %w", err)
	}
	if len(hits) == 0 {
		return fmt.Sprintf("No matches found for %q.", q), nil
	}
	return strings.Join(hits, "\n"), nil
}
