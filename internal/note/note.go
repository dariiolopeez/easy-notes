package note

import (
	"time"
)

type Note struct{
	Info string
	UpdatedAt string
}

func NewNote(info string) Note{
	return Note{
		Info: info,
		UpdatedAt: time.Now().Format("15:04 02/01/2006"),
	}
}

func (n *Note) UpdateNote(info string){
	n.Info = info
	n.UpdatedAt = time.Now().Format("15:04 02/01/2006")
}

