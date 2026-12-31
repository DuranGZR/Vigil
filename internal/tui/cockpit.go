package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/DuranGZR/Vigil/internal/agent"
	"github.com/DuranGZR/Vigil/internal/detect"
)

type cockpitLayout struct {
	w           int
	h           int
	bodyH       int
	leftOuterW  int
	rightOuterW int
	incOuterH   int
	logOuterH   int
	zoomed      bool
	focused     paneKind
}

func computeCockpitLayout(m *AppModel) cockpitLayout {
	w, h := m.width, m.height
	bodyH := h - 2
	if bodyH < 12 {
		bodyH = 12
	}

	leftPct := m.leftSplitPct
	if leftPct == 0 {
		leftPct = 38
	}
	leftPct = clampInt(leftPct, 22, 75)
	leftOuterW := w * leftPct / 100
	if leftOuterW < 28 {
		leftOuterW = 28
	}
	if leftOuterW > w-28 {
		leftOuterW = w - 28
	}
	rightOuterW := w - leftOuterW

	incPct := m.incSplitPct
	if incPct == 0 {
		incPct = 56
	}
	incPct = clampInt(incPct, 20, 80)
	incOuterH := bodyH * incPct / 100
	if incOuterH < 6 {
		incOuterH = 6
	}
	if incOuterH > bodyH-6 {
		incOuterH = bodyH - 6
	}
	logOuterH := bodyH - incOuterH

	return cockpitLayout{
		w:           w,
		h:           h,
		bodyH:       bodyH,
		leftOuterW:  leftOuterW,
		rightOuterW: rightOuterW,
		incOuterH:   incOuterH,
		logOuterH:   logOuterH,
		zoomed:      m.zoomed,
		focused:     m.focusedPane,
	}
}

func (lay cockpitLayout) paneAt(x, y int) paneKind {
	if lay.zoomed {
		return lay.focused
	}
	if x >= lay.leftOuterW {
		return paneDiagnosis
	}
	if y >= 1+lay.incOuterH {
		return paneStream
	}
	return paneIncidents
}

func paneBorderColor(m *AppModel, pane paneKind) lipgloss.Color {
	if m.dragging == dragVertical {
		return colorBorderDrag
	}
	if m.dragging == dragHorizontal && (pane == paneIncidents || pane == paneStream) {
		return colorBorderDrag
	}
	if m.focusedPane == pane {
		return colorBorderAct
	}
	return colorBorder
}

func incidentWindowStart(visible []int, selectedIdx int, innerH int, filterOpen bool) int {
	maxRows := (innerH - 2) / 4
	if filterOpen {
		maxRows = (innerH - 4) / 4
	}
	if maxRows < 1 {
		maxRows = 1
	}
	selPos := 0
	for pos, realIdx := range visible {
		if realIdx == selectedIdx {
			selPos = pos
			break
		}
	}
	start := 0
	if selPos >= maxRows {
		start = selPos - maxRows + 1
	}
	return start
}

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func panelTitleStyle(focused bool) lipgloss.Style {
	if focused {
		return styleText.Bold(true)
	}
	return styleSectionTitle
}

func renderCockpitView(m *AppModel) string {
	lay := computeCockpitLayout(m)

	header := renderCockpitHeader(m, lay.w)
	footerItems := cockpitFooterItems
	if m.helpOpen {
		footerItems = helpFooterItems
	} else if m.ignoreManagerOpen {
		footerItems = ignoreManagerFooterItems
	} else if m.promptPreviewOpen {
		footerItems = promptPreviewFooterItems
	}
	footer := renderFooterBar(lay.w, footerItems)

	var mainRow string
	if m.zoomed {
		switch m.focusedPane {
		case paneStream:
			mainRow = renderLiveLogPanel(m, lay.w, lay.bodyH)
		case paneDiagnosis:
			mainRow = renderDiagnosisPanel(m, lay.w, lay.bodyH)
		default:
			mainRow = renderIncidentsPanel(m, lay.w, lay.bodyH)
		}
	} else {
		incPanel := renderIncidentsPanel(m, lay.leftOuterW, lay.incOuterH)
		logPanel := renderLiveLogPanel(m, lay.leftOuterW, lay.logOuterH)
		leftCol := lipgloss.JoinVertical(lipgloss.Left, incPanel, logPanel)

		rightPanel := renderDiagnosisPanel(m, lay.rightOuterW, lay.bodyH)
		mainRow = lipgloss.JoinHorizontal(lipgloss.Top, leftCol, rightPanel)
	}

	return clampLines(lipgloss.JoinVertical(lipgloss.Left, header, mainRow, footer), lay.h)
}

