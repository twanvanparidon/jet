// Package scaffold writes the Taskfile layout jet expects: `jet init` and
// `jet add <category>`. See ADR 0008 and docs/components/scaffold.md.
//
// Edits to an existing root Taskfile are text insertions, not a YAML
// round trip, so comments, blank lines, quoting and order stay as written.
package scaffold

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// RootNames are the root Taskfile names go-task looks for, in its order.
var RootNames = []string{"Taskfile.yml", "taskfile.yml", "Taskfile.yaml", "taskfile.yaml"}

// Root is what `jet init` writes.
const Root = `version: '3'

includes: {}

tasks:
  # Runs for plain ` + "`task`" + `; lists what there is. No desc, so the jet picker skips it.
  default:
    cmds:
      - task --list
`

// Category is what `jet add` writes for a new category.
const Category = `version: '3'

tasks: {}
`

// Init writes Root to dir/Taskfile.yml, unless a root Taskfile exists.
func Init(dir string) (string, error) {
	if existing := findRoot(dir); existing != "" {
		return "", fmt.Errorf("%s already exists", filepath.Base(existing))
	}
	path := filepath.Join(dir, "Taskfile.yml")
	return path, os.WriteFile(path, []byte(Root), 0o644)
}

var categoryRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// Add writes dir/.taskfiles/<category>.yml and includes it in the root
// Taskfile with dir: ., so its tasks run from the project root. It returns
// the paths of the new file and the root Taskfile.
func Add(dir, category string) (string, string, error) {
	if !categoryRe.MatchString(category) {
		return "", "", fmt.Errorf("category %q: use letters, digits, - and _, starting with a letter or digit", category)
	}
	root := findRoot(dir)
	if root == "" {
		return "", "", errors.New("no Taskfile.yml here; run jet init first")
	}
	file := filepath.Join(dir, ".taskfiles", category+".yml")
	if _, err := os.Stat(file); err == nil {
		return "", "", fmt.Errorf("%s already exists", rel(dir, file))
	}

	data, err := os.ReadFile(root)
	if err != nil {
		return "", "", err
	}
	updated, err := addInclude(data, category)
	if err != nil {
		return "", "", fmt.Errorf("%s: %w", filepath.Base(root), err)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(file, []byte(Category), 0o644); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(root, updated, 0o644); err != nil {
		return "", "", err
	}
	return file, root, nil
}

// findRoot returns the root Taskfile in dir, with its name as stored on
// disk: on case-insensitive filesystems Taskfile.yml also finds taskfile.yml.
func findRoot(dir string) string {
	entries, _ := os.ReadDir(dir)
	for _, name := range RootNames {
		for _, e := range entries {
			if strings.EqualFold(e.Name(), name) && !e.IsDir() {
				return filepath.Join(dir, e.Name())
			}
		}
	}
	for _, name := range RootNames {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil || !errors.Is(err, fs.ErrNotExist) {
			return p
		}
	}
	return ""
}

func rel(dir, path string) string {
	if r, err := filepath.Rel(dir, path); err == nil {
		return r
	}
	return path
}

// addInclude inserts an include for category into the root Taskfile text.
func addInclude(data []byte, category string) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("not a YAML mapping")
	}
	top := doc.Content[0]
	lines := strings.SplitAfter(string(data), "\n")

	var includesKey, includes, next *yaml.Node
	for i := 0; i+1 < len(top.Content); i += 2 {
		if top.Content[i].Value == "includes" {
			includesKey, includes = top.Content[i], top.Content[i+1]
			if i+2 < len(top.Content) {
				next = top.Content[i+2]
			}
		}
	}
	entry := func(indent string) string {
		return fmt.Sprintf("%s%s:\n%s  taskfile: ./.taskfiles/%s.yml\n%s  dir: .\n", indent, category, indent, category, indent)
	}

	switch {
	case includes == nil:
		// No includes yet: add a block before tasks:, or at the end.
		block := "includes:\n" + entry("  ") + "\n"
		at := len(lines)
		for i := 0; i+1 < len(top.Content); i += 2 {
			if top.Content[i].Value == "tasks" {
				at = top.Content[i].Line - 1
			}
		}
		return insert(lines, at, block), nil

	case includes.Kind != yaml.MappingNode:
		return nil, errors.New("includes is not a mapping")

	case includes.Style&yaml.FlowStyle != 0:
		if len(includes.Content) > 0 {
			return nil, errors.New("includes is written inline ({...}); write it as a block to use jet add")
		}
		// includes: {} becomes a block.
		i := includesKey.Line - 1
		lines[i] = strings.Replace(lines[i], "{}", "", 1)
		lines[i] = strings.TrimRight(lines[i], " \n") + "\n"
		return insert(lines, i+1, entry("  ")), nil
	}

	for i := 0; i < len(includes.Content); i += 2 {
		if includes.Content[i].Value == category {
			return nil, fmt.Errorf("includes already has %s", category)
		}
	}
	indent := strings.Repeat(" ", includes.Content[0].Column-1)
	// Insert after the last include: before the next top-level key, skipping
	// back over blank lines and top-level comments that belong to that key.
	at := len(lines)
	if next != nil {
		at = next.Line - 1
	}
	for at > includesKey.Line && isGap(lines[at-1]) {
		at--
	}
	return insert(lines, at, entry(indent)), nil
}

// isGap reports whether a line is blank or a comment at column 0.
func isGap(line string) bool {
	t := strings.TrimRight(line, "\r\n")
	return strings.TrimSpace(t) == "" || strings.HasPrefix(t, "#")
}

func insert(lines []string, at int, text string) []byte {
	if at > 0 && !strings.HasSuffix(lines[at-1], "\n") {
		lines[at-1] += "\n"
	}
	var b bytes.Buffer
	for _, l := range lines[:at] {
		b.WriteString(l)
	}
	b.WriteString(text)
	for _, l := range lines[at:] {
		b.WriteString(l)
	}
	return b.Bytes()
}
