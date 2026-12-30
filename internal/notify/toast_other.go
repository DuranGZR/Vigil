//go:build !windows

package notify

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
)

type unixToastSender struct{}

func newPlatformSender() Sender {
	return &unixToastSender{}
}

func (s *unixToastSender) Send(ctx context.Context, alert Alert) error {
	switch runtime.GOOS {
	case "darwin":
		script := fmt.Sprintf(`display notification %q with title %q`, alert.Body, alert.Title)
		return exec.CommandContext(ctx, "osascript", "-e", script).Run()
	default:
		if _, err := exec.LookPath("notify-send"); err != nil {
			return err
		}
		return exec.CommandContext(ctx, "notify-send", alert.Title, alert.Body).Run()
	}
}

func hideCommandWindow(_ *exec.Cmd) {}
