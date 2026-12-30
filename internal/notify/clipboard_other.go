//go:build !windows

package notify

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

func copyToSystemClipboard(ctx context.Context, text string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.CommandContext(ctx, "pbcopy")
	default:
		if _, err := exec.LookPath("wl-copy"); err == nil {
			cmd = exec.CommandContext(ctx, "wl-copy")
		} else if _, err := exec.LookPath("xclip"); err == nil {
			cmd = exec.CommandContext(ctx, "xclip", "-selection", "clipboard")
		} else {
			return fmt.Errorf("no clipboard utility found (install wl-copy or xclip)")
		}
	}

	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}
