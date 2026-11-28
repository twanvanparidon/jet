package taskbin

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"

	"github.com/creack/pty"
	"golang.org/x/term"
)

// InteractiveArgs are added in front of the user's arguments when task runs
// in a pseudo-terminal: --interactive so task asks for missing required vars
// (ADR 0013), --output prefixed and --verbose for the events windows need
// (ADR 0020). They are flags, not environment variables, so the commands a
// task runs, and task calls inside them, behave as under plain task.
var InteractiveArgs = []string{"--interactive", "--output", "prefixed", "--verbose"}

// ctrlC is the byte a terminal in raw mode sends for Ctrl+C.
const ctrlC = 0x03

// RunTerminal runs task inside a pseudo-terminal (ADR 0013). jet's own
// terminal, in, goes into raw mode: every keystroke, Ctrl+C included, is
// forwarded to task, and size changes follow. Everything task prints is
// written to out.
//
// The exit code follows Run: task's own, or ExitInterrupted when Ctrl+C was
// pressed and task did not finish cleanly.
func RunTerminal(args []string, env []string, in *os.File, out io.Writer, stderr io.Writer) int {
	path, err := exec.LookPath(Name)
	if err != nil {
		fmt.Fprintf(stderr, "jet: %s not found on PATH; install go-task: https://taskfile.dev/installation\n", Name)
		return ExitNotFound
	}
	cmd := exec.Command(path, append(append([]string{}, InteractiveArgs...), args...)...)
	cmd.Env = env

	size, _ := pty.GetsizeFull(in)
	master, err := pty.StartWithSize(cmd, size)
	if err != nil {
		fmt.Fprintf(stderr, "jet: %v\n", err)
		return 1
	}
	defer master.Close()

	if state, err := term.MakeRaw(int(in.Fd())); err == nil {
		defer term.Restore(int(in.Fd()), state)
	}

	resize := make(chan os.Signal, 1)
	signal.Notify(resize, syscall.SIGWINCH)
	defer signal.Stop(resize)
	go func() {
		for range resize {
			_ = pty.InheritSize(in, master)
		}
	}()

	var (
		mu          sync.Mutex
		interrupted bool
	)
	go func() {
		buf := make([]byte, 1024)
		for {
			n, err := in.Read(buf)
			if n > 0 {
				for _, b := range buf[:n] {
					if b == ctrlC {
						mu.Lock()
						interrupted = true
						mu.Unlock()
					}
				}
				if _, werr := master.Write(buf[:n]); werr != nil {
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()

	// The master returns EIO once task and its children close the terminal.
	copied := make(chan struct{})
	go func() {
		_, err := io.Copy(out, master)
		if err != nil && !errors.Is(err, syscall.EIO) {
			fmt.Fprintf(stderr, "jet: %v\n", err)
		}
		close(copied)
	}()

	waitErr := cmd.Wait()
	<-copied
	mu.Lock()
	defer mu.Unlock()
	return exitCode(waitErr, interrupted)
}

// IsTerminal reports whether f is a terminal.
func IsTerminal(f *os.File) bool {
	return term.IsTerminal(int(f.Fd()))
}