func renderCockpitHeader(m *AppModel, width int) string {
	targetName := "detached"
	if m.activeTarget != nil {
		targetName = m.activeTarget.Name
	}

	var status string
	failed := 0
	for _, s := range m.streams {
		if s.failed {
			failed++
		}
	}
	switch {
	case m.streamErr != "":
		status = styleAmberText.Render("events reconnecting")
	case failed > 0:
		status = styleAmberText.Render(fmt.Sprintf("%d/%d live · retrying", len(m.streams)-failed, len(m.streams)))
	case m.analyzingCount > 0:
		frame := spinnerFrames[m.spinnerIdx%len(spinnerFrames)]
		label := "analyzing"
		if !m.analyzingSince.IsZero() {
			label = fmt.Sprintf("analyzing %.1fs", time.Since(m.analyzingSince).Seconds())
		}
		status = styleAmberText.Render(frame) + " " + styleSecondary.Render(label)
	case m.activeTarget != nil:
		status = styleEmeraldText.Render("●") + " " + styleSecondary.Render("watching")
	default:
		status = styleDim.Render("● idle")
	}

	left := styleBrand.Render("◈ vigil") +
		styleDim.Render("  /  ") +
		styleText.Render(targetName) +
		styleDim.Render("   ") +
		status

	if m.readOnly {
		left += styleDim.Render("  [read-only]")
	}

	if m.confirmRestartTarget != "" {
		prompt := "Restart " + truncateDisplay(m.confirmRestartTarget, width-25) + "? y/n"
		return styleHeaderBar.Width(width).MaxWidth(width).MaxHeight(1).Render(styleAmberText.Render(prompt))
	}
	if m.confirmClear {
		return styleHeaderBar.Width(width).Render("Clear all mute rules? y/n")
	}
	if m.ignoreErr != nil && m.flashMsg == "" {
		left += styleAmberText.Render("  " + truncateDisplay(m.ignoreErr.Error(), width/2))
	} else if m.flashMsg != "" {
		msg := truncateDisplay(m.flashMsg, max(20, width-lipgloss.Width(left)-7))
		if m.flashIsErr {
			left += styleDim.Render("   ") + styleCrimsonSoft.Render("▲ "+msg)
		} else {
			left += styleDim.Render("   ") + styleEmeraldText.Render("✓ "+msg)
		}
	} else if m.provider == nil {
		left += styleDim.Render("   ") + styleAmberText.Render("AI off · no API key")
	} else if m.filterQuery != "" {
		left += styleDim.Render("   ") + styleSecondary.Render("filter: "+truncateDisplay(m.filterQuery, 18))
	} else if m.notifier != nil && m.notifier.IsMuted() {
		left += styleDim.Render("   ") + styleAmberText.Render("muted")
	}

	parts := []string{}
	if len(m.containerUp) > 1 {
		upCount := 0
		for _, up := range m.containerUp {
			if up {
				upCount++
			}
		}
		label := fmt.Sprintf("%d/%d up", upCount, len(m.containerUp))
		if upCount < len(m.containerUp) {
			parts = append(parts, styleAmberText.Bold(true).Render(label))
		} else {
			parts = append(parts, styleMuted.Render(label))
		}
	}
	if res := formatResourceSummary(m); res != "" {
		parts = append(parts, res)
	}
	tokens := m.totalTokens
	active := 0
	for _, inc := range m.incidents {
		tokens += inc.liveTokens()
		if !inc.replaced && !inc.recovered {
			active++
		}
	}
	usage := strconv.Itoa(tokens)
	if m.usageUnknown {
		usage += "+"
		if tokens == 0 {
			usage = "?"
		}
	}
	parts = append(parts,
		styleMuted.Render(strconv.Itoa(m.linesSeen)+" lines"),
		styleText.Render(strconv.Itoa(active))+styleMuted.Render(" errs"),
		styleMuted.Render(usage+" tok"),
	)
	sep := styleDim.Render(" · ")
	metrics := strings.Join(parts, sep)
	withModel := metrics + sep + styleDim.Render(m.cfg.Model)
	innerHeaderW := width - 2
	if lipgloss.Width(left)+lipgloss.Width(withModel)+2 <= innerHeaderW {
		metrics = withModel
	} else if lipgloss.Width(left)+lipgloss.Width(metrics)+2 > innerHeaderW {
		metrics = ""
	}

	content := left
	if metrics != "" {
		content = joinLeftRight(left, metrics, innerHeaderW)
	}
	return styleHeaderBar.Width(width).MaxWidth(width).MaxHeight(1).Render(content)
}

func formatResourceSummary(m *AppModel) string {
	if len(m.statsByID) == 0 {
		return ""
	}
	var totalCPU float64
	var maxMem float64
	for _, st := range m.statsByID {
		if !st.Timestamp.IsZero() && time.Since(st.Timestamp) > 15*time.Second {
			return "stats stale"
		}
		totalCPU += st.CPUPercent
		if st.MemPercent > maxMem {
			maxMem = st.MemPercent
		}
	}
	cpuText := styleMuted.Render(fmt.Sprintf("cpu %.1f%%", totalCPU))
	memRaw := fmt.Sprintf("mem %.0f%%", maxMem)
	var memText string
	switch {
	case maxMem >= 92:
		memText = styleCrimsonText.Bold(true).Render(memRaw)
	case maxMem >= 85:
		memText = styleAmberText.Render(memRaw)
	default:
		memText = styleMuted.Render(memRaw)
	}
	return cpuText + styleDim.Render("  ") + memText
}

func renderIncidentsPanel(m *AppModel, outerW, outerH int) string {
	innerW := outerW - 4
	innerH := outerH - 2
	if innerH < 3 {
		innerH = 3
	}

	borderColor := paneBorderColor(m, paneIncidents)
	var b strings.Builder
	visible := m.filteredIncidentIndices()
	countLabel := fmt.Sprintf("  %d", len(visible))
	if m.filterQuery != "" {
		countLabel = fmt.Sprintf("  %d/%d", len(visible), len(m.incidents))
	}
	mutedCount := 0
	if m.ignoreList != nil {
		mutedCount = m.ignoreList.Len()
	}
	title := panelTitleStyle(m.focusedPane == paneIncidents).Render("INCIDENTS") + styleDim.Render(countLabel)
	if m.serviceFilter != "" {
		title += styleEmeraldText.Render(" · [" + m.serviceFilter + "]")
	}
	if mutedCount > 0 {
		title += styleDim.Render(fmt.Sprintf(" · %d muted", mutedCount))
	}
	if m.incHScroll > 0 {
		title += styleDim.Render(fmt.Sprintf("  →+%d", m.incHScroll))
	}
	if m.zoomed && m.focusedPane == paneIncidents {
		title += styleEmeraldText.Render("  zoomed")
	}
	b.WriteString(lipgloss.NewStyle().MaxWidth(innerW).MaxHeight(1).Render(title))
	b.WriteString("\n\n")

	if m.filterOpen {
		b.WriteString(m.filterInput.View())
		b.WriteString("\n" + styleHairline.Render(strings.Repeat("─", innerW)) + "\n")
	}

	if len(m.incidents) == 0 {
		b.WriteString(styleEmeraldText.Render("● ") + styleSecondary.Render("no errors detected"))
		b.WriteString("\n")
		b.WriteString(styleDim.Render("waiting for new events"))
		b.WriteString("\n")
		b.WriteString(styleDim.Render("h scan 5m · may use AI"))
		if mutedCount > 0 {
			b.WriteString("\n\n")
			label := "in .vigilignore"
			if m.readOnly || m.sourceRoot == "" {
				label = "this session"
			}
			b.WriteString(styleAmberText.Render(fmt.Sprintf("%d muted %s", mutedCount, label)))
			b.WriteString("\n")
			b.WriteString(styleDim.Render("press u to manage muted rules"))
		}
		return panelStyleBorder(outerW, innerH, borderColor).Render(b.String())
	}

	if len(visible) == 0 {
		b.WriteString(styleDim.Render("no incidents match filter"))
		return panelStyleBorder(outerW, innerH, borderColor).Render(b.String())
	}

	maxRows := (innerH - 2) / 4
	if m.filterOpen {
		maxRows = (innerH - 4) / 4
	}
	if maxRows < 1 {
		maxRows = 1
	}

	start := incidentWindowStart(visible, m.selectedIdx, innerH, m.filterOpen)
	end := start + maxRows
	if end > len(visible) {
		end = len(visible)
	}

	now := time.Now()
	noAPIKey := m.provider == nil
	for pos := start; pos < end; pos++ {
		realIdx := visible[pos]
		inc := m.incidents[realIdx]
		b.WriteString(renderIncidentItem(inc, innerW, realIdx == m.selectedIdx, noAPIKey, m.incHScroll, now))
		if pos < end-1 {
			b.WriteString("\n" + styleHairline.Render(strings.Repeat("─", innerW)) + "\n")
		}
	}

	return panelStyleBorder(outerW, innerH, borderColor).Render(clampLines(b.String(), innerH))
}

