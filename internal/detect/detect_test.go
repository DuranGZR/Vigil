package detect

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRingBuffer(t *testing.T) {
	rb := NewRingBuffer[int](3)
	if rb.Len() != 0 || rb.Snapshot() != nil {
		t.Fatalf("expected empty ring buffer")
	}

	rb.Push(1)
	rb.Push(2)
	rb.Push(3)
	rb.Push(4)

	if rb.Len() != 3 {
		t.Fatalf("Len() = %d, want 3", rb.Len())
	}
	got := rb.Snapshot()
	want := []int{2, 3, 4}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Snapshot()[%d] = %d, want %d (full=%v)", i, got[i], want[i], got)
		}
	}
	last2 := rb.Last(2)
	if len(last2) != 2 || last2[0] != 3 || last2[1] != 4 {
		t.Fatalf("Last(2) = %v, want [3 4]", last2)
	}
}

func TestNormalizeAndSignatureStability(t *testing.T) {
	a := "2026-12-30T09:00:01.123Z user 550e8400-e29b-41d4-a716-446655440000 at 10.0.0.15 order 98123 ptr 0xdeadbeef failed"
	b := "2026-12-30T11:22:33.999Z user 123e4567-e89b-12d3-a456-426614174000 at 192.168.1.9 order 102 ptr 0xcafebabe failed"

	na := Normalize(a)
	nb := Normalize(b)
	if na != nb {
		t.Fatalf("Normalize mismatch:\n a=%q\n b=%q", na, nb)
	}

	sigA := Signature("api", a)
	sigB := Signature("api", b)
	if sigA != sigB {
		t.Fatalf("expected identical signatures, got %s vs %s", sigA, sigB)
	}
	if len(sigA) != 16 {
		t.Fatalf("expected 16-char hex signature, got %d (%s)", len(sigA), sigA)
	}
	if sigA == Signature("worker", a) {
		t.Fatalf("different services should produce different signatures")
	}
}

func TestExtractSourceRef(t *testing.T) {
	cases := []struct {
		name     string
		block    string
		wantFile string
		wantLine int
		wantOK   bool
	}{
		{
			name: "python prefers app frame over stdlib",
			block: `Traceback (most recent call last):
  File "/usr/lib/python3.12/json/__init__.py", line 293, in loads
    return _default_decoder.decode(s)
  File "/app/src/orders.py", line 42, in calculate
    return cart["discount"]
KeyError: 'discount'`,
			wantFile: "/app/src/orders.py",
			wantLine: 42,
			wantOK:   true,
		},
		{
			name: "node prefers app frame over node_modules",
			block: `TypeError: Cannot read properties of undefined (reading 'discount')
    at validate (/app/node_modules/zod/lib/index.js:99:12)
    at createOrder (/app/src/orders.ts:42:17)`,
			wantFile: "/app/src/orders.ts",
			wantLine: 42,
			wantOK:   true,
		},
		{
			name: "go panic extracts app file",
			block: `panic: runtime error: invalid memory address
main.handleRequest(0x0)
	/app/cmd/api/main.go:88 +0x42`,
			wantFile: "/app/cmd/api/main.go",
			wantLine: 88,
			wantOK:   true,
		},
		{
			name:   "no file ref",
			block:  "ERROR database connection refused",
			wantOK: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, line, ok := ExtractSourceRef(tc.block)
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v (file=%q line=%d)", ok, tc.wantOK, f, line)
			}
			if !ok {
				return
			}
			if f != tc.wantFile || line != tc.wantLine {
				t.Fatalf("got %s:%d, want %s:%d", f, line, tc.wantFile, tc.wantLine)
			}
		})
	}
}

