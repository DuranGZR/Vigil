package tui

import (
	"errors"
	"fmt"
	"hash/maphash"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/DuranGZR/Vigil/internal/detect"
	"github.com/DuranGZR/Vigil/internal/docker"
)

type logSource struct {
	lines   <-chan docker.LogLine
	errs    <-chan error
	backoff time.Duration
	failed  bool
}
type streamBatch struct {
	sid   uint64
	id    string
	lines []docker.LogLine
	err   error
	retry bool
}
type eventsLost struct {
	sid    uint64
	reason string
}
type retryTarget struct{ sid uint64 }

func (m *AppModel) connect(t docker.Target, rebuild bool) tea.Cmd {
	m.watchStart = time.Now()
	m.streams = make(map[string]*logSource)
	for id := range m.lastLog {
		if !m.containerUp[id] {
			delete(m.lastLog, id)
		}
	}
	m.streamEvents, m.eventErrors = docker.WatchEventsForTarget(m.watchCtx, m.dockerCli, t)
	cmds := []tea.Cmd{waitForEvent(m.sessionID, m.streamEvents, m.eventErrors), m.pollStatsCmd()}
	for _, c := range t.Containers {
		since := m.watchStart
		if rebuild {
			since = since.Add(-5 * time.Second)
		}
		if m.lastLog[c.ID].IsZero() {
			m.lastLog[c.ID] = since
		}
		m.streams[c.ID] = &logSource{}
		cmds = append(cmds, m.subscribe(c.ID))
	}
	return tea.Batch(cmds...)
}

func (m *AppModel) subscribe(id string) tea.Cmd {
	s := m.streams[id]
	s.lines, s.errs = m.dockerCli.StreamLogs(m.watchCtx, id, docker.LogOptions{Since: m.lastLog[id], Follow: true})
	return s.read(m.sessionID, id)
}

func (s *logSource) read(sid uint64, id string) tea.Cmd {
	lines, errs := s.lines, s.errs
	return func() tea.Msg {
		msg := streamBatch{sid: sid, id: id}
		for lines != nil || errs != nil {
			select {
			case e, ok := <-errs:
				if !ok {
					errs = nil
					continue
				}
				if e != nil {
					for len(lines) > 0 {
						msg.lines = append(msg.lines, <-lines)
					}
					msg.err = e
					return msg
				}
			case line, ok := <-lines:
				if !ok {
					lines = nil
					continue
				}
				msg.lines = append(msg.lines, line)
				for len(msg.lines) < 64 && len(lines) > 0 {
					msg.lines = append(msg.lines, <-lines)
				}
				return msg
			}
		}
		msg.err = errors.New("stream closed")
		return msg
	}
}

func (m *AppModel) handleStream(msg streamBatch) tea.Cmd {
	s := m.streams[msg.id]
	if msg.sid != m.sessionID || s == nil {
		return nil
	}
	if msg.retry {
		return m.subscribe(msg.id)
	}
	var cmds []tea.Cmd
	for _, line := range msg.lines {
		if line.Timestamp.After(m.lastLog[msg.id]) {
			m.lastLog[msg.id] = line.Timestamp
		}
		if !m.replay.seen(line) {
			m.ingestLogLine(line, &cmds)
		}
	}
	if msg.err != nil {
		s.failed = true
		s.backoff = min(30*time.Second, max(time.Second, 2*s.backoff))
		sid, id := msg.sid, msg.id
		cmds = append(cmds, m.setFlash(fmt.Sprintf("%s · retry in %s", msg.err, s.backoff), true), tea.Tick(s.backoff, func(time.Time) tea.Msg { return streamBatch{sid: sid, id: id, retry: true} }))
	} else {
		s.failed = false
		s.backoff = 0
		cmds = append(cmds, s.read(msg.sid, msg.id))
	}
	return tea.Batch(cmds...)
}

func waitForEvent(sid uint64, events <-chan docker.LifecycleEvent, errs <-chan error) tea.Cmd {
	return func() tea.Msg {
		for events != nil || errs != nil {
			select {
			case ev, ok := <-events:
				if !ok {
					events = nil
					continue
				}
				return lifecycleMsg{sessionID: sid, ev: ev}
			case err, ok := <-errs:
				if !ok {
					errs = nil
					continue
				}
				if err != nil {
					return eventsLost{sid, err.Error()}
				}
			}
		}
		return eventsLost{sid, "event feed closed"}
	}
}

func (m *AppModel) retryTarget(reason string) tea.Cmd {
	if m.retryPending {
		return nil
	}
	m.retryPending = true
	m.streamErr = reason
	m.retryDelay = min(30*time.Second, max(time.Second, m.retryDelay*2))
	sid := m.sessionID
	return tea.Tick(m.retryDelay, func(time.Time) tea.Msg { return retryTarget{sid} })
}

// Keep fingerprints only, never another copy of raw log contents.
type replayCache struct {
	seed  maphash.Seed
	keys  map[uint64]bool
	order []uint64
	next  int
}

func (r *replayCache) seen(l docker.LogLine) bool {
	if l.Timestamp.IsZero() {
		return false
	}
	if r.keys == nil {
		r.keys = map[uint64]bool{}
		r.seed = maphash.MakeSeed()
	}
	var h maphash.Hash
	h.SetSeed(r.seed)
	h.WriteString(l.ContainerID)
	h.WriteString(l.Stream)
	h.WriteString(l.Timestamp.UTC().Format(time.RFC3339Nano))
	h.WriteString(l.Message)
	k := h.Sum64()
	if r.keys[k] {
		return true
	}
	if len(r.order) < 32768 {
		r.order = append(r.order, k)
	} else {
		delete(r.keys, r.order[r.next])
		r.order[r.next] = k
		r.next = (r.next + 1) % len(r.order)
	}
	r.keys[k] = true
	return false
}

func (m *AppModel) scanHistory(msg historyMsg) tea.Cmd {
	var cmds []tea.Cmd
	a := detect.NewAssembler()
	count := 0
	for _, l := range msg.lines {
		if m.replay.seen(l) {
			continue
		}
		count++
		if ev := a.Ingest(detect.LogEntry{ContainerID: l.ContainerID, ContainerName: l.ContainerName, Service: l.Service, Stream: l.Stream, Timestamp: l.Timestamp, Message: l.Message}); ev != nil {
			m.recordErrorEvent(*ev, &cmds)
		}
	}
	for _, ev := range a.Flush() {
		m.recordErrorEvent(ev, &cmds)
	}
	return tea.Batch(append(cmds, m.setFlash(fmt.Sprintf("%d new lines · %d failed · cap 200/svc", count, msg.failed), msg.failed > 0))...)
}

func sameContainers(a, b []docker.ContainerInfo) bool {
	if len(a) != len(b) {
		return false
	}
	ids := make(map[string]bool, len(a))
	for _, c := range a {
		ids[c.ID] = true
	}
	for _, c := range b {
		if !ids[c.ID] {
			return false
		}
	}
	return true
}
