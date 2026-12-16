package note

import (
	"errors"
	"slices"
	"time"
	"unicode/utf8"
)

const MaxNoteLength = 200

var (
	ErrNotebookFull  = errors.New("notebook is full")
	ErrInvalidNoteID = errors.New("invalid note id")
	ErrEmptyNote     = errors.New("the note is empty")
	ErrInvalidLength = errors.New("the length is incorrect")
)

type Note struct {
	Info      string
	UpdatedAt string
}

type Notebook struct {
	Notes []Note
}

func newNote(info string) Note {
	return Note{
		Info:      info,
		UpdatedAt: time.Now().Format("02 Jan 15:04"),
	}
}

func (n *Note) update(info string) {
	n.Info = info
	n.UpdatedAt = time.Now().Format("02 Jan 15:04")
}

func NewNotebook(maxNotes int) Notebook {
	return Notebook{
		make([]Note, 0, maxNotes),
	}
}

func (nb *Notebook) Add(info string) error {
	if info == "" {
		return ErrEmptyNote
	}
	if utf8.RuneCountInString(info) > MaxNoteLength {
		return ErrInvalidLength
	}
	if len(nb.Notes) < cap(nb.Notes) {
		nb.Notes = append(nb.Notes, newNote(info))
		return nil
	}
	return ErrNotebookFull
}

func (nb *Notebook) Delete(id int) {
	nb.Notes = slices.Delete(nb.Notes, id-1, id)
}

func (nb *Notebook) Update(id int, info string) error {
	if info == "" {
		return ErrEmptyNote
	}
	if utf8.RuneCountInString(info) > MaxNoteLength {
		return ErrInvalidLength
	}
	nb.Notes[id-1].update(info)
	return nil
}

func (nb *Notebook) Clear(maxNotes int) {
	nb.Notes = make([]Note, 0, maxNotes)
}

func (nb *Notebook) SetMaxNotes(maxNotes int) error {
	if maxNotes >= len(nb.Notes) {
		newNotes := make([]Note, len(nb.Notes), maxNotes)
		copy(newNotes, nb.Notes)
		nb.Notes = newNotes
		return nil
	}
	return ErrInvalidLength
}

func (nb *Notebook) ViewNote(id int) string {
	return nb.Notes[id-1].Info
}

func (nb *Notebook) Exists(id int) bool {
	return id > 0 && len(nb.Notes) > (id-1)
}
