package scheduler

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
	"testing"

	"github.com/escarcelle/trial-lib/core/filesafe"
)

// entryCalls is each call that writes an entry, and entryReads each that reads one.
var (
	entryCalls = map[string]func(root *os.Root, name string) error{
		"Record": func(root *os.Root, name string) error { return NewStamp(root, name).Record(true) },
		"TryLock": func(root *os.Root, name string) error {
			l, ok, err := TryLock(root, name)
			if ok {
				l.Unlock()
			}
			return err
		},
		"Mutate": func(root *os.Root, name string) error {
			_, err := NewSlotFile(root, name).Mutate(func([]byte) []byte { return []byte("x") })
			return err
		},
	}
	entryReads = map[string]func(root *os.Root, name string) bool{
		"Last": func(root *os.Root, name string) bool {
			_, known := NewStamp(root, name).Last()
			return known
		},
		"ReadHolder": func(root *os.Root, name string) bool {
			_, known := ReadHolder(root, name)
			return known
		},
	}
)

// What lies at the name is used only when it is a regular file, and nothing else is changed.
func TestEntry_noRegularFile(t *testing.T) {
	t.Parallel()
	link := func(t *testing.T, dir, content string) {
		if err := errors.Join(
			os.WriteFile(filepath.Join(dir, "target"), []byte(content), 0o600),
			os.Symlink("target", filepath.Join(dir, "entry")),
		); err != nil {
			t.Fatal(err)
		}
	}
	for what, c := range map[string]struct {
		plant func(t *testing.T, dir, entry string)
		want  error
		left  []string
	}{
		"a link to a record": {
			func(t *testing.T, dir, _ string) { link(t, dir, "2026-09-02T12:00:00Z ok\n") },
			filesafe.ErrSymlinkTarget,
			[]string{"entry", "target"},
		},
		"a link to a holder": {
			func(t *testing.T, dir, _ string) { link(t, dir, "2026-09-02T12:00:00Z\n") },
			filesafe.ErrSymlinkTarget,
			[]string{"entry", "target"},
		},
		"a link to nothing": {
			func(t *testing.T, _, entry string) { orFatal(t, os.Symlink("target", entry)) },
			filesafe.ErrSymlinkTarget,
			[]string{"entry"},
		},
		"a FIFO": {
			func(t *testing.T, _, entry string) { orFatal(t, syscall.Mkfifo(entry, 0o600)) },
			filesafe.ErrNotRegular,
			[]string{"entry"},
		},
		"a folder": {
			func(t *testing.T, _, entry string) { orFatal(t, os.Mkdir(entry, 0o700)) },
			filesafe.ErrNotRegular,
			[]string{"entry"},
		},
		"a socket": {bindSocket, filesafe.ErrNotRegular, []string{"entry"}},
	} {
		for call, do := range entryCalls {
			t.Run(call+" on "+what, func(t *testing.T) {
				t.Parallel()
				dir := t.TempDir()
				c.plant(t, dir, filepath.Join(dir, "entry"))
				before, _ := os.ReadFile(filepath.Join(dir, "target"))
				if err := do(rootAt(t, dir), "entry"); !errors.Is(err, c.want) {
					t.Errorf("%s = %v, want %v", call, err, c.want)
				}
				if after, _ := os.ReadFile(filepath.Join(dir, "target")); !bytes.Equal(after, before) {
					t.Errorf("the target holds %q now, want %q", after, before)
				}
				wantEntries(t, dir, c.left...)
			})
		}
		for call, known := range entryReads {
			t.Run(call+" on "+what, func(t *testing.T) {
				t.Parallel()
				dir := t.TempDir()
				c.plant(t, dir, filepath.Join(dir, "entry"))
				if known(rootAt(t, dir), "entry") {
					t.Errorf("%s takes it for a record", call)
				}
			})
		}
	}
}

