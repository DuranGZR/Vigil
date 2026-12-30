package docker

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func buildMuxFrame(stream byte, payload string) []byte {
	header := make([]byte, 8)
	header[0] = stream // 1 = stdout, 2 = stderr
	binary.BigEndian.PutUint32(header[4:], uint32(len(payload)))
	return append(header, []byte(payload)...)
}

func TestGroupTargets(t *testing.T) {
	containers := []ContainerInfo{
		{ID: "1", Name: "solo-redis"},
		{ID: "2", Name: "shop-worker-1", ComposeProject: "shop", ComposeService: "worker"},
		{ID: "3", Name: "shop-api-1", ComposeProject: "shop", ComposeService: "api"},
		{ID: "4", Name: "alpha-db-1", ComposeProject: "alpha", ComposeService: "db"},
	}

	targets := GroupTargets(containers)
	if len(targets) != 3 {
		t.Fatalf("expected 3 targets, got %d", len(targets))
	}
	if targets[0].Kind != TargetKindCompose || targets[0].Name != "alpha" {
		t.Fatalf("targets[0] = %+v, want compose alpha", targets[0])
	}
	if targets[1].Kind != TargetKindCompose || targets[1].Name != "shop" {
		t.Fatalf("targets[1] = %+v, want compose shop", targets[1])
	}
	if targets[1].Containers[0].ComposeService != "api" || targets[1].Containers[1].ComposeService != "worker" {
		t.Fatalf("compose services not sorted: %+v", targets[1].Containers)
	}
	if targets[2].Kind != TargetKindContainer || targets[2].Name != "solo-redis" {
		t.Fatalf("targets[2] = %+v, want container solo-redis", targets[2])
	}
}

func TestResolveHostPath(t *testing.T) {
	mounts := []Mount{
		{Source: `C:\work\shop`, Destination: "/app"},
		{Source: `C:\work\shop\shared`, Destination: "/app/shared"},
	}

	got := ResolveHostPath(mounts, "/app/shared/types.ts", "")
	want := filepath.Join(`C:\work\shop\shared`, "types.ts")
	if got != want {
		t.Fatalf("longest mount match = %q, want %q", got, want)
	}

	fallback := ResolveHostPath(nil, "/app/src/orders.ts", `C:\fallback`)
	wantFallback := filepath.Join(`C:\fallback`, "src", "orders.ts")
	if fallback != wantFallback {
		t.Fatalf("fallback match = %q, want %q", fallback, wantFallback)
	}
}

func TestParseDockerLogLine(t *testing.T) {
	c := ContainerInfo{ID: "abc", Name: "api-1", ComposeService: "api"}
	parsed := ParseDockerLogLine("2026-12-30T09:00:01.500Z ERROR boom", c, "stderr")
	if parsed.Message != "ERROR boom" {
		t.Fatalf("Message = %q, want 'ERROR boom'", parsed.Message)
	}
	if parsed.Service != "api" || parsed.Stream != "stderr" {
		t.Fatalf("unexpected metadata: %+v", parsed)
	}
	if parsed.Timestamp.Year() != 2026 || parsed.Timestamp.Month() != time.December {
		t.Fatalf("unexpected timestamp: %v", parsed.Timestamp)
	}

	raw := ParseDockerLogLine("plain message without ts", c, "stdout")
	if raw.Message != "plain message without ts" {
		t.Fatalf("raw Message = %q", raw.Message)
	}
}

func TestDemuxStreamTTYAndMultiplexed(t *testing.T) {
	c := ContainerInfo{ID: "c1", Name: "api", ComposeService: "api"}

	// TTY raw stream.
	ttyOut := make(chan LogLine, 10)
	if err := DemuxStream(context.Background(), strings.NewReader("2026-12-30T09:00:00Z hello\nworld\n"), true, c, ttyOut); err != nil {
		t.Fatalf("TTY DemuxStream failed: %v", err)
	}
	close(ttyOut)
	var ttyLines []LogLine
	for l := range ttyOut {
		ttyLines = append(ttyLines, l)
	}
	if len(ttyLines) != 2 || ttyLines[0].Stream != "stdout" || ttyLines[1].Message != "world" {
		t.Fatalf("unexpected TTY lines: %+v", ttyLines)
	}

	// Non-TTY multiplexed stream (Docker 8-byte headers).
	var mux bytes.Buffer
	mux.Write(buildMuxFrame(1, "2026-12-30T09:00:01Z INFO started\n"))
	mux.Write(buildMuxFrame(2, "2026-12-30T09:00:02Z ERROR failed\n"))

	muxOut := make(chan LogLine, 10)
	if err := DemuxStream(context.Background(), &mux, false, c, muxOut); err != nil {
		t.Fatalf("Mux DemuxStream failed: %v", err)
	}
	close(muxOut)

	var gotStdout, gotStderr bool
	for l := range muxOut {
		if l.Stream == "stdout" && l.Message == "INFO started" {
			gotStdout = true
		}
		if l.Stream == "stderr" && l.Message == "ERROR failed" {
			gotStderr = true
		}
	}
	if !gotStdout || !gotStderr {
		t.Fatalf("missing demuxed stream: stdout=%t stderr=%t", gotStdout, gotStderr)
	}
}

