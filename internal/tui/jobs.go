package tui

import (
	"context"
	"sync/atomic"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/DuranGZR/Vigil/internal/agent"
	"github.com/DuranGZR/Vigil/internal/detect"
	"github.com/DuranGZR/Vigil/internal/docker"
	"github.com/DuranGZR/Vigil/internal/llm"
	"github.com/DuranGZR/Vigil/internal/redact"
	"github.com/DuranGZR/Vigil/internal/tools"
)

func (m *AppModel) investigateCmd(ev detect.ErrorEvent) tea.Cmd {
	inc := m.incidents[m.sigIndex[ev.Signature]]
	sid := m.sessionID
	ctx, id := m.startJob(inc, false)
	inv := m.investigatorFor(ev.ContainerID, inc.progress)
	return func() tea.Msg {
		diag, err := inv.Investigate(ctx, ev)
		return diagnosisMsg{request: id, sessionID: sid, signature: ev.Signature, diag: diag, err: err}
	}
}

func (m *AppModel) reanalyzeSelectedCmd() tea.Cmd {
	if !m.hasSelection() {
		return nil
	}
	if m.provider == nil {
		return m.setFlash("Set VIGIL_API_KEY or GEMINI_API_KEY to run AI diagnosis", true)
	}
	inc := m.incidents[m.selectedIdx]
	if inc.replaced {
		return m.setFlash("container replaced · select a current incident", true)
	}
	if inc.cancel != nil {
		return m.setFlash("already working · x cancels", false)
	}
	m.gate.ForceAllow(inc.Event.Signature)
	return m.beginAnalysis(inc)
}

func (m *AppModel) beginAnalysis(inc *Incident) tea.Cmd {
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

func (m *AppModel) runFollowUpCmd(inc *Incident, priorHistory []llm.Message, question string) tea.Cmd {
	if m.provider == nil {
		return m.setFlash("No LLM provider configured", true)
	}
	ev := inc.Event
	var diag agent.Diagnosis
	if inc.Diagnosis != nil {
		diag = *inc.Diagnosis
	}
	history := append([]llm.Message(nil), priorHistory...)
	sid := m.sessionID
	ctx, id := m.startJob(inc, true)
	inv := m.investigatorFor(ev.ContainerID, inc.progress)
	return func() tea.Msg {
		ans, usage, err := inv.FollowUp(ctx, ev, diag, history, question)
		return followUpMsg{request: id, sessionID: sid, signature: ev.Signature, answer: ans, usage: usage, err: err}
	}
}

func (m *AppModel) mountsFor(id string) []docker.Mount {
	if m.activeTarget != nil {
		for _, c := range m.activeTarget.Containers {
			if c.ID == id {
				return c.Mounts
			}
		}
	}
	return nil
}

func (m *AppModel) investigatorFor(id string, progress *atomic.Int64) *agent.Investigator {
	var containers []docker.ContainerInfo
	if m.activeTarget != nil {
		containers = m.activeTarget.Containers
	}
	mounts := m.mountsFor(id)
	pol, _ := redact.NewPolicy(m.sourceRoot)
	reg, _ := tools.NewDetectiveRegistry(tools.Options{SourceRoot: m.sourceRoot, Mounts: mounts, Docker: m.dockerCli, Containers: containers})
	return agent.NewInvestigator(m.provider, reg, agent.Config{
		Model:          m.cfg.Model,
		OnUsage:        func(u llm.Usage) { progress.Store(int64(u.TotalTokens)) },
		SourcePolicy:   pol,
		ContainerMount: mounts,
	})
}

func (m *AppModel) startJob(inc *Incident, question bool) (context.Context, uint64) {
	parent := m.watchCtx
	if parent == nil {
		parent = m.parentCtx
	}
	ctx, cancel := context.WithTimeout(parent, 90*time.Second)
	inc.progress = new(atomic.Int64)
	inc.started = time.Now()
	m.nextRequest++
	inc.request, inc.cancel, inc.question = m.nextRequest, cancel, question
	return ctx, inc.request
}

func (m *AppModel) completeJob(sig string, id uint64, question bool) *Incident {
	idx, ok := m.sigIndex[sig]
	if !ok {
		return nil
	}
	inc := m.incidents[idx]
	if inc.request != id || inc.cancel == nil || inc.question != question {
		return nil
	}
	inc.cancel()
	inc.cancel = nil
	inc.progress = nil
	inc.question = false
	if !question {
		m.analyzingCount = max(0, m.analyzingCount-1)
		if m.analyzingCount == 0 {
			m.analyzingSince = time.Time{}
		}
	}
	return inc
}

func (m *AppModel) cancelJob(inc *Incident) {
	if inc.cancel == nil {
		return
	}
	question := inc.question
	m.usageUnknown = true
	m.totalTokens += inc.liveTokens()
	m.completeJob(inc.Event.Signature, inc.request, question)
	if question {
		inc.failQuestion("Canceled")
	} else if inc.Diagnosis != nil {
		inc.State = IncidentDiagnosed
	} else {
		inc.State = IncidentCanceled
		inc.AnalysisErr = "Analysis interrupted"
	}
}

func (m *AppModel) recordUsage(u llm.Usage, err error) {
	m.totalTokens += u.TotalTokens
	if u.TotalTokens == 0 || err != nil || u.Incomplete {
		m.usageUnknown = true
	}
}

func (inc *Incident) liveTokens() int {
	if inc.progress == nil {
		return 0
	}
	return int(inc.progress.Load())
}

// Keep failed prompts editable without feeding errors back to the model.
func (inc *Incident) failQuestion(reason string) {
	inc.followError = reason
	if n := len(inc.FollowUps); n > 0 && inc.FollowUps[n-1].Role == "user" {
		inc.retryQuestion = inc.FollowUps[n-1].Content
		inc.FollowUps = inc.FollowUps[:n-1]
	}
}
