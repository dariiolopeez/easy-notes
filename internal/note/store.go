package note

import (
	"github.com/dariiolopeez/easy-notes/internal/config"
	"slices"
)

type Notebook struct{
	Notes []Note
}

func NewNotebook() Notebook{
	return Notebook{
		make([]Note, 0, config.MaxLength),
	}
}

func (nb *Notebook) Add(note Note){
	if len(nb.Notes) < config.MaxLength{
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

func (nb *Notebook) Clear(){
	nb.Notes = make([]Note, 0, config.MaxLength)
}
