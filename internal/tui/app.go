package tui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/DuranGZR/Vigil/internal/agent"
	"github.com/DuranGZR/Vigil/internal/config"
	"github.com/DuranGZR/Vigil/internal/detect"
	"github.com/DuranGZR/Vigil/internal/docker"
	"github.com/DuranGZR/Vigil/internal/history"
	"github.com/DuranGZR/Vigil/internal/llm"
	"github.com/DuranGZR/Vigil/internal/notify"
	"github.com/DuranGZR/Vigil/internal/redact"
	"github.com/DuranGZR/Vigil/internal/tools"
)

type screenMode int

const (
	modePicker screenMode = iota
	modeCockpit
)

type paneKind int

const (
	paneIncidents paneKind = iota
	paneStream
	paneDiagnosis
)

func (p paneKind) label() string {
	switch p {
	case paneStream:
		return "STREAM"
	case paneDiagnosis:
		return "DIAGNOSIS"
	default:
		return "INCIDENTS"
	}
}

type dragMode int

const (
	dragNone dragMode = iota
	dragVertical
	dragHorizontal
)

// IncidentState describes the investigation lifecycle of a detected error event.
type IncidentState int

const (
	IncidentPending IncidentState = iota
	IncidentAnalyzing
	IncidentDiagnosed
	IncidentSuppressed
	IncidentFailed
)

// Incident bundles a deduplicated error event with its AI diagnosis, sparkline activity, and follow-up Q&A history.
type Incident struct {
	Event         detect.ErrorEvent
	Count         int
	State         IncidentState
	SuppressedWhy string
	Diagnosis     *agent.Diagnosis
	AnalysisErr   string
	FollowUps     []llm.Message
	Activity      *detect.ActivityTracker
}

// Options configures a live AppModel.
type Options struct {
	Config        config.Config
	Docker        docker.Reader
	Provider      llm.Provider
	Notifier      *notify.Dispatcher
	Clipboard     notify.Clipboard
	History       *history.Store
	IgnoreList    *detect.IgnoreList
	SourceRoot    string
	InitialTarget string
	ReadOnly      bool
}

// AppModel is the top-level Bubble Tea model orchestrating picker, live stream, AI detective, and clipboard export.
type AppModel struct {
	cfg          config.Config
	dockerCli    docker.Reader
	provider     llm.Provider
	notifier     *notify.Dispatcher
	clipboard    notify.Clipboard
	historyStore *history.Store
	ignoreList   *detect.IgnoreList
	sourceRoot   string
	autoTarget   string
	readOnly     bool

	parentCtx    context.Context
	parentCancel context.CancelFunc
	watchCtx     context.Context
	watchCancel  context.CancelFunc

	mode      screenMode
	width     int
	height    int
	targets   []docker.Target
	pickerIdx int
	pickerErr string

	activeTarget *docker.Target
	investigator *agent.Investigator
	assembler    *detect.Assembler
	gate         *detect.Gate
	logRing      *detect.RingBuffer[string]

	streamLines    <-chan docker.LogLine
	streamErrs     <-chan error
	streamEvents   <-chan docker.LifecycleEvent
	streamErr      string
	sessionID      uint64
	linesSeen      int
	analyzingCount int
	totalTokens    int

	incidents   []*Incident
	sigIndex    map[string]int
	selectedIdx int

	followUpOpen    bool
	followUpLoading bool
	followUpInput   textinput.Model

	promptPreviewOpen bool
	promptScroll      int

	ignoreManagerOpen bool
	ignoreIdx         int

	helpOpen       bool
	serviceFilter  string
	spinnerIdx     int
	analyzingSince time.Time
	containerUp    map[string]bool

	lastClickTime time.Time
	lastClickPane paneKind
	lastClickY    int

	filterOpen  bool
	filterInput textinput.Model
	filterQuery string

	statsByID            map[string]docker.ContainerStats
	confirmRestartID     string
	confirmRestartTarget string

	flashMsg   string
	flashIsErr bool
	flashUntil time.Time

	focusedPane   paneKind
	zoomed        bool
	leftSplitPct  int
	incSplitPct   int
	dragging      dragMode
	incHScroll    int
	streamScroll  int
	streamHScroll int
	diagScroll    int
	diagHScroll   int
}

// Internal Bubble Tea messages.
type (
	targetsLoadedMsg struct {
		targets []docker.Target
		err     error
	}
	logLineMsg struct {
		sessionID uint64
		line      docker.LogLine
	}
	lifecycleMsg struct {
		sessionID uint64
		ev        docker.LifecycleEvent
	}
	streamErrMsg struct {
		sessionID uint64
		err       error
	}
	streamClosedMsg struct {
		sessionID uint64
	}
	flushTickMsg time.Time
	diagnosisMsg struct {
		sessionID uint64
		signature string
		diag      agent.Diagnosis
		err       error
	}
	followUpMsg struct {
		sessionID uint64
		signature string
		answer    string
		usage     llm.Usage
		err       error
	}
	clipboardMsg struct {
		kind string
		err  error
	}
	clearFlashMsg struct{}
	historyMsg    struct {
		sessionID uint64
		lines     []docker.LogLine
		err       error
	}
	statsTickMsg time.Time
	statsMsg     struct {
		sessionID uint64
		stats     []docker.ContainerStats
	}
	restartMsg struct {
		sessionID uint64
		name      string
		err       error
	}
	spinnerTickMsg time.Time
	editorOpenMsg  struct {
		target string
		err    error
	}
	initialTailMsg struct {
		sessionID uint64
		lines     []docker.LogLine
	}
	targetRefreshedMsg struct {
		sessionID uint64
		target    docker.Target
		service   string
		err       error
	}
)

// NewAppModel constructs an AppModel wired to real or fake dependencies.
func NewAppModel(parentCtx context.Context, opts Options) *AppModel {
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	ctx, cancel := context.WithCancel(parentCtx)

	ti := textinput.New()
	ti.Placeholder = "Ask about this error (Enter to send, Esc to cancel)..."
	ti.CharLimit = 300
	ti.Width = 56

	fi := textinput.New()
	fi.Placeholder = "filter incidents & stream..."
	fi.CharLimit = 100
	fi.Width = 30

	clip := opts.Clipboard
	if clip == nil {
		clip = notify.NewSystemClipboard()
	}

	il := opts.IgnoreList
	if il == nil {
		if strings.TrimSpace(opts.SourceRoot) != "" {
			if loaded, err := detect.LoadIgnoreFile(filepath.Join(opts.SourceRoot, detect.IgnoreFileName)); err == nil {
				il = loaded
			}
		}
		if il == nil {
			il = detect.NewIgnoreList("")
		}
	}

	hs := opts.History
	if opts.ReadOnly {
		hs = nil
	} else if hs == nil && opts.Config.HistoryEnabled && strings.TrimSpace(opts.SourceRoot) != "" {
		hs = history.NewStore(opts.SourceRoot)
	}

	return &AppModel{
		cfg:           opts.Config,
		dockerCli:     opts.Docker,
		provider:      opts.Provider,
		notifier:      opts.Notifier,
		clipboard:     clip,
		historyStore:  hs,
		ignoreList:    il,
		sourceRoot:    opts.SourceRoot,
		autoTarget:    strings.TrimSpace(opts.InitialTarget),
		readOnly:      opts.ReadOnly,
		parentCtx:     ctx,
		parentCancel:  cancel,
		mode:          modePicker,
		width:         120,
		height:        34,
		assembler:     detect.NewAssembler(),
		gate:          detect.NewGate(opts.Config.Cooldown, opts.Config.MaxAnalysesPerMin, nil),
		logRing:       detect.NewRingBuffer[string](opts.Config.RingBufferSize),
		sigIndex:      make(map[string]int),
		statsByID:     make(map[string]docker.ContainerStats),
		followUpInput: ti,
		filterInput:   fi,
		leftSplitPct:  38,
		incSplitPct:   56,
	}
}

// Init loads available Docker targets and starts the periodic stacktrace flush and stats tickers.
func (m *AppModel) Init() tea.Cmd {
	return tea.Batch(m.loadTargetsCmd(), flushTickCmd(), statsTickCmd())
}

