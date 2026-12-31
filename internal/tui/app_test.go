package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/DuranGZR/Vigil/internal/agent"
	"github.com/DuranGZR/Vigil/internal/config"
	"github.com/DuranGZR/Vigil/internal/detect"
	"github.com/DuranGZR/Vigil/internal/docker"
	"github.com/DuranGZR/Vigil/internal/llm"
	"github.com/DuranGZR/Vigil/internal/notify"
)

type fakeClipboard struct {
	copied string
}

func (f *fakeClipboard) Copy(_ context.Context, text string) error {
	f.copied = text
	return nil
}

func TestAppModelPickerDedupCopyAndMute(t *testing.T) {
	clip := &fakeClipboard{}
	notifier := notify.NewDispatcher(false, false, nil)
	fakeDocker := &docker.FakeReader{
		Targets: []docker.Target{{
			Kind: docker.TargetKindCompose,
			Name: "shop",
			Containers: []docker.ContainerInfo{
				{ID: "c1", Name: "shop-api-1", ComposeProject: "shop", ComposeService: "api"},
			},
		}},
	}

	m := NewAppModel(context.Background(), Options{
		Config:    config.Default(),
		Docker:    fakeDocker,
		Notifier:  notifier,
		Clipboard: clip,
	})

	// Load targets and attach on Enter.
	updated, _ := m.Update(targetsLoadedMsg{targets: fakeDocker.Targets})
	m = updated.(*AppModel)
	if m.mode != modePicker || len(m.targets) != 1 {
		t.Fatalf("expected picker with 1 target")
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(*AppModel)
	if m.mode != modeCockpit || m.activeTarget == nil || m.activeTarget.Name != "shop" {
		t.Fatalf("expected cockpit attached to shop")
	}

	// Record duplicate errors and ensure count increments.
	ev := detect.ErrorEvent{
		ID:         "e1",
		Signature:  "sig-1",
		Service:    "api",
		Severity:   detect.SeverityError,
		Headline:   "boom at src/orders.ts:42",
		SourceFile: "src/orders.ts",
		SourceLine: 42,
		Timestamp:  time.Now(),
	}
	var cmds []tea.Cmd
	m.recordErrorEvent(ev, &cmds)
	m.recordErrorEvent(ev, &cmds)
	if len(m.incidents) != 1 || m.incidents[0].Count != 2 {
		t.Fatalf("expected 1 deduplicated incident with count=2, got %+v", m.incidents)
	}

	// Copy full AI Fix Prompt with [y].
	_, copyCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if copyCmd == nil {
		t.Fatal("expected clipboard command on 'y'")
	}
	msg := copyCmd()
	_, _ = m.Update(msg)
	if !strings.Contains(clip.copied, "src/orders.ts:42") || !strings.Contains(clip.copied, "## Fix & Verification Instructions") {
		t.Fatalf("unexpected full clipboard content: %q", clip.copied)
	}

	// Copy compact prompt with [Y].
	_, compactCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	if compactCmd == nil {
		t.Fatal("expected clipboard command on 'Y'")
	}
	_, _ = m.Update(compactCmd())
	if strings.Contains(clip.copied, "## Fix & Verification Instructions") || !strings.Contains(clip.copied, "src/orders.ts:42") {
		t.Fatalf("unexpected compact clipboard content: %q", clip.copied)
	}

	// Toggle full prompt preview with [p] and close with [esc].
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	if !m.promptPreviewOpen {
		t.Fatal("expected promptPreviewOpen=true on 'p'")
	}
	if !strings.Contains(m.View(), "FULL AI FIX PROMPT") {
		t.Fatalf("expected full prompt preview header in View()")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.promptPreviewOpen {
		t.Fatal("expected promptPreviewOpen=false on 'esc'")
	}

	// Mute toggle with [m].
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	if !notifier.IsMuted() {
		t.Fatal("expected notifier to be muted after 'm'")
	}
}

func TestDemoCockpitRendersCleanly(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {140, 38}} {
		m := NewDemoModel(size[0], size[1])
		out := m.View()
		if !strings.Contains(out, "vigil") || !strings.Contains(out, "AI FIX PROMPT") {
			t.Fatalf("demo view at %dx%d missing expected sections", size[0], size[1])
		}
	}
}

func TestFollowUpStaysVisible(t *testing.T) {
	m := NewDemoModel(136, 36)
	m.followUpOpen = true
	m.followUpInput.Width = 60
	m.followUpInput.SetValue("validate cart length?")
	m.followUpInput.Focus()
	m.incidents[0].FollowUps = []llm.Message{
		{Role: "user", Content: "Could this hit guest checkout?"},
		{Role: "assistant", Content: "Yes, optional chaining fixes both flows."},
	}

	out := m.View()
	for _, want := range []string{"FOLLOW-UP", "Could this hit guest checkout?", "optional chaining fixes both flows", "validate cart length?", "AI FIX PROMPT"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected follow-up view to contain %q", want)
		}
	}
	// Never render SUGGESTED FIX as an orphan heading without its body text.
	if strings.Contains(out, "SUGGESTED FIX") && !strings.Contains(out, "cart.promo?.discount") {
		t.Fatalf("SUGGESTED FIX heading rendered without body text:\n%s", out)
	}
}

