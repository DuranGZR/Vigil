package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DuranGZR/Vigil/internal/docker"
)

func TestDetectiveRegistryReadAndSecurity(t *testing.T) {
	root := t.TempDir()
	srcDir := filepath.Join(root, "src")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	ordersPath := filepath.Join(srcDir, "orders.ts")
	content := "const a = 1\nconst apiKey = '" + "sk-proj-" + "1234567890abcdefghijklmnop'\nconst total = cart.subtotal - cart.discount\n"
	if err := os.WriteFile(ordersPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte("DB_PASSWORD=topsecret\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	fake := &docker.FakeReader{
		Containers: map[string]docker.ContainerInfo{
			"c1-abcdef123456": {
				ID:             "c1-abcdef123456",
				ShortID:        "c1-abcdef123",
				Name:           "shop-api-1",
				ComposeProject: "shop",
				ComposeService: "api",
				Image:          "node:22",
				State:          "running",
				ExitCode:       0,
				OOMKilled:      false,
				RestartCount:   2,
				Mounts:         []docker.Mount{{Source: root, Destination: "/app"}},
			},
			"c2-fedcba654321": {
				ID:             "c2-fedcba654321",
				ShortID:        "c2-fedcba654",
				Name:           "shop-db-1",
				ComposeProject: "shop",
				ComposeService: "db",
				Image:          "postgres:16",
				State:          "running",
			},
		},
		Logs: map[string][]docker.LogLine{
			"c2-fedcba654321": {{
				ContainerID:   "c2-fedcba654321",
				ContainerName: "shop-db-1",
				Service:       "db",
				Timestamp:     time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC),
				Message:       "ERROR connection reset by peer password=supersecret",
			}},
		},
	}

	reg, err := NewDetectiveRegistry(Options{
		SourceRoot: root,
		Mounts:     []docker.Mount{{Source: root, Destination: "/app"}},
		Docker:     fake,
		Containers: []docker.ContainerInfo{fake.Containers["c1-abcdef123456"], fake.Containers["c2-fedcba654321"]},
	})
	if err != nil {
		t.Fatalf("NewDetectiveRegistry failed: %v", err)
	}

	defs := reg.Definitions()
	if len(defs) != 5 {
		t.Fatalf("expected 5 tools, got %d", len(defs))
	}

	// Container path mapped to host + secret scrubbed.
	out, err := reg.Execute(context.Background(), "read_file", json.RawMessage(`{"path":"/app/src/orders.ts","start_line":1,"end_line":3}`))
	if err != nil {
		t.Fatalf("read_file failed: %v", err)
	}
	if !strings.Contains(out, "cart.discount") {
		t.Fatalf("expected line content, got %q", out)
	}
	if strings.Contains(out, "sk-proj-") {
		t.Fatalf("read_file leaked secret: %q", out)
	}

	// Sensitive .env denied.
	if _, err := reg.Execute(context.Background(), "read_file", json.RawMessage(`{"path":".env"}`)); err == nil {
		t.Fatalf("expected .env access to be denied")
	}

	// Path traversal denied.
	if _, err := reg.Execute(context.Background(), "read_file", json.RawMessage(`{"path":"../secret.txt"}`)); err == nil {
		t.Fatalf("expected traversal access to be denied")
	}

	// search_code finds orders.ts and skips .env.
	found, err := reg.Execute(context.Background(), "search_code", json.RawMessage(`{"query":"discount"}`))
	if err != nil || !strings.Contains(found, "src/orders.ts:3:") {
		t.Fatalf("unexpected search_code result: %q (err=%v)", found, err)
	}
	envFound, err := reg.Execute(context.Background(), "search_code", json.RawMessage(`{"query":"topsecret"}`))
	if err != nil || !strings.Contains(envFound, "No matches") {
		t.Fatalf("search_code must skip .env, got %q (err=%v)", envFound, err)
	}

	// docker_logs matches compose service and scrubs password.
	logs, err := reg.Execute(context.Background(), "docker_logs", json.RawMessage(`{"container":"db","tail":10}`))
	if err != nil {
		t.Fatalf("docker_logs failed: %v", err)
	}
	if !strings.Contains(logs, "connection reset") || strings.Contains(logs, "supersecret") {
		t.Fatalf("unexpected docker_logs output: %q", logs)
	}

	// docker_inspect returns state metadata.
	insp, err := reg.Execute(context.Background(), "docker_inspect", json.RawMessage(`{"container":"api"}`))
	if err != nil || !strings.Contains(insp, "restarts=2") {
		t.Fatalf("unexpected docker_inspect output: %q (err=%v)", insp, err)
	}

	// Unknown tool error.
	if _, err := reg.Execute(context.Background(), "rm_rf", json.RawMessage(`{}`)); err == nil {
		t.Fatalf("expected unknown tool error")
	}
}

func TestRegistryTruncatesLargeOutput(t *testing.T) {
	reg := NewRegistry()
	reg.Register(ToolDef{Name: "big"}, func(context.Context, json.RawMessage) (string, error) {
		return strings.Repeat("x", maxToolOutputBytes+2048), nil
	})
	out, err := reg.Execute(context.Background(), "big", json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "truncated") {
		t.Fatalf("expected truncation marker")
	}
}

func TestReplicaSelection(t *testing.T) {
	cs := []docker.ContainerInfo{{ID: "ab1", Name: "api-1", ComposeService: "api"}, {ID: "ab2", Name: "api-2", ComposeService: "api"}}
	for _, s := range []string{"ab", "api"} {
		if _, err := matchContainer(cs, s); err == nil {
			t.Fatal("ambiguous", s)
		}
	}
	if c, err := matchContainer(cs, "api-2"); err != nil || c.ID != "ab2" {
		t.Fatal(c, err)
	}
}
