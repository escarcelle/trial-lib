package scheduler

import (
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
)

// silentLogger returns a logger that discards output, for tests and fuzz
// targets that exercise ParseInterval's fallback paths without spamming stderr.
func silentLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// childGORACE is the GORACE entry for a re-executed test binary: the inherited
// options plus atexit_sleep_ms=0, since a race-enabled binary otherwise sleeps
// 1 s before it exits (https://go.dev/doc/articles/race_detector#Options). It
// goes after os.Environ() in cmd.Env, because os/exec keeps a key's last value.
func childGORACE() string {
	return "GORACE=" + strings.TrimSpace(os.Getenv("GORACE")+" atexit_sleep_ms=0")
}

// rootAt opens dir for the length of the test.
func rootAt(tb testing.TB, dir string) *os.Root {
	tb.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		tb.Fatalf("opening the folder: %v", err)
	}
	tb.Cleanup(func() { _ = root.Close() })
	return root
}

// goneRoot is a folder that was removed while it was open, so no file can be made in it.
func goneRoot(tb testing.TB) *os.Root {
	tb.Helper()
	dir := tb.TempDir() + "/tok3n-abc123"
	if err := os.Mkdir(dir, 0o700); err != nil {
		tb.Fatal(err)
	}
	root := rootAt(tb, dir)
	if err := os.Remove(dir); err != nil {
		tb.Fatal(err)
	}
	return root
}