func TestIgnoreFilterRestartAndOOMWarning(t *testing.T) {
	fakeDocker := &docker.FakeReader{
		Targets: []docker.Target{{
			Kind: docker.TargetKindContainer,
			Name: "api",
			Containers: []docker.ContainerInfo{
				{ID: "c1", Name: "api"},
			},
		}},
	}
	m := NewAppModel(context.Background(), Options{
		Config:     config.Default(),
		Docker:     fakeDocker,
		Notifier:   notify.NewDispatcher(false, false, nil),
		IgnoreList: detect.NewIgnoreList(""),
	})
	m.mode = modeCockpit
	m.activeTarget = &fakeDocker.Targets[0]

	var cmds []tea.Cmd
	ev1 := detect.ErrorEvent{ID: "e1", Signature: "sig-keep", ContainerID: "c1", Service: "api", Severity: detect.SeverityError, Headline: "real payment error", Timestamp: time.Now()}
	ev2 := detect.ErrorEvent{ID: "e2", Signature: "sig-drop", ContainerID: "c1", Service: "api", Severity: detect.SeverityError, Headline: "noisy health timeout", Timestamp: time.Now()}
	m.recordErrorEvent(ev1, &cmds)
	m.recordErrorEvent(ev2, &cmds)
	if len(m.incidents) != 2 {
		t.Fatalf("expected 2 incidents, got %d", len(m.incidents))
	}

	// Filter with '/' matches only "payment".
	m.filterQuery = "payment"
	vis := m.filteredIncidentIndices()
	if len(vis) != 1 || m.incidents[vis[0]].Event.Signature != "sig-keep" {
		t.Fatalf("unexpected filtered indices: %v", vis)
	}
	m.filterQuery = ""

	// Ignore selected incident with [i] and verify future occurrence is skipped.
	m.selectedIdx = 1
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	if len(m.incidents) != 1 {
		t.Fatalf("expected 1 incident after ignore, got %d", len(m.incidents))
	}
	m.recordErrorEvent(ev2, &cmds)
	if len(m.incidents) != 1 {
		t.Fatalf("ignored signature should not reappear")
	}

	// [R] asks confirmation, 'y' restarts container.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}})
	if m.confirmRestartID != "c1" {
		t.Fatalf("expected confirmRestartID=c1, got %q", m.confirmRestartID)
	}
	_, rCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if rCmd == nil {
		t.Fatal("expected restart command on 'y'")
	}
	_ = rCmd()
	if len(fakeDocker.Restarted) != 1 || fakeDocker.Restarted[0] != "c1" {
		t.Fatalf("expected c1 restarted, got %v", fakeDocker.Restarted)
	}

	// High memory stat (>= 90%) emits an early-warning OOM incident.
	_, _ = m.Update(statsMsg{stats: []docker.ContainerStats{{
		ContainerID:   "c1",
		Service:       "api",
		CPUPercent:    15.2,
		MemPercent:    93.4,
		MemUsedBytes:  934 * 1024 * 1024,
		MemLimitBytes: 1000 * 1024 * 1024,
		Timestamp:     time.Now(),
	}}})
	if len(m.incidents) != 2 || !strings.Contains(m.incidents[1].Event.Headline, "OOM risk") {
		t.Fatalf("expected OOM early warning incident, got %+v", m.incidents)
	}
}

func TestSessionSwitchResetsStateAndDropsStaleMessages(t *testing.T) {
	tA := docker.Target{
		Kind:       docker.TargetKindContainer,
		Name:       "svc-a",
		Containers: []docker.ContainerInfo{{ID: "a1", Name: "svc-a"}},
	}
	tB := docker.Target{
		Kind:       docker.TargetKindContainer,
		Name:       "svc-b",
		Containers: []docker.ContainerInfo{{ID: "b1", Name: "svc-b"}},
	}

	m := NewAppModel(context.Background(), Options{
		Config:   config.Default(),
		Docker:   &docker.FakeReader{Targets: []docker.Target{tA, tB}},
		Notifier: notify.NewDispatcher(false, false, nil),
	})

	_ = m.attachTarget(tA)
	oldSID := m.sessionID
	m.promptPreviewOpen = true
	m.promptScroll = 5
	m.filterOpen = true
	m.filterQuery = "checkout"
	m.followUpOpen = true
	m.analyzingCount = 2

	_ = m.attachTarget(tB)
	if m.sessionID == oldSID {
		t.Fatal("expected sessionID to increment on attachTarget")
	}
	if m.promptPreviewOpen || m.promptScroll != 0 || m.filterOpen || m.filterQuery != "" || m.followUpOpen || m.analyzingCount != 0 {
		t.Fatalf("expected modal/UI state reset on switch, got preview=%t scroll=%d filter=%t/%q follow=%t analyzing=%d",
			m.promptPreviewOpen, m.promptScroll, m.filterOpen, m.filterQuery, m.followUpOpen, m.analyzingCount)
	}

	// Inject stale messages carrying the previous sessionID and confirm they are dropped.
	_, _ = m.Update(statsMsg{
		sessionID: oldSID,
		stats:     []docker.ContainerStats{{ContainerID: "a1", Service: "svc-a", MemPercent: 98}},
	})
	_, _ = m.Update(diagnosisMsg{
		sessionID: oldSID,
		signature: "sig-old",
	})
	_, _ = m.Update(historyMsg{
		sessionID: oldSID,
		lines:     []docker.LogLine{{ContainerID: "a1", Service: "svc-a", Message: "ERROR stale"}},
	})
	if len(m.statsByID) != 0 || len(m.incidents) != 0 || m.linesSeen != 0 {
		t.Fatalf("stale session messages leaked into new session: stats=%d incidents=%d lines=%d",
			len(m.statsByID), len(m.incidents), m.linesSeen)
	}
}

func TestWrapPreserveNewlinesWordBoundary(t *testing.T) {
	lines := wrapPreserveNewlines("calculateTotal() crashes when cart is missing on /checkout.", 36)
	if len(lines) < 2 {
		t.Fatalf("expected wrapped output, got %v", lines)
	}
	for _, l := range lines {
		if len([]rune(l)) > 36 {
			t.Fatalf("line exceeded width 36: %q", l)
		}
	}
	if strings.Contains(lines[0], "/che") || !strings.Contains(lines[len(lines)-1], "/checkout.") {
		t.Fatalf("expected /checkout. to stay intact across wrap, got %v", lines)
	}

	// Long unspaced token still wraps cleanly without panicking or overflowing.
	longToken := strings.Repeat("a", 50)
	wrapped := wrapPreserveNewlines(longToken, 20)
	if len(wrapped) != 3 || wrapped[0] != strings.Repeat("a", 20) || wrapped[2] != strings.Repeat("a", 10) {
		t.Fatalf("unexpected long-token wrap: %v", wrapped)
	}
}

