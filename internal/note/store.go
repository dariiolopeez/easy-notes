package note

import (
	"slices"
)

type Notebook struct{
	Notes []Note
}

func NewNotebook(maxNotes int) Notebook{
	return Notebook{
		make([]Note, 0, maxNotes),
	}
}

func (nb *Notebook) Add(note Note, maxNotes int){
	if len(nb.Notes) < maxNotes{
		nb.Notes = append(nb.Notes, note)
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

func (nb *Notebook) Clear(maxNotes int){
	nb.Notes = make([]Note, 0, maxNotes)
}
