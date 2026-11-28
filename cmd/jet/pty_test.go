package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/charmbracelet/x/vt"
	"github.com/creack/pty"
	"github.com/rogpeppe/go-internal/testscript"
)

// ptyCommand is the `pty` script command: it runs a program fully inside a
// pseudo-terminal, so stdin, stdout and stderr are all terminals, then
// writes the screen output (ANSI codes stripped) to the script's stdout,
// followed by "[exit N]".
//
//	pty [-screen] [-rows N] [-cols N] [-delay MS] [-keys file] [-env NAME]... program [args...]
//
// With -screen, the output is replayed through a VT emulator and the final
// screen is printed instead, so a script can check what stays visible.
//
// The keys file holds one Go-quoted string per line ("lint\r", "\x1b"),
// typed in order with a pause before each: 400ms, or -delay milliseconds. A line `resize ROWS COLS`
// resizes the terminal instead. testscript's own ttyin leaves stdout a pipe,
// which is why this command exists (issue 2).
func ptyCommand(ts *testscript.TestScript, neg bool, args []string) {
	rows, cols := 24, 80
	delay := 400 * time.Millisecond
	var keysFile string
	screenMode := false
	if len(args) > 0 && args[0] == "-screen" {
		screenMode = true
		args = args[1:]
	}
	env := []string{"TERM=xterm-256color"}
	for _, name := range []string{"PATH", "HOME", "WORK", "TMPDIR"} {
		env = append(env, name+"="+ts.Getenv(name))
	}
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		if len(args) < 2 {
			ts.Fatalf("pty: %s needs a value", args[0])
		}
		switch args[0] {
		case "-rows":
			rows = atoi(ts, args[1])
		case "-cols":
			cols = atoi(ts, args[1])
		case "-delay":
			delay = time.Duration(atoi(ts, args[1])) * time.Millisecond
		case "-keys":
			keysFile = args[1]
		case "-env":
			env = append(env, args[1]+"="+ts.Getenv(args[1]))
		default:
			ts.Fatalf("pty: unknown flag %s", args[0])
		}
		args = args[2:]
	}
	if len(args) == 0 {
		ts.Fatalf("usage: pty [-rows N] [-cols N] [-keys file] [-env NAME]... program [args...]")
	}

	cmd := exec.Command(lookPath(ts, args[0]), args[1:]...)
	cmd.Dir = ts.MkAbs(".")
	cmd.Env = env
	master, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)})
	ts.Check(err)
	defer master.Close()

	var (
		mu  sync.Mutex
		out bytes.Buffer
	)
	copied := make(chan struct{})
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := master.Read(buf)
			mu.Lock()
			out.Write(buf[:n])
			mu.Unlock()
			if err != nil {
				close(copied)
				return
			}
		}
	}()

	time.Sleep(700 * time.Millisecond) // let the program set up its terminal
	if keysFile != "" {
		sc := bufio.NewScanner(strings.NewReader(ts.ReadFile(keysFile)))
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if f := strings.Fields(line); f[0] == "resize" && len(f) == 3 {
				ts.Check(pty.Setsize(master, &pty.Winsize{Rows: uint16(atoi(ts, f[1])), Cols: uint16(atoi(ts, f[2]))}))
			} else {
				keys, err := strconv.Unquote(line)
				if err != nil {
					ts.Fatalf("pty: keys line %q: %v", line, err)
				}
				_, err = master.Write([]byte(keys))
				ts.Check(err)
			}
			time.Sleep(delay)
		}
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var waitErr error
	select {
	case waitErr = <-done:
	case <-time.After(15 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		mu.Lock()
		screen := clean(out.String())
		mu.Unlock()
		ts.Fatalf("pty: %s did not exit within 15s; screen so far:\n%s", args[0], screen)
	}
	select {
	case <-copied:
	case <-time.After(2 * time.Second):
	}

	code := 0
	if exit, ok := waitErr.(*exec.ExitError); ok {
		code = exit.ExitCode()
		if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() {
			code = 128 + int(status.Signal())
		}
	} else if waitErr != nil {
		ts.Fatalf("pty: %v", waitErr)
	}

	mu.Lock()
	raw := out.String()
	mu.Unlock()
	screen := clean(raw)
	if screenMode {
		screen = finalScreen(raw, cols, rows)
	}
	fmt.Fprintf(ts.Stdout(), "%s\n[exit %d]\n", screen, code)
	if (code != 0) != neg {
		ts.Fatalf("pty: %s exited with %d", args[0], code)
	}
}

var ansi = regexp.MustCompile(`\x1b\[[0-9;?<>=$]*[a-zA-Z~]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)|\x1b[=>78]`)

// clean strips terminal control codes and carriage returns, so scripts can
// match plain lines.
func clean(s string) string {
	s = ansi.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

// finalScreen replays raw terminal output through a VT emulator and returns
// the visible text, trailing blanks trimmed.
func finalScreen(raw string, cols, rows int) string {
	term := vt.NewEmulator(cols, rows)
	go io.Copy(io.Discard, term) // replies to terminal queries
	term.Write([]byte(raw))
	var lines []string
	for y := 0; y < rows; y++ {
		var b strings.Builder
		for x := 0; x < cols; x++ {
			if c := term.CellAt(x, y); c != nil && c.Content != "" {
				b.WriteString(c.Content)
			} else {
				b.WriteByte(' ')
			}
		}
		lines = append(lines, strings.TrimRight(b.String(), " "))
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

func lookPath(ts *testscript.TestScript, name string) string {
	if strings.Contains(name, "/") {
		return name
	}
	for _, dir := range filepath.SplitList(ts.Getenv("PATH")) {
		p := filepath.Join(dir, name)
		if info, err := os.Stat(p); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return p
		}
	}
	ts.Fatalf("pty: %s not found on PATH", name)
	return ""
}

func atoi(ts *testscript.TestScript, s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		ts.Fatalf("pty: %q is not a number", s)
	}
	return n
}
