package tui

import "github.com/charmbracelet/lipgloss"

// Obsidian Minimal palette (Vercel / Linear inspired quiet-luxury monochrome + semantic-only dots).
var (
	colorCanvas     = lipgloss.Color("#09090B")
	colorSurface    = lipgloss.Color("#0F0F12")
	colorSelected   = lipgloss.Color("#202026")
	colorCodeHitBg  = lipgloss.Color("#1F0B12")
	colorBorder     = lipgloss.Color("#27272A")
	colorBorderAct  = lipgloss.Color("#52525B")
	colorBorderDrag = lipgloss.Color("#10B981")
	colorText       = lipgloss.Color("#FAFAFA")
	colorSubtext    = lipgloss.Color("#D4D4D8")
	colorSecondary  = lipgloss.Color("#A1A1AA")
	colorMuted      = lipgloss.Color("#71717A")
	colorDim        = lipgloss.Color("#52525B")
	colorCrimson    = lipgloss.Color("#E11D48")
	colorCrimsonDim = lipgloss.Color("#FB7185")
	colorEmerald    = lipgloss.Color("#10B981")
	colorAmber      = lipgloss.Color("#D97706")
)

var (
	styleBrand = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorText)

	styleHeaderBar = lipgloss.NewStyle().
			Background(colorSurface).
			Foreground(colorSecondary).
			Padding(0, 1)

	styleSectionTitle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorMuted)

	styleLabel = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorMuted)

	styleText = lipgloss.NewStyle().
			Foreground(colorText)

	styleSubtext = lipgloss.NewStyle().
			Foreground(colorSubtext)

	styleSecondary = lipgloss.NewStyle().
			Foreground(colorSecondary)

	styleMuted = lipgloss.NewStyle().
			Foreground(colorMuted)

	styleDim = lipgloss.NewStyle().
			Foreground(colorDim)

	styleEmeraldText = lipgloss.NewStyle().
				Foreground(colorEmerald)

	styleAmberText = lipgloss.NewStyle().
			Foreground(colorAmber)

	styleCrimsonText = lipgloss.NewStyle().
				Foreground(colorCrimson)

	styleCrimsonSoft = lipgloss.NewStyle().
				Foreground(colorCrimsonDim)

	styleFooterKey = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorText)

	styleFooterDesc = lipgloss.NewStyle().
			Foreground(colorMuted)

	styleHairline = lipgloss.NewStyle().
			Foreground(colorBorder)
)

func panelStyle(outerWidth, innerHeight int, active bool) lipgloss.Style {
	borderColor := colorBorder
	if active {
		borderColor = colorBorderAct
	}
	return panelStyleBorder(outerWidth, innerHeight, borderColor)
}

func panelStyleBorder(outerWidth, innerHeight int, borderColor lipgloss.Color) lipgloss.Style {
	st := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Background(colorCanvas).
		Padding(0, 1)
	// Width in Lipgloss v1 includes padding and excludes the 2 border columns.
	if outerWidth > 2 {
		st = st.Width(outerWidth - 2).MaxWidth(outerWidth)
	}
	if innerHeight > 0 {
		st = st.Height(innerHeight).MaxHeight(innerHeight + 2)
	}
	return st
}
