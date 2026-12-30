package history

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/DuranGZR/Vigil/internal/agent"
	"github.com/DuranGZR/Vigil/internal/detect"
	"github.com/DuranGZR/Vigil/internal/redact"
)

var safeNameRe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

// Record summarizes a persisted Markdown diagnosis report stored in .vigil/history/.
type Record struct {
	FilePath string
	FileName string
	Service  string
	Severity string
	Summary  string
	ModTime  time.Time
}

// Store persists and lists redacted Markdown diagnosis reports under <sourceRoot>/.vigil/history.
type Store struct {
	dir string
}

// NewStore returns a Store rooted at <sourceRoot>/.vigil/history.
func NewStore(sourceRoot string) *Store {
	if strings.TrimSpace(sourceRoot) == "" {
		return &Store{}
	}
	return &Store{
		dir: filepath.Join(sourceRoot, ".vigil", "history"),
	}
}

// Dir returns the directory where Markdown reports are saved.
func (s *Store) Dir() string {
	return s.dir
}

// Save writes a redacted Markdown incident report and returns its full file path.
func (s *Store) Save(ev detect.ErrorEvent, diag agent.Diagnosis) (string, error) {
	if strings.TrimSpace(s.dir) == "" {
		return "", fmt.Errorf("history store directory is not configured")
	}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return "", fmt.Errorf("create history directory: %w", err)
	}

	ts := diag.GeneratedAt
	if ts.IsZero() {
		ts = ev.Timestamp
	}
	if ts.IsZero() {
		ts = time.Now()
	}

	svc := sanitizeSegment(ev.Service)
	if svc == "" {
		svc = sanitizeSegment(ev.ContainerName)
	}
	if svc == "" {
		svc = "service"
	}
	sig := sanitizeSegment(ev.Signature)
	if len(sig) > 8 {
		sig = sig[:8]
	}

	pattern := fmt.Sprintf("%s_%s_%s_*.md", ts.Format("2006-01-02_15-04-05.000000000"), svc, sig)

	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", redact.Scrub(nonEmpty(diag.Summary, ev.Headline)))
	fmt.Fprintf(&b, "- **Service:** `%s`\n", nonEmpty(ev.Service, ev.ContainerName))
	fmt.Fprintf(&b, "- **Severity:** `%s`\n", ev.Severity)
	fmt.Fprintf(&b, "- **Timestamp:** `%s`\n", ts.Format(time.RFC3339))
	fmt.Fprintf(&b, "- **Signature:** `%s`\n", ev.Signature)
	if diag.AffectedFile != "" {
		if diag.AffectedLine > 0 {
			fmt.Fprintf(&b, "- **Location:** `%s:%d`\n", diag.AffectedFile, diag.AffectedLine)
		} else {
			fmt.Fprintf(&b, "- **Location:** `%s`\n", diag.AffectedFile)
		}
	}
	if len(diag.ToolsCalled) > 0 {
		fmt.Fprintf(&b, "- **Tools used:** `%s`\n", strings.Join(diag.ToolsCalled, ", "))
	}
	if diag.Usage.TotalTokens > 0 {
		fmt.Fprintf(&b, "- **Tokens:** `%d`\n", diag.Usage.TotalTokens)
	}

	b.WriteString("\n## Root Cause\n\n")
	b.WriteString(redact.Scrub(nonEmpty(diag.RootCause, "No root cause recorded.")))
	b.WriteString("\n")

	if len(diag.Evidence) > 0 {
		b.WriteString("\n## Evidence\n\n")
		for _, item := range diag.Evidence {
			fmt.Fprintf(&b, "- %s\n", redact.Scrub(strings.TrimSpace(item)))
		}
	}

	if strings.TrimSpace(diag.SuggestedFix) != "" {
		b.WriteString("\n## Suggested Fix\n\n")
		b.WriteString(redact.Scrub(strings.TrimSpace(diag.SuggestedFix)))
		b.WriteString("\n")
	}

	if strings.TrimSpace(diag.FixPrompt) != "" {
		b.WriteString("\n## AI Fix Prompt\n\n```text\n")
		b.WriteString(redact.Scrub(strings.TrimSpace(diag.FixPrompt)))
		b.WriteString("\n```\n")
	}

	if strings.TrimSpace(ev.RawBlock) != "" {
		b.WriteString("\n## Stacktrace / Log Excerpt\n\n```text\n")
		b.WriteString(redact.Scrub(strings.TrimSpace(ev.RawBlock)))
		b.WriteString("\n```\n")
	}

	f, err := os.CreateTemp(s.dir, pattern)
	if err != nil {
		return "", err
	}
	fullPath := f.Name()
	_, err = f.WriteString(redact.Scrub(b.String()))
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(fullPath)
		return "", err
	}
	return fullPath, nil
}

// ListRecent returns up to limit Markdown reports ordered newest first.
func (s *Store) ListRecent(limit int) ([]Record, error) {
	if strings.TrimSpace(s.dir) == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read history dir %q: %w", s.dir, err)
	}

	records := make([]Record, 0, len(entries))
	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), ".md") {
			continue
		}
		info, err := ent.Info()
		if err != nil {
			continue
		}
		full := filepath.Join(s.dir, ent.Name())
		rec := Record{
			FilePath: full,
			FileName: ent.Name(),
			ModTime:  info.ModTime(),
		}
		if data, err := os.ReadFile(full); err == nil {
			parseRecordHeader(string(data), &rec)
		}
		records = append(records, rec)
	}

	sort.Slice(records, func(i, j int) bool {
		if records[i].FileName != records[j].FileName {
			return records[i].FileName > records[j].FileName
		}
		return records[i].ModTime.After(records[j].ModTime)
	})

	if limit > 0 && len(records) > limit {
		records = records[:limit]
	}
	return records, nil
}

func parseRecordHeader(content string, rec *Record) {
	lines := strings.Split(content, "\n")
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if rec.Summary == "" && strings.HasPrefix(t, "# ") {
			rec.Summary = strings.TrimSpace(strings.TrimPrefix(t, "# "))
		}
		if strings.HasPrefix(t, "- **Service:**") {
			rec.Service = strings.Trim(strings.TrimSpace(strings.TrimPrefix(t, "- **Service:**")), "`")
		}
		if strings.HasPrefix(t, "- **Severity:**") {
			rec.Severity = strings.Trim(strings.TrimSpace(strings.TrimPrefix(t, "- **Severity:**")), "`")
		}
	}
}

func sanitizeSegment(s string) string {
	out := strings.ToLower(strings.TrimSpace(s))
	out = safeNameRe.ReplaceAllString(out, "-")
	return strings.Trim(out, "-")
}

func nonEmpty(primary, fallback string) string {
	if strings.TrimSpace(primary) != "" {
		return strings.TrimSpace(primary)
	}
	return strings.TrimSpace(fallback)
}
