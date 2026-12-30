package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func renderFooterBar(width int, items [][2]string) string {
	maxW := width - 2
	if maxW < 0 {
		maxW = 0
	}
	parts := make([]string, 0, len(items))
	sep := styleDim.Render("  ")
	sepW := lipgloss.Width(sep)
	used := 0
	for _, it := range items {
		seg := styleFooterKey.Render(it[0]) + " " + styleFooterDesc.Render(it[1])
		segW := lipgloss.Width(seg)
		addW := segW
		if len(parts) > 0 {
			addW += sepW
		}
		if len(parts) > 0 && used+addW > maxW {
			break
		}
		parts = append(parts, seg)
		used += addW
	}
	line := strings.Join(parts, sep)
	return styleHeaderBar.Width(width).MaxWidth(width).MaxHeight(1).Render(line)
}

var pickerFooterItems = [][2]string{
	{"↑/↓", "select"},
	{"enter", "watch"},
	{"/", "find"}, {"s", "source"}, {"r", "refresh"},
	{"q", "quit"},
}

var cockpitFooterItems = [][2]string{
	{"↑/↓", "scroll"},
	{"←/→", "pan"},
	{"tab", "pane"},
	{"z", "zoom"},
	{"y/Y", "prompt"},
	{"d/U", "remove/undo"}, {"x", "cancel AI"},
	{"u", "muted"},
	{"s", "svc"},
	{"l", "logs"},
	{"o", "open"},
	{"H", "help"},
	{"q", "quit"},
}

var helpFooterItems = [][2]string{
	{"H/f1/esc", "close"},
	{"q", "quit"},
}

var ignoreManagerFooterItems = [][2]string{
	{"↑/↓", "select"},
	{"enter/d", "unmute"},
	{"D", "clear all"},
	{"u/esc", "back"},
	{"q", "quit"},
}

var promptPreviewFooterItems = [][2]string{
	{"↑/↓", "scroll"},
	{"←/→", "pan"},
	{"z", "zoom"},
	{"y", "copy full"},
	{"Y", "copy compact"},
	{"p/esc", "back"},
	{"q", "quit"},
}
