package detect

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strconv"
	"strings"
)

var (
	ansiEscapeRe  = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)
	tsRe          = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:[.,:]\d+)?(?:\s*(?:Z|[+-]\d{2}:?\d{2}))?\b`)
	reqIDRe       = regexp.MustCompile(`(?i)\b(req|req_id|request_id|trace_id|span_id|correlation_id)=[^\s,;]+`)
	uuidRe        = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)
	hexRe         = regexp.MustCompile(`(?i)\b0x[0-9a-f]+\b|\b[0-9a-f]{12,}\b`)
	ipv4Re        = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	httpContextRe = regexp.MustCompile(`(?i)\b(?:GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS|HTTP|status(?:_code)?)\b`)
	numRe         = regexp.MustCompile(`\b\d+\b`)
	wsRe          = regexp.MustCompile(`\s+`)

	// Stacktrace source frame extractors ordered from most specific to generic.
	pyFrameRe     = regexp.MustCompile(`File "([^"]+\.py)", line (\d+)`)
	nodeParenRe   = regexp.MustCompile(`at\s+.+?\(([^()\s]+?\.[a-zA-Z0-9]+):(\d+)(?::\d+)?\)`)
	nodePlainRe   = regexp.MustCompile(`(?m)^\s*at\s+([^()\s]+?\.[a-zA-Z0-9]+):(\d+)(?::\d+)?`)
	goFrameRe     = regexp.MustCompile(`(?m)^\s*([^\s:]+\.go):(\d+)\b`)
	genericFileRe = regexp.MustCompile(`([A-Za-z0-9_./\\-]+\.(?:go|py|ts|tsx|js|jsx|mjs|cjs|rs|java|kt|rb|php|cs|cpp|c)):(\d+)`)
)

// StripANSI removes terminal color and cursor escape sequences from log lines.
func StripANSI(s string) string {
	if !strings.ContainsRune(s, '\x1b') {
		return s
	}
	return ansiEscapeRe.ReplaceAllString(s, "")
}

// Normalize replaces high-cardinality tokens (timestamps, UUIDs, hex values, IPs, numbers)
// with stable placeholders so repeated instances of the same error collapse to one signature.
func Normalize(msg string) string {
	s := strings.TrimSpace(StripANSI(msg))
	if s == "" {
		return ""
	}
	s = tsRe.ReplaceAllString(s, "<TS>")
	s = reqIDRe.ReplaceAllString(s, "$1=<ID>")
	s = uuidRe.ReplaceAllString(s, "<UUID>")
	s = hexRe.ReplaceAllString(s, "<HEX>")
	s = ipv4Re.ReplaceAllString(s, "<IP>")
	preserveStatus := httpContextRe.MatchString(s)
	s = numRe.ReplaceAllStringFunc(s, func(n string) string {
		if preserveStatus && len(n) == 3 && n[0] == '5' {
			return n
		}
		return "<NUM>"
	})
	s = wsRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

// Signature returns a stable 16-hex-char SHA-256 fingerprint for an error headline in a service.
func Signature(service, headline string) string {
	return normalizedSignature(service, Normalize(headline))
}
func normalizedSignature(service, normalized string) string {
	norm := strings.ToLower(strings.TrimSpace(service)) + "\n" + normalized
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:8])
}

type sourceCandidate struct {
	file string
	line int
}

// ExtractSourceRef finds the most likely application source file and line number in an error block.
// It prefers non-dependency / non-stdlib frames over library frames.
func ExtractSourceRef(block string) (file string, line int, ok bool) {
	block = StripANSI(block)
	if strings.TrimSpace(block) == "" {
		return "", 0, false
	}

	var candidates []sourceCandidate
	collect := func(re *regexp.Regexp) {
		matches := re.FindAllStringSubmatch(block, -1)
		for _, m := range matches {
			if len(m) < 3 {
				continue
			}
			f := strings.TrimSpace(m[1])
			// Strip file:// URI prefixes commonly emitted by ESM Node stacks.
			f = strings.TrimPrefix(f, "file://")
			n, err := strconv.Atoi(m[2])
			if err != nil || n <= 0 || f == "" {
				continue
			}
			candidates = append(candidates, sourceCandidate{file: f, line: n})
		}
	}

	collect(pyFrameRe)
	collect(nodeParenRe)
	collect(nodePlainRe)
	collect(goFrameRe)
	collect(genericFileRe)

	if len(candidates) == 0 {
		return "", 0, false
	}

	// Python tracebacks put the deepest (closest to failure) frame last;
	// keep first non-vendor frame for Node/Go/generic, or last non-vendor for Python.
	var pyApp *sourceCandidate
	var firstApp *sourceCandidate
	for i := range candidates {
		c := &candidates[i]
		if isVendorOrStdlib(c.file) {
			continue
		}
		if strings.HasSuffix(strings.ToLower(c.file), ".py") {
			pyApp = c
			continue
		}
		if firstApp == nil {
			firstApp = c
		}
	}
	if firstApp != nil {
		return firstApp.file, firstApp.line, true
	}
	if pyApp != nil {
		return pyApp.file, pyApp.line, true
	}

	return candidates[0].file, candidates[0].line, true
}

func isVendorOrStdlib(p string) bool {
	lower := strings.ToLower(strings.ReplaceAll(p, "\\", "/"))
	switch {
	case strings.Contains(lower, "node_modules/"),
		strings.Contains(lower, "site-packages/"),
		strings.Contains(lower, "dist-packages/"),
		strings.Contains(lower, "/usr/lib/python"),
		strings.Contains(lower, "/usr/local/lib/python"),
		strings.Contains(lower, "/usr/local/go/src/"),
		strings.HasPrefix(lower, "node:internal/"),
		strings.HasPrefix(lower, "internal/"):
		return true
	default:
		return false
	}
}
