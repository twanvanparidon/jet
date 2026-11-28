package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// reference/config.md: a missing file uses the defaults.
func TestLoadMissingFile(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg != Default() {
		t.Errorf("cfg = %+v, want defaults", cfg)
	}
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    int
		wantErr string
	}{
		{"steps_from is read", "picker:\n  steps_from: 3\n", 3, ""},
		{"0 never steps", "picker:\n  steps_from: 0\n", 0, ""},
		{"missing key keeps default", "picker: {}\n", 5, ""},
		{"empty file keeps defaults", "", 5, ""},
		{"comments only keep defaults", "# nothing yet\n", 5, ""},
		{"invalid YAML names the line", "picker:\n  steps_from: [\n", 5, "line"},
		{"unknown key is an error", "picker:\n  steps-from: 3\n", 5, "steps-from"},
		{"negative is an error", "picker:\n  steps_from: -1\n", 5, "0 or more"},
		{"wrong type is an error", "picker:\n  steps_from: many\n", 5, "line 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := write(t, tt.content)
			cfg, err := Load(path)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			} else {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) || !strings.Contains(err.Error(), path) {
					t.Fatalf("err = %v, want one with %q and the path", err, tt.wantErr)
				}
			}
			if cfg.Picker.StepsFrom != tt.want {
				t.Errorf("steps_from = %d, want %d", cfg.Picker.StepsFrom, tt.want)
			}
		})
	}
}

func TestPath(t *testing.T) {
	t.Setenv("HOME", "/home/someone")
	got, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if got != "/home/someone/.jet/config.yaml" {
		t.Errorf("Path() = %q", got)
	}
}
