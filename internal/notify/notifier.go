package notify

import (
	"context"
	"os"
	"strings"
	"sync"
	"time"
)

const defaultNotifyTimeout = 3 * time.Second

// Alert describes a desktop notification emitted when vigil detects a new error or diagnosis.
type Alert struct {
	Title    string
	Body     string
	Severity string
}

// Sender delivers an Alert to the host notification mechanism.
type Sender interface {
	Send(ctx context.Context, alert Alert) error
}

// Dispatcher coordinates fail-open desktop toast notifications and optional terminal bells.
type Dispatcher struct {
	mu           sync.RWMutex
	sender       Sender
	toastEnabled bool
	bellEnabled  bool
	muted        bool
	timeout      time.Duration
	bellFn       func()
}

// NewDispatcher creates a Dispatcher. If sender is nil, the platform default sender is used.
func NewDispatcher(toastEnabled, bellEnabled bool, sender Sender) *Dispatcher {
	if sender == nil {
		sender = newPlatformSender()
	}
	return &Dispatcher{
		sender:       sender,
		toastEnabled: toastEnabled,
		bellEnabled:  bellEnabled,
		timeout:      defaultNotifyTimeout,
		bellFn:       defaultBell,
	}
}

func defaultBell() {
	_, _ = os.Stderr.WriteString("\a")
}

// SetMuted toggles whether outgoing alerts are suppressed.
func (d *Dispatcher) SetMuted(muted bool) {
	d.mu.Lock()
	d.muted = muted
	d.mu.Unlock()
}

// IsMuted reports whether outgoing alerts are currently suppressed.
func (d *Dispatcher) IsMuted() bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.muted
}

// ToggleMute flips the mute state and returns the new value.
func (d *Dispatcher) ToggleMute() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.muted = !d.muted
	return d.muted
}

// Notify dispatches an alert asynchronously in a fail-open manner.
// Notification failures are silently ignored so they never disrupt monitoring.
func (d *Dispatcher) Notify(alert Alert) {
	d.mu.RLock()
	muted := d.muted
	toast := d.toastEnabled
	bell := d.bellEnabled
	sender := d.sender
	timeout := d.timeout
	bellFn := d.bellFn
	d.mu.RUnlock()

	if muted {
		return
	}

	if bell && bellFn != nil {
		bellFn()
	}

	if !toast || sender == nil {
		return
	}

	alert.Title = truncateText(strings.TrimSpace(alert.Title), 120)
	alert.Body = truncateText(strings.TrimSpace(alert.Body), 240)
	if alert.Title == "" && alert.Body == "" {
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		_ = sender.Send(ctx, alert)
	}()
}

// EscapeXML escapes special XML characters for safe Windows Toast payload interpolation.
func EscapeXML(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	)
	return r.Replace(s)
}

func truncateText(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen-1]) + "…"
}