// Update processes keyboard input, window resizes, live log events, and async diagnosis results.
func (m *AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if w := msg.Width - (msg.Width * 40 / 100) - 10; w > 20 {
			m.followUpInput.Width = w
		}
		if fw := (msg.Width * 38 / 100) - 8; fw > 16 {
			m.filterInput.Width = fw
		}
		return m, nil

	case targetsLoadedMsg:
		if msg.err != nil {
			m.pickerErr = msg.err.Error()
			m.targets = nil
			return m, nil
		}
		m.pickerErr = ""
		m.targets = msg.targets
		if m.pickerIdx >= len(m.targets) {
			m.pickerIdx = 0
		}
		if m.autoTarget != "" {
			for i, t := range m.targets {
				if strings.EqualFold(t.Name, m.autoTarget) {
					m.pickerIdx = i
					m.autoTarget = ""
					return m, m.attachTarget(t)
				}
			}
			m.autoTarget = ""
		}
		return m, nil

	case logLineMsg:
		if msg.sessionID != m.sessionID {
			return m, nil
		}
		cmds := []tea.Cmd{waitForLogLine(m.sessionID, m.streamLines, m.streamErrs)}
		m.ingestLogLine(msg.line, &cmds)
		return m, tea.Batch(cmds...)

	case initialTailMsg:
		if msg.sessionID != m.sessionID {
			return m, nil
		}
		// Seed STREAM preview strictly at 0 tokens (do not feed into error assembler).
		for _, l := range msg.lines {
			cleanMsg := redact.Scrub(detect.StripANSI(l.Message))
			display := cleanMsg
			if l.Service != "" {
				display = fmt.Sprintf("[%s] %s", l.Service, cleanMsg)
			}
			m.pushStreamLine(display)
		}
		return m, nil

	case targetRefreshedMsg:
		if msg.sessionID != m.sessionID {
			return m, nil
		}
		if msg.err != nil || len(msg.target.Containers) == 0 {
			return m, nil
		}
		return m, m.rebindTargetStreams(msg.target, msg.service)

	case lifecycleMsg:
		if msg.sessionID != m.sessionID {
			return m, nil
		}
		cmds := []tea.Cmd{waitForEvent(m.sessionID, m.streamEvents)}
		if m.containerUp == nil {
			m.containerUp = make(map[string]bool)
		}
		switch msg.ev.Action {
		case "die", "stop", "kill", "oom":
			m.containerUp[msg.ev.ContainerID] = false
		case "start", "restart":
			wasUp, known := m.containerUp[msg.ev.ContainerID]
			m.containerUp[msg.ev.ContainerID] = true
			svcName := msg.ev.ComposeService
			if svcName == "" && m.activeTarget != nil {
				for _, c := range m.activeTarget.Containers {
					if c.ID == msg.ev.ContainerID && c.ComposeService != "" {
						svcName = c.ComposeService
						break
					}
				}
			}
			if svcName == "" {
				svcName = msg.ev.ContainerName
			}
			ts := msg.ev.Timestamp
			if ts.IsZero() {
				ts = time.Now()
			}
			m.pushStreamLine(fmt.Sprintf("──── %s %s (%s) ────", svcName, msg.ev.Action, ts.Format("15:04:05")))
			if m.dockerCli != nil && m.activeTarget != nil && (!known || !wasUp || msg.ev.Action == "restart") {
				cmds = append(cmds, m.refreshTargetStreamsCmd(m.sessionID, m.activeTarget.Kind, m.activeTarget.Name, svcName))
			}
		}
		if msg.ev.Action == "oom" || (msg.ev.Action == "die" && msg.ev.ExitCode != "" && msg.ev.ExitCode != "0") {
			headline := fmt.Sprintf("Container %s %s (exit=%s)", msg.ev.ContainerName, msg.ev.Action, msg.ev.ExitCode)
			ev := detect.ErrorEvent{
				ID:            fmt.Sprintf("lc-%d", time.Now().UnixNano()),
				Signature:     detect.Signature(msg.ev.ContainerName, "lifecycle-"+msg.ev.Action+"-"+msg.ev.ExitCode),
				ContainerID:   msg.ev.ContainerID,
				ContainerName: msg.ev.ContainerName,
				Service:       msg.ev.ContainerName,
				Severity:      detect.SeverityFatal,
				Headline:      headline,
				RawBlock:      headline,
				Timestamp:     msg.ev.Timestamp,
				Count:         1,
			}
			m.recordErrorEvent(ev, &cmds)
		}
		return m, tea.Batch(cmds...)

	case streamErrMsg:
		if msg.sessionID != m.sessionID {
			return m, nil
		}
		m.streamErr = msg.err.Error()
		return m, m.setFlash("Stream error: "+msg.err.Error(), true)

	case streamClosedMsg:
		if msg.sessionID != m.sessionID {
			return m, nil
		}
		return m, nil

	case flushTickMsg:
		cmds := []tea.Cmd{flushTickCmd()}
		if m.mode == modeCockpit && m.assembler != nil {
			for _, ev := range m.assembler.FlushStale(time.Time(msg), 600*time.Millisecond) {
				m.recordErrorEvent(ev, &cmds)
			}
		}
		if !m.flashUntil.IsZero() && time.Now().After(m.flashUntil) {
			m.flashMsg = ""
			m.flashUntil = time.Time{}
		}
		return m, tea.Batch(cmds...)

	case statsTickMsg:
		cmds := []tea.Cmd{statsTickCmd()}
		if m.mode == modeCockpit && m.dockerCli != nil && m.activeTarget != nil {
			cmds = append(cmds, m.pollStatsCmd())
		}
		return m, tea.Batch(cmds...)

	case statsMsg:
		if msg.sessionID != m.sessionID {
			return m, nil
		}
		var cmds []tea.Cmd
		for _, st := range msg.stats {
			m.statsByID[st.ContainerID] = st
			if st.MemPercent >= 90 {
				sev := detect.SeverityWarning
				if st.MemPercent >= 95 {
					sev = detect.SeverityFatal
				}
				svc := st.Service
				if svc == "" {
					svc = st.ContainerID
				}
				headline := fmt.Sprintf("High memory pressure: %.0f%% (OOM risk)", st.MemPercent)
				ev := detect.ErrorEvent{
					ID:            fmt.Sprintf("mem-%d", time.Now().UnixNano()),
					Signature:     detect.Signature(svc, "high-memory-pressure"),
					ContainerID:   st.ContainerID,
					ContainerName: svc,
					Service:       svc,
					Severity:      sev,
					Headline:      headline,
					RawBlock:      fmt.Sprintf("%s\ncpu=%.1f%% mem=%.1f%% (%.1f MiB / %.1f MiB) pids=%d", headline, st.CPUPercent, st.MemPercent, float64(st.MemUsedBytes)/(1024*1024), float64(st.MemLimitBytes)/(1024*1024), st.PIDs),
					Timestamp:     st.Timestamp,
					Count:         1,
				}
				m.recordErrorEvent(ev, &cmds)
			}
		}
		return m, tea.Batch(cmds...)

	case spinnerTickMsg:
		if m.analyzingCount > 0 {
			m.spinnerIdx = (m.spinnerIdx + 1) % len(spinnerFrames)
			return m, spinnerTickCmd()
		}
		return m, nil

	case editorOpenMsg:
		if msg.err != nil {
			return m, m.setFlash("open editor failed: "+msg.err.Error(), true)
		}
		return m, m.setFlash("opened "+msg.target, false)

	case restartMsg:
		if msg.sessionID != m.sessionID {
			return m, nil
		}
		if msg.err != nil {
			return m, m.setFlash("restart failed: "+msg.err.Error(), true)
		}
		m.pushStreamLine(fmt.Sprintf("──── %s restarted (%s) ────", msg.name, time.Now().Format("15:04:05")))
		return m, m.setFlash("restarted "+msg.name, false)

	case historyMsg:
		if msg.sessionID != m.sessionID {
			return m, nil
		}
		if msg.err != nil {
			return m, m.setFlash("History scan failed: "+msg.err.Error(), true)
		}
		var cmds []tea.Cmd
		for _, l := range msg.lines {
			m.ingestLogLine(l, &cmds)
		}
		for _, ev := range m.assembler.Flush() {
			m.recordErrorEvent(ev, &cmds)
		}
		cmds = append(cmds, m.setFlash(fmt.Sprintf("Scanned %d lines from the last 5 minutes", len(msg.lines)), false))
		return m, tea.Batch(cmds...)

	case diagnosisMsg:
		if msg.sessionID != m.sessionID {
			return m, nil
		}
		if m.analyzingCount > 0 {
			m.analyzingCount--
		}
		if m.analyzingCount == 0 {
			m.analyzingSince = time.Time{}
		}
		idx, ok := m.sigIndex[msg.signature]
		if !ok {
			return m, nil
		}
		inc := m.incidents[idx]
		if msg.err != nil {
			if inc.Diagnosis != nil {
				inc.State = IncidentDiagnosed
				inc.AnalysisErr = ""
				return m, m.setFlash("re-analyze failed (kept diagnosis)", true)
			}
			inc.State = IncidentFailed
			inc.AnalysisErr = msg.err.Error()
			return m, nil
		}
		diag := msg.diag
		inc.Diagnosis = &diag
		inc.State = IncidentDiagnosed
		inc.AnalysisErr = ""
		m.totalTokens += diag.Usage.TotalTokens
		if m.historyStore != nil && m.cfg.HistoryEnabled {
			evCopy := inc.Event
			evCopy.Count = inc.Count
			diagCopy := diag
			diagCopy.FixPrompt = m.buildFullPromptForIncident(inc)
			store := m.historyStore
			go func() {
				_, _ = store.Save(evCopy, diagCopy)
			}()
		}
		if m.notifier != nil {
			m.notifier.Notify(notify.Alert{
				Title:    fmt.Sprintf("vigil [%s] %s", inc.Event.Service, inc.Event.Severity),
				Body:     diag.Summary,
				Severity: string(inc.Event.Severity),
			})
		}
		return m, nil

	case followUpMsg:
		if msg.sessionID != m.sessionID {
			return m, nil
		}
		m.followUpLoading = false
		idx, ok := m.sigIndex[msg.signature]
		if !ok {
			return m, nil
		}
		if msg.err != nil {
			return m, m.setFlash("Follow-up failed: "+msg.err.Error(), true)
		}
		m.totalTokens += msg.usage.TotalTokens
		m.incidents[idx].FollowUps = append(m.incidents[idx].FollowUps, llm.Message{
			Role:    "assistant",
			Content: msg.answer,
		})
		return m, nil

	case clipboardMsg:
		if msg.err != nil {
			return m, m.setFlash("copy failed: "+msg.err.Error(), true)
		}
		switch msg.kind {
		case "compact":
			return m, m.setFlash("copied compact prompt", false)
		case "logs":
			return m, m.setFlash("copied visible stream logs", false)
		default:
			return m, m.setFlash("copied full prompt", false)
		}

	case clearFlashMsg:
		if !m.flashUntil.IsZero() && time.Now().After(m.flashUntil) {
			m.flashMsg = ""
			m.flashUntil = time.Time{}
		}
		return m, nil

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case tea.KeyMsg:
		if m.confirmRestartTarget != "" {
			return m.handleRestartConfirmKey(msg)
		}
		if m.filterOpen {
			return m.handleFilterKey(msg)
		}
		if m.followUpOpen {
			return m.handleFollowUpKey(msg)
		}
		if m.helpOpen {
			return m.handleHelpKey(msg)
		}
		if m.ignoreManagerOpen {
			return m.handleIgnoreManagerKey(msg)
		}
		if m.promptPreviewOpen {
			return m.handlePromptPreviewKey(msg)
		}
		if m.mode == modePicker {
			return m.handlePickerKey(msg)
		}
		return m.handleCockpitKey(msg)
	}

	return m, nil
}

