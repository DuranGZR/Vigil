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

func TestLoadDotEnvRespectsExistingValues(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	if err := os.WriteFile(envPath, []byte("VIGIL_TEST_EXISTING=from-file\nVIGIL_TEST_FALLBACK=\"loaded-ok\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("VIGIL_TEST_EXISTING", "from-env")
	_ = os.Unsetenv("VIGIL_TEST_FALLBACK")
	t.Cleanup(func() { _ = os.Unsetenv("VIGIL_TEST_FALLBACK") })

	loadDotEnv(envPath)

	if got := os.Getenv("VIGIL_TEST_EXISTING"); got != "from-env" {
		t.Fatalf("VIGIL_TEST_EXISTING = %q, want from-env", got)
	}
	if got := os.Getenv("VIGIL_TEST_FALLBACK"); got != "loaded-ok" {
		t.Fatalf("VIGIL_TEST_FALLBACK = %q, want loaded-ok", got)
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