func TestAssemblerPythonTraceback(t *testing.T) {
	asm := NewAssembler()
	base := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)

	feed := []string{
		"INFO starting request /checkout",
		"Traceback (most recent call last):",
		`  File "/app/src/orders.py", line 42, in checkout`,
		"    return cart['discount']",
		"KeyError: 'discount'",
	}

	var events []ErrorEvent
	for i, line := range feed {
		if ev := asm.Ingest(LogEntry{
			ContainerID:   "c1",
			ContainerName: "api",
			Service:       "api",
			Timestamp:     base.Add(time.Duration(i) * time.Second),
			Message:       line,
		}); ev != nil {
			events = append(events, *ev)
		}
	}

	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	ev := events[0]
	if ev.Severity != SeverityFatal {
		t.Fatalf("Severity = %s, want FATAL", ev.Severity)
	}
	if ev.Headline != "KeyError: 'discount'" {
		t.Fatalf("Headline = %q, want KeyError: 'discount'", ev.Headline)
	}
	if ev.SourceFile != "/app/src/orders.py" || ev.SourceLine != 42 {
		t.Fatalf("SourceRef = %s:%d, want /app/src/orders.py:42", ev.SourceFile, ev.SourceLine)
	}
	if len(ev.ContextLines) != 1 || !strings.Contains(ev.ContextLines[0], "starting request") {
		t.Fatalf("unexpected ContextLines: %v", ev.ContextLines)
	}
}

func TestAssemblerNodeStackAndFlush(t *testing.T) {
	asm := NewAssembler()
	base := time.Now()

	if ev := asm.Ingest(LogEntry{ContainerID: "c1", Service: "web", Timestamp: base, Message: "INFO healthy"}); ev != nil {
		t.Fatalf("INFO line should not produce an error")
	}
	if ev := asm.Ingest(LogEntry{ContainerID: "c1", Service: "web", Timestamp: base, Message: "TypeError: Cannot read 'discount' of undefined"}); ev != nil {
		t.Fatalf("error headline should buffer for stack continuation")
	}
	if ev := asm.Ingest(LogEntry{ContainerID: "c1", Service: "web", Timestamp: base, Message: "    at checkout (/app/src/orders.ts:42:9)"}); ev != nil {
		t.Fatalf("stack frame should attach to active event")
	}

	// Non-continuation line flushes the active event.
	ev := asm.Ingest(LogEntry{ContainerID: "c1", Service: "web", Timestamp: base, Message: "INFO listening"})
	if ev == nil {
		t.Fatalf("expected flushed Node error event")
	}
	if ev.SourceFile != "/app/src/orders.ts" || ev.SourceLine != 42 {
		t.Fatalf("got %s:%d, want /app/src/orders.ts:42", ev.SourceFile, ev.SourceLine)
	}
	if !strings.Contains(ev.RawBlock, "at checkout") {
		t.Fatalf("RawBlock missing continuation frame: %q", ev.RawBlock)
	}
}

func TestAssemblerGoPanicAndJSONError(t *testing.T) {
	asm := NewAssembler()
	base := time.Now()

	_ = asm.Ingest(LogEntry{ContainerID: "g1", Service: "svc", Timestamp: base, Message: "panic: nil pointer dereference"})
	_ = asm.Ingest(LogEntry{ContainerID: "g1", Service: "svc", Timestamp: base, Message: "main.run()"})
	_ = asm.Ingest(LogEntry{ContainerID: "g1", Service: "svc", Timestamp: base, Message: "/app/main.go:21 +0x10"})
	stale := asm.FlushStale(base.Add(2*time.Second), time.Second)
	if len(stale) != 1 || stale[0].SourceFile != "/app/main.go" || stale[0].SourceLine != 21 {
		t.Fatalf("unexpected stale flush result: %+v", stale)
	}

	_ = asm.Ingest(LogEntry{ContainerID: "j1", Service: "api", Timestamp: base, Message: `{"level":"info","msg":"ok"}`})
	_ = asm.Ingest(LogEntry{ContainerID: "j1", Service: "api", Timestamp: base, Message: `{"level":"error","msg":"db timeout"}`})
	flushed := asm.Flush()
	if len(flushed) != 1 || flushed[0].Headline != "db timeout" {
		t.Fatalf("expected single JSON error 'db timeout', got %+v", flushed)
	}
}

