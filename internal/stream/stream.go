// Package stream turns task's output into events. jet runs task with
// --output prefixed --verbose (ADR 0012, ADR 0020), so every line is one of:
//
//	task: "up" started                    Started
//	task: "up" finished                   Finished
//	task: "up" failed: exit status 3      Failed
//	task: Task "up" is up to date         UpToDate (its status checks passed)
//	task: "up" failed: context canceled   Stopped (watch mode restarted it)
//	task: Started watching for tasks: up  Watching
//	task: [up] echo hi                    Command (the command being run)
//	task: Failed to run task "up": ...    Log (any other task: line)
//	[up] hi                               Output of task up
//	[up] [inner] hi                       Output of inner, when a nested task
//	[up] task: "inner" started            run is prefixed too (the user's own
//	                                      TASK_OUTPUT); jet no longer sets it
//	Deploy now? [y/N]:                    Passthrough (prompts, interactive tasks)
//
// Lines go-task prints only because of --verbose, such as status command
// results and dynamic variables, are dropped: plain task never shows them.
//
// Lines may carry color codes; they are matched without them and kept in
// Text. Passthrough is emitted as soon as a partial line cannot become one
// of the other kinds, so prompts without a newline show right away.
package stream

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
)

// Kind is the type of an Event.
type Kind int

const (
	Started Kind = iota
	Finished
	Failed
	Command
	Output
	Log
	Passthrough
	UpToDate
	Stopped
	Watching
)

func (k Kind) String() string {
	return [...]string{"started", "finished", "failed", "command", "output", "log", "passthrough", "uptodate", "stopped", "watching"}[k]
}

// Event is one parsed piece of the stream.
type Event struct {
	Kind Kind
	// Task is the task the event is about; for Output, the innermost prefix.
	Task string
	// Parents are the calling tasks for nested runs, outermost first:
	// [up] [inner] hi gives Task inner, Parents [up].
	Parents []string
	// Text is the rest of the line with its color codes and without the
	// prefixes: the output for Output, the command for Command, the line
	// for Log, the error for Failed, and raw bytes for Passthrough.
	Text string
	// ExitStatus is the command's exit status for Failed, when the error is
	// "exit status N"; otherwise -1.
	ExitStatus int
}

// Parser splits a byte stream into events. The zero value is ready to use.
type Parser struct {
	pending  []byte // bytes of the current line not yet emitted
	passLine bool   // the current line is passthrough; stream it raw
	// inEcho is set after a colored command echo: --verbose prints a
	// multi-line command with only its first line prefixed, inside one
	// color span. Lines until the span's closing reset are the command's
	// source, not output, and are dropped.
	inEcho bool
}

// reset is the SGR reset that closes a colored span.
var reset = []byte("\x1b[0m")

// Feed parses more of the stream and returns the events it completes.
func (p *Parser) Feed(data []byte) []Event {
	var events []Event
	for len(data) > 0 {
		nl := bytes.IndexByte(data, '\n')
		if p.passLine {
			end := len(data)
			if nl >= 0 {
				end = nl + 1
			}
			events = append(events, Event{Kind: Passthrough, Text: string(data[:end])})
			data = data[end:]
			if nl >= 0 {
				p.passLine = false
			}
			continue
		}
		if nl < 0 {
			p.pending = append(p.pending, data...)
			data = nil
			if !p.inEcho && !holdable(strip(p.pending)) {
				events = append(events, Event{Kind: Passthrough, Text: string(p.pending)})
				p.pending = p.pending[:0]
				p.passLine = true
			}
			break
		}
		line := append(p.pending, data[:nl]...)
		p.pending = nil
		data = data[nl+1:]
		if ev, ok := p.line(line); ok {
			events = append(events, ev)
		}
	}
	return events
}

// Close flushes a final line without a newline.
func (p *Parser) Close() []Event {
	if len(p.pending) == 0 {
		return nil
	}
	line := p.pending
	p.pending = nil
	if ev, ok := p.line(line); ok {
		if ev.Kind == Passthrough {
			ev.Text = strings.TrimSuffix(ev.Text, "\n")
		}
		return []Event{ev}
	}
	return nil
}

// holdable reports whether a partial line may still become a prefixed or
// task: line, so it must wait for more bytes.
func holdable(visible string) bool {
	switch {
	case visible == "":
		return true
	case visible[0] == '\x1b': // an escape sequence cut in half
		return true
	case visible[0] == '[':
		return true
	case strings.HasPrefix("task: ", visible) || strings.HasPrefix(visible, "task: "):
		return true
	}
	return false
}

var (
	ansiRe     = regexp.MustCompile(`\x1b\[[0-9;?<>=$]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)|\x1b[@-Z\\-_]`)
	prefixRe   = regexp.MustCompile(`^\[([^\]\s]+)\] `)
	startedRe  = regexp.MustCompile(`^task: "([^"]+)" started$`)
	finishedRe = regexp.MustCompile(`^task: "([^"]+)" finished$`)
	failedRe   = regexp.MustCompile(`^task: "([^"]+)" failed: (.*)$`)
	commandRe  = regexp.MustCompile(`^task: \[([^\]]+)\] (.*)$`)
	exitRe     = regexp.MustCompile(`^exit status (\d+)$`)
	upToDateRe = regexp.MustCompile(`^task: Task "([^"]+)" is up to date$`)
	watchingRe = regexp.MustCompile(`^task: Started watching for tasks: (.+)$`)
	// go-task's watch loop prints this after every run, failed or not; the
	// window already shows the outcome.
	runDoneRe = regexp.MustCompile(`^task: task "[^"]+" finished running$`)

	// verboseOnlyRe matches every other line go-task prints only with
	// --verbose (from its Logger.VerboseErrf and VerboseOutf calls, 3.53).
	verboseOnlyRe = regexp.MustCompile(`^task: (` + strings.Join([]string{
		`dynamic variable: `,
		`status command .* exited (zero|non-zero)`,
		`(\[[^\]]+\] )?if condition not met - skipped`,
		`(\[[^\]]+\] |"[^"]+" ).*not for current platform - ignored`,
		`skipping execution of task: `,
		`(\[[^\]]+\] )?(task|command) error ignored: `,
		`error cleaning status on error: `,
		`ignored error in deferred cmd: `,
		`received watch event: `,
		`watching new dir: `,
		`event skipped for being an ignored dir: `,
		`skipped for file not in sources: `,
	}, "|") + `)`)
)

