package stream

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"

	"github.com/twanvanparidon/jet/internal/golden"
)

// recordings are streams of the testdata Taskfile, captured from task in a
// pseudo-terminal with the flags jet passes. keys are typed after a
// pause, for prompts.
var recordings = []struct {
	name, task, keys string
	// touch lists when to change watch-input.txt, for watch mode; the
	// recording then stops after watchFor, since watch mode never ends.
	touch []time.Duration
}{
	{"parallel", "up", "", nil},
	{"fail", "fail", "", nil},
	{"prompt", "ask", "y\r", nil},
	{"interactive", "tty", "", nil},
	{"multiline", "multi", "", nil},
	{"uptodate", "current", "", nil},
	{"skipping", "skipping", "", nil},
	{"watchrestart", "watched", "", []time.Duration{500 * time.Millisecond}},
	{"watchfail", "watchfail", "", []time.Duration{1500 * time.Millisecond}},
}

// watchFor is how long a watch-mode recording runs before it is stopped.
const watchFor = 3500 * time.Millisecond

// TestRecord rewrites testdata/*.stream from the real task binary. It only
// runs with UPDATE_GOLDEN=1, so the other tests are deterministic and need
// no task.
func TestRecord(t *testing.T) {
	if !golden.Update() {
		t.Skip("set UPDATE_GOLDEN=1 to record streams")
	}
	if _, err := exec.LookPath("task"); err != nil {
		t.Skip("task is not installed")
	}
	for _, r := range recordings {
		cmd := exec.Command("task", "--interactive", "--output", "prefixed", "--verbose", r.task)
		cmd.Dir = "testdata"
		cmd.Env = os.Environ()
		var input string
		if len(r.touch) > 0 { // watch mode: work in a copy, so testdata stays clean
			dir := t.TempDir()
			data, err := os.ReadFile("testdata/Taskfile.yml")
			if err != nil {
				t.Fatal(err)
			}
			os.WriteFile(filepath.Join(dir, "Taskfile.yml"), data, 0o644)
			input = filepath.Join(dir, "watch-input.txt")
			os.WriteFile(input, []byte("a\n"), 0o644)
			cmd.Dir = dir
		}
		f, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 24, Cols: 80})
		if err != nil {
			t.Fatal(err)
		}
		if r.keys != "" {
			go func() {
				time.Sleep(800 * time.Millisecond)
				f.Write([]byte(r.keys))
			}()
		}
		if len(r.touch) > 0 {
			start := time.Now()
			for _, at := range r.touch {
				go func(at time.Duration) {
					time.Sleep(at - time.Since(start))
					os.WriteFile(input, []byte("changed\n"), 0o644)
				}(at)
			}
			go func() {
				time.Sleep(watchFor)
				cmd.Process.Kill()
			}()
		}
		var out bytes.Buffer
		io.Copy(&out, f) // ends with EIO when task exits
		cmd.Wait()
		f.Close()
		if len(r.touch) > 0 {
			// Watch messages name the temp dir; keep recordings stable.
			out = *bytes.NewBuffer(bytes.ReplaceAll(out.Bytes(), []byte(cmd.Dir), []byte("$DIR")))
		}
		golden.Assert(t, filepath.Join("testdata", r.name+".stream"), out.Bytes())
	}
}

// TestParse checks the events of every recording against a golden file.
func TestParse(t *testing.T) {
	for _, r := range recordings {
		t.Run(r.name, func(t *testing.T) {
			data := read(t, r.name)
			golden.Assert(t, filepath.Join("testdata", r.name+".events"), []byte(format(parse(data, len(data)))))
		})
	}
}

// Events must not depend on how the bytes arrive.
func TestParseIgnoresChunking(t *testing.T) {
	for _, r := range recordings {
		data := read(t, r.name)
		want := format(parse(data, len(data)))
		for _, size := range []int{1, 2, 7, 64} {
			if got := format(parse(data, size)); got != want {
				t.Errorf("%s in chunks of %d:\n%s\nwant:\n%s", r.name, size, got, want)
			}
		}
	}
}

