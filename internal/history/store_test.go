package history

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/DuranGZR/Vigil/internal/agent"
	"github.com/DuranGZR/Vigil/internal/detect"
)

func TestStoreSaveRedactsAndListsNewestFirst(t *testing.T) {
	root := t.TempDir()
	st := NewStore(root)

	ev1 := detect.ErrorEvent{
		Signature: "aaaa1111bbbb2222",
		Service:   "api",
		Severity:  detect.SeverityError,
		Headline:  "boom token=supersecret123",
		RawBlock:  "Authorization: Bearer abcdef123456789",
		Timestamp: time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC),
	}
	d1 := agent.Diagnosis{
		Summary:      "First error",
		RootCause:    "Bad token handling",
		AffectedFile: "src/auth.ts",
		AffectedLine: 18,
		Evidence:     []string{"Header missing"},
		SuggestedFix: "Validate header first",
		FixPrompt:    "Fix src/auth.ts:18",
		GeneratedAt:  ev1.Timestamp,
	}

	path1, err := st.Save(ev1, d1)
	if err != nil {
		t.Fatalf("Save 1 failed: %v", err)
	}
	raw, err := os.ReadFile(path1)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Contains(text, "supersecret123") || strings.Contains(text, "abcdef123456789") {
		t.Fatalf("history report leaked secret:\n%s", text)
	}
	if !strings.Contains(text, "## AI Fix Prompt") || !strings.Contains(text, "src/auth.ts:18") {
		t.Fatalf("unexpected report contents:\n%s", text)
	}

	ev2 := ev1
	ev2.Signature = "cccc3333dddd4444"
	ev2.Service = "worker"
	ev2.Timestamp = ev1.Timestamp.Add(2 * time.Minute)
	d2 := d1
	d2.Summary = "Second error"
	d2.GeneratedAt = ev2.Timestamp
	if _, err := st.Save(ev2, d2); err != nil {
		t.Fatalf("Save 2 failed: %v", err)
	}

	recs, err := st.ListRecent(10)
	if err != nil {
		t.Fatalf("ListRecent failed: %v", err)
	}
	if len(recs) != 2 {
		t.Fatalf("expected 2 records, got %d", len(recs))
	}
	if recs[0].Service != "worker" || recs[0].Summary != "Second error" {
		t.Fatalf("expected newest report first, got %+v", recs[0])
	}
}

func TestSameSecondReportsKeepBoth(t *testing.T) {
	s := NewStore(t.TempDir())
	ev := detect.ErrorEvent{Service: "api", Signature: "ab", Timestamp: time.Now()}
	first, err := s.Save(ev, agent.Diagnosis{Summary: "first"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.Save(ev, agent.Diagnosis{Summary: "second"})
	if err != nil || first == second {
		t.Fatal("collision", err)
	}
	b, err := os.ReadFile(first)
	if err != nil || !strings.Contains(string(b), "first") {
		t.Fatal("overwritten")
	}
}
