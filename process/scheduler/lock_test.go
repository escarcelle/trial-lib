package scheduler

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestTryLockMutualExclusion(t *testing.T) {
	t.Parallel()
	root := rootAt(t, t.TempDir())

	first, ok, err := TryLock(root, ".test.lock")
	if err != nil || !ok {
		t.Fatalf("first TryLock = (ok=%v, err=%v), want (true, nil)", ok, err)
	}

	// flock is per open-file-description, so a second acquisition contends even
	// within the same process.
	second, ok, err := TryLock(root, ".test.lock")
	if err != nil {
		t.Fatalf("second TryLock err = %v, want nil", err)
	}
	if ok {
		second.Unlock()
		t.Fatal("second TryLock acquired the lock while the first still held it")
	}

	first.Unlock()

	third, ok, err := TryLock(root, ".test.lock")
	if err != nil || !ok {
		t.Fatalf("third TryLock after unlock = (ok=%v, err=%v), want (true, nil)", ok, err)
	}
	third.Unlock()
}

func TestTryLockOpenError(t *testing.T) {
	t.Parallel()
	_, ok, err := TryLock(goneRoot(t), ".lock")
	if err == nil || ok {
		t.Fatalf("TryLock in a folder that is gone = (ok=%v, err=%v), want (false, an error)", ok, err)
	}
	wantNamedError(t, err, "lock file", fs.ErrNotExist)
}

// wantNamedError fails the test unless err is an *Error that says what, holds no part of
// the folder's path in its message or in an *fs.PathError below it, and matches each cause.
func wantNamedError(t *testing.T, err error, what string, causes ...error) {
	t.Helper()
	if strings.Contains(err.Error(), "tok3n-abc123") || !strings.Contains(err.Error(), what) {
		t.Errorf("error = %q, want it to say %q and no path", err, what)
	}
	if _, ok := errors.AsType[*Error](err); !ok {
		t.Fatalf("error %v is not an *Error", err)
	}
	if pe, ok := errors.AsType[*fs.PathError](err); ok && strings.Contains(pe.Path, "/") {
		t.Errorf("errors.As reached %#v, want no path", pe)
	}
	for _, target := range causes {
		if !errors.Is(err, target) {
			t.Errorf("errors.Is(%v, %v) = false, want the cause kept", err, target)
		}
	}
}

// TestErrorRendersNoPath pins where the path sits, not only what the message
// says: the cause behind Unwrap, so no rendering of the struct reaches it. The
// cause has a path in a field of its own, as those of package os do.
func TestErrorRendersNoPath(t *testing.T) {
	t.Parallel()
	const path = "/srv/state/tok3n-abc123/.lock"
	cause := &fs.PathError{Op: "open", Path: path, Err: syscall.ENOENT}
	err := fileFault("open lock file", cause)

	if got := fmt.Sprintf("%#v", err); strings.Contains(got, path) {
		t.Errorf("%%#v of the error = %s, must not render the path", got)
	}
	if got := fmt.Sprintf("%+v", *err); strings.Contains(got, path) {
		t.Errorf("%%+v of the dereferenced error = %s, must not render the path", got)
	}
	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).Error("lock not taken", "err", *err)
	if strings.Contains(buf.String(), path) {
		t.Errorf("log record %s, must not render the path", buf.String())
	}
	if pe, ok := errors.AsType[*fs.PathError](err); !ok || pe != cause {
		t.Errorf("errors.As to *fs.PathError = (%v, %v), want the cause the call site passed", pe, ok)
	}
}

func TestReadHolder(t *testing.T) {
	t.Parallel()
	root := rootAt(t, t.TempDir())

	before := time.Now()
	lock, ok, err := TryLock(root, ".test.lock")
	if err != nil || !ok {
		t.Fatalf("TryLock = (ok=%v, err=%v), want (true, nil)", ok, err)
	}
	defer lock.Unlock()

	since, known := ReadHolder(root, ".test.lock")
	if !known {
		t.Fatal("ReadHolder after acquire known = false, want true")
	}
	// The recorded time is written at acquisition, so it sits between the
	// pre-acquire timestamp and now (allowing a small clock slack).
	if since.Before(before.Add(-time.Second)) || since.After(time.Now().Add(time.Second)) {
		t.Errorf("ReadHolder since = %s, want near %s", since, before)
	}
}

func TestReadHolderMissingFile(t *testing.T) {
	t.Parallel()
	_, known := ReadHolder(rootAt(t, t.TempDir()), "never-created.lock")
	if known {
		t.Error("ReadHolder(missing) known = true, want false")
	}
}

func TestReadHolderTornOrGarbageLine(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root, path := rootAt(t, dir), filepath.Join(dir, ".test.lock")
	if err := os.WriteFile(path, []byte("not-a-timestamp\n"), 0o644); err != nil {
		t.Fatalf("seeding lock file: %v", err)
	}
	since, known := ReadHolder(root, ".test.lock")
	if known {
		t.Errorf("ReadHolder(garbage) known = true, want false")
	}
	if !since.IsZero() {
		t.Errorf("ReadHolder(garbage) since = %s, want zero time", since)
	}
}

func TestReadHolderValidPrefixPastTheCap(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root, path := rootAt(t, dir), filepath.Join(dir, ".test.lock")
	line := time.Now().UTC().Format(time.RFC3339Nano) + "\n" + strings.Repeat(" ", holderMaxBytes)
	if err := os.WriteFile(path, []byte(line), 0o644); err != nil {
		t.Fatalf("seeding lock file: %v", err)
	}
	if since, known := ReadHolder(root, ".test.lock"); known || !since.IsZero() {
		t.Errorf("ReadHolder(valid prefix past the cap) = (%s, %v), want (zero, false)", since, known)
	}
}

func TestWriteHolderTruncatesStaleTail(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root, path := rootAt(t, dir), filepath.Join(dir, ".test.lock")
	// Seed a longer valid line than writeHolder produces, plus a tail. If
	// writeHolder skipped Truncate, the shorter new line would leave the
	// tail behind and ReadHolder would fail to parse the mixed content.
	seed := "2099-12-31T23:59:59.999999999Z\nleftover-stale-tail-bytes\n"
	if err := os.WriteFile(path, []byte(seed), 0o644); err != nil {
		t.Fatalf("seeding lock file: %v", err)
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0o644)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = f.Close() }()

	writeHolder(f)

	since, known := ReadHolder(root, ".test.lock")
	if !known {
		t.Fatal("ReadHolder after writeHolder over a longer line: known = false, want true (stale tail not truncated)")
	}
	if d := time.Since(since); d < 0 || d > time.Minute {
		t.Errorf("ReadHolder since = %s (age %s), want a fresh near-now timestamp", since, d)
	}
}
