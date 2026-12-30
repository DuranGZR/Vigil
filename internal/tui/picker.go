package tui

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/DuranGZR/Vigil/internal/detect"
	"github.com/DuranGZR/Vigil/internal/docker"
	"github.com/DuranGZR/Vigil/internal/history"
)

func renderPickerView(m *AppModel) string {
	w, h := m.width, m.height
	left := styleBrand.Render("◈ vigil") + styleDim.Render("  /  ") + styleMuted.Render("select target")
	right := styleMuted.Render(m.cfg.Model)
	if m.provider == nil {
		right = styleAmberText.Render("monitoring only · AI off") + styleDim.Render(" · ") + right
	}
	header := styleHeaderBar.Width(w).MaxWidth(w).MaxHeight(1).Render(joinLeftRight(left, right, w-2))

	boxOuterW := w - 4
	if boxOuterW > 88 {
		boxOuterW = 88
	}
	innerW := boxOuterW - 4
	var body strings.Builder

	title := "RUNNING TARGETS"
	if len(m.targets) > 0 {
		title += fmt.Sprintf("  %d/%d", m.pickerIdx+1, len(m.targets))
	}
	if m.searching || m.search != "" {
		title += "  /" + m.search
	}
	body.WriteString(styleSectionTitle.Render(truncateDisplay(title, innerW)) + "\n")
	src := m.configuredRoot
	if m.logsOnly || src == "" {
		src = "Docker only · no source or history"
	}
	body.WriteString(styleDim.Render(truncateDisplay(src, innerW)) + "\n")
	mode := "history off"
	if m.readOnly {
		mode = "read-only"
	} else if m.cfg.HistoryEnabled && !m.logsOnly && m.configuredRoot != "" {
		mode = "history on"
	}
	if u, err := url.Parse(m.cfg.BaseURL); err == nil && m.provider != nil {
		mode += " · " + u.Host
		if m.cfg.KeySource != "" {
			mode += " · key from " + m.cfg.KeySource
		}
	}
	body.WriteString(styleSecondary.Render(truncateDisplay(mode, innerW)) + "\n")
	note := m.pickerNote
	if m.ignoreErr != nil && !m.logsOnly {
		note = m.ignoreErr.Error()
	}
	body.WriteString(styleAmberText.Render(truncateDisplay(note, innerW)) + "\n")
	_, start, rows := m.pickerWindow()
	if m.loading {
		body.WriteString("Connecting to Docker…")
	} else if m.search != "" && len(m.targets) == 0 {
		body.WriteString("No matches · Esc clears search")
	} else if m.pickerErr != "" {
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
		for i := start; i < min(start+rows, len(m.targets)); i++ {
			tgt := m.targets[i]
			body.WriteString(renderTargetRow(tgt, innerW, i == m.pickerIdx))
			if i < len(m.targets)-1 {
				body.WriteString("\n")
			}
		}
	}

	bodyHeight := h - 4
	boxInnerH := min(22, bodyHeight-2)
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

func (m *AppModel) pickerWindow() (top, start, rows int) {
	body := m.height - 4
	box := min(22, body-2)
	rows = max(1, (box-4)/2)
	return 1 + (body-box-2)/2 + 5, max(0, m.pickerIdx-rows+1), rows
}

func (m *AppModel) filterTargets() {
	m.targets = nil
	for _, t := range m.allTargets {
		if strings.Contains(strings.ToLower(t.Name), strings.ToLower(m.search)) {
			m.targets = append(m.targets, t)
		}
	}
	if m.pickerIdx >= len(m.targets) {
		m.pickerIdx = 0
	}
}

func (m *AppModel) pick(t docker.Target) tea.Cmd {
	if m.loading {
		return nil
	}
	if m.logsOnly {
		m.sourceRoot = ""
		m.ignoreErr = nil
		m.historyStore = nil
		m.ignoreList = detect.NewIgnoreList("")
	} else if m.configuredRoot != "" {
		m.sourceRoot = m.configuredRoot
		m.ignoreList, m.ignoreErr = detect.LoadIgnoreFile(filepath.Join(m.sourceRoot, detect.IgnoreFileName))
		if m.cfg.HistoryEnabled && !m.readOnly {
			m.historyStore = history.NewStore(m.sourceRoot)
		}
	}
	return m.attachTarget(t)
}
