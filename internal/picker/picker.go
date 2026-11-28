// Package picker is jet's interactive task menu: a fuzzy filter over task
// names and descriptions. See docs/components/picker.md.
package picker

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/sahilm/fuzzy"

	"github.com/twanvanparidon/jet/internal/tasks"
)

// ErrCancelled is returned when the user leaves without picking a task.
var ErrCancelled = errors.New("picker cancelled")

// Item is one entry in the menu.
type Item struct {
	Name string
	Desc string
}

// Items returns the menu entries for a listing: tasks with a desc, the same
// set `task --list` shows, or every task when all is true (ADR 0006).
func Items(l tasks.Listing, all bool) []Item {
	var items []Item
	for _, t := range l.All() {
		if t.Desc == "" && !all {
			continue
		}
		items = append(items, Item{Name: t.Name, Desc: t.Desc})
	}
	return items
}

// Pick shows the menu on out, reads keys from in, and returns the chosen
// task name, or ErrCancelled.
func Pick(items []Item, in io.Reader, out io.Writer) (string, error) {
	final, err := tea.NewProgram(New(items), tea.WithInput(in), tea.WithOutput(out)).Run()
	if err != nil {
		return "", err
	}
	m := final.(Model)
	if m.cancelled || m.chosen == "" {
		return "", ErrCancelled
	}
	return m.chosen, nil
}

// maxRows is how many matches the menu shows at once.
const maxRows = 10

var (
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
	nameStyle   = lipgloss.NewStyle().Bold(true)
	matchStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	descStyle   = lipgloss.NewStyle().Faint(true)
)

// Model is the Bubble Tea model behind Pick, exported for tests.
type Model struct {
	input     textinput.Model
	items     []Item
	matches   []match
	cursor    int
	offset    int
	chosen    string
	cancelled bool
}

type match struct {
	item    int
	indexes []int // matched characters in Item.Name, for highlighting
}

// New returns a model with every item matching.
func New(items []Item) Model {
	in := textinput.New()
	in.Prompt = "> "
	in.Placeholder = "Pick a task..."
	in.Focus()
	m := Model{input: in, items: items}
	m.filter()
	return m
}

func (m Model) Init() tea.Cmd { return textinput.Blink }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.Keystroke() {
		case "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit
		case "enter":
			if len(m.matches) > 0 {
				m.chosen = m.items[m.matches[m.cursor].item].Name
				return m, tea.Quit
			}
			return m, nil
		case "up", "ctrl+p", "shift+tab":
			m.move(-1)
			return m, nil
		case "down", "ctrl+n", "tab":
			m.move(1)
			return m, nil
		}
	}
	before := m.input.Value()
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != before {
		m.filter()
	}
	return m, cmd
}

func (m *Model) move(delta int) {
	if len(m.matches) == 0 {
		return
	}
	m.cursor = (m.cursor + delta + len(m.matches)) % len(m.matches)
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+maxRows {
		m.offset = m.cursor - maxRows + 1
	}
}

// filter keeps the listing order for an empty query. Otherwise tasks whose
// name matches come first, by fuzzy score; then tasks that only match
// through "name desc".
func (m *Model) filter() {
	m.cursor, m.offset = 0, 0
	m.matches = m.matches[:0]
	query := m.input.Value()
	if query == "" {
		for i := range m.items {
			m.matches = append(m.matches, match{item: i})
		}
		return
	}
	seen := make(map[int]bool)
	for _, r := range fuzzy.FindFrom(query, nameSource(m.items)) {
		seen[r.Index] = true
		m.matches = append(m.matches, match{item: r.Index, indexes: r.MatchedIndexes})
	}
	for _, r := range fuzzy.FindFrom(query, lineSource(m.items)) {
		if !seen[r.Index] {
			m.matches = append(m.matches, match{item: r.Index})
		}
	}
}

type nameSource []Item

func (s nameSource) String(i int) string { return s[i].Name }
func (s nameSource) Len() int            { return len(s) }

type lineSource []Item

func (s lineSource) String(i int) string { return s[i].Name + " " + s[i].Desc }
func (s lineSource) Len() int            { return len(s) }

func (m Model) View() tea.View {
	if m.chosen != "" || m.cancelled {
		return tea.NewView("")
	}
	var b strings.Builder
	b.WriteString(m.input.View())
	b.WriteString("\n")
	end := min(m.offset+maxRows, len(m.matches))
	for i := m.offset; i < end; i++ {
		mt := m.matches[i]
		it := m.items[mt.item]
		prefix := "  "
		if i == m.cursor {
			prefix = cursorStyle.Render("❯ ")
		}
		b.WriteString(prefix + highlight(it.Name, mt.indexes))
		if it.Desc != "" {
			b.WriteString("  " + descStyle.Render(it.Desc))
		}
		b.WriteString("\n")
	}
	if len(m.matches) == 0 {
		b.WriteString(descStyle.Render("  no matching task") + "\n")
	}
	fmt.Fprintf(&b, "%s\n", descStyle.Render(fmt.Sprintf("  %d/%d", len(m.matches), len(m.items))))
	return tea.NewView(b.String())
}

func highlight(name string, indexes []int) string {
	if len(indexes) == 0 {
		return nameStyle.Render(name)
	}
	hit := make(map[int]bool, len(indexes))
	for _, i := range indexes {
		hit[i] = true
	}
	var b strings.Builder
	for i, r := range name {
		if hit[i] {
			b.WriteString(matchStyle.Render(string(r)))
		} else {
			b.WriteString(nameStyle.Render(string(r)))
		}
	}
	return b.String()
}
