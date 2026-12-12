package note

import (
	"github.com/dariiolopeez/easy-notes/internal/config"
	"slices"
)

type Notebook struct{
	Notes []Note
}

func NewNotebook(cfg config.Config) Notebook{
	return Notebook{
		make([]Note, 0, cfg.MaxNotes),
	}
}

func (nb *Notebook) Add(note Note, cfg config.Config){
	if len(nb.Notes) < cfg.MaxNotes{
		nb.Notes = slices.Insert(nb.Notes, len(nb.Notes), note)
	}
}

func (nb *Notebook) Delete(id int){
	if id > 0 && len(nb.Notes) > (id - 1){
		nb.Notes = slices.Delete(nb.Notes, id - 1, id)
	}
}

func (nb *Notebook) Update(id int, info string){
	if id > 0 && len(nb.Notes) > (id - 1){
		nb.Notes[id - 1].Update(info)
	}
}

func (nb *Notebook) Clear(cfg config.Config){
	nb.Notes = make([]Note, 0, cfg.MaxNotes)
}