// The parts that matter most, spelled out instead of only in golden files.
func TestParseLines(t *testing.T) {
	tests := []struct {
		line string
		want Event
	}{
		{"\x1b[35mtask: \"up\" started\x1b[0m", Event{Kind: Started, Task: "up"}},
		{"task: \"up\" finished", Event{Kind: Finished, Task: "up"}},
		{"task: \"fail\" failed: exit status 3", Event{Kind: Failed, Task: "fail", Text: "exit status 3", ExitStatus: 3}},
		{"task: \"fail\" failed: something else", Event{Kind: Failed, Task: "fail", Text: "something else", ExitStatus: -1}},
		{"task: [up] echo hi", Event{Kind: Command, Task: "up", Text: "echo hi"}},
		{"[\x1b[35mup\x1b[0m] hi", Event{Kind: Output, Task: "up", Text: "hi"}},
		{"[up] \x1b[32mgreen\x1b[0m", Event{Kind: Output, Task: "up", Text: "\x1b[32mgreen\x1b[0m"}},
		{"[up] [inner] hi", Event{Kind: Output, Task: "inner", Parents: []string{"up"}, Text: "hi"}},
		{"[up] task: \"inner\" started", Event{Kind: Started, Task: "inner", Parents: []string{"up"}}},
		{"[up] ", Event{Kind: Output, Task: "up", Text: ""}},
		{"task: Failed to run task \"x\": exit status 1", Event{Kind: Log, Text: "task: Failed to run task \"x\": exit status 1"}},
		{"plain line", Event{Kind: Passthrough, Text: "plain line\r\n"}},
	}
	for _, tt := range tests {
		var p Parser
		got := p.Feed([]byte(tt.line + "\r\n"))
		if len(got) != 1 || fmt1(got[0]) != fmt1(tt.want) {
			t.Errorf("line %q:\n got %v\nwant %s", tt.line, fmtAll(got), fmt1(tt.want))
		}
	}
}

// A reset-only line after nested output is dropped.
func TestDropsResetOnlyLines(t *testing.T) {
	var p Parser
	if got := p.Feed([]byte("[up] \x1b[0m\r\n\x1b[0m\r\n")); len(got) != 0 {
		t.Errorf("got %v, want no events", fmtAll(got))
	}
}

// Prompts have no newline; they must show before the user answers.
func TestPartialPromptIsPassthroughRightAway(t *testing.T) {
	var p Parser
	got := p.Feed([]byte("\x1b[33mGo? [y/N]: \x1b[0m"))
	if len(got) != 1 || got[0].Kind != Passthrough {
		t.Fatalf("got %v, want one passthrough event", fmtAll(got))
	}
	// The rest of that line streams raw too.
	got = p.Feed([]byte("y\r\n"))
	if len(got) != 1 || got[0].Kind != Passthrough || got[0].Text != "y\r\n" {
		t.Fatalf("got %v, want the echoed answer as passthrough", fmtAll(got))
	}
	// The next line is parsed again.
	got = p.Feed([]byte("[ask] went\r\n"))
	if len(got) != 1 || got[0].Kind != Output {
		t.Fatalf("got %v, want output", fmtAll(got))
	}
}

// Partial lines that may still become task lines wait for more bytes.
func TestPartialTaskLinesWait(t *testing.T) {
	for _, partial := range []string{"t", "task", "task: \"up", "[u", "\x1b[3", "\x1b[35m"} {
		var p Parser
		if got := p.Feed([]byte(partial)); len(got) != 0 {
			t.Errorf("partial %q: got %v, want nothing yet", partial, fmtAll(got))
		}
	}
}

func TestCloseFlushesLastLine(t *testing.T) {
	var p Parser
	p.Feed([]byte("[b] no-newline"))
	got := p.Close()
	if len(got) != 1 || got[0].Kind != Output || got[0].Text != "no-newline" {
		t.Errorf("got %v", fmtAll(got))
	}
}

func read(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name+".stream"))
	if err != nil {
		t.Fatalf("%v (record with UPDATE_GOLDEN=1)", err)
	}
	return data
}

// parse feeds data in chunks of size and merges neighboring passthrough
// events, which split differently per chunking.
func parse(data []byte, size int) []Event {
	var p Parser
	var events []Event
	for len(data) > 0 {
		n := min(size, len(data))
		events = append(events, p.Feed(data[:n])...)
		data = data[n:]
	}
	events = append(events, p.Close()...)
	var merged []Event
	for _, ev := range events {
		if n := len(merged); n > 0 && ev.Kind == Passthrough && merged[n-1].Kind == Passthrough {
			merged[n-1].Text += ev.Text
			continue
		}
		merged = append(merged, ev)
	}
	return merged
}

func fmt1(ev Event) string {
	s := fmt.Sprintf("%-11s task=%q", ev.Kind, ev.Task)
	if len(ev.Parents) > 0 {
		s += fmt.Sprintf(" parents=%q", ev.Parents)
	}
	if ev.Text != "" {
		s += fmt.Sprintf(" text=%q", ev.Text)
	}
	if ev.Kind == Failed {
		s += fmt.Sprintf(" exit=%d", ev.ExitStatus)
	}
	return s
}

