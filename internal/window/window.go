// Package window draws a live window per task from task's event stream
// (ADR 0012, ADR 0015). See docs/reference/output.md for what each state
// looks like.
//
// The renderer writes to a terminal in raw mode, so every line ends in
// "\r\n". It keeps a live area at the bottom for running tasks and redraws
// it in place; a finished top-level task is printed above it for good.
package window

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/twanvanparidon/jet/internal/stream"
)

// Options configure a Renderer.
type Options struct {
	// Lines is how many output lines a running window shows.
	Lines int
	// Titles maps task names to window titles; missing names use the name.
	Titles map[string]string
	// Width returns the terminal width; nil means 80.
	Width func() int
	// Now returns the current time; nil means time.Now.
	Now func() time.Time
}

type state int

const (
	running state = iota
	succeeded
	failed
	cancelled
	restarted // stopped by watch mode for a new run
)

type win struct {
	name     string
	title    string
	parent   *win
	children []*win
	start    time.Time
	end      time.Time
	state    state
	exit     int
	upToDate bool     // finished without running: its status checks passed
	tail     []string // last Lines output lines, colors stripped
	all      []string // every output line, colors kept
}

// Renderer turns task output into windows. It is an io.Writer for task's
// output; call Finish when task exits.
type Renderer struct {
	out  io.Writer
	opts Options

	mu     sync.Mutex
	parser stream.Parser
	roots  []*win
	byKey  map[string]*win
	drawn  int          // terminal rows the live area takes
	last   string       // the live area as last drawn, to skip identical frames
	buf    bytes.Buffer // output for the current update, written in one piece
	paused bool         // passthrough output is on screen; don't redraw over it
	// watching is set once task reports watch mode: a stopped run is a
	// restart then.
	watching bool
	frame    int
	stop     chan struct{}
}

var frames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

var (
	spinStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
	titleStyle  = lipgloss.NewStyle().Bold(true)
	dimStyle    = lipgloss.NewStyle().Faint(true)
	okStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	failStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true)
	cancelStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	boxStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("1")).Padding(0, 1)
)

// New returns a renderer writing to out.
func New(out io.Writer, opts Options) *Renderer {
	if opts.Lines <= 0 {
		opts.Lines = 10
	}
	if opts.Width == nil {
		opts.Width = func() int { return 80 }
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	return &Renderer{out: out, opts: opts, byKey: map[string]*win{}}
}

// Start redraws the live area every 100ms, for the spinner and timers.
func (r *Renderer) Start() {
	r.stop = make(chan struct{})
	io.WriteString(r.out, "\x1b[?25l")
	go func() {
		t := time.NewTicker(100 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-r.stop:
				return
			case <-t.C:
				r.mu.Lock()
				r.frame++
				r.redraw()
				r.flush()
				r.mu.Unlock()
			}
		}
	}()
}

// Write feeds task output to the renderer.
func (r *Renderer) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, ev := range r.parser.Feed(p) {
		r.apply(ev)
	}
	r.redraw()
	r.flush()
	return len(p), nil
}

