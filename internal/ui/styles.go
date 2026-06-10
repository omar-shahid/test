package ui

import "github.com/charmbracelet/lipgloss"

// Brand palette — a neon, "gamer" terminal aesthetic.
var (
	colNeon    = lipgloss.Color("#00E5FF") // cyan accent
	colMagenta = lipgloss.Color("#FF2EC4") // magenta accent
	colGreen   = lipgloss.Color("#39FF14") // success / price
	colYellow  = lipgloss.Color("#FFD400") // ratings / warnings
	colRed     = lipgloss.Color("#FF5555") // errors / out of stock
	colText    = lipgloss.Color("#E6E6E6") // primary text
	colDim     = lipgloss.Color("#8A8FA0") // secondary text
	colBg      = lipgloss.Color("#1A1B26") // panel background
	colSelBg   = lipgloss.Color("#2A2C42") // selected-row background
)

type styles struct {
	app        lipgloss.Style
	logo       lipgloss.Style
	tagline    lipgloss.Style
	navBar     lipgloss.Style
	navItem    lipgloss.Style
	navActive  lipgloss.Style
	panel      lipgloss.Style
	panelTitle lipgloss.Style
	rowSel     lipgloss.Style
	row        lipgloss.Style
	price      lipgloss.Style
	rating     lipgloss.Style
	dim        lipgloss.Style
	text       lipgloss.Style
	accent     lipgloss.Style
	magenta    lipgloss.Style
	badge      lipgloss.Style
	badgeOut   lipgloss.Style
	chip       lipgloss.Style
	chipOn     lipgloss.Style
	help       lipgloss.Style
	helpKey    lipgloss.Style
	status     lipgloss.Style
	statusErr  lipgloss.Style
	inputLabel lipgloss.Style
	inputBox   lipgloss.Style
	divider    lipgloss.Style
	heroTotal  lipgloss.Style
}

// newStyles builds the style set used across every view.
func newStyles() styles {
	return styles{
		app:     lipgloss.NewStyle().Padding(0, 1),
		logo:    lipgloss.NewStyle().Foreground(colNeon).Bold(true),
		tagline: lipgloss.NewStyle().Foreground(colMagenta).Italic(true),

		navBar:  lipgloss.NewStyle().Padding(0, 0).MarginBottom(1),
		navItem: lipgloss.NewStyle().Foreground(colDim).Padding(0, 2),
		navActive: lipgloss.NewStyle().Foreground(colBg).Background(colNeon).
			Bold(true).Padding(0, 2),

		panel: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colNeon).
			Padding(0, 1),
		panelTitle: lipgloss.NewStyle().Foreground(colMagenta).Bold(true),

		rowSel: lipgloss.NewStyle().Background(colSelBg).Foreground(colText).Bold(true),
		row:    lipgloss.NewStyle().Foreground(colText),

		price:   lipgloss.NewStyle().Foreground(colGreen).Bold(true),
		rating:  lipgloss.NewStyle().Foreground(colYellow),
		dim:     lipgloss.NewStyle().Foreground(colDim),
		text:    lipgloss.NewStyle().Foreground(colText),
		accent:  lipgloss.NewStyle().Foreground(colNeon),
		magenta: lipgloss.NewStyle().Foreground(colMagenta),

		badge: lipgloss.NewStyle().Foreground(colBg).Background(colGreen).
			Bold(true).Padding(0, 1),
		badgeOut: lipgloss.NewStyle().Foreground(colBg).Background(colRed).
			Bold(true).Padding(0, 1),

		chip:   lipgloss.NewStyle().Foreground(colDim).Border(lipgloss.NormalBorder(), false, true, false, true).BorderForeground(colDim).Padding(0, 1),
		chipOn: lipgloss.NewStyle().Foreground(colBg).Background(colMagenta).Bold(true).Padding(0, 1),

		help:    lipgloss.NewStyle().Foreground(colDim),
		helpKey: lipgloss.NewStyle().Foreground(colNeon).Bold(true),

		status:    lipgloss.NewStyle().Foreground(colGreen).Bold(true),
		statusErr: lipgloss.NewStyle().Foreground(colRed).Bold(true),

		inputLabel: lipgloss.NewStyle().Foreground(colDim),
		inputBox: lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
			BorderForeground(colDim).Padding(0, 1),

		divider:   lipgloss.NewStyle().Foreground(colDim),
		heroTotal: lipgloss.NewStyle().Foreground(colGreen).Bold(true),
	}
}
