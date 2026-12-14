package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

func (m Model) View() tea.View {
	var content string

	switch m.st {
	case stateStartupPrompt:
		content = m.viewStartup()
	case stateNormal:
		content = m.viewNormal()
	case stateExitPrompt:
		content = m.viewExit()
	}

	return tea.NewView(content)
}

func (m Model) viewStartup() string {
	return m.viewMenu()
}

func (m Model) viewNormal() string {
	return m.viewMenu()
}

func (m Model) viewExit() string {
	return m.viewMenu()
}

func (m Model) viewMenu() string {
	options := []string{"notes", "config", "exit"}
	var lines []string

	for i, opt := range options {
		if i == int(m.MenuCursor){
			lines = append(lines, activeMenuStyle.Render(opt))
		} else{
			lines = append(lines, inactiveMenuStyle.Render(opt))
		}
	}

	return strings.Join(lines, "\n")
}