func TestGateDedupCooldownAndCircuitBreaker(t *testing.T) {
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	gate := NewGate(60*time.Second, 2, func() time.Time { return now })

	d1 := gate.Evaluate("sig-a")
	if !d1.AllowLLM || d1.IsDuplicate || d1.Count != 1 {
		t.Fatalf("unexpected d1: %+v", d1)
	}

	// Same signature inside cooldown is suppressed and counted.
	now = now.Add(10 * time.Second)
	d2 := gate.Evaluate("sig-a")
	if d2.AllowLLM || !d2.IsDuplicate || d2.Count != 2 {
		t.Fatalf("unexpected d2: %+v", d2)
	}

	// Second distinct signature allowed (reaches budget 2/min).
	d3 := gate.Evaluate("sig-b")
	if !d3.AllowLLM || d3.Count != 1 {
		t.Fatalf("unexpected d3: %+v", d3)
	}

	// Third distinct signature inside 1 min triggers circuit breaker.
	d4 := gate.Evaluate("sig-c")
	if d4.AllowLLM || !strings.Contains(d4.SuppressionReason, "circuit breaker") {
		t.Fatalf("expected circuit breaker suppression, got %+v", d4)
	}

	// Manual ForceAllow bypasses cooldown and circuit breaker.
	df := gate.ForceAllow("sig-a")
	if !df.AllowLLM {
		t.Fatalf("expected ForceAllow to bypass limits, got %+v", df)
	}

	// After cooldown and 1-minute window pass, sig-a is allowed again.
	now = now.Add(61 * time.Second)
	d5 := gate.Evaluate("sig-a")
	if !d5.AllowLLM || d5.Count != 3 {
		t.Fatalf("expected sig-a allowed after cooldown, got %+v", d5)
	}
}

func TestIgnoreListLoadSaveAndMatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), IgnoreFileName)

	// Missing file returns empty list cleanly.
	il, err := LoadIgnoreFile(path)
	if err != nil || il.Len() != 0 {
		t.Fatalf("expected empty list for missing file, len=%d err=%v", il.Len(), err)
	}

	if err := os.WriteFile(path, []byte("# comment\nhealthcheck timeout\nre:retryable\\s+503\nsig:deadbeef12345678\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	il, err = LoadIgnoreFile(path)
	if err != nil {
		t.Fatalf("LoadIgnoreFile failed: %v", err)
	}
	if il.Len() != 3 {
		t.Fatalf("expected 3 rules, got %d", il.Len())
	}

	if !il.Matches(ErrorEvent{Headline: "HealthCheck timeout reached"}) {
		t.Fatal("expected substring ignore match")
	}
	if !il.Matches(ErrorEvent{Headline: "upstream retryable  503"}) {
		t.Fatal("expected regex ignore match")
	}
	if !il.Matches(ErrorEvent{Signature: "deadbeef12345678", Headline: "other"}) {
		t.Fatal("expected signature ignore match")
	}
	if il.Matches(ErrorEvent{Signature: "other", Headline: "real crash"}) {
		t.Fatal("unexpected ignore match for real crash")
	}

	if err := il.AddSignature("cafebabe00001111", "expected dev warning"); err != nil {
		t.Fatalf("AddSignature failed: %v", err)
	}
	// Reload from disk to verify persistence.
	reloaded, err := LoadIgnoreFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reloaded.Matches(ErrorEvent{Signature: "cafebabe00001111"}) {
		t.Fatal("expected persisted signature to match after reload")
	}
}

func TestIgnoreListRulesRemoveAndClear(t *testing.T) {
	path := filepath.Join(t.TempDir(), IgnoreFileName)
	content := "# OTel collector unreachable\nsig:1111222233334444\n\n# noisy healthcheck\nre:health.*timeout\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	il, err := LoadIgnoreFile(path)
	if err != nil {
		t.Fatalf("LoadIgnoreFile failed: %v", err)
	}
	rules := il.Rules()
	if len(rules) != 2 || rules[0].Note != "OTel collector unreachable" || rules[1].Raw != "re:health.*timeout" {
		t.Fatalf("unexpected rules: %+v", rules)
	}

	// Non-persistent remove updates memory only.
	if err := il.RemoveRule("sig:1111222233334444", false); err != nil {
		t.Fatal(err)
	}
	if il.Matches(ErrorEvent{Signature: "1111222233334444"}) {
		t.Fatal("expected signature unmuted in memory")
	}
	if data, _ := os.ReadFile(path); !strings.Contains(string(data), "sig:1111222233334444") {
		t.Fatal("expected disk file untouched when persist=false")
	}

	// Reload and persist removal.
	il, _ = LoadIgnoreFile(path)
	if err := il.RemoveRule("sig:1111222233334444", true); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); strings.Contains(string(data), "sig:1111222233334444") || !strings.Contains(string(data), "re:health.*timeout") {
		t.Fatalf("unexpected persisted file after RemoveRule: %q", string(data))
	}

	// Clear removes empty .vigilignore cleanly.
	if err := il.Clear(true); err != nil {
		t.Fatal(err)
	}
	if il.Len() != 0 {
		t.Fatalf("expected 0 rules after Clear, got %d", il.Len())
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected .vigilignore removed after Clear, stat err=%v", err)
	}
}

