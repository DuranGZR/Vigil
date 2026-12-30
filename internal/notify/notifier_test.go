package notify

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeSender struct {
	mu     sync.Mutex
	alerts []Alert
	err    error
	done   chan struct{}
}

func (f *fakeSender) Send(_ context.Context, a Alert) error {
	f.mu.Lock()
	f.alerts = append(f.alerts, a)
	err := f.err
	done := f.done
	f.mu.Unlock()
	if done != nil {
		select {
		case done <- struct{}{}:
		default:
		}
	}
	return err
}

func TestDispatcherMuteAndFailOpen(t *testing.T) {
	sender := &fakeSender{
		err:  errors.New("toast service down"),
		done: make(chan struct{}, 2),
	}
	d := NewDispatcher(true, false, sender)

	// Fail-open even when sender returns an error.
	d.Notify(Alert{Title: "vigil", Body: "error detected", Severity: "ERROR"})
	select {
	case <-sender.done:
	case <-time.After(time.Second):
		t.Fatal("expected async send to run")
	}

	// Mute suppresses alerts.
	if !d.ToggleMute() || !d.IsMuted() {
		t.Fatal("expected muted=true after ToggleMute")
	}
	d.Notify(Alert{Title: "vigil", Body: "suppressed"})
	time.Sleep(40 * time.Millisecond)

	sender.mu.Lock()
	count := len(sender.alerts)
	sender.mu.Unlock()
	if count != 1 {
		t.Fatalf("expected exactly 1 alert sent while second was muted, got %d", count)
	}
}

func TestEscapeXML(t *testing.T) {
	in := `<error msg="a & b" detail='x'>`
	got := EscapeXML(in)
	if strings.ContainsAny(got, `<>'"`) || !strings.Contains(got, "&amp;") {
		t.Fatalf("EscapeXML failed: %q", got)
	}
}

func TestDispatcherBellDefaultAndMute(t *testing.T) {
	d := NewDispatcher(false, true, &fakeSender{})
	if d.bellFn == nil {
		t.Fatal("expected NewDispatcher to initialize default bellFn")
	}

	calls := 0
	d.bellFn = func() { calls++ }
	d.Notify(Alert{Title: "vigil", Body: "boom"})
	if calls != 1 {
		t.Fatalf("expected bellFn to fire once, got %d", calls)
	}

	d.SetMuted(true)
	d.Notify(Alert{Title: "vigil", Body: "muted"})
	if calls != 1 {
		t.Fatalf("expected muted dispatcher not to ring bell, got %d", calls)
	}

	disabled := NewDispatcher(false, false, &fakeSender{})
	disabledCalls := 0
	disabled.bellFn = func() { disabledCalls++ }
	disabled.Notify(Alert{Title: "vigil", Body: "no bell"})
	if disabledCalls != 0 {
		t.Fatalf("expected disabled bell not to fire, got %d", disabledCalls)
	}
}