// View renders the active screen (picker or 2-panel live cockpit).
func (m *AppModel) View() string {
	if m.mode == modePicker {
		return renderPickerView(m)
	}
	return renderCockpitView(m)
}

func (m *AppModel) handlePickerKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		m.shutdown()
		return m, tea.Quit
	case "up", "k":
		if m.pickerIdx > 0 {
			m.pickerIdx--
		}
	case "down", "j":
		if m.pickerIdx < len(m.targets)-1 {
			m.pickerIdx++
		}
	case "r":
		return m, m.loadTargetsCmd()
	case "enter":
		if len(m.targets) > 0 && m.pickerIdx < len(m.targets) {
			return m, m.attachTarget(m.targets[m.pickerIdx])
		}
	}
	return m, nil
}

func (m *AppModel) handleCockpitKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		m.shutdown()
		return m, tea.Quit
	case "tab":
		m.focusedPane = (m.focusedPane + 1) % 3
		return m, nil
	case "shift+tab":
		m.focusedPane = (m.focusedPane + 2) % 3
		return m, nil
	case "z":
		m.zoomed = !m.zoomed
		if m.zoomed {
			return m, m.setFlash("zoomed "+m.focusedPane.label()+" (z/esc restore)", false)
		}
		return m, m.setFlash("split view restored", false)
	case "=", "0":
		m.leftSplitPct = 38
		m.incSplitPct = 56
		m.incHScroll = 0
		m.streamHScroll = 0
		m.diagHScroll = 0
		m.syncInputWidths()
		return m, m.setFlash("layout reset", false)
	case "left":
		m.panFocused(-1)
		return m, nil
	case "right":
		m.panFocused(1)
		return m, nil
	case "up", "k":
		m.scrollFocused(-1)
	case "down", "j":
		m.scrollFocused(1)
	case "pgup":
		m.scrollFocusedPage(-1)
	case "pgdown":
		m.scrollFocusedPage(1)
	case "end", "G":
		if m.focusedPane == paneStream {
			m.streamScroll = 0
			return m, m.setFlash("stream live", false)
		}
	case "m":
		if m.notifier != nil {
			muted := m.notifier.ToggleMute()
			if muted {
				return m, m.setFlash("Notifications muted", false)
			}
			return m, m.setFlash("Notifications unmuted", false)
		}
	case "c":
		m.detachTarget()
		m.mode = modePicker
		return m, m.loadTargetsCmd()
	case "y":
		return m, m.copySelectedPromptCmd(false)
	case "Y":
		return m, m.copySelectedPromptCmd(true)
	case "p":
		if len(m.incidents) == 0 || m.selectedIdx >= len(m.incidents) {
			return m, m.setFlash("no incident selected", true)
		}
		m.promptPreviewOpen = true
		m.promptScroll = 0
		m.diagHScroll = 0
		m.focusedPane = paneDiagnosis
		return m, nil
	case "a":
		return m, m.reanalyzeSelectedCmd()
	case "h":
		return m, m.fetchHistoryCmd()
	case "i":
		return m, m.ignoreSelectedCmd()
	case "d":
		return m, m.dismissSelectedCmd()
	case "D":
		return m, m.clearAllIncidentsCmd()
	case "f1", "H":
		m.helpOpen = true
		m.ignoreManagerOpen = false
		m.promptPreviewOpen = false
		m.followUpOpen = false
		m.focusedPane = paneDiagnosis
		return m, nil
	case "s":
		return m, m.cycleServiceFilter()
	case "l":
		return m, m.copyVisibleLogsCmd()
	case "o":
		return m, m.openInEditorCmd()
	case "u":
		if m.ignoreList == nil || m.ignoreList.Len() == 0 {
			return m, m.setFlash("no muted rules in .vigilignore", false)
		}
		m.ignoreManagerOpen = true
		m.ignoreIdx = 0
		m.helpOpen = false
		m.promptPreviewOpen = false
		m.followUpOpen = false
		m.focusedPane = paneDiagnosis
		return m, nil
	case "/":
		m.filterOpen = true
		m.filterInput.SetValue(m.filterQuery)
		m.filterInput.Focus()
		return m, textinput.Blink
	case "R":
		return m, m.requestRestartCmd()
	case "esc":
		if m.zoomed {
			m.zoomed = false
			return m, nil
		}
		if m.serviceFilter != "" {
			m.serviceFilter = ""
			m.streamScroll = 0
			m.ensureValidSelection()
			return m, m.setFlash("service: all", false)
		}
		if m.filterQuery != "" {
			m.filterQuery = ""
			m.filterInput.SetValue("")
			return m, m.setFlash("filter cleared", false)
		}
	case "?":
		if len(m.incidents) == 0 || m.selectedIdx >= len(m.incidents) {
			return m, m.setFlash("No incident selected for follow-up", true)
		}
		m.followUpOpen = true
		m.focusedPane = paneDiagnosis
		m.followUpInput.Focus()
		return m, textinput.Blink
	}
	return m, nil
}

func (m *AppModel) handleFilterKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.filterOpen = false
		m.filterQuery = ""
		m.filterInput.SetValue("")
		m.filterInput.Blur()
		return m, nil
	case "enter":
		m.filterOpen = false
		m.filterQuery = strings.TrimSpace(m.filterInput.Value())
		m.filterInput.Blur()
		m.ensureValidSelection()
		return m, nil
	case "ctrl+c":
		m.shutdown()
		return m, tea.Quit
	}
	var cmd tea.Cmd
	m.filterInput, cmd = m.filterInput.Update(msg)
	m.filterQuery = strings.TrimSpace(m.filterInput.Value())
	m.ensureValidSelection()
	return m, cmd
}

