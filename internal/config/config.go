package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

var (
	ErrInvalidMaxNotes = errors.New("invalid max notes")
)

type Config struct {
	MaxNotes      int
	ConfirmDelete bool
}

func Default() Config {
	return Config{
		MaxNotes:      5,
		ConfirmDelete: true,
	}
}

func (cfg *Config) SetMaxNotes(maxNotes int) error {
	if maxNotes >= 3 && maxNotes <= 10 {
		cfg.MaxNotes = maxNotes
		return nil
	}
	return ErrInvalidMaxNotes
}

func Load() (config Config, err error) {
	path, err := configFilePath()
	if err != nil {
		return Config{0, false}, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			cfg := Default()
			return cfg, cfg.Save()
		}
		return Config{0, false}, err
	}
	err = json.Unmarshal(data, &config)
	return config, err
}

func (config Config) Save() error {
	path, err := configFilePath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	data, err := json.Marshal(config)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func configFilePath() (path string, err error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "easy-notes", "config.json"), nil
}
