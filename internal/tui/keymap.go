package tui

import "strings"

func renderFooterBar(width int, items [][2]string) string {
	parts := make([]string, 0, len(items))
	for _, it := range items {
		parts = append(parts, styleFooterKey.Render(it[0])+" "+styleFooterDesc.Render(it[1]))
	}
	sep := styleDim.Render("  ")
	line := strings.Join(parts, sep)
	return styleHeaderBar.Width(width).Render(line)
}

var pickerFooterItems = [][2]string{
	{"↑/↓", "select"},
	{"enter", "watch"},
	{"r", "refresh"},
	{"q", "quit"},
}

var cockpitFooterItems = [][2]string{
	{"↑/↓", "incident"},
	{"y/Y", "prompt"},
	{"p", "preview"},
	{"?", "ask"},
	{"/", "filter"},
	{"i", "ignore"},
	{"R", "restart"},
	{"c", "switch"},
	{"m", "mute"},
	{"q", "quit"},
}

var promptPreviewFooterItems = [][2]string{
	{"↑/↓", "scroll"},
	{"y", "copy full"},
	{"Y", "copy compact"},
	{"p/esc", "back"},
	{"q", "quit"},
}
