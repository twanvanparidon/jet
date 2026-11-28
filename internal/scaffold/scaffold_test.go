package scaffold

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddInclude(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{
			name: "empty flow includes becomes a block",
			in:   "version: '3'\n\nincludes: {}\n\ntasks: {}\n",
			want: "version: '3'\n\nincludes:\n  k3d:\n    taskfile: ./.taskfiles/k3d.yml\n    dir: .\n\ntasks: {}\n",
		},
		{
			name: "appends after the last include, keeping comments and blank lines",
			in:   "version: '3'\n\nincludes:\n  # Cluster lifecycle\n  k3d:\n    taskfile: ./.taskfiles/k3d.yml\n    dir: .\n    vars:\n      CLUSTER_NAME: dev # k3d names it k3d-dev\n\n# Project tasks\ntasks:\n  lint:\n    cmds: [echo lint]\n",
			want: "version: '3'\n\nincludes:\n  # Cluster lifecycle\n  k3d:\n    taskfile: ./.taskfiles/k3d.yml\n    dir: .\n    vars:\n      CLUSTER_NAME: dev # k3d names it k3d-dev\n  flux:\n    taskfile: ./.taskfiles/flux.yml\n    dir: .\n\n# Project tasks\ntasks:\n  lint:\n    cmds: [echo lint]\n",
		},
		{
			name: "keeps the existing indentation",
			in:   "version: '3'\nincludes:\n    k3d:\n        taskfile: ./.taskfiles/k3d.yml\n",
			want: "version: '3'\nincludes:\n    k3d:\n        taskfile: ./.taskfiles/k3d.yml\n    flux:\n      taskfile: ./.taskfiles/flux.yml\n      dir: .\n",
		},
		{
			name: "adds includes before tasks when missing",
			in:   "version: '3'\n\ntasks:\n  lint:\n    cmds: [echo lint]\n",
			want: "version: '3'\n\nincludes:\n  flux:\n    taskfile: ./.taskfiles/flux.yml\n    dir: .\n\ntasks:\n  lint:\n    cmds: [echo lint]\n",
		},
		{
			name: "file without a final newline",
			in:   "version: '3'\nincludes:\n  k3d:\n    taskfile: ./.taskfiles/k3d.yml",
			want: "version: '3'\nincludes:\n  k3d:\n    taskfile: ./.taskfiles/k3d.yml\n  flux:\n    taskfile: ./.taskfiles/flux.yml\n    dir: .\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			category := "flux"
			if strings.Contains(tt.name, "flow") {
				category = "k3d"
			}
			got, err := addInclude([]byte(tt.in), category)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestAddIncludeErrors(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"duplicate", "includes:\n  k3d:\n    taskfile: x.yml\n", "already has k3d"},
		{"inline includes with entries", "includes: {flux: x.yml}\n", "inline"},
		{"includes not a mapping", "includes: [a]\n", "not a mapping"},
		{"invalid YAML", "includes: [\n", "yaml"},
	}
	for _, tt := range tests {
		_, err := addInclude([]byte(tt.in), "k3d")
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want %q", tt.name, err, tt.want)
		}
	}
}

// reference: neither command overwrites an existing file.
func TestNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "taskfile.yaml"), []byte("version: '3'\n"), 0o644)
	if _, err := Init(dir); err == nil || !strings.Contains(err.Error(), "taskfile.yaml already exists") {
		t.Errorf("Init over an existing taskfile.yaml: err = %v", err)
	}

	dir = t.TempDir()
	if _, err := Init(dir); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(dir, ".taskfiles"), 0o755)
	os.WriteFile(filepath.Join(dir, ".taskfiles", "k3d.yml"), []byte("keep me"), 0o644)
	if _, _, err := Add(dir, "k3d"); err == nil {
		t.Error("Add over an existing category file: want an error")
	}
	if data, _ := os.ReadFile(filepath.Join(dir, ".taskfiles", "k3d.yml")); string(data) != "keep me" {
		t.Error("existing category file changed")
	}
}

func TestAddNeedsRoot(t *testing.T) {
	if _, _, err := Add(t.TempDir(), "k3d"); err == nil || !strings.Contains(err.Error(), "jet init") {
		t.Errorf("err = %v, want a hint to run jet init", err)
	}
}

func TestAddRejectsBadNames(t *testing.T) {
	for _, name := range []string{"", "k3d:up", "../x", "a b", "-x"} {
		if _, _, err := Add(t.TempDir(), name); err == nil {
			t.Errorf("Add(%q): want an error", name)
		}
	}
}

// reference: task --list-all works right after jet init and jet add.
func TestTaskAcceptsTheResult(t *testing.T) {
	if _, err := exec.LookPath("task"); err != nil {
		t.Skip("task is not installed")
	}
	dir := t.TempDir()
	if _, err := Init(dir); err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"k3d", "flux"} {
		if _, _, err := Add(dir, c); err != nil {
			t.Fatal(err)
		}
	}
	// A task in a category proves the include and dir: . resolve.
	os.WriteFile(filepath.Join(dir, ".taskfiles", "k3d.yml"), []byte("version: '3'\ntasks:\n  where:\n    cmds: [pwd]\n"), 0o644)
	out, err := exec.Command("task", "--dir", dir, "--list-all").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "k3d:where") || !strings.Contains(string(out), "default") {
		t.Fatalf("task --list-all: %v\n%s", err, out)
	}
	out, err = exec.Command("task", "--dir", dir, "--silent", "k3d:where").Output()
	real, _ := filepath.EvalSymlinks(dir)
	ran, _ := filepath.EvalSymlinks(strings.TrimSpace(string(out)))
	if err != nil || ran != real {
		t.Errorf("k3d:where ran in %q, want the project root %q (%v)", strings.TrimSpace(string(out)), real, err)
	}
}

// TestMain drops TASK_ variables from the user's shell, so tests that run
// the real task see its defaults.
func TestMain(m *testing.M) {
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "TASK_") {
			os.Unsetenv(name)
		}
	}
	os.Exit(m.Run())
}
