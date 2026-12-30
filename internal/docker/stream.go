package docker

import (
	"bufio"
	"context"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/pkg/stdcopy"
)

const maxScanLineBytes = 1024 * 1024 // 1 MiB

// ParseDockerLogLine splits an optional leading RFC3339Nano timestamp emitted by Docker logs.
func ParseDockerLogLine(raw string, c ContainerInfo, streamName string) LogLine {
	line := strings.TrimRight(raw, "\r\n")
	service := c.ComposeService
	if service == "" {
		service = c.Name
	}

	ts := time.Now()
	msg := line
	if idx := strings.IndexByte(line, ' '); idx > 0 {
		if parsed, err := time.Parse(time.RFC3339Nano, line[:idx]); err == nil {
			ts = parsed
			msg = line[idx+1:]
		}
	}

	return LogLine{
		ContainerID:   c.ID,
		ContainerName: c.Name,
		Service:       service,
		Stream:        streamName,
		Timestamp:     ts,
		Message:       msg,
	}
}

// CloseOnCancel closes c immediately when ctx is canceled and returns a stop function
// that should be deferred so the watcher goroutine exits when normal reading finishes.
func CloseOnCancel(ctx context.Context, c io.Closer) func() {
	done := make(chan struct{})
	var once sync.Once
	go func() {
		select {
		case <-ctx.Done():
			_ = c.Close()
		case <-done:
		}
	}()
	return func() {
		once.Do(func() { close(done) })
	}
}

// DemuxStream reads either a raw TTY stream or a Docker 8-byte multiplexed stdout/stderr stream.
func DemuxStream(ctx context.Context, r io.Reader, isTTY bool, c ContainerInfo, out chan<- LogLine) error {
	if isTTY {
		return scanStream(ctx, r, c, "stdout", out)
	}

	outR, outW := io.Pipe()
	errR, errW := io.Pipe()

	var stdoutErr, stderrErr error
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		stdoutErr = scanStream(ctx, outR, c, "stdout", out)
		_ = outR.Close()
	}()
	go func() {
		defer wg.Done()
		stderrErr = scanStream(ctx, errR, c, "stderr", out)
		_ = errR.Close()
	}()

	_, copyErr := stdcopy.StdCopy(outW, errW, r)
	_ = outW.Close()
	_ = errW.Close()
	wg.Wait()

	if stdoutErr != nil {
		return stdoutErr
	}
	if stderrErr != nil {
		return stderrErr
	}
	if copyErr != nil && copyErr != io.EOF {
		return copyErr
	}
	return nil
}

func scanStream(ctx context.Context, r io.Reader, c ContainerInfo, streamName string, out chan<- LogLine) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), maxScanLineBytes)

	for sc.Scan() {
		parsed := ParseDockerLogLine(sc.Text(), c, streamName)
		select {
		case out <- parsed:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return sc.Err()
}

// FanInLogs merges live log streams from multiple containers into one channel until ctx is canceled.
func FanInLogs(ctx context.Context, reader Reader, containers []ContainerInfo, opts LogOptions) (<-chan LogLine, <-chan error) {
	out := make(chan LogLine, 256)
	errCh := make(chan error, len(containers))

	var wg sync.WaitGroup
	for _, c := range containers {
		wg.Add(1)
		go func(info ContainerInfo) {
			defer wg.Done()
			lines, errs := reader.StreamLogs(ctx, info.ID, opts)
			for lines != nil || errs != nil {
				select {
				case <-ctx.Done():
					return
				case l, ok := <-lines:
					if !ok {
						lines = nil
						continue
					}
					select {
					case out <- l:
					case <-ctx.Done():
						return
					}
				case err, ok := <-errs:
					if !ok {
						errs = nil
						continue
					}
					if err != nil {
						select {
						case errCh <- err:
						default:
						}
					}
				}
			}
		}(c)
	}

	go func() {
		wg.Wait()
		close(out)
		close(errCh)
	}()

	return out, errCh
}
