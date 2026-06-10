// Command gamerstore is a terminal-based e-commerce store for gaming PCs and
// peripherals. Browse the catalog, filter by category/price, manage a cart,
// run a simulated checkout, and track your orders — all from the terminal.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"gamerstore/internal/ui"
)

func main() {
	p := tea.NewProgram(ui.New(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "gamerstore: fatal error:", err)
		os.Exit(1)
	}
}