func TestGateResetAndResetAll(t *testing.T) {
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	gate := NewGate(60*time.Second, 5, func() time.Time { return now })

	if d := gate.Evaluate("sig-x"); !d.AllowLLM {
		t.Fatal("expected initial sig-x allowed")
	}
	if d := gate.Evaluate("sig-x"); d.AllowLLM {
		t.Fatal("expected second sig-x inside cooldown suppressed")
	}
	gate.Reset("sig-x")
	if d := gate.Evaluate("sig-x"); !d.AllowLLM || d.Count != 1 {
		t.Fatalf("expected sig-x allowed fresh after Reset, got %+v", d)
	}

	_ = gate.Evaluate("sig-y")
	gate.ResetAll()
	if gate.Count("sig-x") != 0 || gate.Count("sig-y") != 0 {
		t.Fatalf("expected all counts reset after ResetAll, got x=%d y=%d", gate.Count("sig-x"), gate.Count("sig-y"))
	}
}

func TestAssemblerPostgresMultiLineAndCommonCrashPatterns(t *testing.T) {
	asm := NewAssembler()
	base := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	if ev := asm.Ingest(LogEntry{ContainerID: "pg", Service: "postgres", Timestamp: base, Message: "ERROR: duplicate key value violates unique constraint \"users_pkey\""}); ev != nil {
		t.Fatalf("expected event to wait for continuation lines, got %+v", ev)
	}
	_ = asm.Ingest(LogEntry{ContainerID: "pg", Service: "postgres", Timestamp: base, Message: "DETAIL: Key (id)=(42) already exists."})
	_ = asm.Ingest(LogEntry{ContainerID: "pg", Service: "postgres", Timestamp: base, Message: "STATEMENT: INSERT INTO users (id) VALUES (42);"})
	ev := asm.Ingest(LogEntry{ContainerID: "pg", Service: "postgres", Timestamp: base, Message: "LOG: checkpoint starting"})
	if ev == nil || !strings.Contains(ev.RawBlock, "DETAIL:") || !strings.Contains(ev.RawBlock, "STATEMENT:") {
		t.Fatalf("expected Postgres DETAIL and STATEMENT grouped into RawBlock, got %+v", ev)
	}

	for _, line := range []string{
		"listen tcp :8080: bind: address already in use",
		"Error: listen EADDRINUSE: address already in use :::3000",
		"java.lang.OutOfMemoryError: Java heap space",
	} {
		if _, _, ok := classifyLine(line); !ok {
			t.Fatalf("expected line to be classified as error: %q", line)
		}
	}
}

