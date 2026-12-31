package tui

import (
	"context"
	"errors"
	"fmt"
	"github.com/DuranGZR/Vigil/internal/notify"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/DuranGZR/Vigil/internal/config"
	"github.com/DuranGZR/Vigil/internal/detect"
	"github.com/DuranGZR/Vigil/internal/docker"
	"github.com/DuranGZR/Vigil/internal/llm"
)

func reviewModel(t *testing.T) *AppModel {
	t.Helper()
	m := NewAppModel(t.Context(), Options{Config: config.Default(), Provider: &llm.FakeProvider{}})
	m.attachTarget(docker.Target{Name: "one", Containers: []docker.ContainerInfo{{ID: "old", Name: "worker"}}})
	t.Cleanup(m.shutdown)
	return m
}

func emitReviewError(m *AppModel) {
	var cmds []tea.Cmd
	m.recordErrorEvent(detect.ErrorEvent{ID: "event", ContainerID: "old", Signature: "sig", Service: "worker", Severity: detect.SeverityError, Headline: "ERROR payment", Timestamp: time.Now()}, &cmds)
}

func TestRebuildStopsOldWorkAndRejectsWrongRestart(t *testing.T) {
	m := reviewModel(t)
	emitReviewError(m)
	m.requestRestartCmd()
	if m.confirmRestartID != "old" {
		t.Fatal("no confirmation")
	}
	old := diagnosisMsg{sessionID: m.sessionID, request: m.incidents[0].request, signature: "sig"}
	m.rebindTargetStreams(docker.Target{Name: "one", Containers: []docker.ContainerInfo{{ID: "db"}, {ID: "new", Name: "worker"}}}, "worker")
	m.Update(old)
	if m.confirmRestartID != "" || m.analyzingCount != 0 || m.incidents[0].State == IncidentAnalyzing {
		t.Fatal("stale confirmation or work")
	}
	m.requestRestartCmd()
	if m.confirmRestartID != "" {
		t.Fatal("offered wrong restart")
	}
}

func TestVisibleSelectionOnly(t *testing.T) {
	m := reviewModel(t)
	emitReviewError(m)
	m.filterQuery = "missing"
	m.ensureValidSelection()
	for _, k := range []string{"d", "i", "a", "R", "p", "?", "o", "y"} {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
	}
	if len(m.incidents) != 1 || m.confirmRestartID != "" || m.promptPreviewOpen || m.followUpOpen || m.analyzingCount != 1 {
		t.Fatal("hidden action")
	}
	m.filterQuery = ""
	m.ensureValidSelection()
	if !m.hasSelection() {
		t.Fatal("selection not restored")
	}
}

func TestIsolateWorkAndTargets(t *testing.T) {
	m := reviewModel(t)
	emitReviewError(m)
	first := m.incidents[0].request
	m.reanalyzeSelectedCmd()
	m.reanalyzeSelectedCmd()
	if m.analyzingCount != 1 {
		t.Fatal("duplicate requests")
	}
	m.dismissSelectedCmd()
	emitReviewError(m)
	m.Update(diagnosisMsg{sessionID: m.sessionID, request: first, signature: "sig", err: errors.New("old")})
	if m.incidents[0].AnalysisErr != "" || m.analyzingCount != 1 {
		t.Fatal("late response applied")
	}
	m.attachTarget(docker.Target{Name: "two"})
	emitReviewError(m)
	if m.incidents[0].Count != 1 || m.incidents[0].State != IncidentAnalyzing {
		t.Fatal("cross-target suppression")
	}
}

func TestMemoryEscalationAndRecovery(t *testing.T) {
	m := reviewModel(t)
	for _, pct := range []float64{91, 97, 70} {
		m.Update(statsMsg{sessionID: m.sessionID, stats: []docker.ContainerStats{{ContainerID: "old", Service: "worker", MemPercent: pct}}})
		inc := m.incidents[0]
		if pct == 97 && (inc.Event.Severity != detect.SeverityFatal || !strings.Contains(inc.Event.Headline, "97%")) {
			t.Fatal(inc.Event)
		}
		if pct == 70 && !strings.Contains(inc.Event.Headline, "recovered") {
			t.Fatal(inc.Event)
		}
	}
	m.rebindTargetStreams(docker.Target{Name: "one"}, "worker")
	if len(m.statsByID) != 0 {
		t.Fatal("stale samples")
	}
}

