package storage

import (
	"encoding/gob"
	"errors"
	"os"
	"path/filepath"

	"github.com/dariiolopeez/easy-notes/internal/note"
)

func SaveSnapshot(nb note.Notebook) error {
	path, err := storageFilePath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return gob.NewEncoder(f).Encode(nb)
}

func LoadSnapshot(maxNotes int) (nb note.Notebook, err error) {
	path, err := storageFilePath()
	if err != nil {
		return note.Notebook{}, err
	}
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return note.NewNotebook(maxNotes), nil
		}
		return note.Notebook{}, err
	}
	defer f.Close()
	err = gob.NewDecoder(f).Decode(&nb)
	return nb, err
}

func storageFilePath() (path string, err error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "easy-notes", "snapshots.gob"), nil
}

func HasSnapshot() (snap bool, err error) {
	path, err := storageFilePath()
	if err != nil {
		return false, err
	}
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
