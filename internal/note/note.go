package note

import (
	"time"
	"slices"
)

type Note struct{
	Info string
	UpdatedAt string
}

type Notebook struct{
	Notes []Note
}

func NewNote(info string) Note{
	return Note{
		Info: info,
		UpdatedAt: time.Now().Format("15:04 02/01/2006"),
	}
}

func (n *Note) Update(info string){
	n.Info = info
	n.UpdatedAt = time.Now().Format("15:04 02/01/2006")
}

func NewNotebook(maxNotes int) Notebook{
	return Notebook{
		make([]Note, 0, maxNotes),
	}
}

func (nb *Notebook) Add(note Note, maxNotes int) bool{
	if len(nb.Notes) < maxNotes{
		nb.Notes = append(nb.Notes, note)
		return true
	}
	return false
}

func (nb *Notebook) Delete(id int) bool{
	if id > 0 && len(nb.Notes) > (id - 1){
		nb.Notes = slices.Delete(nb.Notes, id - 1, id)
		return true
	}
	return false
}

func (nb *Notebook) Update(id int, info string) bool{
	if id > 0 && len(nb.Notes) > (id - 1){
		nb.Notes[id - 1].Update(info)
		return true
	}
	return false
}

func (nb *Notebook) Clear(maxNotes int){
	nb.Notes = make([]Note, 0, maxNotes)
}

