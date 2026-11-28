package window

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/twanvanparidon/jet/internal/golden"
)

// screen is a minimal terminal: enough of cursor-up, clear-to-end, carriage
// return and newline to show what the renderer leaves on screen.
type screen struct {
	rows []string
	row  int
	col  int
}

var escRe = regexp.MustCompile(`^\x1b\[([0-9;?<>=$]*)([ -/]*[@-~])`)

func (s *screen) Write(p []byte) (int, error) {
	text := string(p)
	for len(text) > 0 {
		if m := escRe.FindStringSubmatch(text); m != nil {
			switch m[2] {
			case "A":
				n, _ := strconv.Atoi(m[1])
				s.row = max(s.row-max(n, 1), 0)
			case "J":
				if s.row < len(s.rows) {
					s.rows = append(s.rows[:s.row], cut(s.rows[s.row], s.col))
				}
			case "K":
				if s.row < len(s.rows) {
					s.rows[s.row] = cut(s.rows[s.row], s.col)
				}
			}
			text = text[len(m[0]):]
			continue
		}
		r, size := []rune(text)[0], len(string([]rune(text)[0]))
		text = text[size:]
		switch r {
		case '\r':
			s.col = 0
		case '\n':
			s.row++
		default:
			for len(s.rows) <= s.row {
				s.rows = append(s.rows, "")
			}
			line := []rune(s.rows[s.row])
			for len(line) < s.col {
				line = append(line, ' ')
			}
			if s.col < len(line) {
				line[s.col] = r
			} else {
				line = append(line, r)
			}
			s.rows[s.row] = string(line)
			s.col++
		}
	}
	return len(p), nil
}

func cut(line string, col int) string {
	r := []rune(line)
	if col < len(r) {
		return string(r[:col])
	}
	return line
}

func (s *screen) String() string {
	var out []string
	for _, l := range s.rows {
		out = append(out, strings.TrimRight(l, " "))
	}
	return strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n"
}

func render(t *testing.T, name string, code int, opts Options) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "stream", "testdata", name+".stream"))
	if err != nil {
		t.Fatal(err)
	}
	var s screen
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	opts.Now = func() time.Time { return start }
	opts.Width = func() int { return 60 }
	r := New(&s, opts)
	for len(data) > 0 { // arrive in pieces, as from a terminal
		n := min(13, len(data))
		r.Write(data[:n])
		data = data[n:]
	}
	r.Finish(code)
	return s.String()
}

// reference/output.md: what each recorded run leaves on screen.
func TestFinalScreen(t *testing.T) {
	titles := map[string]string{"up": "Bring everything up", "inner": "Inner step"}
	tests := []struct {
		name string
		code int
	}{
		{"parallel", 0},
		{"fail", 201},
		{"prompt", 0},
		{"interactive", 0},
		{"watchrestart", 137}, // stopped by the recorder, like Ctrl+C
		{"watchfail", 137},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.name, tt.code, Options{Titles: titles})
			golden.Assert(t, filepath.Join("testdata", tt.name+".screen"), []byte(got))
		})
	}
}