func TestNormalizeOTelAndLog4jTimestamps(t *testing.T) {
	otel1 := "[otel.javaagent 2026-12-30 14:42:17:605 +0000] [OkHttp http://localhost:4318/...] ERROR io.opentelemetry.exporter.otlp.internal.HttpExporter - Failed to export 10 metrics. The request could not be executed."
	otel2 := "[otel.javaagent 2026-12-30 14:43:19:012 +0000] [OkHttp http://localhost:4318/...] ERROR io.opentelemetry.exporter.otlp.internal.HttpExporter - Failed to export 12 metrics. The request could not be executed."
	if s1, s2 := Signature("backend", otel1), Signature("backend", otel2); s1 != s2 {
		t.Fatalf("expected identical signatures for OTel colon-ms timestamps:\n  s1=%s norm=%s\n  s2=%s norm=%s", s1, Normalize(otel1), s2, Normalize(otel2))
	}

	log4j1 := "2026-12-30 14:42:17,123 ERROR com.example.App - Connection refused"
	log4j2 := "2026-12-30 14:45:01,987 ERROR com.example.App - Connection refused"
	if s1, s2 := Signature("backend", log4j1), Signature("backend", log4j2); s1 != s2 {
		t.Fatalf("expected identical signatures for Log4j comma-ms timestamps:\n  s1=%s norm=%s\n  s2=%s norm=%s", s1, Normalize(log4j1), s2, Normalize(log4j2))
	}
}

func TestActivityTrackerSparklineAndSpike(t *testing.T) {
	tr := NewActivityTracker()
	base := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)

	// Record baseline of 1 event per bucket for 3 earlier buckets.
	tr.Record(base)
	tr.Record(base.Add(10 * time.Second))
	tr.Record(base.Add(20 * time.Second))
	bars, spike := tr.Render(base.Add(20 * time.Second))
	if len([]rune(bars)) != sparkBuckets {
		t.Fatalf("expected %d glyphs, got %d (%q)", sparkBuckets, len([]rune(bars)), bars)
	}
	if spike {
		t.Fatalf("baseline activity should not trigger spike: %q", bars)
	}

	// Spike latest bucket with 5 events (>= 3 and >= 3x baseline mean of 1).
	latest := base.Add(30 * time.Second)
	for i := 0; i < 5; i++ {
		tr.Record(latest)
	}
	bars, spike = tr.Render(latest)
	if !spike {
		t.Fatalf("expected spike to be detected: %q", bars)
	}
	if !strings.HasSuffix(bars, "█") {
		t.Fatalf("expected latest bucket to render tallest block, got %q", bars)
	}
}

func TestAssemblerStripsANSIAndPreservesRealInfoWordErrors(t *testing.T) {
	asm := NewAssembler()
	base := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)

	// ANSI-colored JSON error must parse and keep clean headline.
	_ = asm.Ingest(LogEntry{
		ContainerID: "c-ansi-json",
		Service:     "api",
		Timestamp:   base,
		Message:     "\x1b[31m{\"level\":\"error\",\"msg\":\"db timeout\"}\x1b[0m",
	})
	// ANSI-colored stacktrace must extract clean SourceFile/SourceLine.
	_ = asm.Ingest(LogEntry{
		ContainerID: "c-ansi-stack",
		Service:     "web",
		Timestamp:   base,
		Message:     "\x1b[31mTypeError: boom\x1b[0m",
	})
	_ = asm.Ingest(LogEntry{
		ContainerID: "c-ansi-stack",
		Service:     "web",
		Timestamp:   base,
		Message:     "\x1b[2m    at checkout (/app/src/orders.ts:42:9)\x1b[0m",
	})
	// Real errors containing user_info or lowercase info must NOT be dropped.
	_ = asm.Ingest(LogEntry{
		ContainerID: "c-user-info",
		Service:     "auth",
		Timestamp:   base,
		Message:     "2026-12-30 ERROR failed to load user_info",
	})
	_ = asm.Ingest(LogEntry{
		ContainerID: "c-lower-info",
		Service:     "shop",
		Timestamp:   base,
		Message:     "ERROR missing info in checkout",
	})
	// Benign INFO lines mentioning error=0 / errors=0 must remain ignored.
	_ = asm.Ingest(LogEntry{
		ContainerID: "c-ok-1",
		Service:     "api",
		Timestamp:   base,
		Message:     "10:00:01 INFO startup complete error=0",
	})
	_ = asm.Ingest(LogEntry{
		ContainerID: "c-ok-2",
		Service:     "api",
		Timestamp:   base,
		Message:     `level=info msg="errors=0"`,
	})

	events := asm.Flush()
	if len(events) != 4 {
		t.Fatalf("expected 4 error events, got %d: %+v", len(events), events)
	}

	var sawJSON, sawStack, sawUserInfo, sawLowerInfo bool
	for _, ev := range events {
		if strings.ContainsRune(ev.RawBlock, '\x1b') || strings.ContainsRune(ev.Headline, '\x1b') {
			t.Fatalf("ANSI escape leaked into event: %+v", ev)
		}
		switch ev.ContainerID {
		case "c-ansi-json":
			sawJSON = ev.Severity == SeverityError && ev.Headline == "db timeout"
		case "c-ansi-stack":
			sawStack = ev.SourceFile == "/app/src/orders.ts" && ev.SourceLine == 42
		case "c-user-info":
			sawUserInfo = ev.Severity == SeverityError
		case "c-lower-info":
			sawLowerInfo = ev.Severity == SeverityError
		}
	}
	if !sawJSON || !sawStack || !sawUserInfo || !sawLowerInfo {
		t.Fatalf("missing expected events: json=%t stack=%t userInfo=%t lowerInfo=%t", sawJSON, sawStack, sawUserInfo, sawLowerInfo)
	}
}

