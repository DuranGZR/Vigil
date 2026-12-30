package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/DuranGZR/Vigil/internal/docker"
)

func renderPickerView(m *AppModel) string {
	w := m.width
	if w < 60 {
		w = 80
	}
	h := m.height
	if h < 18 {
		h = 24
	}

	left := styleBrand.Render("◈ vigil") + styleDim.Render("  /  ") + styleMuted.Render("select target")
	right := styleMuted.Render(m.cfg.Model)
	if m.provider == nil {
		right = styleAmberText.Render("no API key") + styleDim.Render(" · ") + right
	}
	header := styleHeaderBar.Width(w).MaxWidth(w).MaxHeight(1).Render(joinLeftRight(left, right, w-2))

	boxOuterW := w - 4
	if boxOuterW > 88 {
		boxOuterW = 88
	}
	innerW := boxOuterW - 4
	var body strings.Builder

	body.WriteString(styleSectionTitle.Render("RUNNING TARGETS"))
	body.WriteString("\n")
	if m.sourceRoot != "" {
		body.WriteString(styleDim.Render(truncateRunes(m.sourceRoot, innerW)))
		body.WriteString("\n\n")
	} else {
		body.WriteString(styleDim.Render("pass --src <path> to enable code context & git_diff"))
		body.WriteString("\n\n")
	}

	if m.pickerErr != "" {
		body.WriteString(styleCrimsonText.Bold(true).Render("● docker unavailable"))
		body.WriteString("\n\n")
		body.WriteString(styleSecondary.Render(truncateRunes(m.pickerErr, innerW)))
		body.WriteString("\n\n")
		body.WriteString(styleDim.Render("start Docker Desktop, then press r to retry."))
	} else if len(m.targets) == 0 {
		body.WriteString(styleAmberText.Render("● no running containers found"))
		body.WriteString("\n")
		body.WriteString(styleDim.Render("start a container or compose stack, then press r to refresh."))
	} else {
		for i, tgt := range m.targets {
			body.WriteString(renderTargetRow(tgt, innerW, i == m.pickerIdx))
			if i < len(m.targets)-1 {
				body.WriteString("\n")
			}
		}
	}

	bodyHeight := h - 4
	boxInnerH := bodyHeight - 2
	if boxInnerH < 10 {
		boxInnerH = 10
	}
	if boxInnerH > 22 {
		boxInnerH = 22
	}

	box := panelStyle(boxOuterW, boxInnerH, true).Render(clampLines(body.String(), boxInnerH))
	centered := lipgloss.Place(w, bodyHeight, lipgloss.Center, lipgloss.Center, box)
	footer := renderFooterBar(w, pickerFooterItems)

	return clampLines(lipgloss.JoinVertical(lipgloss.Left, header, centered, footer), h)
}

func renderTargetRow(t docker.Target, width int, selected bool) string {
	bar := "  "
	if selected {
		bar = styleText.Render("▎ ")
	}

	kind := styleDim.Render("container")
	if t.Kind == docker.TargetKindCompose {
		kind = styleSecondary.Render("compose")
	}

	var detail string
	if t.Kind == docker.TargetKindCompose {
		svcs := make([]string, 0, len(t.Containers))
		for _, c := range t.Containers {
			if c.ComposeService != "" {
				svcs = append(svcs, c.ComposeService)
			} else {
				svcs = append(svcs, c.Name)
			}
		}
		detail = fmt.Sprintf("%d services · %s", len(svcs), strings.Join(svcs, ", "))
	} else if len(t.Containers) > 0 {
		c := t.Containers[0]
		detail = fmt.Sprintf("%s · %s", c.Image, c.Status)
	}

	line1 := fmt.Sprintf("%s%s  %s", bar, styleText.Bold(selected).Render(truncateDisplay(t.Name, width-16)), kind)
	line2 := "  " + styleDim.Render(truncateDisplay(detail, width-4))
	content := line1 + "\n" + line2

	st := lipgloss.NewStyle().Width(width)
	if selected {
		st = st.Background(colorSelected)
	}
	return st.Render(content)
}
