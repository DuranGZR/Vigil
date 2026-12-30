package detect

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/DuranGZR/Vigil/internal/redact"
)

const (
	defaultMaxStackLines = 60
	defaultContextLines  = 10
)

// Severity classifies the urgency of a detected error event.
type Severity string

const (
	SeverityWarning Severity = "WARN"
	SeverityError   Severity = "ERROR"
	SeverityFatal   Severity = "FATAL"
)

// LogEntry is the detector's container-agnostic view of a single log line.
type LogEntry struct {
	ContainerID   string
	ContainerName string
	Service       string
	Stream        string
	Timestamp     time.Time
	ReceivedAt    time.Time
	Message       string
}

// ErrorEvent represents a detected, assembled error or multi-line stacktrace.
type ErrorEvent struct {
	ID            string
	Signature     string
	ContainerID   string
	ContainerName string
	Service       string
	Severity      Severity
	Headline      string
	RawBlock      string
	ContextLines  []string
	SourceFile    string
	SourceLine    int
	Timestamp     time.Time
	Count         int
}

var (
	fatalLineRe          = regexp.MustCompile(`(?i)\b(FATAL|PANIC|OOMKILLED|SIGKILL|SEGMENTATION FAULT)\b|panic:|Traceback \(most recent call last\):`)
	errorLineRe          = regexp.MustCompile(`(?i)\b(ERROR|CRIT|CRITICAL|SEVERE|UNHANDLED|EXCEPTION|TYPEERROR|REFERENCEERROR|SYNTAXERROR|VALUEERROR|KEYERROR|ATTRIBUTEERROR|NULLPOINTEREXCEPTION|OUTOFMEMORYERROR|ECONNREFUSED|ECONNRESET|ETIMEDOUT|EADDRINUSE|ENOSPC|SQLSTATE|OOM)\b|address already in use|no space left on device|connection refused|\bHTTP/[0-9.]+"\s+5\d\d\b|\s5\d\d\s+\d+ms`)
	warnLineRe           = regexp.MustCompile(`(?i)\b(WARN|WARNING)\b`)
	explicitInfoLevelRe  = regexp.MustCompile(`(?:^|[\s\[|(])INFO(?:$|[\s\])|:])|(?i)\blevel=info\b`)
	severeErrorTokenRe   = regexp.MustCompile(`(?i)\b(EXCEPTION|TYPEERROR|REFERENCEERROR|SYNTAXERROR|VALUEERROR|KEYERROR|ATTRIBUTEERROR|NULLPOINTEREXCEPTION|ECONNREFUSED|ECONNRESET|ETIMEDOUT|SQLSTATE|OOM|CRITICAL|FATAL|PANIC)\b|\b50[0234]\b`)
	explicitUpperErrorRe = regexp.MustCompile(`(?:^|[\s\[|(])ERROR(?:$|[\s\])|:])`)

	// Continuation lines typical of Python, Node/JS, Go, Java, and Ruby stacktraces.
	continuationRe = regexp.MustCompile(`(?i)^(?:\s+|at\s+|File\s+"|Caused by:|Suppressed:|DETAIL:|HINT:|STATEMENT:|CONTEXT:|goroutine\s+\d+\s+\[|created by\s+|\.\.\.\s+\d+\s+more|throw\s+|[\w.$]*(?:Error|Exception):)`)
)

type streamState struct {
	ring       *RingBuffer[string]
	active     *activeEvent
	lastAppend time.Time
}

type activeEvent struct {
	event ErrorEvent
	lines []string
}

// Assembler groups error headlines and multi-line stacktraces per container stream (stdout/stderr separated).
type Assembler struct {
	maxStackLines int
	contextLines  int
	contextRings  map[string]*RingBuffer[string]
	streams       map[string]*streamState
	seq           atomic.Uint64
}

// NewAssembler creates an Assembler with default stacktrace and context window limits.
func NewAssembler() *Assembler {
	return &Assembler{
		maxStackLines: defaultMaxStackLines,
		contextLines:  defaultContextLines,
		contextRings:  make(map[string]*RingBuffer[string]),
		streams:       make(map[string]*streamState),
	}
}

func streamKey(containerID, stream string) string {
	s := strings.TrimSpace(stream)
	if s == "" {
		s = "stdout"
	}
	return containerID + ":" + s
}

func (a *Assembler) stateFor(containerID, stream string) *streamState {
	ring, ok := a.contextRings[containerID]
	if !ok {
		ring = NewRingBuffer[string](a.contextLines)
		a.contextRings[containerID] = ring
	}
	key := streamKey(containerID, stream)
	st, ok := a.streams[key]
	if !ok {
		st = &streamState{
			ring: ring,
		}
		a.streams[key] = st
	}
	return st
}

