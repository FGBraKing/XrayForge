package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/tui"
)

func main() {
	p := tea.NewProgram(tui.NewPlaceholder())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "xrayforge: %v\n", err)
		os.Exit(1)
	}
}
