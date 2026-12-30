package redact

import (
	"fmt"
	"path/filepath"
	"strings"
)

var allowedEnvTemplates = map[string]struct{}{
	".env.example":  {},
	".env.sample":   {},
	".env.template": {},
}

var deniedExactNames = map[string]struct{}{
	"credentials.json": {},
	"secrets.yaml":     {},
	"secrets.yml":      {},
	".npmrc":           {},
	".netrc":           {},
}

var deniedExtensions = map[string]struct{}{
	".pem": {},
	".key": {},
	".p12": {},
	".pfx": {},
	".jks": {},
}

// Policy enforces root-scoped, sensitive-file-denying path validation for read-only tools.
type Policy struct {
	rootDir      string
	resolvedRoot string
}

// NewPolicy creates a Policy anchored at rootDir.
func NewPolicy(rootDir string) (*Policy, error) {
	if strings.TrimSpace(rootDir) == "" {
		return nil, fmt.Errorf("root directory must not be empty")
	}
	abs, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("resolve root directory %q: %w", rootDir, err)
	}
	clean := filepath.Clean(abs)
	resolvedRoot := clean
	if r, err := filepath.EvalSymlinks(clean); err == nil {
		resolvedRoot = filepath.Clean(r)
	}
	return &Policy{
		rootDir:      clean,
		resolvedRoot: resolvedRoot,
	}, nil
}

// RootDir returns the cleaned absolute root directory enforced by this policy.
func (p *Policy) RootDir() string {
	return p.rootDir
}

// ValidatePath resolves target within RootDir, rejects path traversal, and blocks sensitive files.
func (p *Policy) ValidatePath(target string) (string, error) {
	if strings.TrimSpace(target) == "" {
		return "", fmt.Errorf("path must not be empty")
	}

	var candidate string
	if filepath.IsAbs(target) {
		candidate = filepath.Clean(target)
	} else {
		candidate = filepath.Clean(filepath.Join(p.rootDir, target))
	}

	rel, err := filepath.Rel(p.rootDir, candidate)
	if err != nil {
		return "", fmt.Errorf("resolve relative path for %q: %w", target, err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("access denied: path %q escapes project root", target)
	}

	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		switch strings.ToLower(part) {
		case ".git", ".vigil", ".ssh", ".aws", ".gnupg", ".kube":
			return "", fmt.Errorf("access denied: private directory")
		}
	}
	base := strings.ToLower(filepath.Base(candidate))
	if isSensitiveFilename(base) {
		return "", fmt.Errorf("access denied: %q is a sensitive file", filepath.Base(candidate))
	}

	if resolved, err := filepath.EvalSymlinks(candidate); err == nil {
		resolved = filepath.Clean(resolved)
		resRel, relErr := filepath.Rel(p.resolvedRoot, resolved)
		if relErr != nil || resRel == ".." || strings.HasPrefix(resRel, ".."+string(filepath.Separator)) || filepath.IsAbs(resRel) {
			return "", fmt.Errorf("access denied: symlink %q escapes project root", target)
		}
		if isSensitiveFilename(strings.ToLower(filepath.Base(resolved))) {
			return "", fmt.Errorf("access denied: symlink %q targets a sensitive file", target)
		}
	}

	return candidate, nil
}

func isSensitiveFilename(lowerBase string) bool {
	if _, ok := allowedEnvTemplates[lowerBase]; ok {
		return false
	}
	if lowerBase == ".env" || strings.HasPrefix(lowerBase, ".env.") {
		return true
	}
	if _, ok := deniedExactNames[lowerBase]; ok {
		return true
	}
	if strings.HasPrefix(lowerBase, "id_rsa") || strings.HasPrefix(lowerBase, "id_ed25519") {
		return true
	}
	ext := filepath.Ext(lowerBase)
	if _, ok := deniedExtensions[ext]; ok {
		return true
	}
	return false
}