func (m *AppModel) handleRestartConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	targetID := m.confirmRestartID
	targetName := m.confirmRestartTarget
	m.confirmRestartID = ""
	m.confirmRestartTarget = ""

	if strings.EqualFold(msg.String(), "y") && m.dockerCli != nil && targetID != "" {
		cli := m.dockerCli
		ctx := m.parentCtx
		sid := m.sessionID
		return m, func() tea.Msg {
			tctx, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()
			err := cli.RestartContainer(tctx, targetID, 10)
			return restartMsg{sessionID: sid, name: targetName, err: err}
		}
	}
	return m, m.setFlash("restart canceled", false)
}

func (m *AppModel) requestRestartCmd() tea.Cmd {
	if m.readOnly {
		return m.setFlash("restart disabled (--read-only mode)", true)
	}
	if m.activeTarget == nil || len(m.activeTarget.Containers) == 0 {
		return nil
	}
	c := m.activeTarget.Containers[0]
	if len(m.incidents) > 0 && m.selectedIdx >= 0 && m.selectedIdx < len(m.incidents) {
		targetID := m.incidents[m.selectedIdx].Event.ContainerID
		for _, candidate := range m.activeTarget.Containers {
			if candidate.ID == targetID {
				c = candidate
				break
			}
		}
	}
	m.confirmRestartID = c.ID
	m.confirmRestartTarget = c.Name
	if c.ComposeService != "" {
		m.confirmRestartTarget = c.ComposeService
	}
	return nil
}

func (m *AppModel) ignoreSelectedCmd() tea.Cmd {
	if len(m.incidents) == 0 || m.selectedIdx < 0 || m.selectedIdx >= len(m.incidents) {
		return nil
	}
	inc := m.incidents[m.selectedIdx]
	sig := inc.Event.Signature
	note := inc.Event.Headline
	if m.ignoreList != nil {
		if m.readOnly {
			m.ignoreList.AddMemorySignatureWithNote(sig, note)
		} else if err := m.ignoreList.AddSignature(sig, note); err != nil {
			return m.setFlash("ignore failed: "+err.Error(), true)
		}
	}
	m.incidents = append(m.incidents[:m.selectedIdx], m.incidents[m.selectedIdx+1:]...)
	m.rebuildSigIndex()
	m.ensureValidSelection()
	short := sig
	if len(short) > 8 {
		short = short[:8]
	}
	return m.setFlash("ignored "+short+" (.vigilignore · u=manage)", false)
}

func (m *AppModel) dismissSelectedCmd() tea.Cmd {
	if len(m.incidents) == 0 || m.selectedIdx < 0 || m.selectedIdx >= len(m.incidents) {
		return m.setFlash("no incident selected", true)
	}
	inc := m.incidents[m.selectedIdx]
	sig := inc.Event.Signature
	svc := inc.Event.Service
	m.incidents = append(m.incidents[:m.selectedIdx], m.incidents[m.selectedIdx+1:]...)
	m.gate.Reset(sig)
	m.rebuildSigIndex()
	m.ensureValidSelection()
	m.diagScroll = 0
	m.diagHScroll = 0
	return m.setFlash("resolved "+svc+" (re-alerts if it recurs)", false)
}

func (m *AppModel) clearAllIncidentsCmd() tea.Cmd {
	if len(m.incidents) == 0 {
		return m.setFlash("no incidents to clear", false)
	}
	m.incidents = nil
	m.sigIndex = make(map[string]int)
	m.selectedIdx = 0
	m.diagScroll = 0
	m.diagHScroll = 0
	m.promptPreviewOpen = false
	m.followUpOpen = false
	m.gate.ResetAll()
	return m.setFlash("cleared all incidents", false)
}

func (m *AppModel) handleIgnoreManagerKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	rules := m.ignoreList.Rules()
	switch msg.String() {
	case "q", "ctrl+c":
		m.shutdown()
		return m, tea.Quit
	case "u", "esc":
		m.ignoreManagerOpen = false
		return m, nil
	case "up", "k":
		if m.ignoreIdx > 0 {
			m.ignoreIdx--
		}
	case "down", "j":
		if m.ignoreIdx < len(rules)-1 {
			m.ignoreIdx++
		}
	case "enter", "d", "x", "backspace":
		if len(rules) == 0 || m.ignoreIdx >= len(rules) {
			return m, nil
		}
		raw := rules[m.ignoreIdx].Raw
		if err := m.ignoreList.RemoveRule(raw, !m.readOnly); err != nil {
			return m, m.setFlash("unmute failed: "+err.Error(), true)
		}
		if strings.HasPrefix(raw, "sig:") {
			m.gate.Reset(strings.TrimPrefix(raw, "sig:"))
		}
		rem := m.ignoreList.Len()
		if m.ignoreIdx >= rem && rem > 0 {
			m.ignoreIdx = rem - 1
		}
		short := raw
		if len(short) > 16 {
			short = short[:16] + "…"
		}
		if rem == 0 {
			m.ignoreManagerOpen = false
			m.ignoreIdx = 0
			return m, m.setFlash("unmuted "+short+" · 0 rules left", false)
		}
		return m, m.setFlash("unmuted "+short, false)
	case "D":
		if err := m.ignoreList.Clear(!m.readOnly); err != nil {
			return m, m.setFlash("clear failed: "+err.Error(), true)
		}
		m.gate.ResetAll()
		m.ignoreManagerOpen = false
		m.ignoreIdx = 0
		return m, m.setFlash("cleared all muted rules", false)
	}
	return m, nil
}

func (m *AppModel) rebuildSigIndex() {
	m.sigIndex = make(map[string]int, len(m.incidents))
	for i, inc := range m.incidents {
		m.sigIndex[inc.Event.Signature] = i
	}
}

func (m *AppModel) handleHelpKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		m.shutdown()
		return m, tea.Quit
	case "H", "f1", "esc", "enter":
		m.helpOpen = false
		return m, nil
	}
	return m, nil
}

func (m *AppModel) cycleServiceFilter() tea.Cmd {
	if m.activeTarget == nil || len(m.activeTarget.Containers) == 0 {
		return nil
	}
	seen := make(map[string]struct{})
	var svcs []string
	for _, c := range m.activeTarget.Containers {
		name := c.ComposeService
		if name == "" {
			name = c.Name
		}
		if name == "" {
			continue
		}
		if _, ok := seen[name]; !ok {
			seen[name] = struct{}{}
			svcs = append(svcs, name)
		}
	}
	sort.Strings(svcs)
	if len(svcs) <= 1 {
		return m.setFlash("single service target", false)
	}
	next := ""
	if m.serviceFilter == "" {
		next = svcs[0]
	} else {
		for i, s := range svcs {
			if strings.EqualFold(s, m.serviceFilter) {
				if i+1 < len(svcs) {
					next = svcs[i+1]
				}
				break
			}
		}
	}
	m.serviceFilter = next
	m.streamScroll = 0
	m.ensureValidSelection()
	if next == "" {
		return m.setFlash("service: all", false)
	}
	return m.setFlash("service: "+next, false)
}

func (m *AppModel) copyVisibleLogsCmd() tea.Cmd {
	lines := m.filteredLogLines()
	if len(lines) == 0 {
		return m.setFlash("no stream logs to copy", true)
	}
	if len(lines) > 50 {
		lines = lines[len(lines)-50:]
	}
	payload := redact.Scrub(strings.Join(lines, "\n"))
	clip := m.clipboard
	ctx := m.parentCtx
	return func() tea.Msg {
		tctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		return clipboardMsg{kind: "logs", err: clip.Copy(tctx, payload)}
	}
}

func (m *AppModel) openInEditorCmd() tea.Cmd {
	if len(m.incidents) == 0 || m.selectedIdx < 0 || m.selectedIdx >= len(m.incidents) {
		return m.setFlash("no incident selected", true)
	}
	inc := m.incidents[m.selectedIdx]
	file := inc.Event.SourceFile
	line := inc.Event.SourceLine
	if inc.Diagnosis != nil && inc.Diagnosis.AffectedFile != "" {
		file = inc.Diagnosis.AffectedFile
		line = inc.Diagnosis.AffectedLine
	}
	if strings.TrimSpace(file) == "" {
		return m.setFlash("no source file for this incident", true)
	}

	var mounts []docker.Mount
	if m.activeTarget != nil {
		for _, c := range m.activeTarget.Containers {
			mounts = append(mounts, c.Mounts...)
		}
	}
	hostPath := docker.ResolveHostPath(mounts, file, m.sourceRoot)
	if m.sourceRoot != "" && !filepath.IsAbs(hostPath) {
		hostPath = filepath.Join(m.sourceRoot, hostPath)
	}
	target := hostPath
	if line > 0 {
		target = fmt.Sprintf("%s:%d", hostPath, line)
	}

	editor := strings.TrimSpace(os.Getenv("VIGIL_EDITOR"))
	if editor == "" {
		if p, err := exec.LookPath("cursor"); err == nil {
			editor = p
		} else if p, err := exec.LookPath("code"); err == nil {
			editor = p
		}
	}
	if editor == "" {
		return m.setFlash("set VIGIL_EDITOR or install VS Code/Cursor CLI", true)
	}

	displayTarget := shortPath(target)
	return func() tea.Msg {
		cmd := exec.Command(editor, "-g", target)
		if err := cmd.Start(); err != nil {
			return editorOpenMsg{target: displayTarget, err: err}
		}
		go func() { _ = cmd.Wait() }()
		return editorOpenMsg{target: displayTarget}
	}
}