func TestFollowUpKeyDoesNotDuplicateQuestionToLLM(t *testing.T) {
	provider := &llm.FakeProvider{
		Steps: []llm.ScriptedStep{
			{
				Response: llm.Response{
					Message: llm.Message{Role: "assistant", Content: "Optional chaining fixes guest checkout."},
					Usage:   llm.Usage{TotalTokens: 32},
				},
			},
		},
	}
	target := docker.Target{
		Kind:       docker.TargetKindContainer,
		Name:       "shop-api",
		Containers: []docker.ContainerInfo{{ID: "c1", Name: "shop-api"}},
	}

	m := NewAppModel(context.Background(), Options{
		Config:   config.Default(),
		Provider: provider,
		Notifier: notify.NewDispatcher(false, false, nil),
	})
	_ = m.attachTarget(target)
	m.incidents = []*Incident{{
		Event: detect.ErrorEvent{
			ID:        "e1",
			Signature: "sig-1",
			Service:   "api",
			Severity:  detect.SeverityError,
			Headline:  "TypeError: reading discount",
			Timestamp: time.Now(),
		},
		Count:     1,
		State:     IncidentDiagnosed,
		Diagnosis: &agent.Diagnosis{Summary: "cart.promo is undefined"},
	}}
	m.sigIndex["sig-1"] = 0
	m.selectedIdx = 0

	// Open follow-up input with '?', type question, and submit with Enter.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	if !m.followUpOpen {
		t.Fatal("expected followUpOpen=true on '?'")
	}
	q := "Could this hit guest checkout?"
	m.followUpInput.SetValue(q)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected follow-up command on Enter")
	}
	msg := cmd()
	_, _ = m.Update(msg)

	if len(provider.Requests) != 1 {
		t.Fatalf("expected 1 LLM request, got %d", len(provider.Requests))
	}
	seen := 0
	for _, mmsg := range provider.Requests[0].Messages {
		if mmsg.Role == "user" && mmsg.Content == q {
			seen++
		}
	}
	if seen != 1 {
		t.Fatalf("expected follow-up question exactly once in LLM request, got %d: %+v", seen, provider.Requests[0].Messages)
	}
	if got := len(m.incidents[0].FollowUps); got != 2 {
		t.Fatalf("expected 2 follow-up messages (user + assistant), got %d: %+v", got, m.incidents[0].FollowUps)
	}
}

func TestIngestLogLineScrubsSecretsBeforeLogRingAndView(t *testing.T) {
	m := NewAppModel(context.Background(), Options{
		Config:   config.Default(),
		Notifier: notify.NewDispatcher(false, false, nil),
	})
	m.width = 136
	m.height = 36
	_ = m.attachTarget(docker.Target{
		Kind:       docker.TargetKindContainer,
		Name:       "api",
		Containers: []docker.ContainerInfo{{ID: "c1", Name: "api"}},
	})

	var cmds []tea.Cmd
	fakeGeminiKey := "AIza" + "SyLIVECANARY12345678901234567890"
	m.ingestLogLine(docker.LogLine{
		ContainerID: "c1",
		Service:     "api",
		Stream:      "stderr",
		Timestamp:   time.Now(),
		Message:     "\x1b[31mERROR\x1b[0m auth failed Authorization: Bearer LIVE_CANARY_BEARER GEMINI_API_KEY=" + fakeGeminiKey,
	}, &cmds)
	for _, ev := range m.assembler.Flush() {
		m.recordErrorEvent(ev, &cmds)
	}

	ringText := strings.Join(m.logRing.Snapshot(), "\n")
	viewText := m.View()
	for _, secret := range []string{"LIVE_CANARY_BEARER", fakeGeminiKey} {
		if strings.Contains(ringText, secret) {
			t.Fatalf("secret %q leaked into logRing: %q", secret, ringText)
		}
		if strings.Contains(viewText, secret) {
			t.Fatalf("secret %q leaked into rendered TUI View()", secret)
		}
	}
	if strings.Contains(ringText, "[REDACTED]]") || strings.Contains(viewText, "[REDACTED]]") {
		t.Fatalf("double bracket [REDACTED]] found in logRing/View")
	}
}

