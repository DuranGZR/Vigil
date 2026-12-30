package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DuranGZR/Vigil/internal/agent"
	"github.com/DuranGZR/Vigil/internal/detect"
	"github.com/DuranGZR/Vigil/internal/history"
)

func TestHistorySubcommandAcceptsPersistentSrcFlag(t *testing.T) {
	dir := t.TempDir()
	store := history.NewStore(dir)
	ev := detect.ErrorEvent{
		Signature: "abcdef1234567890",
		Service:   "api",
		Severity:  detect.SeverityError,
		Headline:  "boom in checkout",
		Timestamp: time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC),
	}
	if _, err := store.Save(ev, agent.Diagnosis{Summary: "checkout crash"}); err != nil {
		t.Fatalf("seed history report: %v", err)
	}

	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w

	cmd := newRootCmd()
	cmd.SetArgs([]string{"history", "--src", dir})
	execErr := cmd.Execute()

	_ = w.Close()
	os.Stdout = origStdout
	var out bytes.Buffer
	_, _ = io.Copy(&out, r)
	_ = r.Close()

	if execErr != nil {
		t.Fatalf("vigil history --src failed: %v", execErr)
	}
	if !strings.Contains(out.String(), "checkout crash") {
		t.Fatalf("expected saved summary in output, got %q", out.String())
	}
}

func TestSettingsIsolation(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("UNRELATED=foo\nVIGIL_MODEL=\"override\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	project, err := readSettings(path)
	if err != nil || len(project) != 1 || project["VIGIL_MODEL"] != "override" {
		t.Fatal("unexpected settings")
	}
	global := settings{"GEMINI_API_KEY": "fake"}
	for _, base := range []string{"https://example.org/v1", "http://localhost:11434/v1", "http://[::1]:1234/v1"} {
		project["VIGIL_BASE_URL"] = base
		cfg, err := mergeSettings(cliFlags{}, settings{}, project, global)
		if err != nil || cfg.APIKey.IsSet() {
			t.Fatal("key carried across providers", err)
		}
	}
	cfg, err := mergeSettings(cliFlags{baseURL: "https://example.org/v1"}, global)
	if err != nil || cfg.APIKey.IsSet() {
		t.Fatal("CLI leaked a key")
	}
	cfg, err = mergeSettings(cliFlags{}, settings{"VIGIL_API_KEY": "bound", "VIGIL_BASE_URL": "https://example.org/v1"}, project, global)
	if err != nil || cfg.APIKey.Value() != "bound" {
		t.Fatal("provider key lost")
	}
	if _, err = mergeSettings(cliFlags{baseURL: "http://localhost.example.org"}, global); err == nil {
		t.Fatal("non-local HTTP")
	}
	cfg, err = mergeSettings(cliFlags{}, settings{}, settings{"VIGIL_MODEL": "project"}, global)
	if err != nil || cfg.APIKey.Value() != "fake" || cfg.Model != "project" {
		t.Fatal("fallback")
	}
}

func TestReadOnlyFlagRegistered(t *testing.T) {
	f := newRootCmd().Flags().Lookup("read-only")
	if f == nil {
		t.Fatal("expected --read-only flag to be registered on root command")
	}
	if f.DefValue != "false" {
		t.Fatalf("--read-only default = %q, want false", f.DefValue)
	}
}

func TestInitWizardWritesGeminiAndOllamaConfigs(t *testing.T) {
	dir := t.TempDir()
	geminiPath := filepath.Join(dir, "gemini.env")
	secretKey := "synthetic-unit-test-key-0001"
	var out bytes.Buffer
	in := strings.NewReader("1\n\n" + secretKey + "\n")
	if err := runInitWizard(in, &out, geminiPath); err != nil {
		t.Fatalf("gemini init wizard failed: %v", err)
	}
	if strings.Contains(out.String(), secretKey) {
		t.Fatalf("init wizard echoed API key to stdout: %s", out.String())
	}
	data, err := os.ReadFile(geminiPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "GEMINI_API_KEY="+secretKey) || !strings.Contains(string(data), "VIGIL_MODEL=gemini-flash-lite-latest") {
		t.Fatalf("unexpected gemini env file: %q", string(data))
	}

	ollamaPath := filepath.Join(dir, "ollama.env")
	out.Reset()
	if err := runInitWizard(strings.NewReader("2\n\n"), &out, ollamaPath); err != nil {
		t.Fatalf("ollama init wizard failed: %v", err)
	}
	data, err = os.ReadFile(ollamaPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "VIGIL_BASE_URL=http://localhost:11434/v1") || !strings.Contains(string(data), "VIGIL_MODEL=qwen2.5-coder:3b") {
		t.Fatalf("unexpected ollama env file: %q", string(data))
	}
}

func TestInitPreservesSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("# keep\nVIGIL_HISTORY_ENABLED=false\nGEMINI_API_KEY=old\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := runInitWizard(strings.NewReader("2\n\n"), io.Discard, path); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(b), "# keep\nVIGIL_HISTORY_ENABLED=false") || strings.Contains(string(b), "old") || strings.Count(string(b), "VIGIL_MODEL") != 1 {
		t.Fatal("settings changed")
	}
}