func renderIncidentItem(inc *Incident, innerW int, selected bool, noAPIKey bool, hScroll int, now time.Time) string {
	gutter := "  "
	if selected {
		gutter = styleCrimsonText.Render("▎ ")
	}

	dot := renderSeverityDot(inc.Event.Severity)
	sevLabel := styleMuted.Render(strings.ToLower(string(inc.Event.Severity)))
	svc := styleText.Bold(selected).Render(sanitizeSingleLine(inc.Event.Service))
	count := styleSecondary.Render(fmt.Sprintf("×%d", inc.Count))
	ts := styleDim.Render(inc.Event.Timestamp.Local().Format("15:04"))

	var state string
	switch inc.State {
	case IncidentAnalyzing:
		state = styleAmberText.Render(" · analyzing")
	case IncidentFailed:
		if noAPIKey {
			state = styleAmberText.Render(" · no key")
		} else {
			state = styleCrimsonSoft.Render(" · failed")
		}
	case IncidentSuppressed:
		state = styleDim.Render(" · paused")
	case IncidentCanceled:
		state = styleDim.Render(" · canceled")
	}
	if inc.replaced {
		state = styleDim.Render(" · replaced")
	} else if inc.recovered {
		state = styleDim.Render(" · restarted")
	}

	spark := ""
	if inc.Activity != nil {
		bars, isSpike := inc.Activity.Render(now)
		if isSpike {
			spark = styleCrimsonSoft.Render(bars)
		} else {
			spark = styleDim.Render(bars)
		}
	}

	leftMeta := fmt.Sprintf("%s%s %s  %s  %s  %s%s", gutter, dot, svc, sevLabel, count, ts, state)
	if lipgloss.Width(leftMeta) > innerW {
		// Drop verbose severity text on narrow panels (dot already conveys severity) so state stays visible.
		leftMeta = fmt.Sprintf("%s%s %s %s %s%s", gutter, dot, svc, count, ts, state)
	}
	if lipgloss.Width(leftMeta) > innerW {
		leftMeta = fmt.Sprintf("%s%s %s %s%s", gutter, dot, svc, count, state)
	}
	line1 := leftMeta
	if spark != "" && innerW >= lipgloss.Width(leftMeta)+lipgloss.Width(spark)+2 {
		line1 = joinLeftRight(leftMeta, spark, innerW)
	}
	headlineStyle := styleSecondary
	if selected {
		headlineStyle = styleText.Bold(true)
	}
	line1 = lipgloss.NewStyle().MaxWidth(innerW).MaxHeight(1).Render(line1)
	line2 := lipgloss.NewStyle().MaxWidth(innerW).MaxHeight(1).Render(gutter + headlineStyle.Render(sliceDisplayWindow(inc.Event.Headline, hScroll, innerW-3)))

	loc := ""
	if inc.Event.SourceFile != "" {
		loc = fmt.Sprintf("%s:%d", shortPath(inc.Event.SourceFile), inc.Event.SourceLine)
	} else if inc.SuppressedWhy != "" {
		loc = inc.SuppressedWhy
	}
	line3 := lipgloss.NewStyle().MaxWidth(innerW).MaxHeight(1).Render(gutter + styleDim.Render(sliceDisplayWindow(loc, hScroll, innerW-3)))

	block := line1 + "\n" + line2 + "\n" + line3
	st := lipgloss.NewStyle().Width(innerW).MaxWidth(innerW).MaxHeight(3)
	if selected {
		st = st.Background(colorSelected)
	}
	return st.Render(block)
}

func renderLiveLogPanel(m *AppModel, outerW, outerH int) string {
	innerW := outerW - 4
	innerH := outerH - 2
	if innerH < 3 {
		innerH = 3
	}

	available := innerH - 2
	if available < 1 {
		available = 1
	}

	lines := m.filteredLogLines()
	total := len(lines)
	maxScroll := total - available
	if maxScroll < 0 {
		maxScroll = 0
	}
	sc := m.streamScroll
	if sc > maxScroll {
		sc = maxScroll
	}
	if sc < 0 {
		sc = 0
	}

	var b strings.Builder
	title := panelTitleStyle(m.focusedPane == paneStream).Render("STREAM")
	if sc > 0 {
		title += styleAmberText.Render(fmt.Sprintf("  paused ↑%d", sc))
	} else {
		title += styleDim.Render("  live")
	}
	if m.serviceFilter != "" {
		title += styleEmeraldText.Render(" · [" + m.serviceFilter + "]")
	}
	if m.streamHScroll > 0 {
		title += styleDim.Render(fmt.Sprintf("  →+%d", m.streamHScroll))
	}
	if m.zoomed && m.focusedPane == paneStream {
		title += styleEmeraldText.Render("  zoomed")
	}
	b.WriteString(lipgloss.NewStyle().MaxWidth(innerW).MaxHeight(1).Render(title))
	b.WriteString("\n\n")

	end := total - sc
	start := end - available
	if start < 0 {
		start = 0
	}
	if end < start {
		end = start
	}
	slice := lines[start:end]

	if len(slice) == 0 {
		if m.filterQuery != "" {
			b.WriteString(styleDim.Render("no log lines match filter"))
		} else {
			b.WriteString(styleDim.Render("waiting for log lines..."))
		}
	} else {
		for i, l := range slice {
			b.WriteString(formatLiveLogLine(l, m.streamHScroll, innerW))
			if i < len(slice)-1 {
				b.WriteString("\n")
			}
		}
	}

	return panelStyleBorder(outerW, innerH, paneBorderColor(m, paneStream)).Render(clampLines(b.String(), innerH))
}

func formatLiveLogLine(line string, offsetCols int, width int) string {
	clean := sanitizeSingleLine(line)
	if strings.HasPrefix(clean, "──── ") {
		return styleEmeraldText.Render(sliceDisplayWindow(clean, offsetCols, width))
	}
	clipped := sliceDisplayWindow(clean, offsetCols, width)
	upper := strings.ToUpper(clean)
	switch {
	case strings.Contains(upper, "FATAL") || strings.Contains(upper, "PANIC") || strings.Contains(upper, "TRACEBACK"):
		return styleCrimsonText.Render(clipped)
	case strings.Contains(upper, "ERROR") || strings.Contains(upper, "EXCEPTION") || strings.Contains(upper, "TYPEERROR"):
		return styleCrimsonSoft.Render(clipped)
	case strings.Contains(upper, "WARN"):
		return styleAmberText.Render(clipped)
	default:
		if offsetCols == 0 && strings.HasPrefix(clipped, "[") {
			if end := strings.Index(clipped, "] "); end > 1 && end < 24 {
				return styleSecondary.Render(clipped[:end+1]) + styleDim.Render(clipped[end+1:])
			}
		}
		return styleDim.Render(clipped)
	}
}