// Finish ends every window still running, using task's exit code: 130 marks
// them cancelled, other non-zero codes failed. It leaves the summary on
// screen and shows the cursor again.
func (r *Renderer) Finish(code int) {
	if r.stop != nil {
		close(r.stop)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, ev := range r.parser.Close() {
		r.apply(ev)
	}
	now := r.opts.Now()
	var end func(w *win)
	end = func(w *win) {
		if w.state == running {
			w.end = now
			switch {
			case code == 130:
				w.state = cancelled
			case code != 0:
				w.state = failed
				w.exit = code
			default:
				w.state = succeeded
			}
		}
		for _, c := range w.children {
			end(c)
		}
	}
	for _, w := range r.roots {
		end(w)
	}
	r.clear()
	for _, w := range r.roots {
		r.commit(w)
	}
	r.roots = nil
	r.buf.WriteString("\x1b[?25h")
	r.flush()
}

// flush writes the update in one piece, inside synchronized output marks
// so terminals that support them show it all at once: no frame is ever
// seen half drawn, which looked like flicker.
func (r *Renderer) flush() {
	if r.buf.Len() == 0 {
		return
	}
	io.WriteString(r.out, "\x1b[?2026h")
	r.out.Write(r.buf.Bytes())
	io.WriteString(r.out, "\x1b[?2026l")
	r.buf.Reset()
}

func key(parents []string, task string) string {
	return strings.Join(append(append([]string{}, parents...), task), "\x00")
}

// window returns the running window for task, creating it when needed.
func (r *Renderer) window(parents []string, task string) *win {
	k := key(parents, task)
	if w, ok := r.byKey[k]; ok && w.state == running {
		return w
	}
	w := &win{name: task, title: r.title(task), start: r.opts.Now()}
	if len(parents) > 0 {
		w.parent = r.window(parents[:len(parents)-1], parents[len(parents)-1])
		w.parent.children = append(w.parent.children, w)
	} else {
		r.roots = append(r.roots, w)
	}
	r.byKey[k] = w
	return w
}

func (r *Renderer) title(task string) string {
	if t, ok := r.opts.Titles[task]; ok && t != "" {
		return t
	}
	return task
}

func (r *Renderer) apply(ev stream.Event) {
	if ev.Kind != stream.Passthrough && r.paused {
		r.paused = false
		r.buf.WriteString("\x1b[?25l")
	}
	switch ev.Kind {
	case stream.Started:
		r.window(ev.Parents, ev.Task)
	case stream.Output:
		w := r.window(ev.Parents, ev.Task)
		if msg, ok := message(stripANSI(ev.Text)); ok {
			r.clear()
			r.buf.WriteString(msg)
			return
		}
		w.all = append(w.all, ev.Text)
		w.tail = append(w.tail, stripANSI(ev.Text))
		if len(w.tail) > r.opts.Lines {
			w.tail = w.tail[len(w.tail)-r.opts.Lines:]
		}
	case stream.Watching:
		r.watching = true
		r.clear()
		r.buf.WriteString(dimStyle.Render("◎ Watching "+ev.Text+" for changes; Ctrl+C stops") + "\x1b[0m\r\n")
	case stream.Stopped:
		w := r.window(ev.Parents, ev.Task)
		w.end = r.opts.Now()
		w.state = cancelled
		if r.watching {
			w.state = restarted
		}
		if w.parent == nil {
			r.clear()
			r.commit(w)
			r.removeRoot(w)
		}
	case stream.Finished, stream.Failed, stream.UpToDate:
		w := r.window(ev.Parents, ev.Task)
		w.end = r.opts.Now()
		w.state = succeeded
		w.upToDate = ev.Kind == stream.UpToDate
		if ev.Kind == stream.Failed {
			w.state = failed
			w.exit = ev.ExitStatus
		}
		if w.parent == nil {
			r.clear()
			r.commit(w)
			r.removeRoot(w)
		}
	case stream.Log:
		// task 3.52 prints no `failed` line; its summary line has the code.
		if m := failedRunRe.FindStringSubmatch(stripANSI(ev.Text)); m != nil {
			if w, ok := r.byKey[key(ev.Parents, m[1])]; ok && w.state == running {
				w.end = r.opts.Now()
				w.state = failed
				w.exit, _ = strconv.Atoi(m[2])
				if w.parent == nil {
					r.clear()
					r.commit(w)
					r.removeRoot(w)
				}
			}
		}
		r.clear()
		r.buf.WriteString(ev.Text + "\x1b[0m\r\n")
	case stream.Passthrough:
		if !r.paused {
			r.clear()
			r.paused = true
			r.buf.WriteString("\x1b[?25h")
		}
		r.buf.WriteString(ev.Text)
	case stream.Command:
		// The command line is not shown; the title says what runs.
	}
}

func (r *Renderer) removeRoot(w *win) {
	for i, x := range r.roots {
		if x == w {
			r.roots = append(r.roots[:i], r.roots[i+1:]...)
			return
		}
	}
}

// clear erases the live area.
func (r *Renderer) clear() {
	if r.drawn > 0 {
		fmt.Fprintf(&r.buf, "\x1b[%dA\r\x1b[J", r.drawn)
		r.drawn = 0
		r.last = ""
	}
}

// redraw rewrites the live area in place: each line is overwritten and its
// end cleared, rather than erasing the area first, and an unchanged frame is
// not written at all.
func (r *Renderer) redraw() {
	if r.paused {
		return
	}
	var lines []string
	for _, w := range r.roots {
		lines = append(lines, r.live(w, 0)...)
	}
	frame := strings.Join(lines, "\n")
	if r.drawn > 0 && frame == r.last {
		return
	}
	if r.drawn > 0 {
		fmt.Fprintf(&r.buf, "\x1b[%dA", r.drawn)
	}
	for _, l := range lines {
		r.buf.WriteString("\r" + l + "\x1b[0m\x1b[K\r\n")
	}
	r.buf.WriteString("\r\x1b[J") // rows left over from a taller frame
	r.drawn, r.last = len(lines), frame
}

func (r *Renderer) fit(s string) string {
	return ansi.Truncate(s, max(r.opts.Width()-1, 10), "…")
}

// live renders a running window and its children.
func (r *Renderer) live(w *win, depth int) []string {
	indent := strings.Repeat("  ", depth)
	if w.state != running {
		return []string{r.fit(indent + r.summary(w))}
	}
	elapsed := dimStyle.Render(fmt.Sprintf("(%ds)", r.seconds(w)))
	lines := []string{r.fit(indent + spinStyle.Render(frames[r.frame%len(frames)]) + " " + titleStyle.Render(w.title) + " " + elapsed)}
	for _, t := range w.tail {
		lines = append(lines, r.fit(indent+dimStyle.Render("  │ "+t)))
	}
	for _, c := range w.children {
		lines = append(lines, r.live(c, depth+1)...)
	}
	return lines
}

func (r *Renderer) seconds(w *win) int {
	end := w.end
	if w.state == running {
		end = r.opts.Now()
	}
	return int(end.Sub(w.start).Seconds())
}

func (r *Renderer) summary(w *win) string {
	s := r.seconds(w)
	switch w.state {
	case failed:
		return failStyle.Render(fmt.Sprintf("✗ %s failed with exit code %d (%ds)", w.title, w.exit, s))
	case cancelled:
		return cancelStyle.Render(fmt.Sprintf("⊘ %s cancelled after %ds", w.title, s))
	case restarted:
		return dimStyle.Render(fmt.Sprintf("↻ %s restarted after %ds", w.title, s))
	default:
		if w.upToDate {
			return okStyle.Render(fmt.Sprintf("✓ %s (up to date)", w.title))
		}
		return okStyle.Render(fmt.Sprintf("✓ %s (%ds)", w.title, s))
	}
}

// commit prints a finished window and its children for good: one line each,
// and the full output in a box for failed ones.
func (r *Renderer) commit(w *win) {
	var lines []string
	var walk func(w *win, depth int)
	walk = func(w *win, depth int) {
		indent := strings.Repeat("  ", depth)
		if w.state == failed && len(w.all) > 0 {
			box := boxStyle.Width(max(r.opts.Width()-2-len(indent), 20)).Render(strings.Join(w.all, "\n"))
			for _, l := range strings.Split(box, "\n") {
				lines = append(lines, indent+l)
			}
		}
		lines = append(lines, r.fit(indent+r.summary(w)))
		for _, c := range w.children {
			walk(c, depth+1)
		}
	}
	walk(w, 0)
	for _, l := range lines {
		r.buf.WriteString(l + "\x1b[0m\r\n")
	}
}

// markerRe matches a message line (ADR 0018): ::name params::text, where
// params are ignored, as in GitHub Actions.
var markerRe = regexp.MustCompile(`^::(notice|warning|error|done)(?: [^:]*)?::(.*)$`)

var (
	noticeStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	warningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true)
	doneStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("2")).Padding(0, 2).Bold(true)
)

// message renders a marker line for the screen, with "\r\n" line ends;
// see docs/reference/output.md#messages.
func message(line string) (string, bool) {
	m := markerRe.FindStringSubmatch(line)
	if m == nil {
		return "", false
	}
	text := m[2]
	var out string
	switch m[1] {
	case "notice":
		out = noticeStyle.Render("• " + text)
	case "warning":
		out = warningStyle.Render("! " + text)
	case "error":
		out = errorStyle.Render("✗ " + text)
	case "done":
		out = doneStyle.Render(text)
	}
	return strings.ReplaceAll(out, "\n", "\x1b[0m\r\n") + "\x1b[0m\r\n", true
}

var failedRunRe = regexp.MustCompile(`^task: Failed to run task "([^"]+)": exit status (\d+)`)

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;?<>=$]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)`)

func stripANSI(s string) string { return ansiRe.ReplaceAllString(s, "") }
