package ui

import (
	"strconv"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/dariiolopeez/easy-notes/internal/config"
	"github.com/dariiolopeez/easy-notes/internal/note"
	"github.com/dariiolopeez/easy-notes/internal/storage"
)

type modelState int
type screenState int

const (
	stateStartupPrompt modelState = iota
	stateNormal
)

const (
	menuNotes screenState = iota
	menuConfig
	menuExit
	menuCount
)

type Model struct {
	nb         note.Notebook
	cfg        config.Config
	st         modelState
	menuCursor screenState
	textInput  textinput.Model
	onSubmit   func(m *Model, val string) error
	statusErr  error
	promptYes  bool
	help       help.Model
	keys       keyMap
	width      int
	height     int
	viewNote   int
}

func InitialModel(cfg config.Config) (m Model, err error) {
	hasSnap, err := storage.HasSnapshot()
	if err != nil {
		return Model{}, err
	}

	ti := textinput.New()

	st := stateNormal
	if hasSnap {
		st = stateStartupPrompt
	}

	m = Model{
		nb:         note.NewNotebook(cfg.MaxNotes),
		cfg:        cfg,
		st:         st,
		menuCursor: menuNotes,
		textInput:  ti,
		onSubmit:   nil,
		promptYes:  true,
		help:       help.New(),
		keys:       keys,
		viewNote:   -1,
	}

	m.updateKeyHelp()
	return m, nil
}

func (m Model) Init() tea.Cmd {
	// Just return `nil`, which means "no I/O right now, please."
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		switch m.st {
		case stateStartupPrompt:
			return m.updateStartup(msg)
		case stateNormal:
			return m.updateNormal(msg)
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	default:
		if m.onSubmit != nil {
			var cmd tea.Cmd
			m.textInput, cmd = m.textInput.Update(msg)
			return m, cmd
		}
	}
	return m, nil
}

func (m Model) updateStartup(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "left", "right":
		m.promptYes = !m.promptYes
	case "enter":
		if m.promptYes {
			if nb, err := storage.LoadSnapshot(m.cfg.MaxNotes); err == nil {
				if err2 := nb.SetMaxNotes(m.cfg.MaxNotes); err2 != nil {
					m.st = stateNormal
					m.statusErr = err2
					return m, nil
				}
				m.nb = nb
			} else {
				m.statusErr = err
			}
		}
		m.st = stateNormal
	}
	return m, nil
}