func (m *AppModel) pushStreamLine(display string) {
	if m.logRing == nil {
		return
	}
	m.logRing.Push(display)
	if m.streamScroll > 0 {
		m.streamScroll++
		if maxLen := m.streamMaxScroll(); m.streamScroll > maxLen {
			m.streamScroll = maxLen
		}
	}
}

func spinnerTickCmd() tea.Cmd {
	return tea.Tick(120*time.Millisecond, func(t time.Time) tea.Msg {
		return spinnerTickMsg(t)
	})
}

func (m *AppModel) filteredIncidentIndices() []int {
	q := strings.ToLower(strings.TrimSpace(m.filterQuery))
	svc := strings.ToLower(strings.TrimSpace(m.serviceFilter))
	indices := make([]int, 0, len(m.incidents))
	for i, inc := range m.incidents {
		if svc != "" && !strings.EqualFold(inc.Event.Service, svc) {
			continue
		}
		if q == "" ||
			strings.Contains(strings.ToLower(inc.Event.Headline), q) ||
			strings.Contains(strings.ToLower(inc.Event.Service), q) ||
			strings.Contains(strings.ToLower(inc.Event.SourceFile), q) {
			indices = append(indices, i)
		}
	}
	return indices
}

func (m *AppModel) moveSelection(delta int) {
	visible := m.filteredIncidentIndices()
	if len(visible) == 0 {
		m.selectedIdx = 0
		return
	}
	curPos := 0
	for pos, realIdx := range visible {
		if realIdx == m.selectedIdx {
			curPos = pos
			break
		}
	}
	nextPos := curPos + delta
	if nextPos < 0 {
		nextPos = 0
	}
	if nextPos >= len(visible) {
		nextPos = len(visible) - 1
	}
	if m.selectedIdx != visible[nextPos] {
		m.selectedIdx = visible[nextPos]
		m.diagScroll = 0
		m.diagHScroll = 0
	}
}

func (m *AppModel) ensureValidSelection() {
	visible := m.filteredIncidentIndices()
	if len(visible) == 0 {
		m.selectedIdx = 0
		return
	}
	for _, realIdx := range visible {
		if realIdx == m.selectedIdx {
			return
		}
	}
	m.selectedIdx = visible[0]
	m.diagScroll = 0
	m.diagHScroll = 0
}

func (m *AppModel) scrollStream(deltaUp int) {
	next := m.streamScroll + deltaUp
	if next < 0 {
		next = 0
	}
	maxLen := m.streamMaxScroll()
	if next > maxLen {
		next = maxLen
	}
	m.streamScroll = next
}

func (m *AppModel) streamMaxScroll() int {
	if m.logRing == nil {
		return 0
	}
	lay := computeCockpitLayout(m)
	panelH := lay.logOuterH
	if m.zoomed {
		panelH = lay.bodyH
	}
	innerH := panelH - 2
	avail := innerH - 2
	if avail < 1 {
		avail = 1
	}
	total := len(m.filteredLogLines())
	if total <= avail {
		return 0
	}
	return total - avail
}

func (m *AppModel) scrollDiagnosis(deltaDown int) {
	next := m.diagScroll + deltaDown
	if next < 0 {
		next = 0
	}
	m.diagScroll = next
}

func (m *AppModel) panPane(p paneKind, dir int) {
	switch p {
	case paneIncidents:
		next := m.incHScroll + dir*4
		if next < 0 {
			next = 0
		}
		m.incHScroll = next
	case paneStream:
		next := m.streamHScroll + dir*6
		if next < 0 {
			next = 0
		}
		m.streamHScroll = next
	case paneDiagnosis:
		next := m.diagHScroll + dir*6
		if next < 0 {
			next = 0
		}
		m.diagHScroll = next
	}
}

func (m *AppModel) panFocused(dir int) {
	m.panPane(m.focusedPane, dir)
}

func (m *AppModel) scrollFocused(dirDown int) {
	switch m.focusedPane {
	case paneIncidents:
		m.moveSelection(dirDown)
	case paneStream:
		m.scrollStream(-dirDown)
	case paneDiagnosis:
		m.scrollDiagnosis(dirDown)
	}
}

func (m *AppModel) scrollFocusedPage(dirDown int) {
	switch m.focusedPane {
	case paneIncidents:
		m.moveSelection(dirDown * 5)
	case paneStream:
		m.scrollStream(-dirDown * 10)
	case paneDiagnosis:
		m.scrollDiagnosis(dirDown * 10)
	}
}

func (m *AppModel) syncInputWidths() {
	lay := computeCockpitLayout(m)
	if rw := lay.rightOuterW - 6; rw > 20 {
		m.followUpInput.Width = rw
	}
	if fw := lay.leftOuterW - 6; fw > 16 {
		m.filterInput.Width = fw
	}
}

func (m *AppModel) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.mode == modePicker {
		return m.handlePickerMouse(msg)
	}
	lay := computeCockpitLayout(m)

	if msg.Action == tea.MouseActionRelease {
		m.dragging = dragNone
		return m, nil
	}

	if msg.Action == tea.MouseActionMotion {
		switch m.dragging {
		case dragVertical:
			if lay.w > 0 {
				m.leftSplitPct = clampInt(msg.X*100/lay.w, 22, 75)
				m.syncInputWidths()
			}
		case dragHorizontal:
			if lay.bodyH > 0 {
				m.incSplitPct = clampInt((msg.Y-1)*100/lay.bodyH, 20, 80)
			}
		}
		return m, nil
	}

	if msg.Action != tea.MouseActionPress {
		return m, nil
	}

	// Mouse wheel: vertical or horizontal (Shift+Wheel / WheelLeft / WheelRight).
	switch msg.Button {
	case tea.MouseButtonWheelUp, tea.MouseButtonWheelDown, tea.MouseButtonWheelLeft, tea.MouseButtonWheelRight:
		hovered := lay.paneAt(msg.X, msg.Y)
		dir := 1
		if msg.Button == tea.MouseButtonWheelUp || msg.Button == tea.MouseButtonWheelLeft {
			dir = -1
		}
		isHoriz := msg.Shift || msg.Button == tea.MouseButtonWheelLeft || msg.Button == tea.MouseButtonWheelRight
		if m.ignoreManagerOpen && (hovered == paneDiagnosis || m.zoomed) {
			rules := m.ignoreList.Rules()
			if len(rules) > 0 {
				next := m.ignoreIdx + dir
				if next < 0 {
					next = 0
				}
				if next >= len(rules) {
					next = len(rules) - 1
				}
				m.ignoreIdx = next
			}
			return m, nil
		}
		if m.promptPreviewOpen && (hovered == paneDiagnosis || m.zoomed) {
			if isHoriz {
				m.panPane(paneDiagnosis, dir)
			} else {
				next := m.promptScroll + dir*3
				if next < 0 {
					next = 0
				}
				m.promptScroll = next
			}
			return m, nil
		}
		if isHoriz {
			m.panPane(hovered, dir)
			return m, nil
		}
		switch hovered {
		case paneIncidents:
			m.moveSelection(dir)
		case paneStream:
			m.scrollStream(-dir * 3)
		case paneDiagnosis:
			m.scrollDiagnosis(dir * 3)
		}
		return m, nil
	}

	if msg.Button != tea.MouseButtonLeft {
		return m, nil
	}

	// Left-click drag hitboxes on the vertical and horizontal split borders.
	if !m.zoomed && msg.Y >= 1 && msg.Y < lay.h-1 {
		if msg.X >= lay.leftOuterW-1 && msg.X <= lay.leftOuterW {
			m.dragging = dragVertical
			return m, nil
		}
		if msg.X >= 0 && msg.X < lay.leftOuterW && msg.Y >= 1+lay.incOuterH-1 && msg.Y <= 1+lay.incOuterH {
			m.dragging = dragHorizontal
			return m, nil
		}
	}

	hovered := lay.paneAt(msg.X, msg.Y)
	m.focusedPane = hovered

	// Double-click any panel title row to toggle single-pane zoom.
	isTitleRow := msg.Y == 2 && (hovered == paneIncidents || hovered == paneDiagnosis || m.zoomed)
	if !m.zoomed && hovered == paneStream && msg.Y == 1+lay.incOuterH+1 {
		isTitleRow = true
	}
	if isTitleRow {
		now := time.Now()
		if now.Sub(m.lastClickTime) <= 400*time.Millisecond && m.lastClickPane == hovered && m.lastClickY == msg.Y {
			m.zoomed = !m.zoomed
			m.lastClickTime = time.Time{}
			return m, nil
		}
		m.lastClickTime = now
		m.lastClickPane = hovered
		m.lastClickY = msg.Y
		return m, nil
	}
	m.lastClickTime = time.Time{}

	// Click directly on the AI FIX PROMPT bar inside DIAGNOSIS: y full, Y compact, or p preview.
	if !m.promptPreviewOpen && !m.ignoreManagerOpen && !m.helpOpen && len(m.incidents) > 0 && hovered == paneDiagnosis && msg.Y >= lay.h-8 && msg.Y <= lay.h-2 {
		panelLeft := lay.leftOuterW
		if m.zoomed {
			panelLeft = 0
		}
		relX := msg.X - panelLeft - 2 // subtract left border(1) + padding(1)
		switch {
		case relX >= 25 && relX <= 36:
			return m, m.copySelectedPromptCmd(true)
		case relX >= 37 && relX <= 49:
			m.promptPreviewOpen = true
			m.promptScroll = 0
			m.diagHScroll = 0
			return m, nil
		default:
			return m, m.copySelectedPromptCmd(false)
		}
	}

	// Click directly on a rule row inside the Muted Rules Manager.
	if m.ignoreManagerOpen && (hovered == paneDiagnosis || m.zoomed) && m.ignoreList != nil {
		rules := m.ignoreList.Rules()
		// Inside panel: header(1) + topBorder(1) + "MUTED RULES"(1) + hairline(1) = 4 rows.
		relY := msg.Y - 4
		if relY >= 0 && len(rules) > 0 {
			innerH := lay.bodyH - 2
			start := ignoreWindowStart(len(rules), m.ignoreIdx, innerH)
			idx := start + relY/3
			if idx >= 0 && idx < len(rules) {
				m.ignoreIdx = idx
			}
		}
		return m, nil
	}

	// Click directly on an incident row to select it.
	if hovered == paneIncidents && !m.filterOpen {
		visible := m.filteredIncidentIndices()
		if len(visible) > 0 {
			innerH := lay.incOuterH - 2
			if m.zoomed {
				innerH = lay.bodyH - 2
			}
			relY := msg.Y - 4 // header(1) + border(1) + "INCIDENTS"(1) + blank(1)
			if relY >= 0 {
				rowOffset := relY / 4
				start := incidentWindowStart(visible, m.selectedIdx, innerH, false)
				pos := start + rowOffset
				if pos >= 0 && pos < len(visible) && m.selectedIdx != visible[pos] {
					m.selectedIdx = visible[pos]
					m.diagScroll = 0
					m.diagHScroll = 0
				}
			}
		}
	}
	return m, nil
}