func renderDiagnosisPanel(m *AppModel, outerW, outerH int) string {
	innerW := outerW - 4
	innerH := outerH - 2
	if innerH < 6 {
		innerH = 6
	}

	borderColor := paneBorderColor(m, paneDiagnosis)

	if m.helpOpen {
		return renderHelpPanel(m, outerW, innerW, innerH, borderColor)
	}

	if m.ignoreManagerOpen {
		return renderIgnoreManagerPanel(m, outerW, innerW, innerH, borderColor)
	}

	if !m.hasSelection() {
		var empty strings.Builder
		empty.WriteString(panelTitleStyle(m.focusedPane == paneDiagnosis).Render("DIAGNOSIS"))
		empty.WriteString("\n\n")
		if len(m.incidents) > 0 {
			empty.WriteString("No match · Esc clears filters")
			return panelStyleBorder(outerW, innerH, borderColor).Render(empty.String())
		}
		empty.WriteString(styleSecondary.Render("Waiting for an error, crash, or OOM event."))
		empty.WriteString("\n\n")
		empty.WriteString(styleDim.Render("01  assemble stacktrace & deduplicate spam"))
		empty.WriteString("\n")
		empty.WriteString(styleDim.Render("02  inspect source code, git diff & sibling logs"))
		empty.WriteString("\n")
		empty.WriteString(styleDim.Render("03  prepare copy-ready [y] AI Fix Prompt"))
		empty.WriteString("\n")
		empty.WriteString(styleDim.Render("04  send quiet desktop toast notification"))
		return panelStyleBorder(outerW, innerH, borderColor).Render(empty.String())
	}

	inc := m.incidents[m.selectedIdx]
	if m.promptPreviewOpen {
		return renderPromptPreviewPanel(m, inc, outerW, innerW, innerH, borderColor)
	}
	var b strings.Builder

	// Minimal single-line header: DIAGNOSIS · src/orders.ts:42
	hdrLeft := panelTitleStyle(m.focusedPane == paneDiagnosis).Render("DIAGNOSIS")
	if loc := incidentLocation(inc); loc != "" {
		hdrLeft += styleDim.Render("  ·  ") + styleText.Bold(true).Render(shortPath(loc))
	}
	hdrLeft += styleDim.Render("  ·  ") + renderSeverityDot(inc.Event.Severity) + " " + styleMuted.Render(strings.ToLower(string(inc.Event.Severity)))
	hdrRight := ""
	if m.diagHScroll > 0 {
		hdrRight += fmt.Sprintf("→+%d", m.diagHScroll)
	}
	if m.zoomed && m.focusedPane == paneDiagnosis {
		if hdrRight != "" {
			hdrRight += " · "
		}
		hdrRight += "zoomed"
	}

	renderDiagBody := func(bodyText string, bottomBlock string) string {
		bodyLines := strings.Split(strings.TrimRight(bodyText, "\n"), "\n")
		headerLine := hdrLeft
		budget := innerH - 1
		if bottomBlock != "" {
			budget = innerH - lipgloss.Height(bottomBlock) - 2
		}
		if budget < 2 {
			budget = 2
		}
		maxScroll := len(bodyLines) - budget
		if maxScroll < 0 {
			maxScroll = 0
		}
		sc := m.diagScroll
		if sc > maxScroll {
			sc = maxScroll
		}
		if sc < 0 {
			sc = 0
		}
		end := sc + budget
		if end > len(bodyLines) {
			end = len(bodyLines)
		}
		if len(bodyLines) > budget || sc > 0 {
			pos := fmt.Sprintf("%d-%d/%d", sc+1, end, len(bodyLines))
			if hdrRight != "" {
				hdrRight = pos + " · " + hdrRight
			} else {
				hdrRight = pos
			}
		}
		if hdrRight != "" {
			rightStyled := styleDim.Render(hdrRight)
			if lipgloss.Width(hdrLeft)+lipgloss.Width(rightStyled)+2 <= innerW {
				headerLine = joinLeftRight(hdrLeft, rightStyled, innerW)
			}
		}
		headerLine = lipgloss.NewStyle().MaxWidth(innerW).MaxHeight(1).Render(headerLine)
		visible := bodyLines[sc:end]
		if m.diagHScroll > 0 {
			for i := range visible {
				visible[i] = styleSubtext.Render(sliceDisplayWindow(lipgloss.NewStyle().Render(stripANSIForPan(visible[i])), m.diagHScroll, innerW))
			}
		} else if len(visible) > 0 && end < len(bodyLines) {
			// Avoid leaving an orphaned section heading on the bottom visible row with no body text below it.
			lastPlain := strings.TrimSpace(detect.StripANSI(visible[len(visible)-1]))
			switch lastPlain {
			case "SUGGESTED FIX", "VERIFY", "EVIDENCE", "ROOT CAUSE", "CODE", "RAW ERROR":
				visible = visible[:len(visible)-1]
			}
		}
		for len(visible) < budget {
			visible = append(visible, "")
		}
		if bottomBlock != "" {
			return panelStyleBorder(outerW, innerH, borderColor).Render(clampLines(headerLine+"\n"+strings.Join(visible, "\n")+"\n\n"+bottomBlock, innerH))
		}
		return panelStyleBorder(outerW, innerH, borderColor).Render(clampLines(headerLine+"\n"+strings.Join(visible, "\n"), innerH))
	}

	rawRender := func(raw string) string {
		if m.diagHScroll > 0 {
			return styleSecondary.Render(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(raw), "\r", ""), "\t", "  "))
		}
		return renderWrappedBlock(raw, innerW, 120, styleSecondary)
	}

	if inc.replaced {
		b.WriteString(styleAmberText.Render("Replaced container · historical incident") + "\n")
	} else if inc.recovered {
		b.WriteString(styleDim.Render("Container restarted · previous exit") + "\n")
	}
	if !inc.firstSeen.IsZero() {
		b.WriteString(styleDim.Render(fmt.Sprintf("First %s · last %s · ×%d · local", inc.firstSeen.Local().Format("15:04:05"), inc.Event.Timestamp.Local().Format("15:04:05"), inc.Count)) + "\n")
	}
	if inc.peakMem > 0 {
		b.WriteString(styleText.Render(inc.Event.Headline) + "\n")
	}
	switch inc.State {
	case IncidentAnalyzing:
		frame := spinnerFrames[m.spinnerIdx%len(spinnerFrames)]
		elapsed := ""
		if !inc.started.IsZero() {
			elapsed = fmt.Sprintf(" (%.1fs)", time.Since(inc.started).Seconds())
		}
		b.WriteString("\n")
		b.WriteString(styleAmberText.Render(frame+" ") + styleText.Render("investigating · x to cancel "+elapsed))
		b.WriteString("\n")
		b.WriteString(styleDim.Render(inc.tokenProgress()))
		b.WriteString("\n\n")
		b.WriteString(styleLabel.Render("RAW ERROR"))
		b.WriteString("\n")
		b.WriteString(rawRender(inc.Event.RawBlock))
		return renderDiagBody(b.String(), "")
	case IncidentCanceled:
		if !inc.replaced {
			b.WriteString(styleAmberText.Render("Analysis canceled · a to retry") + "\n")
		}
		b.WriteString(rawRender(inc.Event.RawBlock))
		return renderDiagBody(b.String(), "")
	case IncidentFailed:
		b.WriteString("\n")
		b.WriteString(styleCrimsonText.Render("● ") + styleText.Render("ai diagnosis unavailable"))
		b.WriteString("\n")
		b.WriteString(renderWrappedBlock(inc.AnalysisErr, innerW, 4, styleCrimsonSoft))
		b.WriteString("\n")
		if !inc.replaced && m.provider != nil {
			b.WriteString(styleDim.Render("press a to retry · or switch model with --model"))
		}
		b.WriteString("\n\n")
		b.WriteString(styleLabel.Render("RAW ERROR"))
		b.WriteString("\n")
		b.WriteString(rawRender(inc.Event.RawBlock))
		fallbackPrompt := agent.BuildFixPrompt(inc.Event, agent.Diagnosis{
			Summary:      inc.Event.Headline,
			AffectedFile: inc.Event.SourceFile,
			AffectedLine: inc.Event.SourceLine,
		}, m.promptBundleOpts(inc))
		promptBlock := renderFixPromptSection(fallbackPrompt, innerW, 4, m.flashMsg, m.flashIsErr)
		return renderDiagBody(b.String(), promptBlock)
	case IncidentSuppressed:
		b.WriteString("\n")
		b.WriteString(styleDim.Render("● automatic analysis paused · " + inc.SuppressedWhy))
		b.WriteString("\n")
		b.WriteString(styleMuted.Render("press a to investigate now"))
		b.WriteString("\n\n")
		b.WriteString(styleLabel.Render("RAW ERROR"))
		b.WriteString("\n")
		b.WriteString(rawRender(inc.Event.RawBlock))
		return renderDiagBody(b.String(), "")
	}

	d := inc.Diagnosis
	if d == nil {
		b.WriteString("\n" + styleDim.Render("queued for investigation · press a to run now"))
		return renderDiagBody(b.String(), "")
	}

	// Quiet inline metadata line (tools + tokens).
	if d.Quality != "" {
		b.WriteString(styleAmberText.Render(d.Quality) + "\n")
	}
	if !d.GeneratedAt.IsZero() {
		label := "Analysis " + d.GeneratedAt.Local().Format("15:04:05")
		if d.Duration > 0 {
			label += fmt.Sprintf(" · %.1fs", d.Duration.Seconds())
		}
		b.WriteString(styleDim.Render(label) + "\n")
	}
	usage := strconv.Itoa(d.Usage.TotalTokens)
	if d.Usage.TotalTokens == 0 {
		usage = "?"
	} else if d.Usage.Incomplete {
		usage += "+"
	}
	line := usage + " tok"
	if len(d.ToolsCalled) > 0 {
		line = d.ToolSummary() + " — " + line
	}
	b.WriteString(styleDim.Render(line) + "\n")

	hasFollowUp := m.followUpOpen || len(inc.FollowUps) > 0 || inc.question || inc.followError != ""
	promptMaxLines := 4
	if innerH <= 22 || hasFollowUp {
		promptMaxLines = 3
	}
	if innerH <= 22 {
		promptMaxLines = 2
	}
	promptBlock := renderFixPromptSection(m.buildFullPromptForIncident(inc), innerW, promptMaxLines, m.flashMsg, m.flashIsErr)
	bottomBlock := promptBlock
	if hasFollowUp {
		followBlock := renderFollowUpSection(m, inc, innerW)
		if !m.followUpOpen && !inc.question && lipgloss.Height(followBlock) > min(8, innerH-lipgloss.Height(promptBlock)-6) {
			b.WriteString("\n" + followBlock + "\n")
		} else {
			bottomBlock = styleHairline.Render(strings.Repeat("─", innerW)) + "\n" + followBlock + "\n" + promptBlock
		}
	}
	bottomH := lipgloss.Height(bottomBlock)
	upperBudget := innerH - bottomH - 1
	if upperBudget < 4 {
		upperBudget = 4
	}

	b.WriteString("\n")
	heading := "ROOT CAUSE"
	if strings.HasPrefix(d.Quality, "Possible") || d.RawFallback != "" {
		heading = "POSSIBLE CAUSE"
	}
	b.WriteString(styleLabel.Render(heading))
	b.WriteString("\n")
	rootMax := 8
	b.WriteString(renderWrappedBlock(d.RootCause, innerW, rootMax, styleText))
	b.WriteString("\n")

	if d.CodeSnippet != "" && upperBudget >= 14 {
		b.WriteString("\n")
		b.WriteString(styleLabel.Render("CODE"))
		b.WriteString("\n")
		codeLines := 6
		if upperBudget < 20 {
			codeLines = 4
		}
		b.WriteString(renderCodeSnippet(d.CodeSnippet, d.AffectedLine, innerW, codeLines))
	}

	if len(d.Evidence) > 0 {
		b.WriteString("\n")
		b.WriteString(styleLabel.Render("EVIDENCE"))
		b.WriteString("\n")
		for _, evItem := range d.Evidence {
			b.WriteString(styleDim.Render("  – ") + styleSecondary.Render(truncateDisplay(evItem, innerW-5)))
			b.WriteString("\n")
		}
	}

	if d.SuggestedFix != "" {
		b.WriteString("\n")
		b.WriteString(styleLabel.Render("SUGGESTED FIX"))
		b.WriteString("\n")
		b.WriteString(renderWrappedBlock(d.SuggestedFix, innerW, 8, styleSubtext))
		b.WriteString("\n")
	}

	if d.Verification != "" || d.VerificationCommand != "" {
		b.WriteString("\n" + styleLabel.Render("VERIFY") + "\n")
		if d.Verification != "" {
			b.WriteString(renderWrappedBlock(d.Verification, innerW, 4, styleSecondary) + "\n")
		}
		if d.VerificationCommand != "" {
			b.WriteString(renderWrappedBlock("Suggested command · "+d.VerificationCommand, innerW, 3, styleEmeraldText) + "\n")
		}
	}

	return renderDiagBody(b.String(), bottomBlock)
}

