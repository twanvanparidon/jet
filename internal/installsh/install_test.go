// Package installsh tests the repo's install.sh against a local release
// server that behaves like GitHub's: /latest redirects to the newest tag,
// and /download/<tag>/ serves the archives and checksums.txt.
package installsh

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const script = "../../install.sh"

// fakeJet is the "binary" in the test archives: enough for install.sh's
// `jet --version` check.
const fakeJet = "#!/bin/sh\necho \"jet v0.2.0\"\n"

// release builds an archive the way .goreleaser.yaml names it.
func release(t *testing.T, version string) (name string, data []byte) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, f := range []struct {
		name, body string
		mode       int64
	}{{"jet", fakeJet, 0o755}, {"LICENSE", "MIT\n", 0o644}} {
		tw.WriteHeader(&tar.Header{Name: f.name, Mode: f.mode, Size: int64(len(f.body))})
		tw.Write([]byte(f.body))
	}
	tw.Close()
	gz.Close()
	return fmt.Sprintf("jet_%s_%s_%s.tar.gz", strings.TrimPrefix(version, "v"), runtime.GOOS, runtime.GOARCH), buf.Bytes()
}

// server serves one release, v0.2.0, with sums as checksums.txt; nil sums
// means correct ones.
func server(t *testing.T, sums func(name string, data []byte) string) *httptest.Server {
	t.Helper()
	name, data := release(t, "v0.2.0")
	if sums == nil {
		sums = func(name string, data []byte) string {
			return fmt.Sprintf("%x  %s\n", sha256.Sum256(data), name)
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/releases/tag/v0.2.0", http.StatusFound)
	})
	mux.HandleFunc("/releases/tag/v0.2.0", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("/releases/download/v0.2.0/"+name, func(w http.ResponseWriter, r *http.Request) { w.Write(data) })
	mux.HandleFunc("/releases/download/v0.2.0/checksums.txt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, sums(name, data))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// install runs install.sh with a PATH of system tools only, so task is
// missing and the install dir is not on PATH.
func install(t *testing.T, srv *httptest.Server, env ...string) (dir, out string, err error) {
	t.Helper()
	dir = filepath.Join(t.TempDir(), "bin")
	cmd := exec.Command("sh", script)
	cmd.Env = append([]string{
		"PATH=/usr/bin:/bin:/usr/sbin:/sbin",
		"HOME=" + t.TempDir(),
		"JET_RELEASE_URL=" + srv.URL + "/releases",
		"JET_INSTALL_DIR=" + dir,
	}, env...)
	b, err := cmd.CombinedOutput()
	return dir, string(b), err
}

func TestInstallLatest(t *testing.T) {
	dir, out, err := install(t, server(t, nil))
	if err != nil {
		t.Fatalf("install.sh: %v\n%s", err, out)
	}
	info, err := os.Stat(filepath.Join(dir, "jet"))
	if err != nil || info.Mode()&0o111 == 0 {
		t.Fatalf("jet not installed as an executable: %v", err)
	}
	for _, want := range []string{
		"downloading jet v0.2.0 for " + runtime.GOOS + "/" + runtime.GOARCH,
		"installed jet v0.2.0 to " + dir + "/jet",
		"is not on your PATH",
		"go-task, which is not installed",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestInstallVersionWithoutV(t *testing.T) {
	if _, out, err := install(t, server(t, nil), "JET_VERSION=0.2.0"); err != nil {
		t.Fatalf("install.sh: %v\n%s", err, out)
	}
}

func TestChecksumMismatchFails(t *testing.T) {
	srv := server(t, func(name string, _ []byte) string {
		return strings.Repeat("0", 64) + "  " + name + "\n"
	})
	dir, out, err := install(t, srv)
	if err == nil || !strings.Contains(out, "checksum mismatch") {
		t.Fatalf("want a checksum failure, got err=%v:\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "jet")); err == nil {
		t.Error("jet was installed despite the bad checksum")
	}
}

func TestMissingFromChecksumsFails(t *testing.T) {
	srv := server(t, func(string, []byte) string { return "" })
	if _, out, err := install(t, srv); err == nil || !strings.Contains(out, "not in checksums.txt") {
		t.Fatalf("got err=%v:\n%s", err, out)
	}
}

func TestUnknownVersionFails(t *testing.T) {
	if _, out, err := install(t, server(t, nil), "JET_VERSION=v9.9.9"); err == nil || !strings.Contains(out, "could not download") {
		t.Fatalf("got err=%v:\n%s", err, out)
	}
}
