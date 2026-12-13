package note

import (
	"time"
	"slices"
	"errors"
)

var (
	ErrNotebookFull  = errors.New("notebook is full")
	ErrInvalidNoteID = errors.New("invalid note id")
	ErrEmptyNote = errors.New("the note is empty")
)

type Note struct{
	Info string
	UpdatedAt string
}

type Notebook struct{
	Notes []Note
}

func newNote(info string) Note{
	return Note{
		Info: info,
		UpdatedAt: time.Now().Format("15:04 02/01/2006"),
	}
}

func (n *Note) update(info string){
	n.Info = info
	n.UpdatedAt = time.Now().Format("15:04 02/01/2006")
}

func NewNotebook(maxNotes int) Notebook{
	return Notebook{
		make([]Note, 0, maxNotes),
	}
}

func (nb *Notebook) Add(info string) error{
	if info == ""{
		return ErrEmptyNote
	}
	if len(nb.Notes) < cap(nb.Notes){
		nb.Notes = append(nb.Notes, newNote(info))
		return nil
	}
	return ErrNotebookFull
}

func (nb *Notebook) Delete(id int) error{
	if id > 0 && len(nb.Notes) > (id - 1){
		nb.Notes = slices.Delete(nb.Notes, id - 1, id)
		return nil
	}
	return ErrInvalidNoteID
}

func (nb *Notebook) Update(id int, info string) error{
	if id > 0 && len(nb.Notes) > (id - 1){
		nb.Notes[id - 1].update(info)
		return nil
	}
	return ErrInvalidNoteID
}

func (nb *Notebook) Clear(){
	nb.Notes = make([]Note, 0, cap(nb.Notes))
}