func (m *AppModel) handlePickerMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Action != tea.MouseActionPress {
		return m, nil
	}
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		if m.pickerIdx > 0 {
			m.pickerIdx--
		}
	case tea.MouseButtonWheelDown:
		if m.pickerIdx < len(m.targets)-1 {
			m.pickerIdx++
		}
	case tea.MouseButtonLeft:
		if len(m.targets) == 0 {
			return m, nil
		}
		w, h := m.width, m.height
		if w < 60 {
			w = 80
		}
		if h < 18 {
			h = 24
		}
		bodyHeight := h - 4
		boxInnerH := bodyHeight - 2
		if boxInnerH < 10 {
			boxInnerH = 10
		}
		if boxInnerH > 22 {
			boxInnerH = 22
		}
		boxOuterH := boxInnerH + 2
		boxTop := 1 + (bodyHeight-boxOuterH)/2
		// Inside box: top border(1) + "RUNNING TARGETS"(1) + subtitle(1) + blank(1) = 4 rows.
		relY := msg.Y - (boxTop + 4)
		if relY >= 0 {
			idx := relY / 2
			if idx >= 0 && idx < len(m.targets) {
				if idx == m.pickerIdx {
					return m, m.attachTarget(m.targets[idx])
				}
				m.pickerIdx = idx
			}
		}
	}
	return m, nil
}

func (m *AppModel) filteredLogLines() []string {
	if m.logRing == nil {
		return nil
	}
	lines := m.logRing.Snapshot()
	q := strings.ToLower(strings.TrimSpace(m.filterQuery))
	svc := strings.ToLower(strings.TrimSpace(m.serviceFilter))
	if q == "" && svc == "" {
		return lines
	}
	svcPrefix := "[" + svc + "] "
	divPrefix := "──── " + svc + " "
	filtered := make([]string, 0, len(lines))
	for _, l := range lines {
		low := strings.ToLower(l)
		if svc != "" && !strings.HasPrefix(low, svcPrefix) && !strings.HasPrefix(low, divPrefix) {
			continue
		}
		if q != "" && !strings.Contains(low, q) {
			continue
		}
		filtered = append(filtered, l)
	}
	return filtered
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (m *AppModel) handleFollowUpKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.followUpOpen = false
		m.followUpInput.Blur()
		return m, nil
	case "ctrl+c":
		m.shutdown()
		return m, tea.Quit
	case "enter":
		q := strings.TrimSpace(m.followUpInput.Value())
		m.followUpInput.SetValue("")
		m.followUpOpen = false
		m.followUpInput.Blur()
		if q == "" || len(m.incidents) == 0 || m.selectedIdx >= len(m.incidents) {
			return m, nil
		}
		inc := m.incidents[m.selectedIdx]
		priorHistory := append([]llm.Message(nil), inc.FollowUps...)
		inc.FollowUps = append(inc.FollowUps, llm.Message{Role: "user", Content: q})
		m.followUpLoading = true
		return m, m.runFollowUpCmd(inc, priorHistory, q)
	}

	var cmd tea.Cmd
	m.followUpInput, cmd = m.followUpInput.Update(msg)
	return m, cmd
}

func (m *AppModel) loadTargetsCmd() tea.Cmd {
	if m.dockerCli == nil {
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(m.parentCtx, 5*time.Second)
		defer cancel()
		targets, err := m.dockerCli.ListTargets(ctx)
		return targetsLoadedMsg{targets: targets, err: err}
	}
}

func (m *AppModel) attachTarget(t docker.Target) tea.Cmd {
	m.detachTarget()
	m.watchCtx, m.watchCancel = context.WithCancel(m.parentCtx)

	tCopy := t
	m.activeTarget = &tCopy
	m.mode = modeCockpit
	m.streamErr = ""
	m.linesSeen = 0
	m.incidents = nil
	m.sigIndex = make(map[string]int)
	m.selectedIdx = 0
	m.assembler = detect.NewAssembler()
	m.logRing = detect.NewRingBuffer[string](m.cfg.RingBufferSize)
	m.statsByID = make(map[string]docker.ContainerStats)
	m.confirmRestartID = ""
	m.confirmRestartTarget = ""
	m.promptPreviewOpen = false
	m.promptScroll = 0
	m.ignoreManagerOpen = false
	m.ignoreIdx = 0
	m.helpOpen = false
	m.serviceFilter = ""
	m.spinnerIdx = 0
	m.analyzingSince = time.Time{}
	m.containerUp = make(map[string]bool, len(t.Containers))
	for _, c := range t.Containers {
		m.containerUp[c.ID] = true
	}
	m.focusedPane = paneIncidents
	m.zoomed = false
	m.dragging = dragNone
	m.incHScroll = 0
	m.streamScroll = 0
	m.streamHScroll = 0
	m.diagScroll = 0
	m.diagHScroll = 0
	m.filterOpen = false
	m.filterQuery = ""
	m.filterInput.SetValue("")
	m.filterInput.Blur()
	m.followUpOpen = false
	m.followUpLoading = false
	m.followUpInput.SetValue("")
	m.followUpInput.Blur()
	m.analyzingCount = 0

	// Collect mounts and IDs across the attached target.
	var mounts []docker.Mount
	ids := make([]string, 0, len(t.Containers))
	for _, c := range t.Containers {
		ids = append(ids, c.ID)
		mounts = append(mounts, c.Mounts...)
	}

	var pol *redact.Policy
	if m.sourceRoot != "" {
		if p, err := redact.NewPolicy(m.sourceRoot); err == nil {
			pol = p
		}
	}
	reg, _ := tools.NewDetectiveRegistry(tools.Options{
		SourceRoot: m.sourceRoot,
		Mounts:     mounts,
		Docker:     m.dockerCli,
		Containers: t.Containers,
	})
	m.investigator = agent.NewInvestigator(m.provider, reg, agent.Config{
		Model:          m.cfg.Model,
		MaxSteps:       4,
		SourcePolicy:   pol,
		ContainerMount: mounts,
	})

	if m.dockerCli == nil {
		return nil
	}

	opts := docker.LogOptions{Since: time.Now(), Follow: true}
	sid := m.sessionID
	m.streamLines, m.streamErrs = docker.FanInLogs(m.watchCtx, m.dockerCli, t.Containers, opts)
	m.streamEvents, _ = docker.WatchEventsForTarget(m.watchCtx, m.dockerCli, t)

	return tea.Batch(
		waitForLogLine(sid, m.streamLines, m.streamErrs),
		waitForEvent(sid, m.streamEvents),
		m.pollStatsCmd(),
		m.initialTailCmd(sid, t.Containers),
	)
}

