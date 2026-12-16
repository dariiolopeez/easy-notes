package ui

import "charm.land/lipgloss/v2"

const (
	menuWidth   = 12
	panelWidth  = 58
	panelHeight = 12
)

const (
	// Green
	greenLight = "#7EF2C4"
	greenBase  = "#34D99C"
	greenDeep  = "#152924"

	// Purple
	purpleLight = "#E09EFF"
	purpleBase  = "#C95CFF"
	purpleDeep  = "#8A2BE2"

	// Pik
	pinkLight = "#FF94C8"
	pinkBase  = "#FF4DA6"
	pinkDeep  = "#B81D6B"

	// Others
	darkInk   = "#12121A"
	textMain  = "#F1F5F9"
	textMuted = "#7E8299"
	colorErr  = "#FF4D6D"
)

var (
	activeMenuStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(textMain)).
			Background(lipgloss.Color(purpleDeep)).
			Padding(1, 2).
			Width(menuWidth - 2)

	inactiveMenuStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color(textMain)).
				Background(lipgloss.Color(greenDeep)).
				Padding(1, 2).
				Width(menuWidth - 2)

	errStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(colorErr))

	activeButtonStyle = lipgloss.NewStyle().
				Bold(true).
				Background(lipgloss.Color(greenBase)).
				Foreground(lipgloss.Color(textMain)).
				Padding(0, 2)

	inactiveButtonStyle = lipgloss.NewStyle().
				Background(lipgloss.Color(greenDeep)).
				Foreground(lipgloss.Color(textMain)).
				Padding(0, 2)

	easyLogoStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(purpleLight))

	notesLogoStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(greenLight))

	panelStyle = lipgloss.NewStyle().
			Width(panelWidth).
			Padding(1, 2).
			Height(panelHeight)

	tableHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color(pinkLight)).
				Border(lipgloss.NormalBorder(), false, false, true, false)

	mutedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(textMuted))

	boldStyle = lipgloss.NewStyle().
			Bold(true)
)
