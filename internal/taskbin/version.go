package taskbin

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"sync"
)

// Minimum is the oldest task jet is tested with; the picker needs its
// `--list-all --json --nested` listing.
var Minimum = [3]int{3, 45, 0}

// WindowsMinimum is the oldest task that supports everything windows need:
// --interactive (3.48), TASK_VERBOSE (3.50) and TASK_OUTPUT (3.52) from the
// environment. See docs/reference/cli.md#task-versions.
var WindowsMinimum = [3]int{3, 52, 0}

var (
	versionOnce sync.Once
	version     [3]int
	versionOK   bool
)

var semverRe = regexp.MustCompile(`(\d+)\.(\d+)\.(\d+)`)

// ParseVersion reads the version from `task --version` output, which is
// "Task version: v3.40.0 (h1:...)" in older releases and "3.45.0" in newer.
func ParseVersion(out string) ([3]int, bool) {
	m := semverRe.FindStringSubmatch(out)
	if m == nil {
		return [3]int{}, false
	}
	var v [3]int
	for i := range v {
		v[i], _ = strconv.Atoi(m[i+1])
	}
	return v, true
}

// SupportsWindows reports whether the installed task is new enough for
// windows. An unknown version is assumed new enough.
func SupportsWindows() bool { return AtLeast(WindowsMinimum) }

// AtLeast reports whether the installed task is min or newer. An unknown
// version is assumed new enough.
func AtLeast(min [3]int) bool {
	v, ok := Installed()
	return !ok || !less(v, min)
}

// Installed returns the installed task's version, read once.
func Installed() ([3]int, bool) {
	versionOnce.Do(func() {
		path, err := exec.LookPath(Name)
		if err != nil {
			return
		}
		out, err := exec.Command(path, "--version").Output()
		if err != nil {
			return
		}
		version, versionOK = ParseVersion(string(out))
	})
	return version, versionOK
}

// Format writes a version as 3.45.0.
func Format(v [3]int) string { return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2]) }

func less(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}
