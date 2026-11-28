// Package picker is jet's interactive task menu: a fuzzy filter over task
// names and descriptions that steps by category once a project has many
// categories. See docs/components/picker.md and ADR 0010.
package picker

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/sahilm/fuzzy"

	"github.com/twanvanparidon/jet/internal/tasks"
)

// ErrCancelled is returned when the user leaves without picking a task.
var ErrCancelled = errors.New("picker cancelled")

// Item is one task in the menu.
type Item struct {
	Name string
	Desc string
}

// Group is a category and its tasks.
type Group struct {
	Name  string
	Items []Item
}

// Menu is what the picker shows: tasks without a colon, and categories.
type Menu struct {
	Root   []Item
	Groups []Group
}

// FromListing builds the menu for a listing: tasks with a desc, the same
// set `task --list` shows, or every task when all is true (ADR 0006).
// Categories without a visible task are left out.
func FromListing(l tasks.Listing, all bool) Menu {
	visible := func(ts []tasks.Task) []Item {
		var items []Item
		for _, t := range ts {
			if t.Desc != "" || all {
				items = append(items, Item{Name: t.Name, Desc: t.Desc})
			}
		}
		return items
	}
	m := Menu{Root: visible(l.Root)}
	for _, c := range l.Categories {
		if items := visible(c.Tasks); len(items) > 0 {
			m.Groups = append(m.Groups, Group{Name: c.Name, Items: items})
		}
	}
	return m
}

// Items returns every task in the menu, root tasks first.
func (m Menu) Items() []Item {
	out := append([]Item{}, m.Root...)
	for _, g := range m.Groups {
		out = append(out, g.Items...)
	}
	return out
}

// Pick shows the menu on out, reads keys from in, and returns the chosen
// task name, or ErrCancelled. The menu steps by category when it has at
// least stepsFrom categories; 0 never steps.
func Pick(menu Menu, stepsFrom int, in io.Reader, out io.Writer) (string, error) {
	model := New(menu, stepsFrom)
	final, err := tea.NewProgram(model, tea.WithInput(in), tea.WithOutput(out)).Run()
	// Bubble Tea leaves its last frame on screen when it exits inline: it
	// moves below the frame and only erases what follows. Erase the menu.
	if h := *model.drawn; h > 0 {
		fmt.Fprintf(out, "\x1b[%dA\r\x1b[J", h)
	}
	if err != nil {
		return "", err
	}
	m := final.(Model)
	if m.cancelled || m.chosen == "" {
		return "", ErrCancelled
	}
	return m.chosen, nil
}

// maxRows is how many entries the menu shows at once.
const maxRows = 10

var (
	cursorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
	nameStyle     = lipgloss.NewStyle().Bold(true)
	matchStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	categoryStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Bold(true)
	descStyle     = lipgloss.NewStyle().Faint(true)
)

// entry is one row: a task, or a category to step into.
type entry struct {
	name     string
	desc     string
	category bool
}

// Model is the Bubble Tea model behind Pick, exported for tests.
type Model struct {
	input   textinput.Model
	menu    Menu
	stepped bool
	group   int // index into menu.Groups while inside a category, else -1

	entries   []entry
	matches   []match
	cursor    int
	offset    int
	chosen    string
	cancelled bool

	width int  // terminal width; rows are cut to it so each takes one line
	drawn *int // lines in the last menu frame, shared with Pick to erase it
}

type match struct {
	entry   int
	indexes []int // matched characters in the name, for highlighting
}

// New returns a model for menu. It steps when the menu has at least
// stepsFrom categories and stepsFrom is above 0.
func New(menu Menu, stepsFrom int) Model {
	in := textinput.New()
	in.Prompt = "> "
	in.Placeholder = "Pick a task..."
	in.Focus()
	m := Model{
		input:   in,
		menu:    menu,
		stepped: stepsFrom > 0 && len(menu.Groups) >= stepsFrom,
		group:   -1,
		drawn:   new(int),
	}
	m.refresh()
	return m
}

func (m Model) Init() tea.Cmd { return textinput.Blink }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width = size.Width
		return m, nil
	}
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.Keystroke() {
		case "ctrl+c":
			m.cancelled = true
			return m, tea.Quit
		case "esc":
			if m.group >= 0 {
				m.back()
				return m, nil
			}
			m.cancelled = true
			return m, tea.Quit
		case "backspace":
			if m.group >= 0 && m.input.Value() == "" {
				m.back()
				return m, nil
			}
		case "enter":
			return m.choose()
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
		m.refresh()
	}
	return m, cmd
}