func TestNormalizeAlphanumericRequestAndTraceIDs(t *testing.T) {
	a := "ERROR 2026-12-30T10:00:00Z req=abc-xyz trace_id=deadbeef1 TypeError: boom"
	b := "ERROR 2026-12-30T10:05:00Z req=storm-0042 trace_id=z9y8x7 TypeError: boom"
	if na, nb := Normalize(a), Normalize(b); na != nb {
		t.Fatalf("Normalize mismatch:\n a=%q\n b=%q", na, nb)
	}
	if Signature("api", a) != Signature("api", b) {
		t.Fatalf("expected identical signatures for varying req/trace IDs")
	}
}

func TestAssemblerSeparatesStdoutAndStderrStreams(t *testing.T) {
	asm := NewAssembler()
	base := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	// Preceding stdout request log should appear in ContextLines for stderr crashes.
	_ = asm.Ingest(LogEntry{ContainerID: "c1", Service: "svc", Stream: "stdout", Timestamp: base, Message: "INFO handling checkout"})

	// Interleave stdout INFO noise right inside a Go panic on stderr.
	_ = asm.Ingest(LogEntry{ContainerID: "c1", Service: "svc", Stream: "stderr", Timestamp: base, Message: "panic: db pool exhausted"})
	if ev := asm.Ingest(LogEntry{ContainerID: "c1", Service: "svc", Stream: "stdout", Timestamp: base, Message: "INFO noisy access log 1"}); ev != nil {
		t.Fatalf("stdout INFO prematurely flushed stderr Go panic: %+v", ev)
	}
	_ = asm.Ingest(LogEntry{ContainerID: "c1", Service: "svc", Stream: "stderr", Timestamp: base, Message: "goroutine 42 [running]:"})
	if ev := asm.Ingest(LogEntry{ContainerID: "c1", Service: "svc", Stream: "stdout", Timestamp: base, Message: "INFO noisy access log 2"}); ev != nil {
		t.Fatalf("stdout INFO prematurely flushed stderr Go panic: %+v", ev)
	}
	_ = asm.Ingest(LogEntry{ContainerID: "c1", Service: "svc", Stream: "stderr", Timestamp: base, Message: "main.(*Pool).Acquire(0xc000120000)"})
	_ = asm.Ingest(LogEntry{ContainerID: "c1", Service: "svc", Stream: "stderr", Timestamp: base, Message: "\t/app/src/pool.go:27 +0x45"})

	flushed := asm.Flush()
	if len(flushed) != 1 {
		t.Fatalf("expected 1 unified Go panic event, got %d: %+v", len(flushed), flushed)
	}
	if flushed[0].SourceFile != "/app/src/pool.go" || flushed[0].SourceLine != 27 {
		t.Fatalf("expected /app/src/pool.go:27, got %s:%d", flushed[0].SourceFile, flushed[0].SourceLine)
	}
	if !strings.Contains(strings.Join(flushed[0].ContextLines, "\n"), "handling checkout") {
		t.Fatalf("expected preceding stdout context line, got %v", flushed[0].ContextLines)
	}

	// Same interleaving protection for Python Traceback on stderr.
	_ = asm.Ingest(LogEntry{ContainerID: "c2", Service: "worker", Stream: "stderr", Timestamp: base, Message: "Traceback (most recent call last):"})
	if ev := asm.Ingest(LogEntry{ContainerID: "c2", Service: "worker", Stream: "stdout", Timestamp: base, Message: "INFO heartbeat"}); ev != nil {
		t.Fatalf("stdout INFO prematurely flushed Python traceback: %+v", ev)
	}
	_ = asm.Ingest(LogEntry{ContainerID: "c2", Service: "worker", Stream: "stderr", Timestamp: base, Message: `  File "/app/src/worker.py", line 18, in process_job`})
	_ = asm.Ingest(LogEntry{ContainerID: "c2", Service: "worker", Stream: "stderr", Timestamp: base, Message: `    job_id = event["job_payload"]["id"]`})
	ev := asm.Ingest(LogEntry{ContainerID: "c2", Service: "worker", Stream: "stderr", Timestamp: base, Message: "KeyError: 'job_payload'"})
	if ev == nil || ev.Severity != SeverityFatal || ev.Headline != "KeyError: 'job_payload'" || ev.SourceFile != "/app/src/worker.py" || ev.SourceLine != 18 {
		t.Fatalf("unexpected Python traceback event: %+v", ev)
	}
}

