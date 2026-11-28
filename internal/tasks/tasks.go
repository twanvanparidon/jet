// Package tasks loads the task list the picker shows, from task's JSON
// listing (`task --list-all --json --nested --no-status`).
package tasks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"sort"
)

// Task is one task from the listing.
type Task struct {
	Name    string   `json:"name"`
	Desc    string   `json:"desc"`
	Summary string   `json:"summary"`
	Aliases []string `json:"aliases"`
}

// Category groups the tasks whose name starts with the same segment:
// `k3d:up` and `k3d:create` are in category `k3d`, and so is a deeper
// `k3d:node:add`. See ADR 0010.
type Category struct {
	Name  string
	Tasks []Task
}

// Listing is every task, split into root tasks (no colon in the name) and
// categories. Tasks are sorted by name, categories by name.
type Listing struct {
	Root       []Task
	Categories []Category
}

// Args are the arguments jet passes to task for the listing. --no-status
// keeps task from running every task's status checks.
var Args = []string{"--list-all", "--json", "--nested", "--no-status"}

// Error is a failed listing: task's exit code and its stderr, which jet
// shows as is (for example "No Taskfile found").
type Error struct {
	ExitCode int
	Stderr   []byte
}

func (e *Error) Error() string {
	return fmt.Sprintf("task exited with code %d: %s", e.ExitCode, bytes.TrimSpace(e.Stderr))
}

// Load runs task in dir ("" for the current directory) and parses its listing.
func Load(taskBin, dir string) (Listing, error) {
	cmd := exec.Command(taskBin, Args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return Listing{}, &Error{ExitCode: exit.ExitCode(), Stderr: stderr.Bytes()}
		}
		return Listing{}, err
	}
	return Parse(stdout.Bytes())
}

// namespace mirrors one level of task's nested JSON.
type namespace struct {
	Tasks      []Task                `json:"tasks"`
	Namespaces map[string]*namespace `json:"namespaces"`
}

// Parse reads task's nested JSON listing.
func Parse(data []byte) (Listing, error) {
	var root namespace
	if err := json.Unmarshal(data, &root); err != nil {
		return Listing{}, fmt.Errorf("parse task listing: %w", err)
	}
	l := Listing{Root: sorted(root.Tasks)}
	for name, ns := range root.Namespaces {
		var all []Task
		collect(ns, &all)
		l.Categories = append(l.Categories, Category{Name: name, Tasks: sorted(all)})
	}
	sort.Slice(l.Categories, func(i, j int) bool { return l.Categories[i].Name < l.Categories[j].Name })
	return l, nil
}

func collect(ns *namespace, out *[]Task) {
	if ns == nil {
		return
	}
	*out = append(*out, ns.Tasks...)
	for _, child := range ns.Namespaces {
		collect(child, out)
	}
}

func sorted(ts []Task) []Task {
	out := make([]Task, len(ts))
	copy(out, ts)
	for i := range out {
		if out[i].Aliases == nil {
			out[i].Aliases = []string{}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// All returns every task, root tasks first, then each category's.
func (l Listing) All() []Task {
	out := append([]Task{}, l.Root...)
	for _, c := range l.Categories {
		out = append(out, c.Tasks...)
	}
	return out
}