func fmtAll(events []Event) string {
	var out []string
	for _, ev := range events {
		out = append(out, fmt1(ev))
	}
	return "[" + strings.Join(out, "; ") + "]"
}

func format(events []Event) string {
	var b strings.Builder
	for _, ev := range events {
		b.WriteString(fmt1(ev) + "\n")
	}
	return b.String()
}

// Issue 17: the source lines of a colored multi-line command echo are not
// output.
func TestColoredMultilineEchoIsDropped(t *testing.T) {
	var p Parser
	got := p.Feed([]byte("\x1b[0m\x1b[32mtask: [up] STATUS=$(task verify)\r\n" +
		"echo \"branch: WRONG\"\r\n" +
		"\r\n" +
		"\x1b[0m[up] status=ok\r\n"))
	want := "[command     task=\"up\" text=\"STATUS=$(task verify)\"; output      task=\"up\" text=\"status=ok\"]"
	if fmtAll(got) != want {
		t.Errorf("got  %s\nwant %s", fmtAll(got), want)
	}
}

// A single-line colored echo followed by an interactive task's raw output:
// the reset on the next line ends the echo, so the output still shows.
func TestEchoEndsAtReset(t *testing.T) {
	var p Parser
	got := p.Feed([]byte("\x1b[32mtask: [tty] htop\r\n\x1b[0mscreen line\r\n"))
	if len(got) != 2 || got[1].Kind != Passthrough || got[1].Text != "screen line\r\n" {
		t.Errorf("got %s", fmtAll(got))
	}
}

// Without colors there is no span to follow: continuation lines pass
// through rather than risk hiding an interactive task's output.
func TestUncoloredEchoContinuationPassesThrough(t *testing.T) {
	var p Parser
	got := p.Feed([]byte("task: [up] echo one\r\necho two\r\n"))
	if len(got) != 2 || got[1].Kind != Passthrough {
		t.Errorf("got %s", fmtAll(got))
	}
}

// Issue 21: verbose-only lines are dropped; up to date is an event.
func TestVerboseOnlyLines(t *testing.T) {
	dropped := []string{
		`task: dynamic variable: "echo jet" result: "jet"`,
		`task: status command test -f "/x/keys.txt" exited zero`,
		`task: status command false exited non-zero: exit status 1`,
		`task: [x] if condition not met - skipped`,
		`task: if condition not met - skipped: "x"`,
		`task: [x] echo hi not for current platform - ignored`,
		`task: "x" not for current platform - ignored`,
		`task: skipping execution of task: x`,
		`task: [x] command error ignored: exit status 1`,
		`task: task error ignored: boom`,
		`task: received watch event: WRITE "a.yaml"`,
	}
	for _, line := range dropped {
		var p Parser
		if got := p.Feed([]byte(line + "\r\n")); len(got) != 0 {
			t.Errorf("%q: got %s, want it dropped", line, fmtAll(got))
		}
	}
	var p Parser
	got := p.Feed([]byte("task: Task \"sops:init\" is up to date\r\ntask: Failed to run task \"x\": exit status 1\r\n"))
	if len(got) != 2 || got[0].Kind != UpToDate || got[0].Task != "sops:init" || got[1].Kind != Log {
		t.Errorf("got %s", fmtAll(got))
	}
}

// Issue 23: only the exact "context canceled" stops counting as a failure.
func TestStoppedOnlyForContextCanceled(t *testing.T) {
	tests := []struct {
		line string
		want Kind
	}{
		{`task: "w" failed: context canceled`, Stopped},
		{`task: "w" failed: exit status 3`, Failed},
		{`task: "w" failed: exit status 130`, Failed}, // Ctrl+C outside watch mode
		{`task: "w" failed: context deadline exceeded`, Failed},
		{`task: "w" failed: task: Task "w" cancelled by user`, Failed},
		{`task: Started watching for tasks: w`, Watching},
	}
	for _, tt := range tests {
		var p Parser
		got := p.Feed([]byte(tt.line + "\r\n"))
		if len(got) != 1 || got[0].Kind != tt.want {
			t.Errorf("%q: got %s, want %s", tt.line, fmtAll(got), tt.want)
		}
	}
	var p Parser
	if got := p.Feed([]byte("task: task \"w\" finished running\r\n")); len(got) != 0 {
		t.Errorf("finished running: got %s, want it dropped", fmtAll(got))
	}
}
