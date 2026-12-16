package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	minWidth  = 70
	minHeight = 20
)

func (m Model) View() tea.View {
	var content string

	switch m.st {
	case stateStartupPrompt:
		content = m.viewStartup()
	case stateNormal:
		content = m.viewNormal()
	}
	content = lipgloss.JoinVertical(lipgloss.Center, viewLogo(), content)
	if m.width >= minWidth && m.height >= minHeight {
		content = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
	} else {
		msg := fmt.Sprintf(
					"Terminal too small (%dx%d). Please resize to at least %dx%d.",
					m.width, m.height, minWidth, minHeight,
				)
				return tea.NewView(msg)
	}

	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

func (m Model) viewStartup() string {
	return m.viewPromptButtons("do you want to load the saved notes?")
}

func (m Model) viewNormal() string {
	var right string
	switch m.menuCursor {
	case menuNotes:
		right = m.viewMenuNotes()
	case menuConfig:
		right = m.viewMenuConfig()
	case menuExit:
		right = m.viewMenuExit()
	}

	columns := lipgloss.JoinHorizontal(lipgloss.Top, m.viewMenu(), right)
	var footer string
	if m.onSubmit != nil {
		footer = m.textInput.View()
	} else {
		footer = m.help.View(m.keys)
	}
	if m.statusErr != nil {
		footer = lipgloss.JoinVertical(lipgloss.Left, footer, errStyle.Render(m.statusErr.Error()))
	}
	return lipgloss.JoinVertical(lipgloss.Left, columns, footer)
}

func (m Model) viewExit() string {
	return m.viewMenu()
}

func (m Model) viewMenu() string {
	options := []string{"notes", "config", "exit"}
	var lines []string

	for i, opt := range options {
		if i == int(m.menuCursor) {
			lines = append(lines, activeMenuStyle.Render(opt))
		} else {
			lines = append(lines, inactiveMenuStyle.Render(opt))
		}
	}

	return strings.Join(lines, "\n")
}

func (m Model) viewMenuConfig() string {
	var lines []string
	lines = append(lines, fmt.Sprintf("max notes: %d", m.cfg.MaxNotes))
	lines = append(lines, fmt.Sprintf("confirm delete: %t", m.cfg.ConfirmDelete))
	return strings.Join(lines, "\n")
}

func (m Model) viewMenuNotes() string {
	if len(m.nb.Notes) == 0 {
		return "no notes yet"
	}
	var lines []string
	lines = append(lines, fmt.Sprintf("%-5s %-30s %s", "id", "note", "updated at"))
	for i, individualNote := range m.nb.Notes {
		lines = append(lines, fmt.Sprintf("%-5d %-30s %s", i+1, individualNote.Info, individualNote.UpdatedAt))
	}
	return strings.Join(lines, "\n")
}

func (m Model) viewMenuExit() string {
	return m.viewPromptButtons("save snapshot before exit?")
}

func (m Model) viewPromptButtons(text string) string {
	yesBtn := inactiveButtonStyle.Render("yes")
	noBtn := inactiveButtonStyle.Render("no")

	if m.promptYes {
		yesBtn = activeButtonStyle.Render("yes")
	} else {
		noBtn = activeButtonStyle.Render("no")
	}
	columns := lipgloss.JoinHorizontal(lipgloss.Top, yesBtn, "  ", noBtn)
	return lipgloss.JoinVertical(lipgloss.Top, text, columns)
}