func (m Model) updateNormal(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	if m.onSubmit != nil {
		switch msg.String() {
		case "esc":
			m.onSubmit = nil
			m.statusErr = nil
			m.textInput.Blur()
			return m, nil
		case "enter":
			fn := m.onSubmit
			m.onSubmit = nil
			if err := fn(&m, m.textInput.Value()); err != nil {
				m.onSubmit = fn
				m.statusErr = err
				return m, nil
			}
			m.statusErr = nil
			if m.onSubmit == nil {
				m.textInput.Blur()
			}
			return m, nil
		default:
			m.textInput, cmd = m.textInput.Update(msg)
			return m, cmd
		}
	}

	switch msg.String() {
	case "esc":
		m.viewNote = -1
	case "a":
		if m.menuCursor == menuNotes {
			cmd = m.openInput("new note: ", "study for 30 minutes", func(m *Model, val string) error {
				return m.nb.Add(strings.TrimSpace(val))
			})
			m.textInput.CharLimit = note.MaxNoteLength
		}
	case "e":
		if m.menuCursor == menuNotes {
			cmd = m.openInput("edit note: ", "1", func(m *Model, val string) error {
				index, err := strconv.Atoi(strings.TrimSpace(val))
				if err != nil {
					return err
				}
				if !m.nb.Exists(index) {
					return note.ErrInvalidNoteID
				}
				m.openInput("new text: ", "play videogames", func(m *Model, val string) error {
					return m.nb.Update(index, strings.TrimSpace(val))
				})
				m.textInput.CharLimit = note.MaxNoteLength
				return nil
			})
		}
		if m.menuCursor == menuConfig {
			cmd = m.openInput("max notes: ", "5", func(m *Model, val string) error {
				maxNotes, err := strconv.Atoi(strings.TrimSpace(val))
				if err != nil {
					return err
				}
				oldMax := m.cfg.MaxNotes
				if err = m.cfg.SetMaxNotes(maxNotes); err != nil {
					return err
				}
				if err = m.nb.SetMaxNotes(maxNotes); err != nil {
					m.cfg.MaxNotes = oldMax
					return err
				}
				return m.cfg.Save()
			})
		}

	case "d":
		if m.menuCursor == menuNotes {
			cmd = m.openInput("remove note: ", "1", func(m *Model, val string) error {
				index, err := strconv.Atoi(strings.TrimSpace(val))
				if err != nil {
					return err
				}
				if !m.nb.Exists(index) {
					return note.ErrInvalidNoteID
				}
				if m.cfg.ConfirmDelete {
					m.openInput("are you sure? ", "y/n", func(m *Model, val string) error {
						c := strings.TrimSpace(val)
						if c == "y" || c == "Y" {
							m.nb.Delete(index)
							m.viewNote = -1
						}
						return nil
					})
				} else {
					m.nb.Delete(index)
					m.viewNote = -1
					return nil
				}
				return nil
			})
		}
		if m.menuCursor == menuConfig {
			cmd = m.openInput("do you want to revert your delete confirmation? ", "y/n", func(m *Model, val string) error {
				c := strings.TrimSpace(val)
				if c == "y" || c == "Y" {
					m.cfg.ConfirmDelete = !m.cfg.ConfirmDelete
					return m.cfg.Save()
				}
				return nil
			})
		}
	case "c":
		if m.menuCursor == menuNotes {
			if m.cfg.ConfirmDelete {
				cmd = m.openInput("do you want to clean the notebook?: ", "y/n", func(m *Model, val string) error {
					c := strings.TrimSpace(val)
					if c == "y" || c == "Y" {
						m.nb.Clear(m.cfg.MaxNotes)
						m.viewNote = -1
					}
					return nil
				})
			} else {
				m.nb.Clear(m.cfg.MaxNotes)
			}
		}
		if m.menuCursor == menuConfig {
			cmd = m.openInput("do you want to restore config? ", "y/n", func(m *Model, val string) error {
				c := strings.TrimSpace(val)
				if c == "y" || c == "Y" {
					cfg := config.Default()
					if err := m.nb.SetMaxNotes(cfg.MaxNotes); err != nil {
						return err
					}
					m.cfg = cfg
					return m.cfg.Save()
				}
				return nil
			})
		}
	case "v":
		if m.menuCursor == menuNotes {
			cmd = m.openInput("view note: ", "1", func(m *Model, val string) error {
				index, err := strconv.Atoi(strings.TrimSpace(val))
				if err != nil {
					return err
				}
				if !m.nb.Exists(index) {
					return note.ErrInvalidNoteID
				}
				m.viewNote = index
				return nil
			})
		}
	case "down":
		m.viewNote = -1
		if (m.menuCursor + 1) < menuCount {
			m.menuCursor++
			m.updateKeyHelp()
			m.statusErr = nil
		}
	case "up":
		m.viewNote = -1
		if m.menuCursor > 0 {
			m.menuCursor--
			m.updateKeyHelp()
			m.statusErr = nil
		}
	case "left", "right":
		if m.menuCursor == menuExit {
			m.promptYes = !m.promptYes
		}
	case "enter":
		if m.menuCursor == menuExit {
			if m.promptYes {
				if err := storage.SaveSnapshot(m.nb); err != nil {
					m.statusErr = err
					return m, nil
				}
			}
			return m, tea.Quit
		}
	}
	return m, cmd
}

func (m *Model) openInput(prompt string, placeholder string, fn func(m *Model, val string) error) tea.Cmd {
	m.statusErr = nil
	m.textInput.Prompt = prompt
	m.textInput.Placeholder = placeholder
	m.textInput.CharLimit = note.MaxNoteLength
	m.textInput.SetValue("")
	m.onSubmit = fn
	return m.textInput.Focus()
}