func TestReadOnlyModeBlocksContainerRestartAndDiskWrites(t *testing.T) {
	dir := t.TempDir()
	fakeDocker := &docker.FakeReader{
		Targets: []docker.Target{{
			Kind:       docker.TargetKindContainer,
			Name:       "api",
			Containers: []docker.ContainerInfo{{ID: "c1", Name: "api"}},
		}},
	}
	m := NewAppModel(context.Background(), Options{
		Config:     config.Default(),
		Docker:     fakeDocker,
		Notifier:   notify.NewDispatcher(false, false, nil),
		SourceRoot: dir,
		ReadOnly:   true,
	})
	m.width = 120
	m.height = 34
	m.mode = modeCockpit
	m.activeTarget = &fakeDocker.Targets[0]

	if m.historyStore != nil {
		t.Fatal("expected historyStore to be nil under ReadOnly mode")
	}

	var cmds []tea.Cmd
	ev := detect.ErrorEvent{
		ID:          "e1",
		Signature:   "sig-ro-1",
		ContainerID: "c1",
		Service:     "api",
		Severity:    detect.SeverityError,
		Headline:    "temporary dev warning",
		Timestamp:   time.Now(),
	}
	m.recordErrorEvent(ev, &cmds)

	// 'R' must be blocked and subsequent 'y' must not restart container.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}})
	if m.confirmRestartID != "" {
		t.Fatalf("expected restart confirmation to stay empty in read-only mode, got %q", m.confirmRestartID)
	}
	if !strings.Contains(m.flashMsg, "read-only") {
		t.Fatalf("expected read-only flash message, got %q", m.flashMsg)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if len(fakeDocker.Restarted) != 0 {
		t.Fatalf("expected 0 restarts in read-only mode, got %v", fakeDocker.Restarted)
	}

	// View must show read-only mode badge.
	if !strings.Contains(m.View(), "read-only") {
		t.Fatalf("expected read-only badge in TUI View()")
	}

	// 'i' must suppress in memory without writing .vigilignore to disk.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	if len(m.incidents) != 0 {
		t.Fatalf("expected incident ignored in memory, got %d", len(m.incidents))
	}
	m.recordErrorEvent(ev, &cmds)
	if len(m.incidents) != 0 {
		t.Fatalf("expected ignored signature to stay suppressed in memory")
	}
	if _, err := os.Stat(filepath.Join(dir, detect.IgnoreFileName)); !os.IsNotExist(err) {
		t.Fatalf("expected no .vigilignore written in read-only mode, stat err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".vigil")); !os.IsNotExist(err) {
		t.Fatalf("expected no .vigil directory created in read-only mode, stat err=%v", err)
	}
}

func TestCockpitNeverOverflowsWithTabbedStacktracesAndFullscreen(t *testing.T) {
	clip := &fakeClipboard{}
	fakeDocker := &docker.FakeReader{
		Targets: []docker.Target{{
			Kind: docker.TargetKindCompose,
			Name: "hsd-website-yeni",
			Containers: []docker.ContainerInfo{
				{ID: "c1", Name: "hsd-website-yeni-backend-1", ComposeProject: "hsd-website-yeni", ComposeService: "backend"},
			},
		}},
	}
	m := NewAppModel(context.Background(), Options{
		Config:    config.Default(),
		Docker:    fakeDocker,
		Notifier:  notify.NewDispatcher(false, false, nil),
		Clipboard: clip,
		Provider:  nil, // simulate missing API key
	})
	m.mode = modeCockpit
	m.activeTarget = &fakeDocker.Targets[0]

	for i := 0; i < 40; i++ {
		m.logRing.Push("[backend] \tat okhttp3.internal.connection.ConnectPlan.connectSocket(ConnectPlan.kt:285)")
	}
	var cmds []tea.Cmd
	m.recordErrorEvent(detect.ErrorEvent{
		ID:          "e1",
		Signature:   "sig-otel-1",
		ContainerID: "c1",
		Service:     "backend",
		Severity:    detect.SeverityError,
		Headline:    "[otel.javaagent 2026-12-30 14:41:54:955 +0000] ERROR Failed to export 1 logs.",
		RawBlock:    "java.net.ConnectException: Connection refused\n\tat okhttp3.internal.connection.ConnectPlan.connectSocket(ConnectPlan.kt:285)",
		SourceFile:  "ConnectPlan.kt",
		SourceLine:  285,
		Timestamp:   time.Now(),
	}, &cmds)
	m.recordErrorEvent(detect.ErrorEvent{
		ID:          "e2",
		Signature:   "sig-otel-2",
		ContainerID: "c1",
		Service:     "backend",
		Severity:    detect.SeverityError,
		Headline:    "[otel.javaagent 2026-12-30 14:42:17:605 +0000] ERROR Failed to export 10 metrics.",
		RawBlock:    "java.net.ConnectException: Connection refused\n\tat okhttp3.internal.connection.ConnectPlan.connectSocket(ConnectPlan.kt:285)",
		SourceFile:  "ConnectPlan.kt",
		SourceLine:  285,
		Timestamp:   time.Now(),
	}, &cmds)

	sizes := [][2]int{{80, 24}, {120, 34}, {210, 58}}
	for _, sz := range sizes {
		m.width = sz[0]
		m.height = sz[1]
		view := m.View()
		if gotH := lipgloss.Height(view); gotH > sz[1] {
			t.Fatalf("viewport %dx%d overflowed vertically: got height %d > %d", sz[0], sz[1], gotH, sz[1])
		}
		lines := strings.Split(view, "\n")
		if len(lines) == 0 || !strings.Contains(lines[0], "vigil") {
			t.Fatalf("viewport %dx%d lost header on row 1: %q", sz[0], sz[1], lines[0])
		}
		if !strings.Contains(view, "no API key") {
			t.Fatalf("viewport %dx%d missing 'no API key' indicator in header", sz[0], sz[1])
		}
		if !strings.Contains(view, "no key") {
			t.Fatalf("viewport %dx%d missing 'no key' incident state", sz[0], sz[1])
		}
	}

	// Copy full prompt with [y] and verify inline + header confirmation.
	_, copyCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if copyCmd == nil {
		t.Fatal("expected copy command on 'y'")
	}
	_, _ = m.Update(copyCmd())
	if !strings.Contains(m.View(), "copied full") {
		t.Fatalf("expected 'copied full' feedback in View() after pressing 'y'")
	}

	// Copy compact prompt with [Y] and verify feedback.
	_, compactCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	if compactCmd == nil {
		t.Fatal("expected compact copy command on 'Y'")
	}
	_, _ = m.Update(compactCmd())
	if !strings.Contains(m.View(), "copied compact") {
		t.Fatalf("expected 'copied compact' feedback in View() after pressing 'Y'")
	}
}

func TestCockpitMouseScrollDragResizeAndZoom(t *testing.T) {
	fakeDocker := &docker.FakeReader{
		Targets: []docker.Target{{
			Kind: docker.TargetKindCompose,
			Name: "shop",
			Containers: []docker.ContainerInfo{
				{ID: "c1", Name: "shop-api-1", ComposeProject: "shop", ComposeService: "api"},
			},
		}},
	}
	m := NewAppModel(context.Background(), Options{
		Config:   config.Default(),
		Docker:   fakeDocker,
		Notifier: notify.NewDispatcher(false, false, nil),
		Provider: nil,
	})
	m.width = 120
	m.height = 34
	m.mode = modeCockpit
	m.activeTarget = &fakeDocker.Targets[0]

	const tailMarker = "TAIL_MARKER_999"
	for i := 0; i < 60; i++ {
		m.logRing.Push("[api] \tat com.example.service.VeryLongClassName.executeRequestWithRetryAndTelemetry(VeryLongClassName.java:142) " + tailMarker)
	}
	var rawLines []string
	for i := 0; i < 40; i++ {
		rawLines = append(rawLines, "java.net.ConnectException: line "+strings.Repeat("x", 80)+" "+tailMarker)
	}
	var cmds []tea.Cmd
	m.recordErrorEvent(detect.ErrorEvent{
		ID:          "e1",
		Signature:   "sig-z1",
		ContainerID: "c1",
		Service:     "api",
		Severity:    detect.SeverityError,
		Headline:    "Very long headline " + strings.Repeat("a", 80) + " " + tailMarker,
		RawBlock:    strings.Join(rawLines, "\n"),
		SourceFile:  "ConnectPlan.kt",
		SourceLine:  285,
		Timestamp:   time.Now(),
	}, &cmds)
	m.recordErrorEvent(detect.ErrorEvent{
		ID:          "e2",
		Signature:   "sig-z2",
		ContainerID: "c1",
		Service:     "worker",
		Severity:    detect.SeverityError,
		Headline:    "Second error",
		Timestamp:   time.Now(),
	}, &cmds)

	lay := computeCockpitLayout(m)

	// 1. Mouse wheel up over STREAM scrolls up and shows paused badge; End jumps back to live.
	_, _ = m.Update(tea.MouseMsg{X: 5, Y: 1 + lay.incOuterH + 2, Button: tea.MouseButtonWheelUp, Action: tea.MouseActionPress})
	if m.streamScroll == 0 {
		t.Fatal("expected streamScroll > 0 after wheel up over STREAM")
	}
	if !strings.Contains(m.View(), "paused") {
		t.Fatal("expected 'paused' indicator when STREAM is scrolled up")
	}
	m.focusedPane = paneStream
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	if m.streamScroll != 0 {
		t.Fatalf("expected End to reset streamScroll to 0, got %d", m.streamScroll)
	}

	// 2. Horizontal scroll reveals tail text beyond column 60 in all 3 panes.
	streamBefore := renderLiveLogPanel(m, lay.leftOuterW, lay.logOuterH)
	if strings.Contains(streamBefore, tailMarker) {
		t.Fatal("expected tailMarker to be clipped in STREAM before horizontal pan")
	}
	for i := 0; i < 16; i++ {
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	}
	if m.streamHScroll == 0 {
		t.Fatal("expected streamHScroll > 0 after Right arrow")
	}
	streamAfter := renderLiveLogPanel(m, lay.leftOuterW, lay.logOuterH)
	if !strings.Contains(streamAfter, tailMarker) {
		t.Fatal("expected tailMarker to be visible in STREAM after horizontal pan")
	}

	_, _ = m.Update(tea.MouseMsg{X: 5, Y: 5, Shift: true, Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress})
	if m.incHScroll == 0 {
		t.Fatal("expected incHScroll > 0 after Shift+WheelDown on INCIDENTS")
	}
	_, _ = m.Update(tea.MouseMsg{X: lay.leftOuterW + 5, Y: 5, Shift: true, Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress})
	if m.diagHScroll == 0 {
		t.Fatal("expected diagHScroll > 0 after Shift+WheelDown on DIAGNOSIS")
	}

	// 3. Left-click drag vertical splitter resizes leftSplitPct and clamps cleanly.
	_, _ = m.Update(tea.MouseMsg{X: lay.leftOuterW, Y: 10, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if m.dragging != dragVertical {
		t.Fatalf("expected dragVertical, got %v", m.dragging)
	}
	_, _ = m.Update(tea.MouseMsg{X: 70, Y: 10, Button: tea.MouseButtonLeft, Action: tea.MouseActionMotion})
	if m.leftSplitPct <= 50 || m.leftSplitPct > 75 {
		t.Fatalf("unexpected leftSplitPct after drag to x=70: %d", m.leftSplitPct)
	}
	_, _ = m.Update(tea.MouseMsg{X: 70, Y: 10, Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease})
	if m.dragging != dragNone {
		t.Fatalf("expected dragNone after release, got %v", m.dragging)
	}

	// 4. Left-click drag horizontal splitter resizes incSplitPct and clamps cleanly.
	lay = computeCockpitLayout(m)
	_, _ = m.Update(tea.MouseMsg{X: 5, Y: 1 + lay.incOuterH, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if m.dragging != dragHorizontal {
		t.Fatalf("expected dragHorizontal, got %v", m.dragging)
	}
	_, _ = m.Update(tea.MouseMsg{X: 5, Y: 24, Button: tea.MouseButtonLeft, Action: tea.MouseActionMotion})
	if m.incSplitPct <= 60 || m.incSplitPct > 80 {
		t.Fatalf("unexpected incSplitPct after drag to y=24: %d", m.incSplitPct)
	}
	_, _ = m.Update(tea.MouseMsg{X: 5, Y: 24, Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease})

	// 5. [z] zooms focused pane full-width without overflowing; Esc restores split view.
	m.focusedPane = paneStream
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'z'}})
	if !m.zoomed {
		t.Fatal("expected zoomed=true after pressing 'z'")
	}
	zView := m.View()
	if gotH := lipgloss.Height(zView); gotH > m.height {
		t.Fatalf("zoomed view overflowed: %d > %d", gotH, m.height)
	}
	if !strings.Contains(zView, "STREAM") || strings.Contains(zView, "DIAGNOSIS") {
		t.Fatal("expected zoomed STREAM view to hide DIAGNOSIS pane")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.zoomed {
		t.Fatal("expected Esc to exit zoom mode")
	}

	// 6. '=' resets split percentages and horizontal scroll offsets.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'='}})
	if m.leftSplitPct != 38 || m.incSplitPct != 56 || m.streamHScroll != 0 || m.incHScroll != 0 || m.diagHScroll != 0 {
		t.Fatalf("expected layout reset, got left=%d inc=%d hs=(%d,%d,%d)", m.leftSplitPct, m.incSplitPct, m.incHScroll, m.streamHScroll, m.diagHScroll)
	}
}

func TestDismissClearAndUnignoreManager(t *testing.T) {
	dir := t.TempDir()
	fakeDocker := &docker.FakeReader{
		Targets: []docker.Target{{
			Kind:       docker.TargetKindContainer,
			Name:       "backend",
			Containers: []docker.ContainerInfo{{ID: "c1", Name: "backend"}},
		}},
	}
	m := NewAppModel(context.Background(), Options{
		Config:     config.Default(),
		Docker:     fakeDocker,
		Notifier:   notify.NewDispatcher(false, false, nil),
		SourceRoot: dir,
	})
	m.width = 120
	m.height = 34
	m.mode = modeCockpit
	m.activeTarget = &fakeDocker.Targets[0]

	ev1 := detect.ErrorEvent{ID: "e1", Signature: "sig-one-11111111", ContainerID: "c1", Service: "backend", Severity: detect.SeverityError, Headline: "otel connection refused", Timestamp: time.Now()}
	ev2 := detect.ErrorEvent{ID: "e2", Signature: "sig-two-22222222", ContainerID: "c1", Service: "backend", Severity: detect.SeverityError, Headline: "db pool exhausted", Timestamp: time.Now()}
	var cmds []tea.Cmd
	m.recordErrorEvent(ev1, &cmds)
	m.recordErrorEvent(ev2, &cmds)

	// 1. [d] resolves selected incident without adding it to .vigilignore.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	if len(m.incidents) != 1 || m.incidents[0].Event.Signature != ev2.Signature {
		t.Fatalf("expected ev1 resolved and ev2 remaining, got %+v", m.incidents)
	}
	if m.ignoreList.Len() != 0 {
		t.Fatalf("expected .vigilignore untouched on resolve, got %d rules", m.ignoreList.Len())
	}
	// If ev1 recurs, it must re-appear immediately because cooldown was reset.
	m.recordErrorEvent(ev1, &cmds)
	if len(m.incidents) != 2 {
		t.Fatalf("expected resolved ev1 to re-appear on recurrence, got %d incidents", len(m.incidents))
	}

	// 2. [D] clears all incidents without muting them.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'D'}})
	if len(m.incidents) != 0 {
		t.Fatalf("expected 0 incidents after [D], got %d", len(m.incidents))
	}
	m.recordErrorEvent(ev1, &cmds)
	if len(m.incidents) != 1 {
		t.Fatalf("expected ev1 to re-appear after [D], got %d", len(m.incidents))
	}

	// 3. [i] mutes ev1 to .vigilignore and empty state shows muted hint.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	if len(m.incidents) != 0 || m.ignoreList.Len() != 1 {
		t.Fatalf("expected 0 incidents and 1 muted rule, got inc=%d rules=%d", len(m.incidents), m.ignoreList.Len())
	}
	view := m.View()
	if !strings.Contains(view, "1 muted in .vigilignore") || !strings.Contains(view, "press u to manage muted rules") {
		t.Fatalf("expected muted hint in empty INCIDENTS panel, got:\n%s", view)
	}

	// 4. [u] opens MUTED RULES manager even when INCIDENTS is empty.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})
	if !m.ignoreManagerOpen {
		t.Fatal("expected ignoreManagerOpen=true on 'u'")
	}
	uView := m.View()
	if !strings.Contains(uView, "MUTED RULES") || !strings.Contains(uView, "sig:sig-one-11111111") {
		t.Fatalf("expected MUTED RULES panel with rule, got:\n%s", uView)
	}

	// 5. Enter unmutes the rule, removes .vigilignore, closes manager, and lets ev1 alert again.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ignoreManagerOpen || m.ignoreList.Len() != 0 {
		t.Fatalf("expected manager closed and 0 rules left, open=%v len=%d", m.ignoreManagerOpen, m.ignoreList.Len())
	}
	if _, err := os.Stat(filepath.Join(dir, detect.IgnoreFileName)); !os.IsNotExist(err) {
		t.Fatalf("expected .vigilignore deleted when last rule unmuted, err=%v", err)
	}
	m.recordErrorEvent(ev1, &cmds)
	if len(m.incidents) != 1 {
		t.Fatalf("expected ev1 to alert again after unmute, got %d incidents", len(m.incidents))
	}
}

