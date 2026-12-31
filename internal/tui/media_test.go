package tui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DuranGZR/Vigil/internal/detect"
	"github.com/DuranGZR/Vigil/internal/docker"
	"github.com/DuranGZR/Vigil/internal/llm"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestCaptureDemo(t *testing.T) {
	d := os.Getenv("VIGIL_MEDIA_DIR")
	if d == "" {
		t.Skip("run node scripts/demo.cjs to render documentation")
	}
	lipgloss.SetColorProfile(termenv.TrueColor)
	m := NewDemoModel(120, 32)
	m.provider = &llm.FakeProvider{}
	m.cfg.KeySource = "global"
	clip := &fakeClipboard{}
	m.clipboard = clip
	target := *m.activeTarget
	inc := m.incidents[0]
	ev := inc.Event
	diag := *inc.Diagnosis
	diag.GeneratedAt = ev.Timestamp.Add(4 * time.Second)
	type shot struct {
		At          int
		Label, View string
	}
	shots := []shot{}
	emit := func(at int, label string) {
		s := m.View()
		if lipgloss.Width(s) > 120 || lipgloss.Height(s) > 32 {
			t.Fatal(lipgloss.Width(s), lipgloss.Height(s))
		}
		shots = append(shots, shot{at, label, s})
	}
	key := func(k string) tea.Cmd {
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
		return cmd
	}
	m.mode = modePicker
	m.Update(targetsLoadedMsg{targets: []docker.Target{{Name: "analytics", Kind: "compose", Containers: []docker.ContainerInfo{{ComposeService: "web"}, {ComposeService: "db"}}}, target, {Name: "redis-cache", Kind: "container", Containers: []docker.ContainerInfo{{Image: "redis:7", Status: "Up 2 hours"}}}}})
	emit(90, "Choose a project")
	key("/")
	emit(123, "/  Search")
	for n, ch := range "shop" {
		key(string(ch))
		emit(131+n*5, "/  Search")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	emit(161, "Enter  Attach")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.statsByID["c1"] = docker.ContainerStats{CPUPercent: 18.3, MemPercent: 62}
	m.flashMsg = ""
	m.linesSeen = 1824
	good := []string{"[api] 10:01:58 INFO  GET /health 200", "[postgres] 10:01:59 INFO  ready", "[worker] 10:02:00 INFO  job completed", "[api] 10:02:01 INFO  GET /cart 200", "[api] 10:02:02 INFO  GET /items 200", "[worker] 10:02:03 INFO  queue healthy"}
	for i, l := range good {
		m.pushStreamLine(l)
		m.linesSeen++
		emit(210+i*19, "Watching  ·  0 tokens")
	}
	var cmds []tea.Cmd
	for i := 0; i < 30; i++ {
		if i%8 == 0 {
			num := i/8 + 1
			ev.Timestamp = diag.GeneratedAt.Add(time.Duration(-7+num) * time.Second)
			if num == 1 {
				ev.Timestamp = ev.Timestamp.Add(-10 * time.Second)
			}
			for _, line := range strings.Split(ev.RawBlock, "\n") {
				m.pushStreamLine("[api] " + line)
				m.linesSeen++
			}
			m.recordErrorEvent(ev, &cmds)
			if num == 1 {
				m.incidents[0].Activity = detect.NewActivityTracker()
				m.incidents[0].Activity.Record(time.Now().Add(-11 * time.Second))
			}
		}
		m.spinnerIdx = i
		m.analyzingSince = time.Now().Add(-time.Duration(i) * 133 * time.Millisecond)
		m.incidents[0].started = m.analyzingSince
		emit(330+i*4, fmt.Sprintf("TypeError  ×%d", i/8+1))
	}
	m.Update(diagnosisMsg{sessionID: m.sessionID, signature: ev.Signature, request: m.incidents[0].request, diag: diag})
	emit(450, "Root cause  ·  orders.ts:42")
	m.focusedPane = paneDiagnosis
	for j := 1; j <= 10; j++ {
		key("j")
		emit(540+j*4, "Evidence  ·  Suggested fix")
	}
	key("p")
	emit(630, "p  Preview prompt")
	for j := 1; j <= 34; j++ {
		key("j")
		emit(681+j*4, "j  Scroll")
	}
	key("p")
	m.diagScroll = 0
	emit(840, "y  Copy prompt")
	m.Update(key("y")())
	emit(858, "Copied  ·  Ready for your editor")
	m.flashMsg = ""
	m.incidents[0].FollowUps = []llm.Message{{Role: "user", Content: "Does this affect guest checkout?"}, {Role: "assistant", Content: "Yes. Any cart without a promotion can fail. Test guest checkout with and without a discount."}}
	emit(960, "?  Follow-up")
	if !strings.Contains(clip.copied, "cart.promo") {
		t.Fatal("missing diagnosis")
	}
	data, _ := json.Marshal(shots)
	if err := os.WriteFile(filepath.Join(d, "shots.json"), data, 0600); err != nil {
		t.Fatal(err)
	}

}
