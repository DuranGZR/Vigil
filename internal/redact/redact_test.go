package redact

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScrubSecrets(t *testing.T) {
	cases := []struct {
		name   string
		input  string
		secret string
		keep   string
	}{
		{
			name:   "bearer token",
			input:  "Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.abcdef",
			secret: "eyJhbGciOiJIUzI1NiJ9.abcdef",
			keep:   "Authorization: Bearer [REDACTED]",
		},
		{
			name:   "basic auth",
			input:  "Authorization: Basic dXNlcjpwYXNz",
			secret: "dXNlcjpwYXNz",
			keep:   "Authorization: Basic [REDACTED]",
		},
		{
			name:   "jwt",
			input:  "tok=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c",
			secret: "SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c",
			keep:   "[REDACTED]",
		},
		{
			name:   "gemini api key",
			input:  "calling with " + "AIza" + "SyDUMMYKEY1234567890abcdefgh",
			secret: "AIza" + "SyDUMMYKEY1234567890abcdefgh",
			keep:   "calling with [REDACTED]",
		},
		{
			name:   "openai key",
			input:  "key " + "sk-proj-" + "1234567890abcdefghijklmnop",
			secret: "sk-proj-" + "1234567890abcdefghijklmnop",
			keep:   "key [REDACTED]",
		},
		{
			name:   "github token",
			input:  "auth " + "ghp_" + "1234567890abcdefghijklmnopqr",
			secret: "ghp_" + "1234567890abcdefghijklmnopqr",
			keep:   "auth [REDACTED]",
		},
		{
			name:   "url credentials",
			input:  "postgres://admin:supersecret@localhost:5432/app",
			secret: "supersecret",
			keep:   "postgres://admin:[REDACTED]@localhost:5432/app",
		},
		{
			name:   "env style password",
			input:  "DB_PASSWORD=myTopSecretPassword123",
			secret: "myTopSecretPassword123",
			keep:   "DB_PASSWORD=[REDACTED]",
		},
		{
			name:   "json api_key",
			input:  `{"api_key": "abc-123-xyz", "status": "ok"}`,
			secret: "abc-123-xyz",
			keep:   `"api_key": "[REDACTED]"`,
		},
		{
			name:   "pem private key block",
			input:  "before\n-----BEGIN RSA PRIVATE KEY-----\nMIIEowIBAAKCAQEA\n-----END RSA PRIVATE KEY-----\nafter",
			secret: "MIIEowIBAAKCAQEA",
			keep:   "before\n[REDACTED]\nafter",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Scrub(tc.input)
			if strings.Contains(got, tc.secret) {
				t.Fatalf("Scrub leaked secret %q in %q", tc.secret, got)
			}
			if !strings.Contains(got, tc.keep) {
				t.Fatalf("Scrub(%q) = %q, want substring %q", tc.input, got, tc.keep)
			}
		})
	}
}

func TestScrubPreservesSafeText(t *testing.T) {
	input := "2026-12-30T09:00:00Z ERROR POST /checkout 500 TypeError at src/orders.ts:42"
	if got := Scrub(input); got != input {
		t.Fatalf("Scrub modified safe text:\n got: %q\nwant: %q", got, input)
	}
	if got := Scrub(""); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}

func TestScrubIdempotentAndNoDoubleBrackets(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{
			input: "GEMINI_API_KEY=" + "AIza" + "SyFAKECANARY12345678901234567890123",
			want:  "GEMINI_API_KEY=[REDACTED]",
		},
		{
			input: "OPENAI_API_KEY=" + "sk-proj-" + "1234567890abcdefghijklmnop",
			want:  "OPENAI_API_KEY=[REDACTED]",
		},
		{
			input: "GITHUB_TOKEN=" + "ghp_" + "1234567890abcdefghijklmnopqr",
			want:  "GITHUB_TOKEN=[REDACTED]",
		},
		{
			input: "GEMINI_API_KEY=" + "AIza" + "SyFAKECANARY12345678901234567890123 dsn=postgres://admin:secretpass@db:5432/app",
			want:  "GEMINI_API_KEY=[REDACTED] dsn=postgres://admin:[REDACTED]@db:5432/app",
		},
	}

	for _, tc := range cases {
		once := Scrub(tc.input)
		if once != tc.want {
			t.Fatalf("Scrub(%q)\n got: %q\nwant: %q", tc.input, once, tc.want)
		}
		if strings.Contains(once, "[REDACTED]]") {
			t.Fatalf("Scrub produced double closing bracket in %q", once)
		}
		if twice := Scrub(once); twice != once {
			t.Fatalf("Scrub is not idempotent:\n once: %q\ntwice: %q", once, twice)
		}
	}
}

func TestPolicyValidatePath(t *testing.T) {
	root := t.TempDir()
	pol, err := NewPolicy(root)
	if err != nil {
		t.Fatalf("NewPolicy failed: %v", err)
	}

	allowed := []string{
		"src/orders.ts",
		filepath.Join(root, "internal", "app.go"),
		".env.example",
		"config/.env.template",
		"docs/.env.sample",
	}
	for _, p := range allowed {
		got, err := pol.ValidatePath(p)
		if err != nil {
			t.Errorf("expected %q to be allowed, got error: %v", p, err)
		}
		if !filepath.IsAbs(got) {
			t.Errorf("expected absolute path for %q, got %q", p, got)
		}
	}

	denied := []string{
		"",
		"../outside.txt",
		"src/../../outside.txt",
		filepath.Join(filepath.Dir(root), "other.go"),
		".env",
		".env.local",
		"apps/api/.env.production",
		"certs/server.pem",
		"certs/private.key",
		"certs/app.p12",
		"certs/app.pfx",
		"certs/trust.jks",
		"ssh/id_rsa",
		"ssh/id_ed25519.pub",
		"config/credentials.json",
		"config/secrets.yaml",
		"config/secrets.yml",
		".npmrc",
		".netrc",
	}
	for _, p := range denied {
		if got, err := pol.ValidatePath(p); err == nil {
			t.Errorf("expected %q to be denied, got %q", p, got)
		}
	}
}

func TestNewPolicyRejectsEmptyRoot(t *testing.T) {
	if _, err := NewPolicy("   "); err == nil {
		t.Fatalf("expected error for empty root directory")
	}
}

func TestPolicyBlocksSymlinkEscapeAndSensitiveAlias(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("top-secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	envFile := filepath.Join(root, ".env")
	if err := os.WriteFile(envFile, []byte("API_KEY=secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	escapeLink := filepath.Join(root, "escape.txt")
	if err := os.Symlink(outsideFile, escapeLink); err != nil {
		t.Skipf("symlink creation unavailable in this environment: %v", err)
	}
	envLink := filepath.Join(root, "config-copy.txt")
	if err := os.Symlink(envFile, envLink); err != nil {
		t.Skipf("symlink creation unavailable in this environment: %v", err)
	}

	pol, err := NewPolicy(root)
	if err != nil {
		t.Fatalf("NewPolicy failed: %v", err)
	}
	if _, err := pol.ValidatePath("escape.txt"); err == nil {
		t.Fatal("expected symlink escaping root to be denied")
	}
	if _, err := pol.ValidatePath("config-copy.txt"); err == nil {
		t.Fatal("expected symlink targeting .env to be denied")
	}
}