func TestV110ErgonomicsHelpServiceLogsDividerAndDoubleClick(t *testing.T) {
	clip := &fakeClipboard{}
	fakeDocker := &docker.FakeReader{
		Targets: []docker.Target{{
			Kind: docker.TargetKindCompose,
			Name: "shop",
			Containers: []docker.ContainerInfo{
				{ID: "c1", Name: "shop-api-1", ComposeProject: "shop", ComposeService: "api"},
				{ID: "c2", Name: "shop-worker-1", ComposeProject: "shop", ComposeService: "worker"},
			},
		}},
	}
	m := NewAppModel(context.Background(), Options{
		Config:    config.Default(),
		Docker:    fakeDocker,
		Notifier:  notify.NewDispatcher(false, false, nil),
		Clipboard: clip,
	})
	m.width = 120
	m.height = 34
	_ = m.attachTarget(fakeDocker.Targets[0])

	// 1. [H] opens shortcuts & mouse help panel even with 0 incidents; Esc closes it.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'H'}})
	if !m.helpOpen {
		t.Fatal("expected helpOpen=true on 'H'")
	}
	if !strings.Contains(m.View(), "SHORTCUTS & MOUSE") {
		t.Fatal("expected SHORTCUTS & MOUSE panel in View()")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.helpOpen {
		t.Fatal("expected helpOpen=false on Esc")
	}

	// 2. Service cycle [s] filters both incidents and stream logs.
	var cmds []tea.Cmd
	m.ingestLogLine(docker.LogLine{ContainerID: "c1", Service: "api", Message: "Authorization: Bearer secret-tok-1234567890", Timestamp: time.Now()}, &cmds)
	m.ingestLogLine(docker.LogLine{ContainerID: "c2", Service: "worker", Message: "worker job done", Timestamp: time.Now()}, &cmds)
	m.recordErrorEvent(detect.ErrorEvent{ID: "e1", Signature: "s1", ContainerID: "c1", Service: "api", Severity: detect.SeverityError, Headline: "api boom", Timestamp: time.Now()}, &cmds)
	m.recordErrorEvent(detect.ErrorEvent{ID: "e2", Signature: "s2", ContainerID: "c2", Service: "worker", Severity: detect.SeverityError, Headline: "worker boom", Timestamp: time.Now()}, &cmds)

	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	if m.serviceFilter != "api" {
		t.Fatalf("expected serviceFilter=api, got %q", m.serviceFilter)
	}
	if len(m.filteredIncidentIndices()) != 1 || len(m.filteredLogLines()) != 1 {
		t.Fatalf("expected 1 filtered incident & 1 log for api, got inc=%d logs=%d", len(m.filteredIncidentIndices()), len(m.filteredLogLines()))
	}
	if !strings.Contains(m.View(), "[api]") {
		t.Fatal("expected [api] badge in View()")
	}

	// 3. [l] copies visible stream logs with secrets scrubbed.
	_, logCopyCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	if logCopyCmd == nil {
		t.Fatal("expected clipboard command on 'l'")
	}
	_, _ = m.Update(logCopyCmd())
	if strings.Contains(clip.copied, "secret-tok-1234567890") || !strings.Contains(clip.copied, "[REDACTED]") {
		t.Fatalf("expected copied stream logs redacted, got %q", clip.copied)
	}

	// Cycle back to all services.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}}) // worker
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}}) // all
	if m.serviceFilter != "" {
		t.Fatalf("expected serviceFilter cleared, got %q", m.serviceFilter)
	}

	// 4. Lifecycle events update container health (1/2 up -> 2/2 up) and push restart divider.
	_, _ = m.Update(lifecycleMsg{sessionID: m.sessionID, ev: docker.LifecycleEvent{ContainerID: "c2", ContainerName: "shop-worker-1", Action: "die", ExitCode: "0"}})
	if !strings.Contains(m.View(), "1/2 up") {
		t.Fatal("expected '1/2 up' health indicator in header after worker die")
	}
	_, _ = m.Update(lifecycleMsg{sessionID: m.sessionID, ev: docker.LifecycleEvent{ContainerID: "c2", ContainerName: "shop-worker-1", Action: "restart", Timestamp: time.Now()}})
	if !strings.Contains(m.View(), "2/2 up") || !strings.Contains(strings.Join(m.logRing.Snapshot(), "\n"), "──── worker restart") {
		t.Fatal("expected '2/2 up' and restart divider in STREAM after worker restart")
	}

	// 5. Double-clicking INCIDENTS title row toggles single-pane zoom.
	_, _ = m.Update(tea.MouseMsg{X: 5, Y: 2, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	_, _ = m.Update(tea.MouseMsg{X: 5, Y: 2, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if !m.zoomed {
		t.Fatal("expected double-click on panel title row to toggle zoom")
	}

	// 6. Spinner tick advances while analyzingCount > 0.
	m.analyzingCount = 1
	m.analyzingSince = time.Now().Add(-2 * time.Second)
	before := m.spinnerIdx
	_, nextTick := m.Update(spinnerTickMsg(time.Now()))
	if m.spinnerIdx == before || nextTick == nil {
		t.Fatal("expected spinnerIdx to advance and schedule next tick while analyzing")
	}
}

type countingFakeProvider struct {
	calls int
}

func (p *countingFakeProvider) Complete(_ context.Context, _ llm.Request) (llm.Response, error) {
	p.calls++
	return llm.Response{
		Message: llm.Message{Role: "assistant", Content: `{"summary":"s","root_cause":"rc","suggested_fix":"fix"}`},
		Usage:   llm.Usage{TotalTokens: 100},
	}, nil
}

func TestDiagnosedIncidentSkipsAutoReanalysisAndPreservesOnFailure(t *testing.T) {
	fakeDocker := &docker.FakeReader{
		Targets: []docker.Target{{
			Kind:       docker.TargetKindContainer,
			Name:       "api",
			Containers: []docker.ContainerInfo{{ID: "c1", Name: "api"}},
		}},
	}
	prov := &countingFakeProvider{}
	m := NewAppModel(context.Background(), Options{
		Config:   config.Default(),
		Docker:   fakeDocker,
		Provider: prov,
		Notifier: notify.NewDispatcher(false, false, nil),
	})
	m.width = 120
	m.height = 34
	_ = m.attachTarget(fakeDocker.Targets[0])

	ev := detect.ErrorEvent{
		ID:          "e1",
		Signature:   "sig-dedup-001",
		ContainerID: "c1",
		Service:     "api",
		Severity:    detect.SeverityError,
		Headline:    "otel connection refused",
		Timestamp:   time.Now(),
	}
	var cmds []tea.Cmd
	m.recordErrorEvent(ev, &cmds)
	if len(cmds) == 0 {
		t.Fatal("expected initial LLM dispatch command")
	}

	// Mark diagnosis complete.
	_, _ = m.Update(diagnosisMsg{
		sessionID: m.sessionID,
		signature: ev.Signature, request: m.incidents[0].request,
		diag: agent.Diagnosis{Summary: "missing collector", RootCause: "no otlp on 4318", Usage: llm.Usage{TotalTokens: 420}},
	})
	if m.incidents[0].State != IncidentDiagnosed {
		t.Fatalf("expected IncidentDiagnosed, got %v", m.incidents[0].State)
	}

	// Even if cooldown gate is cleared, repeated occurrences must NOT auto-re-analyze.
	m.gate.Reset(ev.Signature)
	cmds = nil
	for i := 0; i < 5; i++ {
		m.recordErrorEvent(ev, &cmds)
	}
	if len(cmds) != 0 {
		t.Fatalf("expected 0 extra LLM dispatch commands for already-diagnosed incident, got %d", len(cmds))
	}
	if m.incidents[0].Count != 6 {
		t.Fatalf("expected Count=6 after 5 repeats, got %d", m.incidents[0].Count)
	}

	// Manual [a] failure (e.g. HTTP 429) must preserve the previous valid diagnosis.
	_ = m.reanalyzeSelectedCmd()
	_, _ = m.Update(diagnosisMsg{
		sessionID: m.sessionID,
		signature: ev.Signature, request: m.incidents[0].request,
		err: errors.New("HTTP 429 quota exceeded"),
	})
	if m.incidents[0].State != IncidentDiagnosed || m.incidents[0].Diagnosis == nil {
		t.Fatalf("expected previous diagnosis preserved after failed re-analyze, state=%v diag=%v", m.incidents[0].State, m.incidents[0].Diagnosis)
	}
	if !m.flashIsErr || !strings.Contains(m.flashMsg, "kept diagnosis") {
		t.Fatalf("expected error flash mentioning kept diagnosis, got %q (isErr=%v)", m.flashMsg, m.flashIsErr)
	}
}

func TestV120AutoReconnectInitialTailMultiLineFollowUpAndVerify(t *testing.T) {
	clip := &fakeClipboard{}
	fakeDocker := &docker.FakeReader{
		Targets: []docker.Target{{
			Kind: docker.TargetKindCompose,
			Name: "shop",
			Containers: []docker.ContainerInfo{
				{ID: "c-old", Name: "shop-api-1", ComposeProject: "shop", ComposeService: "api"},
			},
		}},
	}
	m := NewAppModel(context.Background(), Options{
		Config:    config.Default(),
		Docker:    fakeDocker,
		Notifier:  notify.NewDispatcher(false, false, nil),
		Clipboard: clip,
	})
	m.width = 140
	m.height = 40
	_ = m.attachTarget(fakeDocker.Targets[0])

	// 1. Initial tail populates STREAM strictly at 0 tokens (no incidents created).
	_, _ = m.Update(initialTailMsg{
		sessionID: m.sessionID,
		lines: []docker.LogLine{
			{ContainerID: "c-old", Service: "api", Message: "ERROR should not trigger AI on initial tail", Timestamp: m.watchStart.Add(-time.Second)},
		},
	})
	if m.logRing.Len() != 1 || len(m.incidents) != 0 {
		t.Fatalf("expected 1 tail line and 0 incidents, got ring=%d inc=%d", m.logRing.Len(), len(m.incidents))
	}

	// 2. Seed a diagnosed incident with VERIFY command & multi-line follow-up answer.
	ev := detect.ErrorEvent{ID: "e1", Signature: "sig-v12", ContainerID: "c-old", Service: "api", Severity: detect.SeverityError, Headline: "boom", Timestamp: time.Now()}
	var cmds []tea.Cmd
	m.recordErrorEvent(ev, &cmds)
	m.incidents[0].State = IncidentDiagnosed
	m.incidents[0].Diagnosis = &agent.Diagnosis{
		Summary:             "boom summary",
		RootCause:           "missing guard",
		SuggestedFix:        "add guard",
		VerificationCommand: "npm test -- orders.spec.ts",
	}
	m.incidents[0].FollowUps = []llm.Message{
		{Role: "user", Content: "Could this affect guest checkout?"},
		{Role: "assistant", Content: "Yes, this affects guest checkout.\nSecond detail line confirming optional chaining covers both paths."},
	}
	m.totalTokens = 512

	view := m.View()
	if !strings.Contains(view, "VERIFY") || !strings.Contains(view, "Suggested command · npm test -- orders.spec.ts") {
		t.Fatalf("expected VERIFY command in View(), got:\n%s", view)
	}
	if !strings.Contains(view, "Second detail line confirming") {
		t.Fatalf("expected multi-line follow-up answer rendered without truncation, got:\n%s", view)
	}

	// 3. Rebuilt container start event triggers refresh & rebind WITHOUT losing incidents or tokens.
	rebuiltTarget := docker.Target{
		Kind: docker.TargetKindCompose,
		Name: "shop",
		Containers: []docker.ContainerInfo{
			{ID: "c-new-build", Name: "shop-api-1", ComposeProject: "shop", ComposeService: "api"},
		},
	}
	_, lcCmd := m.Update(lifecycleMsg{
		sessionID: m.sessionID,
		ev:        docker.LifecycleEvent{ContainerID: "c-new-build", ContainerName: "shop-api-1", ComposeService: "api", Action: "start", Timestamp: time.Now()},
	})
	if lcCmd == nil {
		t.Fatal("expected refresh command on new container ID start event")
	}
	_, _ = m.Update(targetRefreshedMsg{sessionID: m.sessionID, target: rebuiltTarget, service: "api"})
	if m.activeTarget.Containers[0].ID != "c-new-build" {
		t.Fatalf("expected activeTarget updated to c-new-build, got %s", m.activeTarget.Containers[0].ID)
	}
	if len(m.incidents) != 1 || m.totalTokens != 512 {
		t.Fatalf("expected incidents & tokens preserved across rebind, got inc=%d tok=%d", len(m.incidents), m.totalTokens)
	}
	if !strings.Contains(strings.Join(m.logRing.Snapshot(), "\n"), "──── api reconnected") {
		t.Fatal("expected reconnected divider in STREAM after rebuild")
	}

	// 4. Separate click targets on AI FIX PROMPT bar: Y compact and p preview.
	lay := computeCockpitLayout(m)
	_, compactCmd := m.Update(tea.MouseMsg{X: lay.leftOuterW + 2 + 28, Y: lay.h - 3, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if compactCmd == nil {
		t.Fatal("expected compact copy command when clicking Y compact")
	}
	_, _ = m.Update(compactCmd())
	if !strings.Contains(m.flashMsg, "compact") {
		t.Fatalf("expected compact copy flash, got %q", m.flashMsg)
	}
	_, _ = m.Update(tea.MouseMsg{X: lay.leftOuterW + 2 + 40, Y: lay.h - 3, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if !m.promptPreviewOpen {
		t.Fatal("expected prompt preview opened when clicking p preview")
	}
}
