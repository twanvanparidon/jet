// Package taskbin runs the task binary.
package taskbin

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
)

// ExitInterrupted is jet's exit code after Ctrl+C (128 + SIGINT).
const ExitInterrupted = 130

// ExitNotFound is jet's exit code when task is not on PATH.
const ExitNotFound = 127

// Name is the binary jet runs; tests may point it elsewhere.
var Name = "task"

// Run runs task with args, wired to the given streams, and returns the exit
// code jet should exit with: task's own code, or ExitInterrupted when the
// run was interrupted.
//
// The terminal sends Ctrl+C to the whole process group, so task gets the
// signal itself; jet only waits for it to finish.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	path, err := exec.LookPath(Name)
	if err != nil {
		fmt.Fprintf(stderr, "jet: %s not found on PATH; install go-task: https://taskfile.dev/installation\n", Name)
		return ExitNotFound
	}

	cmd := exec.Command(path, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(stderr, "jet: %v\n", err)
		return 1
	}
	interrupted := false
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	for {
		select {
		case sig := <-signals:
			if sig == os.Interrupt {
				interrupted = true
			}
			// SIGTERM is not sent to the group by the terminal; pass it on.
			if sig == syscall.SIGTERM {
				_ = cmd.Process.Signal(sig)
			}
		case err := <-done:
			return exitCode(err, interrupted)
		}
	}
}

func exitCode(err error, interrupted bool) int {
	if err == nil {
		return 0
	}
	if interrupted {
		return ExitInterrupted
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() {
			return 128 + int(status.Signal())
		}
		return exit.ExitCode()
	}
	return 1
}
