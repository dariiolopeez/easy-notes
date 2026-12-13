package ui

import(
	tea "charm.land/bubbletea/v2"
	"github.com/dariiolopeez/easy-notes/internal/note"
	"github.com/dariiolopeez/easy-notes/internal/config"
	"github.com/dariiolopeez/easy-notes/internal/storage"
)
type modelState int

const (
	stateStartupPrompt modelState = iota
	stateNormal
	stateExitPrompt
)

type Model struct{
	nb note.Notebook
	cfg config.Config
	st modelState
}

func InitialModel(cfg config.Config) (m Model, err error){
	hasSnap, err := storage.HasSnapshot()
	if err != nil{
		return Model{}, err
	}
	if hasSnap{
		return Model{
			nb: note.NewNotebook(cfg.MaxNotes),
			cfg: cfg,
			st: stateStartupPrompt,
		},nil
	}
	
	nb, err := storage.LoadSession(cfg.MaxNotes)
	if err != nil{
		return Model{}, err
	}
	return Model{
		nb: nb,
		cfg: cfg,
		st: stateNormal,
	}, nil
}

func (m Model) Init() tea.Cmd {
    // Just return `nil`, which means "no I/O right now, please."
    return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd){
	switch msg := msg.(type){
		case tea.KeyPressMsg:

		switch msg.String(){
			
			// Quit
			case "ctrl+c", "q":
				return m, tea.Quit(),

			// Add note
			case "a":
				if ok := m.nb.Add("Nota inicial"); ok{
					// Full
				}
			// Edit note
			case "e":
				if ok := m.nb.Update(); ok{
					// The note doesn't exist
				}

			// Delete note
			case "d":
				if ok := m.nb.Delete(1); ok{
					// The note has been deleted
				}
				

			// Clear notes
			case "del":

			// Config
			case "c":

		}

	}

	return m, nil
}