func (m Model) choose() (tea.Model, tea.Cmd) {
	if len(m.matches) == 0 {
		return m, nil
	}
	e := m.entries[m.matches[m.cursor].entry]
	if !e.category {
		m.chosen = e.name
		return m, tea.Quit
	}
	for i, g := range m.menu.Groups {
		if g.Name == e.name {
			m.group = i
		}
	}
	m.input.SetValue("")
	m.refresh()
	return m, nil
}

func (m *Model) back() {
	m.group = -1
	m.input.SetValue("")
	m.refresh()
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

// refresh rebuilds the rows for the current step and query.
//
//   - Not stepped: every task.
//   - First step, no query: categories, then tasks without a colon.
//   - First step, with a query: categories and every task, so typing a full
//     name like k3d:st finds k3d:start without stepping in (ADR 0010).
//   - Inside a category: its tasks.
func (m *Model) refresh() {
	tasks := func(items []Item) []entry {
		out := make([]entry, 0, len(items))
		for _, it := range items {
			out = append(out, entry{name: it.Name, desc: it.Desc})
		}
		return out
	}
	categories := func() []entry {
		out := make([]entry, 0, len(m.menu.Groups))
		for _, g := range m.menu.Groups {
			out = append(out, entry{name: g.Name, desc: plural(len(g.Items), "task"), category: true})
		}
		return out
	}
	switch {
	case !m.stepped:
		m.entries = tasks(m.menu.Items())
	case m.group >= 0:
		m.entries = tasks(m.menu.Groups[m.group].Items)
	case m.input.Value() == "":
		m.entries = append(categories(), tasks(m.menu.Root)...)
	default:
		m.entries = append(categories(), tasks(m.menu.Items())...)
	}
	m.filter()
}

// filter keeps the row order for an empty query. Otherwise rows whose name
// matches come first, by fuzzy score; then rows that only match through
// "name desc".
func (m *Model) filter() {
	m.cursor, m.offset = 0, 0
	m.matches = m.matches[:0]
	query := m.input.Value()
	if query == "" {
		for i := range m.entries {
			m.matches = append(m.matches, match{entry: i})
		}
		return
	}
	seen := make(map[int]bool)
	for _, r := range fuzzy.FindFrom(query, nameSource(m.entries)) {
		seen[r.Index] = true
		m.matches = append(m.matches, match{entry: r.Index, indexes: r.MatchedIndexes})
	}
	for _, r := range fuzzy.FindFrom(query, lineSource(m.entries)) {
		if !seen[r.Index] {
			m.matches = append(m.matches, match{entry: r.Index})
		}
	}
}

type nameSource []entry

func (s nameSource) String(i int) string { return s[i].name }
func (s nameSource) Len() int            { return len(s) }

type lineSource []entry

func (s lineSource) String(i int) string { return s[i].name + " " + s[i].desc }
func (s lineSource) Len() int            { return len(s) }

func (m Model) View() tea.View {
	if m.chosen != "" || m.cancelled {
		return tea.NewView("")
	}
	var b strings.Builder
	if m.group >= 0 {
		b.WriteString(categoryStyle.Render(m.menu.Groups[m.group].Name) + descStyle.Render("  (esc to go back)") + "\n")
	}
	b.WriteString(m.input.View())
	b.WriteString("\n")
	end := min(m.offset+maxRows, len(m.matches))
	for i := m.offset; i < end; i++ {
		mt := m.matches[i]
		e := m.entries[mt.entry]
		prefix := "  "
		if i == m.cursor {
			prefix = cursorStyle.Render("❯ ")
		}
		name := highlight(e.name, mt.indexes, nameStyle)
		if e.category {
			name = highlight(e.name, mt.indexes, categoryStyle) + categoryStyle.Render(" ›")
		}
		b.WriteString(prefix + name)
		if e.desc != "" {
			b.WriteString("  " + descStyle.Render(e.desc))
		}
		b.WriteString("\n")
	}
	if len(m.matches) == 0 {
		b.WriteString(descStyle.Render("  no match") + "\n")
	}
	fmt.Fprintf(&b, "%s\n", descStyle.Render(fmt.Sprintf("  %d/%d", len(m.matches), len(m.entries))))
	content := b.String()
	if m.width > 0 {
		lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
		for i, l := range lines {
			lines[i] = ansi.Truncate(l, m.width-1, "…")
		}
		content = strings.Join(lines, "\n") + "\n"
	}
	*m.drawn = strings.Count(content, "\n")
	return tea.NewView(content)
}

func highlight(name string, indexes []int, base lipgloss.Style) string {
	if len(indexes) == 0 {
		return base.Render(name)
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
			b.WriteString(base.Render(string(r)))
		}
	}
	return b.String()
}

func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}