func (m *AppModel) initialTailCmd(sid uint64, containers []docker.ContainerInfo) tea.Cmd {
	if m.dockerCli == nil || len(containers) == 0 {
		return nil
	}
	cli := m.dockerCli
	ctx := m.watchCtx
	copied := append([]docker.ContainerInfo(nil), containers...)
	return func() tea.Msg {
		tctx, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		var all []docker.LogLine
		for _, c := range copied {
			lines, err := cli.FetchLogs(tctx, c.ID, docker.LogOptions{Tail: "20"})
			if err != nil {
				continue
			}
			all = append(all, lines...)
		}
		sort.SliceStable(all, func(i, j int) bool {
			return all[i].Timestamp.Before(all[j].Timestamp)
		})
		if len(all) > 40 {
			all = all[len(all)-40:]
		}
		return initialTailMsg{sessionID: sid, lines: all}
	}
}

func (m *AppModel) refreshTargetStreamsCmd(sid uint64, kind, name, service string) tea.Cmd {
	if m.dockerCli == nil {
		return nil
	}
	cli := m.dockerCli
	ctx := m.watchCtx
	return func() tea.Msg {
		tctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		targets, err := cli.ListTargets(tctx)
		if err != nil {
			return targetRefreshedMsg{sessionID: sid, service: service, err: err}
		}
		for _, t := range targets {
			if t.Kind == kind && strings.EqualFold(t.Name, name) {
				return targetRefreshedMsg{sessionID: sid, target: t, service: service}
			}
		}
		return targetRefreshedMsg{sessionID: sid, service: service, err: fmt.Errorf("target %s not found", name)}
	}
}

// rebindTargetStreams swaps log & event streams to updated containers (e.g. after compose rebuild)
// while preserving incidents, log history, token counters, filters, and pane layout.
func (m *AppModel) rebindTargetStreams(t docker.Target, service string) tea.Cmd {
	m.detachTarget()
	m.watchCtx, m.watchCancel = context.WithCancel(m.parentCtx)

	tCopy := t
	m.activeTarget = &tCopy
	m.containerUp = make(map[string]bool, len(t.Containers))
	var mounts []docker.Mount
	for _, c := range t.Containers {
		m.containerUp[c.ID] = true
		mounts = append(mounts, c.Mounts...)
	}

	var pol *redact.Policy
	if m.sourceRoot != "" {
		if p, err := redact.NewPolicy(m.sourceRoot); err == nil {
			pol = p
		}
	}
	reg, _ := tools.NewDetectiveRegistry(tools.Options{
		SourceRoot: m.sourceRoot,
		Mounts:     mounts,
		Docker:     m.dockerCli,
		Containers: t.Containers,
	})
	m.investigator = agent.NewInvestigator(m.provider, reg, agent.Config{
		Model:          m.cfg.Model,
		MaxSteps:       4,
		SourcePolicy:   pol,
		ContainerMount: mounts,
	})

	if service == "" {
		service = t.Name
	}
	m.pushStreamLine(fmt.Sprintf("──── %s reconnected (%s) ────", service, time.Now().Format("15:04:05")))

	if m.dockerCli == nil {
		return m.setFlash("reconnected "+service, false)
	}

	opts := docker.LogOptions{Since: time.Now().Add(-5 * time.Second), Follow: true}
	sid := m.sessionID
	m.streamLines, m.streamErrs = docker.FanInLogs(m.watchCtx, m.dockerCli, t.Containers, opts)
	m.streamEvents, _ = docker.WatchEventsForTarget(m.watchCtx, m.dockerCli, t)

	return tea.Batch(
		waitForLogLine(sid, m.streamLines, m.streamErrs),
		waitForEvent(sid, m.streamEvents),
		m.pollStatsCmd(),
		m.setFlash("reconnected "+service, false),
	)
}

func (m *AppModel) detachTarget() {
	m.sessionID++
	if m.watchCancel != nil {
		m.watchCancel()
		m.watchCancel = nil
	}
	m.streamLines = nil
	m.streamErrs = nil
	m.streamEvents = nil
}

func (m *AppModel) shutdown() {
	m.detachTarget()
	if m.parentCancel != nil {
		m.parentCancel()
	}
}

func (m *AppModel) ingestLogLine(l docker.LogLine, cmds *[]tea.Cmd) {
	m.linesSeen++
	cleanMsg := redact.Scrub(detect.StripANSI(l.Message))
	display := cleanMsg
	if l.Service != "" {
		display = fmt.Sprintf("[%s] %s", l.Service, cleanMsg)
	}
	m.pushStreamLine(display)

	if ev := m.assembler.Ingest(detect.LogEntry{
		ContainerID:   l.ContainerID,
		ContainerName: l.ContainerName,
		Service:       l.Service,
		Stream:        l.Stream,
		Timestamp:     l.Timestamp,
		ReceivedAt:    time.Now(),
		Message:       l.Message,
	}); ev != nil {
		m.recordErrorEvent(*ev, cmds)
	}
}

func (m *AppModel) recordErrorEvent(ev detect.ErrorEvent, cmds *[]tea.Cmd) {
	if m.ignoreList != nil && m.ignoreList.Matches(ev) {
		return
	}
	now := ev.Timestamp
	if now.IsZero() {
		now = time.Now()
	}
	if idx, exists := m.sigIndex[ev.Signature]; exists {
		inc := m.incidents[idx]
		if inc.State == IncidentDiagnosed || inc.State == IncidentAnalyzing {
			inc.Count++
			inc.Event.Timestamp = ev.Timestamp
			if inc.Activity == nil {
				inc.Activity = detect.NewActivityTracker()
			}
			inc.Activity.Record(now)
			return
		}
	}
	dec := m.gate.Evaluate(ev.Signature)
	idx, exists := m.sigIndex[ev.Signature]
	if !exists {
		tracker := detect.NewActivityTracker()
		tracker.Record(now)
		inc := &Incident{
			Event:    ev,
			Count:    dec.Count,
			State:    IncidentPending,
			Activity: tracker,
		}
		m.incidents = append(m.incidents, inc)
		idx = len(m.incidents) - 1
		m.sigIndex[ev.Signature] = idx
		if len(m.incidents) == 1 {
			m.selectedIdx = 0
		}
	} else {
		m.incidents[idx].Count = dec.Count
		m.incidents[idx].Event.Timestamp = ev.Timestamp
		if m.incidents[idx].Activity == nil {
			m.incidents[idx].Activity = detect.NewActivityTracker()
		}
		m.incidents[idx].Activity.Record(now)
	}

	inc := m.incidents[idx]
	if !dec.AllowLLM {
		if !exists {
			inc.State = IncidentSuppressed
			inc.SuppressedWhy = dec.SuppressionReason
		}
		return
	}

	if m.provider == nil || m.investigator == nil {
		inc.State = IncidentFailed
		inc.AnalysisErr = "No API key configured (set VIGIL_API_KEY or GEMINI_API_KEY)"
		if m.notifier != nil {
			m.notifier.Notify(notify.Alert{
				Title:    fmt.Sprintf("vigil [%s] %s", ev.Service, ev.Severity),
				Body:     ev.Headline,
				Severity: string(ev.Severity),
			})
		}
		return
	}

	inc.State = IncidentAnalyzing
	inc.SuppressedWhy = ""
	wasIdle := m.analyzingCount == 0
	m.analyzingCount++
	if wasIdle {
		m.analyzingSince = time.Now()
		*cmds = append(*cmds, spinnerTickCmd())
	}
	*cmds = append(*cmds, m.investigateCmd(ev))
}

