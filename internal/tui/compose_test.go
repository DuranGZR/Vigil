package tui

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/DuranGZR/Vigil/internal/config"
	"github.com/DuranGZR/Vigil/internal/docker"
	"github.com/DuranGZR/Vigil/internal/llm"
)

// VIGIL_COMPOSE_TEST=1 requires Docker Compose and an existing alpine:latest image.
func TestLiveCompose(t *testing.T) {
	if os.Getenv("VIGIL_COMPOSE_TEST") != "1" {
		t.Skip("opt-in local Docker test")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 65*time.Second)
	defer cancel()
	name := fmt.Sprintf("vigiltest%d", time.Now().UnixNano())
	dir := t.TempDir()
	file := filepath.Join(dir, "compose.yaml")
	manifest := "services:\n"
	for _, svc := range []string{"api", "worker", "db"} {
		manifest += fmt.Sprintf("  %s:\n    image: alpine:latest\n    network_mode: none\n    command: ['sh','-c','sleep 2; echo ERROR %s-synthetic; sleep 100']\n", svc, svc)
	}
	if err := os.WriteFile(file, []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	compose := func(ctx context.Context, args ...string) {
		t.Helper()
		cmd := exec.CommandContext(ctx, "docker", append([]string{"compose", "-p", name, "-f", file}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s %v", out, err)
		}
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 25*time.Second)
		defer stop()
		compose(cleanup, "down", "-t", "0")
	})
	compose(ctx, "up", "-d", "--pull", "never")
	cli, err := docker.NewClient()
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	targets, err := cli.ListTargets(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var target docker.Target
	for _, v := range targets {
		if v.Name == name && v.Kind == docker.TargetKindCompose {
			target = v
		}
	}
	if len(target.Containers) != 3 {
		t.Fatal("missing test services")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected provider request")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"{\"summary\":\"Test\",\"root_cause\":\"Synthetic log\",\"suggested_fix\":\"Check fixture\"}"}}],"usage":{"total_tokens":7}}`)
	}))
	defer server.Close()
	provider := llm.NewOpenAICompatClient(server.URL, config.Secret{}, server.Client())
	m := NewAppModel(ctx, Options{Config: config.Default(), Docker: cli, Provider: provider, ReadOnly: true})
	defer m.shutdown()
	messages := make(chan tea.Msg, 128)
	run := func(cmd tea.Cmd) {
		if cmd != nil {
			go func() {
				msg := cmd()
				select {
				case messages <- msg:
				case <-ctx.Done():
				}
			}()
		}
	}
	run(m.attachTarget(target))
	run(flushTickCmd())
	await := func(done func() bool) {
		t.Helper()
		for !done() {
			select {
			case <-ctx.Done():
				t.Fatalf("timeout %d incidents, %d lines, %s", len(m.incidents), m.linesSeen, m.streamErr)
			case msg := <-messages:
				if batch, ok := msg.(tea.BatchMsg); ok {
					for _, cmd := range batch {
						run(cmd)
					}
					continue
				}
				_, cmd := m.Update(msg)
				run(cmd)
			}
		}
	}
	await(func() bool { return len(m.incidents) == 3 && len(m.statsByID) > 0 && m.analyzingCount == 0 })
	if m.totalTokens != 21 {
		t.Fatalf("expected three provider calls, got %d tokens", m.totalTokens)
	}
	var oldID string
	for i, inc := range m.incidents {
		if inc.Event.Service == "worker" {
			m.selectedIdx = i
			oldID = inc.Event.ContainerID
		}
	}
	if oldID == "" {
		t.Fatal("worker missing")
	}
	m.requestRestartCmd()
	if m.confirmRestartID != "" {
		t.Fatal("read-only allowed restart")
	}
	m.readOnly = false
	m.requestRestartCmd()
	if m.confirmRestartID != oldID {
		t.Fatal("wrong restart target")
	}
	run(m.fetchHistoryCmd())
	await(func() bool { return strings.Contains(m.flashMsg, "new lines") })
	for _, inc := range m.incidents {
		if inc.Count != 1 {
			t.Fatalf("replayed %s %d", inc.Event.Service, inc.Count)
		}
	}
	compose(ctx, "up", "-d", "--pull", "never", "--force-recreate", "-t", "0", "worker")
	await(func() bool {
		for _, c := range m.activeTarget.Containers {
			if c.ComposeService == "worker" && c.ID != oldID {
				return true
			}
		}
		return false
	})
	if m.confirmRestartID != "" {
		t.Fatal("old confirmation survived rebuild")
	}
	await(func() bool {
		for _, inc := range m.incidents {
			if inc.Event.Service == "worker" && inc.Event.ContainerID != oldID && inc.Count >= 2 {
				return true
			}
		}
		return false
	})
	for _, inc := range m.incidents {
		if inc.Event.Service == "api" && inc.Count != 1 {
			t.Fatal("healthy service duplicated")
		}
	}
	oldIDs := map[string]bool{}
	for _, c := range m.activeTarget.Containers {
		if c.ComposeService != "db" {
			oldIDs[c.ID] = true
		}
	}
	compose(ctx, "up", "-d", "--pull", "never", "--force-recreate", "-t", "0", "api", "worker")
	await(func() bool {
		if len(m.activeTarget.Containers) != 3 {
			return false
		}
		for _, c := range m.activeTarget.Containers {
			if oldIDs[c.ID] {
				return false
			}
		}
		var api, worker bool
		for _, inc := range m.incidents {
			if oldIDs[inc.Event.ContainerID] || inc.replaced {
				continue
			}
			api = api || strings.Contains(inc.Event.Headline, "api-synthetic")
			worker = worker || strings.Contains(inc.Event.Headline, "worker-synthetic")
		}
		return api && worker
	})
	t.Log("three services, live errors, stats, history and concurrent rebuilds passed")
}