func TestFanInLogsMultiContainerAndCancel(t *testing.T) {
	fake := &FakeReader{
		Logs: map[string][]LogLine{
			"a": {{ContainerID: "a", Service: "api", Message: "from api"}},
			"b": {{ContainerID: "b", Service: "worker", Message: "from worker"}},
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	lines, errs := FanInLogs(ctx, fake, []ContainerInfo{
		{ID: "a", Name: "api"},
		{ID: "b", Name: "worker"},
	}, LogOptions{Follow: true})

	seen := make(map[string]bool)
	for l := range lines {
		seen[l.Message] = true
	}
	for err := range errs {
		t.Fatalf("unexpected FanInLogs error: %v", err)
	}
	if !seen["from api"] || !seen["from worker"] {
		t.Fatalf("expected lines from both containers, got %+v", seen)
	}
}

func TestParseDockerStatsJSONAndRestart(t *testing.T) {
	payload := []byte(`{
		"read": "2026-12-30T10:00:00Z",
		"cpu_stats": {
			"cpu_usage": {"total_usage": 200000000, "percpu_usage": [100, 100]},
			"system_cpu_usage": 2000000000,
			"online_cpus": 2
		},
		"precpu_stats": {
			"cpu_usage": {"total_usage": 100000000},
			"system_cpu_usage": 1000000000
		},
		"memory_stats": {
			"usage": 524288000,
			"limit": 1048576000,
			"stats": {"inactive_file": 104857600}
		},
		"pids_stats": {"current": 14}
	}`)

	st, err := ParseDockerStatsJSON(payload, "c1", "api")
	if err != nil {
		t.Fatalf("ParseDockerStatsJSON failed: %v", err)
	}
	if st.CPUPercent < 19.9 || st.CPUPercent > 20.1 {
		t.Fatalf("CPUPercent = %.2f, want ~20.0", st.CPUPercent)
	}
	if st.MemPercent < 39.9 || st.MemPercent > 40.1 {
		t.Fatalf("MemPercent = %.2f, want ~40.0 (cache-adjusted)", st.MemPercent)
	}
	if st.PIDs != 14 {
		t.Fatalf("PIDs = %d, want 14", st.PIDs)
	}

	fake := &FakeReader{}
	if err := fake.RestartContainer(context.Background(), "c1", 5); err != nil {
		t.Fatalf("RestartContainer failed: %v", err)
	}
	if len(fake.Restarted) != 1 || fake.Restarted[0] != "c1" {
		t.Fatalf("expected c1 recorded in Restarted, got %v", fake.Restarted)
	}
}

func TestCloseOnCancelUnblocksDemuxStream(t *testing.T) {
	pr, pw := io.Pipe()
	defer func() { _ = pw.Close() }()

	ctx, cancel := context.WithCancel(context.Background())
	stopClose := CloseOnCancel(ctx, pr)
	defer stopClose()

	done := make(chan error, 1)
	go func() {
		out := make(chan LogLine, 4)
		done <- DemuxStream(ctx, pr, false, ContainerInfo{ID: "silent", Name: "silent"}, out)
	}()

	time.Sleep(25 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("DemuxStream stayed blocked after context cancellation")
	}
}

func TestNormalizeMountSourceWindows(t *testing.T) {
	cases := []struct {
		src  string
		goos string
		want string
	}{
		{src: "/run/desktop/mnt/host/c/Projects/app", goos: "windows", want: `C:\Projects\app`},
		{src: "/host_mnt/d/work/svc", goos: "windows", want: `D:\work\svc`},
		{src: "/mnt/c/repo", goos: "windows", want: `C:\repo`},
		{src: "/host_mnt/c", goos: "windows", want: `C:\`},
		{src: `C:\Projects\app`, goos: "windows", want: `C:\Projects\app`},
		{src: "/run/desktop/mnt/host/c/Projects/app", goos: "linux", want: "/run/desktop/mnt/host/c/Projects/app"},
	}

	for _, tc := range cases {
		if got := normalizeMountSource(tc.src, tc.goos); got != tc.want {
			t.Errorf("normalizeMountSource(%q, %q) = %q, want %q", tc.src, tc.goos, got, tc.want)
		}
	}

	if runtime.GOOS == "windows" {
		got := ResolveHostPath([]Mount{{Source: "/host_mnt/c/Projects/app", Destination: "/app"}}, "/app/src/main.go", "")
		want := `C:\Projects\app\src\main.go`
		if got != want {
			t.Fatalf("ResolveHostPath WSL mount = %q, want %q", got, want)
		}
	}
}

func TestOversizedMuxLineReportsError(t *testing.T) {
	data := buildMuxFrame(2, strings.Repeat("x", maxScanLineBytes+1)+"\n")
	if err := DemuxStream(t.Context(), bytes.NewReader(data), false, ContainerInfo{}, make(chan LogLine, 1)); err == nil {
		t.Fatal("missing scanner error")
	}
}