// Ingest processes one log entry and returns any completed ErrorEvent flushed by this line.
func (a *Assembler) Ingest(entry LogEntry) *ErrorEvent {
	_, ev := a.IngestWithDisplay(entry)
	return ev
}

// IngestWithDisplay shares the sanitized line between the terminal and the detector.
func (a *Assembler) IngestWithDisplay(entry LogEntry) (string, *ErrorEvent) {
	entry.Message = redact.Scrub(StripANSI(strings.TrimRight(entry.Message, "\r\n")))
	if len(entry.Message) > 16384 {
		entry.Message = entry.Message[:16384] + " … [truncated]"
	}
	return formatContextLine(entry), a.ingestClean(entry)
}
func (a *Assembler) ingestClean(entry LogEntry) *ErrorEvent {
	msg := entry.Message
	if strings.TrimSpace(msg) == "" {
		return nil
	}

	st := a.stateFor(entry.ContainerID, entry.Stream)
	ts := entry.Timestamp
	if ts.IsZero() {
		ts = time.Now()
	}
	appendTime := entry.ReceivedAt
	if appendTime.IsZero() {
		appendTime = ts
	}

	if st.active != nil {
		if len(st.active.lines) < a.maxStackLines && isContinuationLine(msg, st.active.lines) {
			st.active.lines = append(st.active.lines, msg)
			st.lastAppend = appendTime
			// Python tracebacks end with the exception line (e.g. "ValueError: bad input").
			if isFinalPythonException(st.active.lines[0], msg) {
				ev := a.finalize(st)
				st.ring.Push(formatContextLine(entry))
				return ev
			}
			return nil
		}

		// Current line does not continue the active stacktrace: flush active event first.
		flushed := a.finalize(st)

		// If the new line itself starts a new error, begin capturing it immediately.
		if sev, headline, ok := classifyLine(msg); ok {
			a.startEvent(st, entry, ts, appendTime, sev, headline, msg)
		}
		st.ring.Push(formatContextLine(entry))
		return flushed
	}

	if sev, headline, ok := classifyLine(msg); ok {
		a.startEvent(st, entry, ts, appendTime, sev, headline, msg)
		st.ring.Push(formatContextLine(entry))
		return nil
	}

	st.ring.Push(formatContextLine(entry))
	return nil
}

// Flush completes and returns all currently buffered events across every container stream.
func (a *Assembler) Flush() []ErrorEvent {
	var out []ErrorEvent
	for _, st := range a.streams {
		if st.active != nil {
			out = append(out, *a.finalize(st))
		}
	}
	return out
}

// FlushStale completes and returns active events that have received no continuation lines for quietWindow.
func (a *Assembler) FlushStale(now time.Time, quietWindow time.Duration) []ErrorEvent {
	var out []ErrorEvent
	for _, st := range a.streams {
		if st.active != nil && now.Sub(st.lastAppend) >= quietWindow {
			out = append(out, *a.finalize(st))
		}
	}
	return out
}

// RetainContainers drops old context when Compose replaces container IDs.
func (a *Assembler) RetainContainers(active map[string]bool) []ErrorEvent {
	var pending []ErrorEvent
	for key, st := range a.streams {
		id, _, _ := strings.Cut(key, ":")
		if !active[id] {
			if st.active != nil {
				pending = append(pending, *a.finalize(st))
			}
			delete(a.streams, key)
			delete(a.contextRings, id)
		}
	}
	return pending
}

func (a *Assembler) startEvent(st *streamState, entry LogEntry, ts, appendTime time.Time, sev Severity, headline, rawLine string) {
	service := entry.Service
	if service == "" {
		service = entry.ContainerName
	}
	id := fmt.Sprintf("evt-%d", a.seq.Add(1))
	st.active = &activeEvent{
		event: ErrorEvent{
			ID:            id,
			Signature:     Signature(service, headline),
			ContainerID:   entry.ContainerID,
			ContainerName: entry.ContainerName,
			Service:       service,
			Severity:      sev,
			Headline:      headline,
			ContextLines:  st.ring.Last(a.contextLines),
			Timestamp:     ts,
			Count:         1,
		},
		lines: []string{rawLine},
	}
	st.lastAppend = appendTime
}

func (a *Assembler) finalize(st *streamState) *ErrorEvent {
	ev := st.active.event
	ev.RawBlock = strings.Join(st.active.lines, "\n")
	// Upgrade headline for Python tracebacks so the real exception line is displayed.
	if strings.Contains(ev.Headline, "Traceback (most recent call last):") && len(st.active.lines) > 1 {
		last := strings.TrimSpace(st.active.lines[len(st.active.lines)-1])
		if last != "" {
			ev.Headline = last
			ev.Signature = Signature(ev.Service, ev.Headline)
		}
	}
	if file, line, ok := ExtractSourceRef(ev.RawBlock); ok {
		ev.SourceFile = file
		ev.SourceLine = line
	}
	st.active = nil
	return &ev
}

