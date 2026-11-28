// Package config reads jet's optional user config, ~/.jet/config.yaml.
// See docs/reference/config.md and ADR 0005.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

// Config holds every user setting.
type Config struct {
	Picker Picker `yaml:"picker"`
}

// Picker holds the picker settings.
type Picker struct {
	// StepsFrom is how many categories a project needs before the picker
	// asks for a category first. 0 never steps.
	StepsFrom int `yaml:"steps_from"`
}

// Default is the config used for missing files and missing keys.
func Default() Config {
	return Config{Picker: Picker{StepsFrom: 5}}
}

// Path is the user config location: ~/.jet/config.yaml.
func Path() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".jet", "config.yaml"), nil
}

// Load reads the config at path. A missing file gives Default without an
// error. Unknown keys and invalid values are errors that name the file, so a
// typo like steps-from does not go unnoticed.
func Load(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil && !errors.Is(err, io.EOF) {
		return Default(), fmt.Errorf("%s: %w", path, err)
	}
	if cfg.Picker.StepsFrom < 0 {
		return Default(), fmt.Errorf("%s: picker.steps_from must be 0 or more, got %d", path, cfg.Picker.StepsFrom)
	}
	return cfg, nil
}