func TestHistoryDoesNotDuplicateOrFlushLive(t *testing.T) {
	m := reviewModel(t)
	l := docker.LogLine{Service: "worker", ContainerID: "old", Timestamp: time.Now(), Message: "ERROR failed to load"}
	m.assembler.Ingest(detect.LogEntry{Service: "other", Message: "ERROR live"})
	m.Update(historyMsg{sessionID: m.sessionID, lines: []docker.LogLine{l, l}})
	l.Timestamp = l.Timestamp.Add(time.Nanosecond)
	m.Update(historyMsg{sessionID: m.sessionID, lines: []docker.LogLine{l}})
	if len(m.incidents) != 1 || m.incidents[0].Count != 2 || len(m.assembler.Flush()) != 1 {
		t.Fatal("incorrect history merge")
	}
}

func TestServiceStreamFailureIsolated(t *testing.T) {
	m := reviewModel(t)
	m.streams = map[string]*logSource{"a": {}, "b": {}}
	m.Update(streamBatch{sid: m.sessionID, id: "a", err: errors.New("down")})
	var lines []docker.LogLine
	for range 10 {
		lines = append(lines, docker.LogLine{ContainerID: "b", Message: "hello"})
	}
	m.Update(streamBatch{sid: m.sessionID, id: "b", lines: lines})
	if m.linesSeen != 10 || !m.streams["a"].failed || !strings.Contains(m.View(), "retrying") {
		t.Fatal("healthy logs stalled")
	}
	m.Update(eventsLost{m.sessionID, "closed"})
	if !m.retryPending || !strings.Contains(m.View(), "reconnecting") {
		t.Fatal("events silently lost")
	}
}

func TestSmallTerminalAndLongPicker(t *testing.T) {
	m := reviewModel(t)
	m.mode = modePicker
	for i := 0; i < 40; i++ {
		m.targets = append(m.targets, docker.Target{Name: fmt.Sprintf("target-%02d", i)})
	}
	m.pickerIdx = 39
	if !strings.Contains(m.View(), "target-39") {
		t.Fatal("selection invisible")
	}
	for _, mode := range []screenMode{modePicker, modeCockpit} {
		m.mode = mode
		m.width = 55
		m.height = 16
		if v := m.View(); lipgloss.Width(v) > 55 || lipgloss.Height(v) > 16 {
			t.Fatal("overflow")
		}
	}
}

func TestSourceIsolationAndLogsOnly(t *testing.T) {
	m := reviewModel(t)
	m.activeTarget.Containers = []docker.ContainerInfo{{ID: "worker", Mounts: []docker.Mount{{Source: "worker", Destination: "/app"}}}, {ID: "api", Mounts: []docker.Mount{{Source: "api", Destination: "/app"}}}}
	if got := m.mountsFor("api"); len(got) != 1 || got[0].Source != "api" {
		t.Fatal("wrong mount")
	}
	m.configuredRoot = t.TempDir()
	m.sourceRoot = m.configuredRoot
	m.handleCockpitKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	m.pick(docker.Target{Name: "other"})
	if m.sourceRoot != "" || m.historyStore != nil || m.ignoreList.Len() != 0 {
		t.Fatal("stale source")
	}
}

func TestBoundedSessionAndUndo(t *testing.T) {
	m := reviewModel(t)
	m.provider = nil
	var cmds []tea.Cmd
	for i := range 750 {
		m.recordErrorEvent(detect.ErrorEvent{Signature: fmt.Sprint(i), Service: "api", Headline: "boom"}, &cmds)
	}
	if len(m.incidents) != 500 || len(m.sigIndex) != 500 || m.incidents[0].Event.Signature != "0" {
		t.Fatal("bound or selection lost")
	}
	if m.gate.Count("0") != 0 {
		t.Fatal("consumed AI budget")
	}
	m.dismissSelectedCmd()
	m.handleCockpitKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("U")})
	if len(m.incidents) != 500 || m.incidents[m.selectedIdx].Event.Signature != "0" {
		t.Fatal("undo failed")
	}
}

func TestComposeServiceLifecycleFilter(t *testing.T) {
	m := reviewModel(t)
	m.serviceFilter = "worker"
	m.Update(lifecycleMsg{sessionID: m.sessionID, ev: docker.LifecycleEvent{ContainerID: "old", ContainerName: "shop-worker-1", ComposeService: "worker", Action: "oom"}})
	if !m.hasSelection() {
		t.Fatal("service event hidden")
	}
}

