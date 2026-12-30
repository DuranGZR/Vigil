package docker

import (
	"context"
	"fmt"
	"sync"
)

// FakeReader is a deterministic in-memory Reader implementation for offline tests.
type FakeReader struct {
	mu         sync.Mutex
	PingErr    error
	Targets    []Target
	Containers map[string]ContainerInfo
	Stats      map[string]ContainerStats
	Logs       map[string][]LogLine
	Events     []LifecycleEvent
	Restarted  []string
	RestartErr error
}

// Ping returns PingErr.
func (f *FakeReader) Ping(context.Context) error {
	return f.PingErr
}

// ListTargets returns configured Targets.
func (f *FakeReader) ListTargets(context.Context) ([]Target, error) {
	return f.Targets, nil
}

// InspectContainer looks up id in Containers.
func (f *FakeReader) InspectContainer(_ context.Context, id string) (ContainerInfo, error) {
	if c, ok := f.Containers[id]; ok {
		return c, nil
	}
	return ContainerInfo{}, fmt.Errorf("container %q not found", id)
}

// ContainerStats returns preconfigured stats for id.
func (f *FakeReader) ContainerStats(_ context.Context, id string) (ContainerStats, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if st, ok := f.Stats[id]; ok {
		return st, nil
	}
	return ContainerStats{ContainerID: id}, nil
}

// RestartContainer records id in Restarted and returns RestartErr.
func (f *FakeReader) RestartContainer(_ context.Context, id string, _ int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Restarted = append(f.Restarted, id)
	return f.RestartErr
}

// StreamLogs emits preconfigured lines for id and closes both channels cleanly.
func (f *FakeReader) StreamLogs(ctx context.Context, id string, _ LogOptions) (<-chan LogLine, <-chan error) {
	out := make(chan LogLine, len(f.Logs[id]))
	errCh := make(chan error, 1)

	go func() {
		defer close(out)
		defer close(errCh)
		for _, l := range f.Logs[id] {
			select {
			case out <- l:
			case <-ctx.Done():
				return
			}
		}
	}()

	return out, errCh
}

// FetchLogs returns preconfigured lines for id.
func (f *FakeReader) FetchLogs(_ context.Context, id string, _ LogOptions) ([]LogLine, error) {
	lines := f.Logs[id]
	out := make([]LogLine, len(lines))
	copy(out, lines)
	return out, nil
}

// WatchEvents emits preconfigured Events and closes cleanly.
func (f *FakeReader) WatchEvents(ctx context.Context, _ []string) (<-chan LifecycleEvent, <-chan error) {
	out := make(chan LifecycleEvent, len(f.Events))
	errCh := make(chan error, 1)

	go func() {
		defer close(out)
		defer close(errCh)
		for _, ev := range f.Events {
			select {
			case out <- ev:
			case <-ctx.Done():
				return
			}
		}
	}()

	return out, errCh
}

// Close is a no-op for FakeReader.
func (f *FakeReader) Close() error {
	return nil
}
