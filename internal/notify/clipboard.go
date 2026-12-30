package notify

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// Clipboard writes text to the host system clipboard.
type Clipboard interface {
	Copy(ctx context.Context, text string) error
}

// SystemClipboard copies UTF-8 text using the native OS clipboard utility.
type SystemClipboard struct{}

// NewSystemClipboard returns a Clipboard backed by OS tools.
func NewSystemClipboard() Clipboard {
	return SystemClipboard{}
}

// Copy writes text into the system clipboard preserving UTF-8 characters.
func (SystemClipboard) Copy(ctx context.Context, text string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		// Read stdin as UTF-8 explicitly so Turkish characters copy without mojibake.
		psCmd := "[Console]::InputEncoding = [System.Text.UTF8Encoding]::new($false); $t = [Console]::In.ReadToEnd(); Set-Clipboard -Value $t"
		cmd = exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", psCmd)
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
	hideCommandWindow(cmd)
	return cmd.Run()
}
