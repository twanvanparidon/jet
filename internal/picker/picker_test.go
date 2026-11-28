package picker

import (
	"os"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/twanvanparidon/jet/internal/tasks"
)

func listing(t *testing.T) tasks.Listing {
	t.Helper()
	data, err := os.ReadFile("../tasks/testdata/listing.json")
	if err != nil {
		t.Fatal(err)
	}
	l, err := tasks.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func names(items []Item) []string {
	var out []string
	for _, it := range items {
		out = append(out, it.Name)
	}
	return out
}

// reference: the picker shows tasks with a desc; --all shows every task
// task lists (it leaves internal tasks out).
func TestItems(t *testing.T) {
	l := listing(t)
	got := names(Items(l, false))
	want := []string{"lint", "cluster:init", "k3d:up", "k8s:lint:render"}
	if !equal(got, want) {
		t.Errorf("Items(all=false) = %v, want %v", got, want)
	}
	all := names(Items(l, true))
	if len(all) != 6 || !contains(all, "helper") || !contains(all, "k3d:create") {
		t.Errorf("Items(all=true) = %v, want every task", all)
	}
}

func press(m Model, keys ...tea.KeyPressMsg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	for _, k := range keys {
		var next tea.Model
		next, cmd = m.Update(k)
		m = next.(Model)
	}
	return m, cmd
}

func typed(s string) []tea.KeyPressMsg {
	var out []tea.KeyPressMsg
	for _, r := range s {
		out = append(out, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return out
}

var (
	enter = tea.KeyPressMsg{Code: tea.KeyEnter}
	esc   = tea.KeyPressMsg{Code: tea.KeyEscape}
	down  = tea.KeyPressMsg{Code: tea.KeyDown}
	up    = tea.KeyPressMsg{Code: tea.KeyUp}
)

func testItems() []Item {
	return []Item{
		{"lint", "Run every lint step."},
		{"cluster:init", "Create the cluster."},
		{"k3d:up", "Create or start the cluster."},
		{"k3d:stop", "Stop the cluster."},
	}
}

func TestEnterPicksFirstMatch(t *testing.T) {
	m, cmd := press(New(testItems()), enter)
	if m.chosen != "lint" || cmd == nil {
		t.Errorf("chosen = %q, want lint and a quit command", m.chosen)
	}
}

func TestTypingFilters(t *testing.T) {
	m, _ := press(New(testItems()), append(typed("k3dst"), enter)...)
	if m.chosen != "k3d:stop" {
		t.Errorf("chosen = %q, want k3d:stop", m.chosen)
	}
}

func TestDescriptionMatches(t *testing.T) {
	m, _ := press(New(testItems()), append(typed("every lint"), enter)...)
	if m.chosen != "lint" {
		t.Errorf("chosen = %q, want lint", m.chosen)
	}
}

func TestArrowsMoveAndWrap(t *testing.T) {
	m, _ := press(New(testItems()), down, down, enter)
	if m.chosen != "k3d:up" {
		t.Errorf("down twice: chosen = %q, want k3d:up", m.chosen)
	}
	m, _ = press(New(testItems()), up, enter)
	if m.chosen != "k3d:stop" {
		t.Errorf("up wraps: chosen = %q, want k3d:stop", m.chosen)
	}
}

// reference: Esc runs nothing.
func TestEscCancels(t *testing.T) {
	m, cmd := press(New(testItems()), esc)
	if !m.cancelled || m.chosen != "" || cmd == nil {
		t.Errorf("cancelled = %v, chosen = %q", m.cancelled, m.chosen)
	}
}

func TestEnterWithoutMatchDoesNothing(t *testing.T) {
	m, _ := press(New(testItems()), append(typed("zzzz"), enter)...)
	if m.chosen != "" || m.cancelled {
		t.Errorf("chosen = %q, cancelled = %v", m.chosen, m.cancelled)
	}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
