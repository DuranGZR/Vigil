//go:build windows

package notify

import (
	"context"
	"fmt"
	"os/exec"
	"syscall"
)

type windowsToastSender struct{}

func newPlatformSender() Sender {
	return &windowsToastSender{}
}

func (s *windowsToastSender) Send(ctx context.Context, alert Alert) error {
	title := EscapeXML(alert.Title)
	body := EscapeXML(alert.Body)

	// Use built-in PowerShell WinRT ToastNotificationManager with a well-known app ID
	// so no Start Menu shortcut registration is required.
	script := fmt.Sprintf(`
$ErrorActionPreference = 'Stop'
[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null
[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] | Out-Null
$xml = New-Object Windows.Data.Xml.Dom.XmlDocument
$xml.LoadXml('<toast><visual><binding template="ToastText02"><text id="1">%s</text><text id="2">%s</text></binding></visual></toast>')
$toast = New-Object Windows.UI.Notifications.ToastNotification $xml
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('Windows PowerShell').Show($toast)
`, escapePSString(title), escapePSString(body))

	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", script)
	hideCommandWindow(cmd)
	return cmd.Run()
}

func hideCommandWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

func escapePSString(s string) string {
	out := ""
	for _, r := range s {
		if r == '\'' {
			out += "''"
		} else {
			out += string(r)
		}
	}
	return out
}