func renderCodeSnippet(snippet string, targetLine int, innerW int, maxLines int) string {
	rawLines := strings.Split(strings.TrimRight(snippet, "\n"), "\n")
	if len(rawLines) > 0 && strings.HasPrefix(rawLines[0], "File:") {
		rawLines = rawLines[1:]
	}
	targetPrefix := ""
	if targetLine > 0 {
		targetPrefix = fmt.Sprintf("%4d |", targetLine)
	}

	if len(rawLines) > maxLines {
		start := 0
		for i, line := range rawLines {
			if targetPrefix != "" && strings.HasPrefix(line, targetPrefix) {
				start = max(0, min(i-maxLines/2, len(rawLines)-maxLines))
				break
			}
		}
		rawLines = rawLines[start : start+maxLines]
	}

	out := make([]string, 0, len(rawLines))
	for _, line := range rawLines {
		isHit := targetPrefix != "" && strings.HasPrefix(line, targetPrefix)
		clipped := truncateRunes(line, innerW-3)
		if isHit {
			hit := lipgloss.NewStyle().
				Background(colorCodeHitBg).
				Foreground(colorText).
				Bold(true).
				Width(innerW).
				Render(styleCrimsonText.Render("▎ ") + clipped)
			out = append(out, hit)
		} else {
			out = append(out, styleDim.Render("  "+clipped))
		}
	}
	return strings.Join(out, "\n") + "\n"
}