func BenchmarkBurst(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			lines := make([]docker.LogLine, n)
			for i := range lines {
				lines[i] = docker.LogLine{ContainerID: "test", Service: "api", Message: "INFO GET /orders 200", Timestamp: time.Unix(123, int64(i))}
			}
			b.ReportAllocs()
			for range b.N {
				m := NewAppModel(b.Context(), Options{Config: config.Default()})
				m.attachTarget(docker.Target{})
				m.streams = map[string]*logSource{"test": {}}
				for i := 0; i < n; i += 64 {
					m.handleStream(streamBatch{sid: m.sessionID, id: "test", lines: lines[i:min(n, i+64)]})
				}
				if m.linesSeen != n || m.logRing.Len() != 500 {
					b.Fatal("dropped logs")
				}
				m.shutdown()
			}
		})
	}
}

func TestPickerMouseWindowAndSearch(t *testing.T) {
	m := reviewModel(t)
	m.mode = modePicker
	var targets []docker.Target
	for i := range 40 {
		targets = append(targets, docker.Target{Name: fmt.Sprintf("target-%02d", i)})
	}
	m.Update(targetsLoadedMsg{targets: targets})
	for _, k := range []string{"/", "3", "9"} {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
	}
	if len(m.targets) != 1 || m.targets[0].Name != "target-39" {
		t.Fatal("search")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.pickerIdx = 39
	y, start, _ := m.pickerWindow()
	m.handlePickerMouse(tea.MouseMsg{Y: y, X: 33, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if m.pickerIdx != start {
		t.Fatal("window offset")
	}
}

func TestBufferedErrorPreservesLastLine(t *testing.T) {
	lines := make(chan docker.LogLine, 1)
	errs := make(chan error, 1)
	lines <- docker.LogLine{Message: "last line"}
	errs <- errors.New("disconnect")
	close(lines)
	close(errs)
	s := logSource{lines: lines, errs: errs}
	batch := s.read(1, "api")().(streamBatch)
	if len(batch.lines) != 1 {
		t.Fatal("lost final line")
	}
}

func TestPendingQuestionCancelledOnRebind(t *testing.T) {
	m := reviewModel(t)
	emitReviewError(m)
	inc := m.incidents[0]
	m.Update(diagnosisMsg{sessionID: m.sessionID, signature: "sig", request: inc.request})
	cmd := m.runFollowUpCmd(inc, nil, "What next?")
	m.rebindTargetStreams(*m.activeTarget, "worker")
	m.Update(cmd())
	if inc.question || inc.cancel != nil || inc.Diagnosis == nil || inc.State != IncidentDiagnosed {
		t.Fatal("lost diagnosis or pending job")
	}
}

type alertSink chan notify.Alert

func (s alertSink) Send(ctx context.Context, a notify.Alert) error {
	select {
	case s <- a:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestAlertsIndependentOfAnalysisBudget(t *testing.T) {
	m := reviewModel(t)
	sink := make(alertSink, 8)
	m.notifier = notify.NewDispatcher(true, false, sink)
	var cmds []tea.Cmd
	for i := range 6 {
		m.recordErrorEvent(detect.ErrorEvent{Signature: fmt.Sprint(i), Headline: "ERROR sample"}, &cmds)
	}
	if m.analyzingCount != 5 || m.incidents[5].State != IncidentSuppressed {
		t.Fatal("budget not enforced")
	}
	deadline := time.After(2 * time.Second)
	for range 6 {
		select {
		case <-sink:
		case <-deadline:
			t.Fatal("lost alert")
		}
	}
}

func TestReplacedIncidentAndUndoFeedback(t *testing.T) {
	m := reviewModel(t)
	m.width, m.height = 142, 42
	emitReviewError(m)
	i := m.incidents[0]
	i.progress.Store(321)
	if !strings.Contains(m.View(), "321 tok so far") {
		t.Fatal("missing usage")
	}
	m.rebindTargetStreams(docker.Target{Name: "one", Containers: []docker.ContainerInfo{{ID: "new", Name: "worker"}}}, "worker")
	if !i.replaced || m.totalTokens != 321 || !strings.Contains(m.View(), "0 errs") || !strings.Contains(m.View(), "replaced") {
		t.Fatal(m.View())
	}
	m.reanalyzeSelectedCmd()
	if i.cancel != nil {
		t.Fatal("started stale job")
	}
	m.dismissSelectedCmd()
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("U")})
	if !strings.Contains(m.flashMsg, "restored") {
		t.Fatal(m.flashMsg)
	}
}

func TestFollowUpRetryAndLongAnswer(t *testing.T) {
	m := reviewModel(t)
	m.width, m.height = 142, 42
	emitReviewError(m)
	inc := m.incidents[0]
	m.Update(diagnosisMsg{sessionID: m.sessionID, signature: "sig", request: inc.request})
	inc.FollowUps = []llm.Message{{Role: "user", Content: "totals?"}}
	m.runFollowUpCmd(inc, nil, "totals?")
	m.Update(followUpMsg{sessionID: m.sessionID, signature: "sig", request: inc.request, err: errors.New("offline")})
	if len(inc.FollowUps) != 0 || !strings.Contains(m.View(), "? to retry") {
		t.Fatal(m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
	if m.followUpInput.Value() != "totals?" {
		t.Fatal("lost retry")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(followUpMsg{sessionID: m.sessionID, signature: "sig", request: inc.request, answer: strings.Repeat("line\n", 9) + "139 guest"})
	if !strings.Contains(m.View(), "139 guest") {
		t.Fatal(m.View())
	}
}

func TestLocalTimesVerificationAndCenteredCode(t *testing.T) {
	m := NewDemoModel(142, 42)
	inc := m.incidents[0]
	inc.firstSeen = time.Date(2026, 1, 1, 12, 0, 0, 0, time.FixedZone("test", -7*3600))
	inc.Event.Timestamp = inc.firstSeen
	d := inc.Diagnosis
	d.Duration = 4 * time.Second
	d.GeneratedAt = inc.firstSeen.Add(d.Duration).UTC()
	d.ToolsCalled = []string{"read_file", "git_diff", "read_file"}
	d.Verification = "Check the response"
	d.VerificationCommand = ""
	v := m.View()
	for _, want := range []string{inc.firstSeen.Local().Format("15:04:05"), d.GeneratedAt.Local().Format("15:04:05"), "4.0s", "read_file ×2", "Check the response"} {
		if !strings.Contains(v, want) {
			t.Fatal(want, v)
		}
	}
	if strings.Contains(v, "$ Check") {
		t.Fatal("prose displayed as command")
	}
	code := renderCodeSnippet("File: a\n   1 | a\n   2 | b\n   3 | c\n   4 | target\n   5 | e", 4, 60, 3)
	if !strings.Contains(code, "target") {
		t.Fatal(code)
	}
}

func TestReconcileOverlappingRebuilds(t *testing.T) {
	m := reviewModel(t)
	old := m.sessionID
	m.rebindTargetStreams(docker.Target{Name: "one", Containers: []docker.ContainerInfo{{ID: "a"}}}, "api")
	both := docker.Target{Name: "one", Containers: []docker.ContainerInfo{{ID: "b"}, {ID: "a"}}}
	m.Update(targetRefreshedMsg{sessionID: old, target: both})
	if len(m.activeTarget.Containers) != 1 {
		t.Fatal("stale snapshot applied")
	}
	m.Update(targetRefreshedMsg{sessionID: m.sessionID, target: both, verify: true})
	if !m.containerUp["b"] || !m.containerUp["a"] {
		t.Fatal("missing replacement")
	}
	sid := m.sessionID
	both.Containers = []docker.ContainerInfo{{ID: "a"}, {ID: "b"}}
	m.Update(targetRefreshedMsg{sessionID: sid, target: both, verify: true})
	if sid != m.sessionID {
		t.Fatal("order-only change interrupted work")
	}
}

func TestTurkishMuteKeysInReadOnlyMode(t *testing.T) {
	for _, key := range []tea.KeyMsg{{Type: tea.KeyRunes, Alt: true, Runes: []rune("i")}, {Type: tea.KeyRunes, Runes: []rune("ı")}} {
		m := reviewModel(t)
		m.readOnly = true
		emitReviewError(m)
		m.Update(key)
		if len(m.incidents) != 0 || m.ignoreList.Len() != 1 {
			t.Fatal("mute key failed", key)
		}
	}
}
