package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// frameInterval is the animation tick period (~12.5 fps), fast enough to feel
// alive without thrashing the terminal.
const frameInterval = 80 * time.Millisecond

// tickMsg is delivered on every animation frame.
type tickMsg time.Time

// tick schedules the next animation frame.
func tick() tea.Cmd {
	return tea.Tick(frameInterval, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// Animation timing constants (measured in frames).
const (
	bootRevealFrames = 14 // logo type-in duration
	bootHoldFrames   = 26 // total boot length before auto-entering the store
	payFrames        = 22 // payment-processing animation length
	celebrateFrames  = 26 // confetti duration on the receipt
	toastFrames      = 42 // how long a status flash lingers
)

// spinnerFrames is a braille spinner cycle.
var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// spinner returns the spinner glyph for the current frame.
func (m Model) spinner() string {
	return spinnerFrames[m.frame%len(spinnerFrames)]
}

// advanceAnim progresses every time-based animation by one frame. It returns
// the (possibly mutated) model; screen transitions driven by time happen here.
func (m *Model) advanceAnim() {
	m.frame++

	// Boot splash auto-advances into the dashboard once it has played.
	if m.screen == screenBoot && m.frame-m.bootStart >= bootHoldFrames {
		m.enterStore()
	}

	// Payment processing resolves into the receipt + celebration.
	if m.screen == screenProcessing && m.frame-m.payStart >= payFrames {
		m.screen = screenReceipt
		m.celebrate = celebrateFrames
	}

	// Confetti burns down.
	if m.celebrate > 0 {
		m.celebrate--
	}

	// The order-tracking timeline fills toward the order's true step.
	if m.screen == screenOrderDetail && m.frame%2 == 0 {
		if m.timelineFill < m.viewing.Status.Step() {
			m.timelineFill++
		}
	}

	// Auto-dismiss a stale status toast.
	if m.status != "" && m.frame-m.statusFrame >= toastFrames {
		m.status = ""
	}
}

// enterStore leaves the boot splash and lands on the dashboard.
func (m *Model) enterStore() {
	if m.screen == screenBoot {
		m.screen = screenDashboard
		m.prevTab = screenDashboard
	}
}

// progressBar renders a filled bar of the given width for ratio in [0,1].
func progressBar(ratio float64, width int) (string, string) {
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	filled := int(ratio*float64(width) + 0.5)
	if filled > width {
		filled = width
	}
	done := ""
	for i := 0; i < filled; i++ {
		done += "█"
	}
	rest := ""
	for i := filled; i < width; i++ {
		rest += "░"
	}
	return done, rest
}

// confettiGlyphs are the celebration sparkles.
var confettiGlyphs = []string{"✦", "✷", "★", "✺", "❉", "✸", "●", "◆"}