// renderFixPromptSection renders a minimal divider + sleek emerald left gutter (no nested box).
func renderFixPromptSection(prompt string, innerW int, maxLines int, flashMsg string, flashIsErr bool) string {
	divider := styleHairline.Render(strings.Repeat("─", innerW))
	title := styleEmeraldText.Bold(true).Render("AI FIX PROMPT") +
		styleDim.Render("  ·  ") +
		styleText.Bold(true).Render("y") + styleDim.Render(" full  ") +
		styleText.Bold(true).Render("Y") + styleDim.Render(" compact  ") +
		styleText.Bold(true).Render("p") + styleDim.Render(" preview")
	if !flashIsErr && strings.Contains(strings.ToLower(flashMsg), "copied") {
		badge := styleEmeraldText.Bold(true).Render("  ✓ " + sanitizeSingleLine(flashMsg))
		if lipgloss.Width(title)+lipgloss.Width(badge) <= innerW {
			title += badge
		} else {
			shortBadge := styleEmeraldText.Bold(true).Render("  ✓ copied")
			if lipgloss.Width(title)+lipgloss.Width(shortBadge) <= innerW {
				title += shortBadge
			}
		}
	}

	// Skip the Markdown "# Title" line in the compact preview so the real content leads.
	previewText := strings.TrimSpace(prompt)
	if strings.HasPrefix(previewText, "# ") {
		if idx := strings.IndexByte(previewText, '\n'); idx >= 0 {
			previewText = strings.TrimSpace(previewText[idx+1:])
		}
	}

	bodyWidth := innerW - 2
	if bodyWidth < 16 {
		bodyWidth = 16
	}
	wrapped := renderWrappedBlock(previewText, bodyWidth, maxLines, styleSecondary)
	rawLines := strings.Split(wrapped, "\n")
	gutter := styleEmeraldText.Render("▎") + " "
	accented := make([]string, 0, len(rawLines))
	for _, l := range rawLines {
		accented = append(accented, gutter+l)
	}

	return divider + "\n" + title + "\n" + strings.Join(accented, "\n")
}

func renderHelpPanel(m *AppModel, outerW, innerW, innerH int, borderColor lipgloss.Color) string {
	hdrLeft := styleText.Bold(true).Render("SHORTCUTS & MOUSE")
	hdrRight := styleDim.Render("H / F1 / Esc")
	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().MaxWidth(innerW).MaxHeight(1).Render(joinLeftRight(hdrLeft, hdrRight, innerW)))
	b.WriteString("\n")
	b.WriteString(styleHairline.Render(strings.Repeat("─", innerW)))
	b.WriteString("\n")

	row := func(key, desc string) string {
		k := styleText.Bold(true).Width(13).Render(key)
		return lipgloss.NewStyle().MaxWidth(innerW).MaxHeight(1).Render(k + styleSecondary.Render(desc))
	}

	sections := []struct {
		title string
		rows  [][2]string
	}{
		{
			title: "PROMPTS & INVESTIGATION",
			rows: [][2]string{
				{"y / Y", "copy full / compact AI Fix Prompt"},
				{"p", "open scrollable prompt preview"},
				{"?", "ask a follow-up or retry a failed question"},
				{"o", "open affected file:line in editor"},
				{"a", "force re-analyze (bypass cooldown)"},
				{"l", "copy last 50 visible stream logs (redacted)"},
			},
		},
		{
			title: "TRIAGE & FILTERING",
			rows: [][2]string{
				{"d / U / D", "remove / undo / clear all incidents"}, {"x", "cancel selected AI job"},
				{"i / ı", "mute incident (session only in read-only mode)"}, {"u", "manage muted rules"},
				{"s", "cycle service filter (all → svc)"},
				{"/", "live text filter (Esc clears)"},
				{"h", "scan 5m, up to 200 lines/service · may use AI"},
			},
		},
		{
			title: "LAYOUT & MOUSE",
			rows: [][2]string{
				{"Tab / S-Tab", "switch focused pane"},
				{"↑/↓ / Wheel", "scroll hovered or focused pane"},
				{"←/→ / S-Whl", "pan long lines horizontally"},
				{"End / G", "jump paused STREAM back to live"},
				{"Drag border", "resize splitters (= or 0 resets)"},
				{"z / DblClick", "zoom single pane (Esc restores)"},
				{"R / c / m", "restart / switch target / mute alerts"},
			},
		},
	}

	for si, sec := range sections {
		if si > 0 {
			b.WriteString("\n")
		}
		b.WriteString(styleLabel.Render(sec.title))
		b.WriteString("\n")
		for _, r := range sec.rows {
			b.WriteString(row(r[0], r[1]))
			b.WriteString("\n")
		}
	}

	return panelStyleBorder(outerW, innerH, borderColor).Render(clampLines(b.String(), innerH))
}

func ignoreWindowStart(total, selectedIdx, innerH int) int {
	maxRows := (innerH - 4) / 3
	if maxRows < 1 {
		maxRows = 1
	}
	if selectedIdx >= maxRows {
		return selectedIdx - maxRows + 1
	}
	return 0
}