func TestAssemblerScrubsSecretsFromHeadlineAndRawBlock(t *testing.T) {
	asm := NewAssembler()
	now := time.Now()
	_ = asm.Ingest(LogEntry{
		ContainerID: "c-sec",
		Service:     "api",
		Stream:      "stdout",
		Timestamp:   now,
		Message:     "INFO auth Bearer preSecretToken999",
	})
	fakeGeminiKey := "AIza" + "SyFAKE12345678901234567890123"
	_ = asm.Ingest(LogEntry{
		ContainerID: "c-sec",
		Service:     "api",
		Stream:      "stderr",
		Timestamp:   now,
		Message:     "ERROR failed Authorization: Bearer secret123 GEMINI_API_KEY=" + fakeGeminiKey,
	})
	events := asm.Flush()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	ev := events[0]
	for _, secret := range []string{"secret123", "preSecretToken999", fakeGeminiKey} {
		if strings.Contains(ev.Headline, secret) || strings.Contains(ev.RawBlock, secret) || strings.Contains(strings.Join(ev.ContextLines, "\n"), secret) {
			t.Fatalf("secret %q leaked into ErrorEvent: %+v", secret, ev)
		}
	}
	if strings.Contains(ev.Headline, "[REDACTED]]") || strings.Contains(ev.RawBlock, "[REDACTED]]") {
		t.Fatalf("double bracket [REDACTED]] leaked into ErrorEvent: %+v", ev)
	}
}

func TestAssemblerFlushStaleUsesReceivedAtAgainstClockSkew(t *testing.T) {
	asm := NewAssembler()
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	skewedContainerTS := now.Add(-5 * time.Second)

	_ = asm.Ingest(LogEntry{
		ContainerID: "c-skew",
		Service:     "api",
		Stream:      "stderr",
		Timestamp:   skewedContainerTS,
		ReceivedAt:  now,
		Message:     "TypeError: delayed continuation",
	})
	if got := asm.FlushStale(now.Add(200*time.Millisecond), 600*time.Millisecond); len(got) != 0 {
		t.Fatalf("expected no premature flush under WSL2 clock skew, got %+v", got)
	}
	if got := asm.FlushStale(now.Add(700*time.Millisecond), 600*time.Millisecond); len(got) != 1 {
		t.Fatalf("expected stale flush after quiet window, got %d", len(got))
	}
}

