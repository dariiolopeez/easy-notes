package ui

import "charm.land/bubbles/v2/key"

type keyMap struct {
	Up     key.Binding
	Down   key.Binding
	Left   key.Binding
	Right  key.Binding
	Delete key.Binding
	Edit   key.Binding
	Add    key.Binding
	View   key.Binding
	Clear  key.Binding
	Enter  key.Binding
	Quit   key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Left, k.Right, k.Add, k.View, k.Edit, k.Delete, k.Clear, k.Enter, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return nil
}

var keys = keyMap{
	Up: key.NewBinding(
		key.WithKeys("up"),
		key.WithHelp("↑", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down"),
		key.WithHelp("↓", "down"),
	),
	Left: key.NewBinding(
		key.WithKeys("left"),
		key.WithHelp("←", "left"),
	),
	Right: key.NewBinding(
		key.WithKeys("right"),
		key.WithHelp("→", "right"),
	),
	Add: key.NewBinding(
		key.WithKeys("a"),
		key.WithHelp("a", "add"),
	),
	Quit: key.NewBinding(
		key.WithKeys("ctrl+c"),
		key.WithHelp("ctrl+c", "quit"),
	),
	View: key.NewBinding(
		key.WithKeys("v"),
		key.WithHelp("v", "view"),
	),
	Delete: key.NewBinding(
		key.WithKeys("d"),
		key.WithHelp("d", "delete"),
	),
	Edit: key.NewBinding(
		key.WithKeys("e"),
		key.WithHelp("e", "edit"),
	),
	Clear: key.NewBinding(
		key.WithKeys("c"),
		key.WithHelp("c", "clear"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "confirm"),
	),
}

func (m *Model) updateKeyHelp() {
	switch m.menuCursor {
	case menuNotes:
		m.keys.Add.SetEnabled(true)
		m.keys.Edit.SetEnabled(true)
		m.keys.Edit.SetHelp("e", "edit")
		m.keys.Delete.SetEnabled(true)
		m.keys.Delete.SetHelp("d", "delete")
		m.keys.Clear.SetEnabled(true)
		m.keys.Clear.SetHelp("c", "clear")
		m.keys.Enter.SetEnabled(false)
		m.keys.View.SetEnabled(true)
		m.keys.Left.SetEnabled(false)
		m.keys.Right.SetEnabled(false)

	case menuConfig:
		m.keys.Add.SetEnabled(false)
		m.keys.Edit.SetEnabled(true)
		m.keys.Edit.SetHelp("e", "max notes")
		m.keys.Delete.SetEnabled(true)
		m.keys.Delete.SetHelp("d", "confirm delete")
		m.keys.Clear.SetEnabled(true)
		m.keys.Clear.SetHelp("c", "reset")
		m.keys.Enter.SetEnabled(false)
		m.keys.View.SetEnabled(false)
		m.keys.Left.SetEnabled(false)
		m.keys.Right.SetEnabled(false)

	case menuExit:
		m.keys.Add.SetEnabled(false)
		m.keys.Edit.SetEnabled(false)
		m.keys.Delete.SetEnabled(false)
		m.keys.Clear.SetEnabled(false)
		m.keys.Enter.SetEnabled(true)
		m.keys.Left.SetEnabled(true)
		m.keys.View.SetEnabled(false)
		m.keys.Right.SetEnabled(true)
	}
}
