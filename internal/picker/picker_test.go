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
func TestFromListing(t *testing.T) {
	l := listing(t)
	got := names(FromListing(l, false).Items())
	want := []string{"lint", "cluster:init", "k3d:up", "k8s:lint:render"}
	if !equal(got, want) {
		t.Errorf("FromListing(all=false) = %v, want %v", got, want)
	}
	all := names(FromListing(l, true).Items())
	if len(all) != 6 || !contains(all, "helper") || !contains(all, "k3d:create") {
		t.Errorf("FromListing(all=true) = %v, want every task", all)
	}
}

func TestFromListingDropsEmptyCategories(t *testing.T) {
	l := tasks.Listing{Categories: []tasks.Category{
		{Name: "k3d", Tasks: []tasks.Task{{Name: "k3d:create"}}},
		{Name: "flux", Tasks: []tasks.Task{{Name: "flux:up", Desc: "Up."}}},
	}}
	m := FromListing(l, false)
	if len(m.Groups) != 1 || m.Groups[0].Name != "flux" {
		t.Errorf("groups = %+v, want only flux", m.Groups)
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

func keys(groups ...[]tea.KeyPressMsg) []tea.KeyPressMsg {
	var out []tea.KeyPressMsg
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

var (
	enter     = []tea.KeyPressMsg{{Code: tea.KeyEnter}}
	esc       = []tea.KeyPressMsg{{Code: tea.KeyEscape}}
	down      = []tea.KeyPressMsg{{Code: tea.KeyDown}}
	up        = []tea.KeyPressMsg{{Code: tea.KeyUp}}
	backspace = []tea.KeyPressMsg{{Code: tea.KeyBackspace}}
)

// flat is a menu with two categories: below the default threshold.
func flat() Menu {
	return Menu{
		Root: []Item{{"lint", "Run every lint step."}},
		Groups: []Group{
			{"cluster", []Item{{"cluster:init", "Create the cluster."}}},
			{"k3d", []Item{{"k3d:up", "Create or start the cluster."}, {"k3d:stop", "Stop the cluster."}}},
		},
	}
}

func TestEnterPicksFirstMatch(t *testing.T) {
	m, cmd := press(New(flat(), 5), enter...)
	if m.chosen != "lint" || cmd == nil {
		t.Errorf("chosen = %q, want lint and a quit command", m.chosen)
	}
}

func TestTypingFilters(t *testing.T) {
	m, _ := press(New(flat(), 5), keys(typed("k3dst"), enter)...)
	if m.chosen != "k3d:stop" {
		t.Errorf("chosen = %q, want k3d:stop", m.chosen)
	}
}

func TestDescriptionMatches(t *testing.T) {
	m, _ := press(New(flat(), 5), keys(typed("every lint"), enter)...)
	if m.chosen != "lint" {
		t.Errorf("chosen = %q, want lint", m.chosen)
	}
}

func TestArrowsMoveAndWrap(t *testing.T) {
	m, _ := press(New(flat(), 5), keys(down, down, enter)...)
	if m.chosen != "k3d:up" {
		t.Errorf("down twice: chosen = %q, want k3d:up", m.chosen)
	}
	m, _ = press(New(flat(), 5), keys(up, enter)...)
	if m.chosen != "k3d:stop" {
		t.Errorf("up wraps: chosen = %q, want k3d:stop", m.chosen)
	}
}

// reference: Esc runs nothing.
func TestEscCancels(t *testing.T) {
	m, cmd := press(New(flat(), 5), esc...)
	if !m.cancelled || m.chosen != "" || cmd == nil {
		t.Errorf("cancelled = %v, chosen = %q", m.cancelled, m.chosen)
	}
}

func TestEnterWithoutMatchDoesNothing(t *testing.T) {
	m, _ := press(New(flat(), 5), keys(typed("zzzz"), enter)...)
	if m.chosen != "" || m.cancelled {
		t.Errorf("chosen = %q, cancelled = %v", m.chosen, m.cancelled)
	}
}

// ADR 0010: steps start at the threshold; 0 never steps.
func TestStepsFromThreshold(t *testing.T) {
	tests := []struct {
		stepsFrom int
		want      bool
	}{{0, false}, {1, true}, {2, true}, {3, false}}
	for _, tt := range tests {
		if got := New(flat(), tt.stepsFrom).stepped; got != tt.want {
			t.Errorf("stepsFrom=%d: stepped = %v, want %v", tt.stepsFrom, got, tt.want)
		}
	}
}

func rows(m Model) []string {
	var out []string
	for _, mt := range m.matches {
		e := m.entries[mt.entry]
		if e.category {
			out = append(out, e.name+"/")
		} else {
			out = append(out, e.name)
		}
	}
	return out
}

// ADR 0010: the first step shows categories, then tasks without a colon.
func TestFirstStepRows(t *testing.T) {
	got := rows(New(flat(), 2))
	want := []string{"cluster/", "k3d/", "lint"}
	if !equal(got, want) {
		t.Errorf("rows = %v, want %v", got, want)
	}
}

func TestStepIntoCategoryAndPick(t *testing.T) {
	m, _ := press(New(flat(), 2), keys(down, enter)...)
	if got, want := rows(m), []string{"k3d:up", "k3d:stop"}; !equal(got, want) {
		t.Fatalf("inside k3d: rows = %v, want %v", got, want)
	}
	m, _ = press(m, keys(down, enter)...)
	if m.chosen != "k3d:stop" {
		t.Errorf("chosen = %q, want k3d:stop", m.chosen)
	}
}

func TestBackFromCategory(t *testing.T) {
	inside, _ := press(New(flat(), 2), keys(down, enter)...)

	m, _ := press(inside, esc...)
	if m.cancelled || m.group != -1 {
		t.Errorf("esc inside a category: cancelled = %v, group = %d; want back at the first step", m.cancelled, m.group)
	}
	m, _ = press(inside, backspace...)
	if m.group != -1 {
		t.Errorf("backspace on empty input: group = %d, want the first step", m.group)
	}
	m, _ = press(inside, keys(typed("s"), backspace)...)
	if m.group == -1 {
		t.Error("backspace that deletes a character must not go back")
	}
}

// ADR 0010: typing a full name in the first step finds it without stepping.
func TestFirstStepMatchesFullNames(t *testing.T) {
	m, _ := press(New(flat(), 2), keys(typed("k3d:st"), enter)...)
	if m.chosen != "k3d:stop" {
		t.Errorf("chosen = %q, want k3d:stop", m.chosen)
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
