package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/dariiolopeez/easy-notes/internal/config"
	"github.com/dariiolopeez/easy-notes/internal/ui"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		return
	}
	m, err := ui.InitialModel(cfg)
	if err != nil {
		return
	}
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running app: %v\n", err)
		os.Exit(1)
	}
}