func (m *AppModel) investigateCmd(ev detect.ErrorEvent) tea.Cmd {
	inv := m.investigator
	sid := m.sessionID
	ctx := m.watchCtx
	if ctx == nil {
		ctx = m.parentCtx
	}
	return func() tea.Msg {
		diag, err := inv.Investigate(ctx, ev)
		return diagnosisMsg{sessionID: sid, signature: ev.Signature, diag: diag, err: err}
	}
}

func (m *AppModel) reanalyzeSelectedCmd() tea.Cmd {
	if len(m.incidents) == 0 || m.selectedIdx >= len(m.incidents) {
		return nil
	}
	if m.provider == nil || m.investigator == nil {
		return m.setFlash("Set VIGIL_API_KEY or GEMINI_API_KEY to run AI diagnosis", true)
	}
	inc := m.incidents[m.selectedIdx]
	m.gate.ForceAllow(inc.Event.Signature)
	inc.State = IncidentAnalyzing
	inc.AnalysisErr = ""
	inc.SuppressedWhy = ""
	wasIdle := m.analyzingCount == 0
	m.analyzingCount++
	if wasIdle {
		m.analyzingSince = time.Now()
		return tea.Batch(spinnerTickCmd(), m.investigateCmd(inc.Event))
	}
	return m.investigateCmd(inc.Event)
}

func (m *AppModel) handlePromptPreviewKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		m.shutdown()
		return m, tea.Quit
	case "p", "esc":
		m.promptPreviewOpen = false
		m.promptScroll = 0
		return m, nil
	case "up", "k":
		if m.promptScroll > 0 {
			m.promptScroll--
		}
	case "down", "j":
		m.promptScroll++
	case "pgup":
		m.promptScroll -= 10
		if m.promptScroll < 0 {
			m.promptScroll = 0
		}
	case "pgdown":
		m.promptScroll += 10
	case "left":
		m.panPane(paneDiagnosis, -1)
	case "right":
		m.panPane(paneDiagnosis, 1)
	case "z":
		m.zoomed = !m.zoomed
	case "y":
		return m, m.copySelectedPromptCmd(false)
	case "Y":
		return m, m.copySelectedPromptCmd(true)
	}
	return m, nil
}

func (m *AppModel) copySelectedPromptCmd(compact bool) tea.Cmd {
	if len(m.incidents) == 0 || m.selectedIdx >= len(m.incidents) {
		return m.setFlash("No incident selected to copy", true)
	}
	inc := m.incidents[m.selectedIdx]
	var prompt string
	kind := "full"
	if compact {
		kind = "compact"
		prompt = m.buildCompactPromptForIncident(inc)
	} else {
		prompt = m.buildFullPromptForIncident(inc)
	}
	clip := m.clipboard
	ctx := m.parentCtx
	return func() tea.Msg {
		tctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		return clipboardMsg{kind: kind, err: clip.Copy(tctx, prompt)}
	}
}

func (m *AppModel) promptBundleOpts(inc *Incident) agent.PromptBundleOptions {
	var isSpike bool
	if inc.Activity != nil {
		_, isSpike = inc.Activity.Render(time.Now())
	}
	var statsPtr *docker.ContainerStats
	if st, ok := m.statsByID[inc.Event.ContainerID]; ok {
		stCopy := st
		statsPtr = &stCopy
	}
	return agent.PromptBundleOptions{
		RepeatCount: inc.Count,
		IsSpike:     isSpike,
		Stats:       statsPtr,
	}
}

func (m *AppModel) buildFullPromptForIncident(inc *Incident) string {
	var d agent.Diagnosis
	if inc.Diagnosis != nil {
		d = *inc.Diagnosis
	} else {
		d = agent.Diagnosis{
			Summary:      inc.Event.Headline,
			AffectedFile: inc.Event.SourceFile,
			AffectedLine: inc.Event.SourceLine,
		}
	}
	return agent.BuildFixPrompt(inc.Event, d, m.promptBundleOpts(inc))
}

func (m *AppModel) buildCompactPromptForIncident(inc *Incident) string {
	var d agent.Diagnosis
	if inc.Diagnosis != nil {
		d = *inc.Diagnosis
	} else {
		d = agent.Diagnosis{
			Summary:      inc.Event.Headline,
			AffectedFile: inc.Event.SourceFile,
			AffectedLine: inc.Event.SourceLine,
		}
	}
	return agent.BuildCompactPrompt(inc.Event, d, m.promptBundleOpts(inc))
}

func (m *AppModel) runFollowUpCmd(inc *Incident, priorHistory []llm.Message, question string) tea.Cmd {
	if m.investigator == nil || m.provider == nil {
		m.followUpLoading = false
		return m.setFlash("No LLM provider configured", true)
	}
	ev := inc.Event
	var diag agent.Diagnosis
	if inc.Diagnosis != nil {
		diag = *inc.Diagnosis
	}
	history := append([]llm.Message(nil), priorHistory...)
	inv := m.investigator
	sid := m.sessionID
	ctx := m.watchCtx
	if ctx == nil {
		ctx = m.parentCtx
	}
	return func() tea.Msg {
		ans, usage, err := inv.FollowUp(ctx, ev, diag, history, question)
		return followUpMsg{sessionID: sid, signature: ev.Signature, answer: ans, usage: usage, err: err}
	}
}

func (m *AppModel) fetchHistoryCmd() tea.Cmd {
	if m.dockerCli == nil || m.activeTarget == nil {
		return nil
	}
	containers := append([]docker.ContainerInfo(nil), m.activeTarget.Containers...)
	cli := m.dockerCli
	sid := m.sessionID
	ctx := m.watchCtx
	if ctx == nil {
		ctx = m.parentCtx
	}
	return func() tea.Msg {
		since := time.Now().Add(-5 * time.Minute)
		var all []docker.LogLine
		for _, c := range containers {
			lines, err := cli.FetchLogs(ctx, c.ID, docker.LogOptions{Since: since, Tail: "200"})
			if err != nil {
				return historyMsg{sessionID: sid, err: err}
			}
			all = append(all, lines...)
		}
		return historyMsg{sessionID: sid, lines: all}
	}
}

func (m *AppModel) setFlash(msg string, isErr bool) tea.Cmd {
	m.flashMsg = msg
	m.flashIsErr = isErr
	m.flashUntil = time.Now().Add(4 * time.Second)
	return tea.Tick(4*time.Second, func(time.Time) tea.Msg { return clearFlashMsg{} })
}

func waitForLogLine(sessionID uint64, lines <-chan docker.LogLine, errs <-chan error) tea.Cmd {
	if lines == nil {
		return nil
	}
	return func() tea.Msg {
		for lines != nil || errs != nil {
			select {
			case l, ok := <-lines:
				if !ok {
					return streamClosedMsg{sessionID: sessionID}
				}
				return logLineMsg{sessionID: sessionID, line: l}
			case err, ok := <-errs:
				if !ok {
					errs = nil
					continue
				}
				if err != nil {
					return streamErrMsg{sessionID: sessionID, err: err}
				}
			}
		}
		return streamClosedMsg{sessionID: sessionID}
	}
}

func waitForEvent(sessionID uint64, events <-chan docker.LifecycleEvent) tea.Cmd {
	if events == nil {
		return nil
	}
	return func() tea.Msg {
		ev, ok := <-events
		if !ok {
			return nil
		}
		return lifecycleMsg{sessionID: sessionID, ev: ev}
	}
}

func flushTickCmd() tea.Cmd {
	return tea.Tick(250*time.Millisecond, func(t time.Time) tea.Msg {
		return flushTickMsg(t)
	})
}

func statsTickCmd() tea.Cmd {
	return tea.Tick(3*time.Second, func(t time.Time) tea.Msg {
		return statsTickMsg(t)
	})
}

func (m *AppModel) pollStatsCmd() tea.Cmd {
	if m.dockerCli == nil || m.activeTarget == nil {
		return nil
	}
	containers := append([]docker.ContainerInfo(nil), m.activeTarget.Containers...)
	cli := m.dockerCli
	sid := m.sessionID
	ctx := m.watchCtx
	if ctx == nil {
		ctx = m.parentCtx
	}
	return func() tea.Msg {
		tctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		out := make([]docker.ContainerStats, 0, len(containers))
		for _, c := range containers {
			st, err := cli.ContainerStats(tctx, c.ID)
			if err != nil {
				continue
			}
			if c.ComposeService != "" {
				st.Service = c.ComposeService
			} else {
				st.Service = c.Name
			}
			out = append(out, st)
		}
		return statsMsg{sessionID: sid, stats: out}
	}
}