func TestAssemblerIgnoresStructuredJSONInfoAndWarnWithNullError(t *testing.T) {
	asm := NewAssembler()
	base := time.Now()

	ignored := []string{
		`{"level":"info","error":null,"msg":"ok"}`,
		`{"level":"info","error":"","msg":"ok"}`,
		`{"level":"debug","err":null,"msg":"trace"}`,
		`{"level":"warn","msg":"cache warm miss"}`,
	}
	for i, line := range ignored {
		_ = asm.Ingest(LogEntry{
			ContainerID: "c-ign",
			Service:     "gateway",
			Stream:      "stdout",
			Timestamp:   base.Add(time.Duration(i) * time.Millisecond),
			Message:     line,
		})
	}
	if evs := asm.Flush(); len(evs) != 0 {
		t.Fatalf("expected 0 events for JSON info/debug/warn lines, got %d: %+v", len(evs), evs)
	}

	_ = asm.Ingest(LogEntry{ContainerID: "c-502", Service: "gateway", Stream: "stdout", Timestamp: base, Message: `{"level":"info","status":502,"msg":"bad gateway"}`})
	_ = asm.Ingest(LogEntry{ContainerID: "c-err", Service: "gateway", Stream: "stdout", Timestamp: base, Message: `{"level":"error","msg":"upstream timeout"}`})
	evs := asm.Flush()
	if len(evs) != 2 {
		t.Fatalf("expected 2 actionable JSON events (502 + error), got %d: %+v", len(evs), evs)
	}
	for _, ev := range evs {
		if ev.Severity != SeverityError {
			t.Fatalf("expected ERROR severity for %+v", ev)
		}
	}
}

func TestIndependentErrorsAndHTTPStatus(t *testing.T) {
	if Signature("api", "ERROR GET /orders 500") == Signature("api", "ERROR GET /orders 503") {
		t.Fatal("merged different responses")
	}
	a := NewAssembler()
	a.Ingest(LogEntry{Message: "TypeError: first"})
	if a.Ingest(LogEntry{Message: "TypeError: second"}) == nil || len(a.Flush()) != 1 {
		t.Fatal("merged independent errors")
	}
}
func TestIgnoreErrorsPreserveRulesAndDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), IgnoreFileName)
	for _, content := range []string{"# user note\n\nvalid\nre:[\n", "valid\n"} {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		il, err := LoadIgnoreFile(path)
		if !il.Matches(ErrorEvent{Headline: "valid"}) {
			t.Fatal("lost valid rules")
		}
		if strings.Contains(content, "[") {
			if err == nil || !strings.Contains(err.Error(), "4") {
				t.Fatal("missing line error")
			}
		} else {
			if err := os.WriteFile(path, []byte("external"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if il.AddSignature("abc", "test") == nil || il.Len() != 1 {
			t.Fatal("did not roll back")
		}
	}
}

func TestReadmeIgnoreRules(t *testing.T) {
	raw, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(raw), "#### `.vigilignore` Rules")
	if !ok {
		t.Fatal("missing ignore section")
	}
	_, body, _ := strings.Cut(section, "```text")
	rules, _, _ := strings.Cut(body, "```")
	path := filepath.Join(t.TempDir(), IgnoreFileName)
	if err := os.WriteFile(path, []byte(rules), 0600); err != nil {
		t.Fatal(err)
	}
	il, err := LoadIgnoreFile(path)
	if err != nil || !il.Matches(ErrorEvent{Signature: "9f4a21c8b7e103d2"}) || !il.Matches(ErrorEvent{Headline: "ECONNRESET at health"}) || !il.Matches(ErrorEvent{RawBlock: "deprecated warning"}) {
		t.Fatal("README examples", err)
	}
}