// bindSocket makes a socket in dir. Its address goes by the open folder, since one holds 107
// bytes at most and a test's folder can have a longer path.
func bindSocket(t *testing.T, dir, _ string) {
	at, err := os.Open(dir)
	orFatal(t, err)
	defer func() { _ = at.Close() }()
	fd, err := syscall.Socket(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	orFatal(t, err)
	defer func() { _ = syscall.Close(fd) }()
	orFatal(t, syscall.Bind(fd, &syscall.SockaddrUnix{Name: "/proc/self/fd/" + strconv.Itoa(int(at.Fd())) + "/entry"}))
}

// A folder that somebody moves away and puts a link in the place of is still the one that is used.
func TestEntry_folderSwapped(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	dir, moved, other := filepath.Join(base, "dir"), filepath.Join(base, "moved"), filepath.Join(base, "other")
	orFatal(t, errors.Join(os.Mkdir(dir, 0o700), os.Mkdir(other, 0o700)))
	root := rootAt(t, dir)
	orFatal(t, errors.Join(os.Rename(dir, moved), os.Symlink("other", dir)))
	for call, do := range entryCalls {
		if err := do(root, call); err != nil {
			t.Errorf("%s = %v", call, err)
		}
	}
	if out, err := NewExclusive(root, WithLogger(silentLogger())).Run(func() error { return nil }); err != nil || out != OutcomeRan {
		t.Errorf("Run = (%s, %v), want (ran, nil)", out, err)
	}
	if _, known := NewStamp(root, "Record").Last(); !known {
		t.Error("Last does not find the record it made")
	}
	if _, known := ReadHolder(root, "TryLock"); !known {
		t.Error("ReadHolder does not find the lock it made")
	}
	wantEntries(t, moved, "Mutate", "Record", "TryLock", ExclusiveLockName, ExclusiveQueueName)
	wantEntries(t, other)
}

func TestEntry_badName(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	orFatal(t, os.Mkdir(filepath.Join(dir, "sub"), 0o700))
	root := rootAt(t, dir)
	for what, c := range map[string]struct {
		root *os.Root
		name string
	}{
		"no folder": {nil, "entry"}, "no name": {root, ""}, "the folder": {root, "."}, "the one above": {root, ".."},
		"a path": {root, "sub/entry"}, "an absolute path": {root, "/entry"}, "a temp file": {root, filesafe.TempName()},
	} {
		for call, do := range entryCalls {
			if err := do(c.root, c.name); !errors.Is(err, fs.ErrInvalid) {
				t.Errorf("%s with %s = %v, want fs.ErrInvalid", call, what, err)
			}
		}
	}
	if out, err := new(Exclusive).Run(failIfRun(t)); !errors.Is(err, fs.ErrInvalid) || out != OutcomeNone {
		t.Errorf("Run of an Exclusive without a folder = (%s, %v), want (none, fs.ErrInvalid)", out, err)
	}
	wantEntries(t, dir, "sub")
	wantEntries(t, filepath.Join(dir, "sub"))
}

// A record that lies where no entry of the folder can is none, however good it looks.
func TestEntry_badNameOfARecord(t *testing.T) {
	t.Parallel()
	dir, temp := t.TempDir(), filesafe.TempName()
	root := rootAt(t, dir)
	orFatal(t, os.Mkdir(filepath.Join(dir, "sub"), 0o700))
	for call, record := range map[string]string{"Last": "2026-09-02T12:00:00Z ok\n", "ReadHolder": "2026-09-02T12:00:00Z\n"} {
		for _, name := range []string{"entry", "sub/entry", temp} {
			orFatal(t, os.WriteFile(filepath.Join(dir, name), []byte(record), 0o600))
			if known := entryReads[call](root, name); known != (name == "entry") {
				t.Errorf("%s of %s knows a record: %v", call, name, known)
			}
		}
		if entryReads[call](nil, "entry") {
			t.Errorf("%s without a folder knows a record", call)
		}
	}
}

func TestEntry_mode(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root := rootAt(t, dir)
	for call, do := range entryCalls {
		orFatal(t, do(root, call))
		fi, err := os.Stat(filepath.Join(dir, call))
		orFatal(t, err)
		if fi.Mode() != 0o600 {
			t.Errorf("%s makes a file with mode %v, want 0600", call, fi.Mode())
		}
	}
}

func TestEntry_folderClosed(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root, second := rootAt(t, dir), rootAt(t, dir)
	l, ok, err := TryLock(root, "entry")
	if err != nil || !ok {
		t.Fatalf("TryLock = (%v, %v), want (true, nil)", ok, err)
	}
	orFatal(t, root.Close())
	for call, do := range entryCalls {
		if err := do(root, "other"); !errors.Is(err, fs.ErrClosed) {
			t.Errorf("%s in a closed folder = %v, want fs.ErrClosed", call, err)
		}
	}
	if _, ok, err := TryLock(second, "entry"); ok || err != nil {
		t.Errorf("TryLock beside a lock whose folder is closed = (%v, %v), want (false, nil)", ok, err)
	}
	l.Unlock()
	again, ok, err := TryLock(second, "entry")
	if err != nil || !ok {
		t.Fatalf("TryLock after Unlock = (%v, %v), want (true, nil)", ok, err)
	}
	again.Unlock()
}

// Record puts a new file in the place of the old one, also of one that cannot be written, so
// whoever reads the old one reads it to its end.
func TestStampRecord_newFile(t *testing.T) {
	t.Parallel()
	s, path := stampAt(t)
	const old = "2026-09-02T12:00:00Z failed\n"
	orFatal(t, os.WriteFile(path, []byte(old), 0o400))
	reader, err := os.Open(path)
	orFatal(t, err)
	defer func() { _ = reader.Close() }()
	if err := s.Record(true); err != nil {
		t.Fatalf("Record over a file that cannot be written = %v", err)
	}
	if got, err := io.ReadAll(reader); err != nil || string(got) != old {
		t.Errorf("the reader of the old record has (%q, %v), want %q", got, err, old)
	}
	if rec, known := s.Last(); !known || !rec.OK {
		t.Errorf("Last = (%+v, %v), want the new record", rec, known)
	}
	wantEntries(t, filepath.Dir(path), "last-run")
}

// Whoever reads while a run ends sees the old record or the new one, and never none.
func TestStampLast_duringRecord(t *testing.T) {
	t.Parallel()
	s, _ := stampAt(t)
	orFatal(t, s.Record(true))
	done := make(chan error, 1)
	go func() {
		var err error
		for range 200 {
			err = errors.Join(err, s.Record(true))
		}
		done <- err
	}()
	for {
		select {
		case err := <-done:
			orFatal(t, err)
			return
		default:
			if _, known := s.Last(); !known {
				t.Fatal("Last knows no record while the next one is written")
			}
		}
	}
}

// A folder that may be written and not read cannot be flushed, which filesafe logs by itself.
// The record is in place, and no call on a file logs anything. Root can flush it all the same,
// so the test proves that as CI's user alone. It swaps slog's default.
func TestStampRecord_folderThatCannotBeFlushed(t *testing.T) {
	var buf bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(before) })
	s, path := stampAt(t)
	orFatal(t, os.Chmod(filepath.Dir(path), 0o300))
	t.Cleanup(func() { _ = os.Chmod(filepath.Dir(path), 0o700) })
	if err := s.Record(true); err != nil {
		t.Errorf("Record = %v, want nil", err)
	}
	if _, known := s.Last(); !known || buf.Len() > 0 {
		t.Errorf("Last knows a record: %v, and the log has %q, want one and no line", known, buf.String())
	}
}

func orFatal(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func wantEntries(t *testing.T, dir string, want ...string) {
	t.Helper()
	list, err := os.ReadDir(dir)
	orFatal(t, err)
	got := make([]string, 0, len(list))
	for _, e := range list {
		got = append(got, e.Name())
	}
	if !slices.Equal(got, want) {
		t.Errorf("the folder holds %q, want %q", got, want)
	}
}