func TestSuccessCollapsesToOneLine(t *testing.T) {
	got := render(t, "parallel", 0, Options{Titles: map[string]string{"up": "Bring everything up"}})
	// inner is called from a shell command: it prints into up's window and
	// gets none of its own (ADR 0020).
	if strings.Contains(got, "inner") {
		t.Errorf("nested call got a window:\n%s", got)
	}
	for _, want := range []string{"✓ Bring everything up (0s)", "✓ a (0s)", "✓ b (0s)"} {
		if !strings.Contains(got, want) {
			t.Errorf("screen lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "│") {
		t.Errorf("output lines stayed after success:\n%s", got)
	}
}

func TestFailureKeepsOutput(t *testing.T) {
	got := render(t, "fail", 201, Options{})
	if !strings.Contains(got, "before") || !strings.Contains(got, "✗ fail failed with exit code 3 (0s)") {
		t.Errorf("screen:\n%s", got)
	}
}

func TestCancelledOnInterrupt(t *testing.T) {
	var s screen
	r := New(&s, Options{})
	r.Write([]byte("task: \"sleep\" started\r\n[sleep] zzz\r\n"))
	r.Finish(130)
	if got := s.String(); !strings.Contains(got, "⊘ sleep cancelled after 0s") {
		t.Errorf("screen:\n%s", got)
	}
}

func TestPromptPassesThrough(t *testing.T) {
	got := render(t, "prompt", 0, Options{})
	if !strings.Contains(got, "Go? [y/N]: y") || !strings.Contains(got, "✓ ask (0s)") {
		t.Errorf("screen:\n%s", got)
	}
}

func TestLiveWindowShowsLastLines(t *testing.T) {
	var s screen
	r := New(&s, Options{Lines: 2, Width: func() int { return 40 }})
	r.Write([]byte("task: \"build\" started\r\n[build] one\r\n[build] two\r\n[build] three\r\n"))
	got := s.String()
	if strings.Contains(got, "one") || !strings.Contains(got, "│ two") || !strings.Contains(got, "│ three") {
		t.Errorf("live area:\n%s", got)
	}
}

// task 3.52 has no `failed` line; the summary line gives the exit code.
func TestFailureFromSummaryLine(t *testing.T) {
	var s screen
	r := New(&s, Options{})
	r.Write([]byte("task: \"x\" started\r\n[x] out\r\ntask: Failed to run task \"x\": exit status 4\r\n"))
	r.Finish(201)
	got := s.String()
	if !strings.Contains(got, "✗ x failed with exit code 4") || !strings.Contains(got, "│ out") {
		t.Errorf("screen:\n%s", got)
	}
}

// reference/output.md#messages: markers are styled, lifted out of the
// window and stay after it collapses.
func TestMessages(t *testing.T) {
	var s screen
	r := New(&s, Options{Width: func() int { return 50 }})
	r.Write([]byte("task: \"up\" started\r\n" +
		"[up] ::notice::Cluster dev is already running\r\n" +
		"[up] ::warning title=Key::No age key, creating one\r\n" +
		"[up] ::error::Flux is not installed\r\n" +
		"[up] ::done::Cluster is ready\r\n" +
		"[up] plain line\r\n" +
		"[up] not ::notice:: at the start\r\n" +
		"task: \"up\" finished\r\n"))
	r.Finish(0)
	got := s.String()
	for _, want := range []string{
		"• Cluster dev is already running",
		"! No age key, creating one",
		"✗ Flux is not installed",
		"│  Cluster is ready  │",
		"✓ up (0s)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("screen lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "::") && !strings.Contains(got, "not ::notice::") {
		t.Errorf("a marker was left raw:\n%s", got)
	}
}

func TestMessageNotInFailureBox(t *testing.T) {
	var s screen
	r := New(&s, Options{Width: func() int { return 50 }})
	r.Write([]byte("task: \"x\" started\r\n[x] ::notice::checking\r\n[x] boom\r\ntask: \"x\" failed: exit status 1\r\n"))
	r.Finish(201)
	got := s.String()
	if strings.Count(got, "checking") != 1 || !strings.Contains(got, "│ boom") {
		t.Errorf("screen:\n%s", got)
	}
}

// Issue 20: a redraw overwrites the live area in place, in one write inside
// synchronized output marks, and never erases it first; an unchanged frame
// writes nothing.
func TestRedrawInPlace(t *testing.T) {
	var out bytes.Buffer
	r := New(&out, Options{Width: func() int { return 40 }})
	r.Write([]byte("task: \"build\" started\r\n[build] one\r\n"))

	out.Reset()
	r.mu.Lock()
	r.redraw()
	r.flush()
	r.mu.Unlock()
	if out.Len() != 0 {
		t.Errorf("unchanged frame wrote %q", out.String())
	}

	r.mu.Lock()
	r.frame++ // the spinner moves
	r.redraw()
	r.flush()
	r.mu.Unlock()
	got := out.String()
	if !strings.HasPrefix(got, "\x1b[?2026h") || !strings.HasSuffix(got, "\x1b[?2026l") {
		t.Errorf("redraw not wrapped in synchronized output: %q", got)
	}
	if strings.Contains(got, "\x1b[2A\r\x1b[J") {
		t.Errorf("redraw erases the area before writing: %q", got)
	}
	if !strings.Contains(got, "\x1b[2A\r") || !strings.Contains(got, "\x1b[K") {
		t.Errorf("redraw does not overwrite in place: %q", got)
	}
}

// Issue 21: an up-to-date task closes its window at once, in order.
func TestUpToDateClosesInOrder(t *testing.T) {
	var s screen
	r := New(&s, Options{Titles: map[string]string{"sops:init": "Create the age key"}})
	r.Write([]byte("task: \"sops:init\" started\r\n" +
		"task: status command test -f keys.txt exited zero\r\n" +
		"task: Task \"sops:init\" is up to date\r\n" +
		"task: \"sops:secret\" started\r\n" +
		"task: \"sops:secret\" finished\r\n"))
	r.Finish(0)
	got := s.String()
	want := "✓ Create the age key (up to date)\n✓ sops:secret (0s)\n"
	if got != want {
		t.Errorf("screen:\n%s\nwant:\n%s", got, want)
	}
}

// Issue 23: a watch restart is not a failure; a real failure in watch mode
// still is.
func TestWatchRestartIsNotAFailure(t *testing.T) {
	got := render(t, "watchrestart", 0, Options{})
	for _, want := range []string{"◎ Watching watched for changes", "↻ watched restarted after 0s", "✓ watched (0s)"} {
		if !strings.Contains(got, want) {
			t.Errorf("screen lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "✗") || strings.Contains(got, "╭") || strings.Contains(got, "finished running") {
		t.Errorf("restart shown as a failure, or noise left:\n%s", got)
	}

	got = render(t, "watchfail", 0, Options{})
	if strings.Count(got, "✗ watchfail failed with exit code 3") != 2 || strings.Contains(got, "↻") {
		t.Errorf("real failures in watch mode:\n%s", got)
	}
}

// Without watch mode, a stopped run is cancelled, not restarted.
func TestStoppedOutsideWatchIsCancelled(t *testing.T) {
	var s screen
	r := New(&s, Options{})
	r.Write([]byte("task: \"x\" started\r\ntask: \"x\" failed: context canceled\r\n"))
	r.Finish(0)
	if got := s.String(); !strings.Contains(got, "⊘ x cancelled after 0s") {
		t.Errorf("screen:\n%s", got)
	}
}