func renderIgnoreManagerPanel(m *AppModel, outerW, innerW, innerH int, borderColor lipgloss.Color) string {
	var rules []detect.IgnoreRule
	if m.ignoreList != nil {
		rules = m.ignoreList.Rules()
	}
	srcLabel := ".vigilignore"
	if m.readOnly {
		srcLabel = "in-memory"
	}
	hdrLeft := styleAmberText.Bold(true).Render("MUTED RULES") +
		styleDim.Render("  ·  ") +
		styleMuted.Render(srcLabel)
	hdrRight := styleDim.Render(fmt.Sprintf("%d rules", len(rules)))

	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().MaxWidth(innerW).MaxHeight(1).Render(joinLeftRight(hdrLeft, hdrRight, innerW)))
	b.WriteString("\n")
	b.WriteString(styleHairline.Render(strings.Repeat("─", innerW)))
	b.WriteString("\n")

	if len(rules) == 0 {
		b.WriteString(styleDim.Render("no muted rules active · press esc to close"))
		return panelStyleBorder(outerW, innerH, borderColor).Render(clampLines(b.String(), innerH))
	}

	maxRows := (innerH - 4) / 3
	if maxRows < 1 {
		maxRows = 1
	}
	start := ignoreWindowStart(len(rules), m.ignoreIdx, innerH)
	end := start + maxRows
	if end > len(rules) {
		end = len(rules)
	}

	var rows []string
	for i := start; i < end; i++ {
		r := rules[i]
		selected := i == m.ignoreIdx
		gutter := "  "
		rawSt := styleSecondary
		if selected {
			gutter = styleCrimsonText.Render("▎ ")
			rawSt = styleText.Bold(true)
		}
		line1 := lipgloss.NewStyle().MaxWidth(innerW).MaxHeight(1).Render(gutter + rawSt.Render(truncateDisplay(r.Raw, innerW-3)))
		noteText := r.Note
		if noteText == "" {
			noteText = "(no description)"
		}
		line2 := lipgloss.NewStyle().MaxWidth(innerW).MaxHeight(1).Render(gutter + styleDim.Render(truncateDisplay(noteText, innerW-3)))
		block := line1 + "\n" + line2
		st := lipgloss.NewStyle().Width(innerW).MaxWidth(innerW).MaxHeight(2)
		if selected {
			st = st.Background(colorSelected)
		}
		rows = append(rows, st.Render(block))
	}
	body := strings.Join(rows, "\n"+styleHairline.Render(strings.Repeat("─", innerW))+"\n")
	hint := styleDim.Render("enter/d unmute selected  ·  D clear all  ·  u/esc close")
	b.WriteString(body)
	b.WriteString("\n")
	b.WriteString(styleHairline.Render(strings.Repeat("─", innerW)))
	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().MaxWidth(innerW).MaxHeight(1).Render(hint))

	return panelStyleBorder(outerW, innerH, borderColor).Render(clampLines(b.String(), innerH))
}

func renderPromptPreviewPanel(m *AppModel, inc *Incident, outerW, innerW, innerH int, borderColor lipgloss.Color) string {
	prompt := m.buildFullPromptForIncident(inc)
	var allLines []string
	if m.diagHScroll > 0 {
		cleaned := strings.ReplaceAll(strings.ReplaceAll(strings.TrimRight(prompt, "\n"), "\r", ""), "\t", "  ")
		allLines = strings.Split(cleaned, "\n")
	} else {
		allLines = wrapPreserveNewlines(prompt, innerW-2)
	}

	bodyBudget := innerH - 3
	if bodyBudget < 3 {
		bodyBudget = 3
	}
	maxScroll := len(allLines) - bodyBudget
	if maxScroll < 0 {
		maxScroll = 0
	}
	scroll := m.promptScroll
	if scroll > maxScroll {
		scroll = maxScroll
	}
	if scroll < 0 {
		scroll = 0
	}

	end := scroll + bodyBudget
	if end > len(allLines) {
		end = len(allLines)
	}

	hdrLeft := styleEmeraldText.Bold(true).Render("FULL AI FIX PROMPT") +
		styleDim.Render("  ·  ") +
		styleMuted.Render(fmt.Sprintf("%d lines", len(allLines)))
	hdrRight := fmt.Sprintf("%d-%d/%d", scroll+1, end, len(allLines))
	if m.diagHScroll > 0 {
		hdrRight += fmt.Sprintf(" · →+%d", m.diagHScroll)
	}
	if m.zoomed && m.focusedPane == paneDiagnosis {
		hdrRight += " · zoomed"
	}

	var b strings.Builder
	b.WriteString(joinLeftRight(hdrLeft, styleDim.Render(hdrRight), innerW))
	b.WriteString("\n")
	b.WriteString(styleHairline.Render(strings.Repeat("─", innerW)))
	b.WriteString("\n")

	for i := scroll; i < end; i++ {
		line := allLines[i]
		shown := line
		if m.diagHScroll > 0 {
			shown = sliceDisplayWindow(line, m.diagHScroll, innerW)
		}
		switch {
		case strings.HasPrefix(line, "# ") || strings.HasPrefix(line, "## "):
			b.WriteString(styleText.Bold(true).Render(shown))
		case strings.HasPrefix(strings.TrimSpace(line), ">>>"):
			b.WriteString(lipgloss.NewStyle().Background(colorCodeHitBg).Foreground(colorText).Bold(true).Width(innerW).MaxWidth(innerW).Render(shown))
		case strings.HasPrefix(line, "```"):
			b.WriteString(styleDim.Render(shown))
		case strings.HasPrefix(line, "- "):
			b.WriteString(styleSubtext.Render(shown))
		default:
			b.WriteString(styleSecondary.Render(shown))
		}
		if i < end-1 {
			b.WriteString("\n")
		}
	}

	return panelStyleBorder(outerW, innerH, borderColor).Render(clampLines(b.String(), innerH))
}

func wrapPreserveNewlines(text string, width int) []string {
	if width < 16 {
		width = 16
	}
	cleaned := strings.ReplaceAll(strings.ReplaceAll(text, "\r", ""), "\t", "  ")
	raw := strings.Split(strings.TrimRight(cleaned, "\n"), "\n")
	out := make([]string, 0, len(raw))
	for _, line := range raw {
		if line == "" {
			out = append(out, "")
			continue
		}
		runes := []rune(line)
		if len(runes) <= width {
			out = append(out, line)
			continue
		}
		// Preserve leading spaces on wrapped lines so indented bullets stay aligned.
		indentLen := 0
		for indentLen < len(runes) && runes[indentLen] == ' ' {
			indentLen++
		}
		if indentLen >= width-8 {
			indentLen = 0
		}
		indent := string(runes[:indentLen])
		rest := runes[indentLen:]
		contentWidth := width - indentLen
		if contentWidth < 8 {
			contentWidth = width
			indent = ""
		}

		for len(rest) > contentWidth {
			split := -1
			for i := contentWidth; i > 0; i-- {
				if rest[i] == ' ' {
					split = i
					break
				}
			}
			if split > 0 {
				out = append(out, indent+strings.TrimRight(string(rest[:split]), " "))
				next := rest[split:]
				for len(next) > 0 && next[0] == ' ' {
					next = next[1:]
				}
				rest = next
				continue
			}
			// Fallback for single unspaced tokens longer than contentWidth.
			out = append(out, indent+string(rest[:contentWidth]))
			rest = rest[contentWidth:]
		}
		if len(rest) > 0 {
			out = append(out, indent+string(rest))
		}
	}
	return out
}