func strip(b []byte) string { return ansiRe.ReplaceAllString(string(b), "") }

// line parses one complete line, dropping the source lines of a colored
// multi-line command echo.
func (p *Parser) line(line []byte) (Event, bool) {
	if p.inEcho {
		switch {
		case bytes.HasPrefix(line, reset):
			p.inEcho = false
			line = line[len(reset):]
		case isTaskLine(strip(line)):
			p.inEcho = false
		default:
			return Event{}, false
		}
	}
	ev, ok := parseLine(line)
	if ok && ev.Kind == Command && coloredOpen(line) {
		p.inEcho = true
	}
	return ev, ok
}

// isTaskLine reports whether a visible line is prefixed output or a task:
// line, which always ends a command echo.
func isTaskLine(visible string) bool {
	return prefixRe.MatchString(visible) || strings.HasPrefix(visible, "task: ")
}

// coloredOpen reports whether a command echo opens a color span it does not
// close on the same line, as colored --verbose echoes do: the closing reset
// arrives at the start of the first line after the command.
func coloredOpen(line []byte) bool {
	at := bytes.Index(line, []byte("task: ["))
	if at < 0 {
		return false
	}
	before, after := line[:at], line[at:]
	last := bytes.LastIndex(before, []byte("\x1b["))
	colored := last >= 0 && !bytes.HasPrefix(before[last:], reset)
	return colored && !bytes.Contains(after, reset)
}

func parseLine(line []byte) (Event, bool) {
	raw := bytes.TrimSuffix(line, []byte("\r"))
	visible := strip(raw)

	var chain []string
	rest := visible
	for {
		m := prefixRe.FindStringSubmatch(rest)
		if m == nil {
			break
		}
		chain = append(chain, m[1])
		rest = rest[len(m[0]):]
	}
	text := string(cutVisible(raw, len(visible)-len(rest)))

	if m := startedRe.FindStringSubmatch(rest); m != nil {
		return Event{Kind: Started, Task: m[1], Parents: chain}, true
	}
	if m := finishedRe.FindStringSubmatch(rest); m != nil {
		return Event{Kind: Finished, Task: m[1], Parents: chain}, true
	}
	if m := failedRe.FindStringSubmatch(rest); m != nil {
		// A cancelled context is Go's fixed "context canceled": the run was
		// stopped, in practice by watch mode restarting it, not failed. A
		// command that fails reports "exit status N" (Ctrl+C gives 130).
		if m[2] == "context canceled" {
			return Event{Kind: Stopped, Task: m[1], Parents: chain}, true
		}
		ev := Event{Kind: Failed, Task: m[1], Parents: chain, Text: m[2], ExitStatus: -1}
		if e := exitRe.FindStringSubmatch(m[2]); e != nil {
			ev.ExitStatus, _ = strconv.Atoi(e[1])
		}
		return ev, true
	}
	if m := watchingRe.FindStringSubmatch(rest); m != nil {
		return Event{Kind: Watching, Text: m[1]}, true
	}
	if runDoneRe.MatchString(rest) {
		return Event{}, false
	}
	if m := upToDateRe.FindStringSubmatch(rest); m != nil {
		return Event{Kind: UpToDate, Task: m[1], Parents: chain}, true
	}
	if verboseOnlyRe.MatchString(rest) {
		return Event{}, false
	}
	if m := commandRe.FindStringSubmatch(rest); m != nil {
		return Event{Kind: Command, Task: m[1], Parents: chain, Text: m[2]}, true
	}
	if strings.HasPrefix(rest, "task: ") {
		return Event{Kind: Log, Parents: chain, Text: text}, true
	}
	if rest == "" && bytes.IndexByte(raw, '\x1b') >= 0 && (len(chain) > 0 || visible == "") {
		// Only color codes: a reset left over from the previous line.
		return Event{}, false
	}
	if len(chain) > 0 {
		return Event{Kind: Output, Task: chain[len(chain)-1], Parents: chain[:len(chain)-1], Text: text}, true
	}
	// Passthrough keeps the bytes exactly as task wrote them.
	return Event{Kind: Passthrough, Text: string(line) + "\n"}, true
}

// cutVisible drops the first n visible bytes of raw, and the escape
// sequences among them, and returns the rest unchanged.
func cutVisible(raw []byte, n int) []byte {
	i := 0
	for n > 0 && i < len(raw) {
		if loc := ansiRe.FindIndex(raw[i:]); loc != nil && loc[0] == 0 {
			i += loc[1]
			continue
		}
		i++
		n--
	}
	// Skip escape sequences right after the cut too: they belong to the prefix.
	for i < len(raw) {
		loc := ansiRe.FindIndex(raw[i:])
		if loc == nil || loc[0] != 0 {
			break
		}
		if !isReset(raw[i : i+loc[1]]) {
			break
		}
		i += loc[1]
	}
	return raw[i:]
}

func isReset(seq []byte) bool { return string(seq) == "\x1b[0m" }