func formatContextLine(entry LogEntry) string {
	clean := entry.Message
	if entry.Service != "" {
		return fmt.Sprintf("[%s] %s", entry.Service, clean)
	}
	return clean
}

func isInfoOnlyLine(trimmed string) bool {
	if !explicitInfoLevelRe.MatchString(trimmed) {
		return false
	}
	if severeErrorTokenRe.MatchString(trimmed) || explicitUpperErrorRe.MatchString(trimmed) {
		return false
	}
	return true
}

func classifyLine(msg string) (Severity, string, bool) {
	trimmed := strings.TrimSpace(StripANSI(msg))
	if trimmed == "" {
		return "", "", false
	}

	// Check structured JSON log lines first.
	if strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}") {
		if sev, headline, ok, handled := classifyJSONLine(trimmed); handled {
			return sev, headline, ok
		}
	}

	if fatalLineRe.MatchString(trimmed) {
		return SeverityFatal, truncateHeadline(trimmed), true
	}
	if errorLineRe.MatchString(trimmed) {
		// Avoid misclassifying explicit INFO lines that merely mention a keyword like "error=0".
		if isInfoOnlyLine(trimmed) {
			return "", "", false
		}
		return SeverityError, truncateHeadline(trimmed), true
	}
	return "", "", false
}

func classifyJSONLine(trimmed string) (Severity, string, bool, bool) {
	var obj map[string]any
	if err := json.Unmarshal([]byte(trimmed), &obj); err != nil {
		return "", "", false, false
	}

	levelRaw := ""
	for _, k := range []string{"level", "severity", "lvl"} {
		if v, ok := obj[k].(string); ok {
			levelRaw = strings.ToLower(strings.TrimSpace(v))
			break
		}
	}
	var sev Severity
	switch levelRaw {
	case "fatal", "panic", "dpanic", "critical", "crit":
		sev = SeverityFatal
	case "error", "err", "severe":
		sev = SeverityError
	case "info", "debug", "trace", "warn", "warning":
		// Keep HTTP 5xx actionable, otherwise stop here so plain-text regexes
		// do not false-positive on fields like `"error":null` or `"error":""`.
		_ = warnLineRe
		if code, ok := obj["status"].(float64); ok && code >= 500 {
			sev = SeverityError
		} else {
			return "", "", false, true
		}
	default:
		// Also check HTTP status >= 500 if level is absent.
		if code, ok := obj["status"].(float64); ok && code >= 500 {
			sev = SeverityError
		} else {
			return "", "", false, false
		}
	}

	for _, k := range []string{"error", "err", "msg", "message"} {
		if v, ok := obj[k].(string); ok && strings.TrimSpace(v) != "" {
			return sev, truncateHeadline(strings.TrimSpace(v)), true, true
		}
	}
	return sev, truncateHeadline(trimmed), true, true
}

func isContinuationLine(msg string, activeLines []string) bool {
	if len(activeLines) == 0 {
		return false
	}
	first := activeLines[0]
	// Structured JSON error lines are single-line records.
	if strings.HasPrefix(strings.TrimSpace(first), "{") && strings.HasSuffix(strings.TrimSpace(first), "}") {
		return false
	}
	if strings.TrimSpace(msg) == "" {
		return false
	}
	if strings.HasPrefix(msg, " ") || strings.HasPrefix(msg, "\t") {
		return true
	}
	if !strings.HasPrefix(first, "Traceback (most recent call last):") && !strings.HasPrefix(msg, "Caused by:") && !strings.HasPrefix(msg, "Suppressed:") {
		if _, _, ok := classifyLine(msg); ok {
			return false
		}
	}
	if continuationRe.MatchString(msg) {
		return true
	}
	// Go panic traces include alternating function(...) and path.go:line lines without indentation.
	if strings.Contains(first, "panic:") && (strings.Contains(msg, ".go:") || strings.HasSuffix(strings.TrimSpace(msg), ")")) {
		return true
	}
	return false
}

func isFinalPythonException(firstLine, currentLine string) bool {
	if !strings.Contains(firstLine, "Traceback (most recent call last):") {
		return false
	}
	if strings.HasPrefix(currentLine, " ") || strings.HasPrefix(currentLine, "\t") {
		return false
	}
	trimmed := strings.TrimSpace(currentLine)
	return strings.Contains(trimmed, "Error") || strings.Contains(trimmed, "Exception")
}

func truncateHeadline(s string) string {
	const maxLen = 180
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