func renderFollowUpSection(m *AppModel, inc *Incident, innerW int) string {
	var b strings.Builder
	b.WriteString(styleLabel.Render("FOLLOW-UP"))
	b.WriteString("\n")
	if len(inc.FollowUps) > 0 && inc.followError == "" {
		lastStart := len(inc.FollowUps) - 2
		if inc.question {
			lastStart++
		}
		if lastStart < 0 {
			lastStart = 0
		}
		for _, msg := range inc.FollowUps[lastStart:] {
			prefix := styleSecondary.Bold(true).Render("you  ")
			indent := "     "
			if msg.Role == "assistant" {
				prefix = styleText.Bold(true).Render("vigil  ")
				indent = "       "
			}
			bodyW := innerW - lipgloss.Width(prefix)
			if bodyW < 16 {
				bodyW = 16
			}
			wrapped := wrapPreserveNewlines(strings.TrimSpace(msg.Content), bodyW)
			if (m.followUpOpen || inc.question) && len(wrapped) > 2 {
				wrapped = append(wrapped[:1], "…")
			}
			for li, wl := range wrapped {
				if li == 0 {
					b.WriteString(prefix + styleSubtext.Render(wl))
				} else {
					b.WriteString(indent + styleSubtext.Render(wl))
				}
				b.WriteString("\n")
			}
		}
	}
	if inc.question {
		b.WriteString(styleAmberText.Render("● thinking · " + inc.tokenProgress()))
		b.WriteString("\n")
	}
	if inc.followError != "" && !m.followUpOpen && !inc.replaced {
		b.WriteString(renderWrappedBlock("? to retry · "+inc.followError, innerW, 2, styleAmberText) + "\n")
	}
	if m.followUpOpen {
		b.WriteString(m.followUpInput.View())
		b.WriteString("\n")
	}
	return b.String()
}

func renderSeverityDot(sev detect.Severity) string {
	switch sev {
	case detect.SeverityFatal:
		return styleCrimsonText.Render("●")
	case detect.SeverityWarning:
		return styleAmberText.Render("●")
	default:
		return styleCrimsonSoft.Render("●")
	}
}

func incidentLocation(inc *Incident) string {
	file := inc.Event.SourceFile
	line := inc.Event.SourceLine
	if inc.Diagnosis != nil && inc.Diagnosis.AffectedFile != "" {
		file = inc.Diagnosis.AffectedFile
		line = inc.Diagnosis.AffectedLine
	}
	if file == "" {
		return ""
	}
	if line > 0 {
		return fmt.Sprintf("%s:%d", file, line)
	}
	return file
}

func pinBottom(upper, bottom string, totalH int) string {
	bottomH := lipgloss.Height(bottom)
	upperBudget := totalH - bottomH - 1
	if upperBudget < 1 {
		upperBudget = 1
	}
	upperLines := strings.Split(strings.TrimRight(upper, "\n"), "\n")
	if len(upperLines) > upperBudget {
		upperLines = upperLines[:upperBudget]
	}
	for len(upperLines) < upperBudget {
		upperLines = append(upperLines, "")
	}
	return clampLines(strings.Join(upperLines, "\n")+"\n\n"+bottom, totalH)
}

func renderWrappedBlock(text string, width int, maxLines int, st lipgloss.Style) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	if width < 10 {
		width = 10
	}
	cleaned := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(text), "\r", ""), "\t", "  ")
	wrapped := lipgloss.NewStyle().Width(width).Render(cleaned)
	lines := strings.Split(wrapped, "\n")
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		last := strings.TrimRight(lines[maxLines-1], " ")
		lines[maxLines-1] = truncateRunes(last, width-1) + "…"
	}
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return st.Render(strings.Join(lines, "\n"))
}

func countRenderedLines(s string) int {
	trimmed := strings.TrimRight(s, "\n")
	if trimmed == "" {
		return 0
	}
	return strings.Count(trimmed, "\n") + 1
}

func clampLines(s string, maxLines int) string {
	if maxLines <= 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	if len(lines) > maxLines {
		return strings.Join(lines[:maxLines], "\n")
	}
	return s
}

func joinLeftRight(left, right string, width int) string {
	lw := lipgloss.Width(left)
	rw := lipgloss.Width(right)
	gap := width - lw - rw
	if gap < 2 {
		gap = 2
	}
	return left + strings.Repeat(" ", gap) + right
}

func sanitizeSingleLine(s string) string {
	if s == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\t':
			b.WriteString("  ")
		case r == '\r':
			continue
		case r == '\n':
			b.WriteByte(' ')
		case r < 0x20 || r == 0x7f:
			continue
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func sliceDisplayWindow(s string, offsetCols, maxCols int) string {
	s = sanitizeSingleLine(s)
	if maxCols <= 0 {
		return ""
	}
	if offsetCols <= 0 {
		return truncateDisplay(s, maxCols)
	}
	runes := []rune(s)
	skipped := 0
	idx := 0
	for idx < len(runes) && skipped < offsetCols {
		rw := lipgloss.Width(string(runes[idx]))
		skipped += rw
		idx++
	}
	if idx >= len(runes) {
		return ""
	}
	if maxCols == 1 {
		return "‹"
	}
	avail := maxCols - 1
	var b strings.Builder
	b.WriteRune('‹')
	cur := 0
	truncated := false
	for ; idx < len(runes); idx++ {
		rw := lipgloss.Width(string(runes[idx]))
		if cur+rw > avail {
			truncated = true
			break
		}
		b.WriteRune(runes[idx])
		cur += rw
	}
	if truncated {
		// Replace the last written rune to make room for trailing ellipsis.
		out := []rune(b.String())
		if len(out) > 1 {
			out[len(out)-1] = '…'
			return string(out)
		}
	}
	return b.String()
}

func stripANSIForPan(s string) string {
	return detect.StripANSI(s)
}

func truncateDisplay(s string, maxCols int) string {
	s = sanitizeSingleLine(s)
	if maxCols <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxCols {
		return s
	}
	if maxCols == 1 {
		return "…"
	}
	target := maxCols - 1
	var b strings.Builder
	cur := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if cur+rw > target {
			break
		}
		b.WriteRune(r)
		cur += rw
	}
	b.WriteRune('…')
	return b.String()
}

func truncateRunes(s string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	if maxLen == 1 {
		return "…"
	}
	return string(runes[:maxLen-1]) + "…"
}

func shortPath(p string) string {
	norm := strings.ReplaceAll(p, "\\", "/")
	parts := strings.Split(norm, "/")
	if len(parts) <= 3 {
		return norm
	}
	return "…/" + strings.Join(parts[len(parts)-3:], "/")
}

func (inc *Incident) tokenProgress() string {
	if n := inc.liveTokens(); n > 0 {
		return fmt.Sprintf("%d tok so far", n)
	}
	return "waiting for token usage"
}
