package sealed

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/escarcelle/trial-lib/core/filesafe"
	"github.com/escarcelle/trial-lib/core/filesafe/filesafetest"
)

const stored Purpose = "example/stored"

// madeKey is an open key file in a folder of its own, one value sealed with it, and its log.
func madeKey(t *testing.T) (f *KeyFile, dir, value string, log *logRecorder) {
	t.Helper()
	dir, log = filepath.Join(t.TempDir(), "keys"), &logRecorder{}
	f, err := OpenKeyFile(t.Context(), filepath.Join(dir, "sealing.key"), WithLongestTTL(time.Hour), WithLogger(slog.New(log)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := f.Close(); err != nil {
			t.Errorf("Close = %v", err)
		}
	})
	if err := f.Create(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	if value, err = f.Sealer().SealAtRest(stored, []byte("secret")); err != nil {
		t.Fatal(err)
	}
	return f, dir, value, log
}

func must(t *testing.T, errs ...error) {
	t.Helper()
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
}

// nextStart fails the test unless a program that starts now opens value with the file at path.
func nextStart(t *testing.T, path, value string) {
	t.Helper()
	o, err := OpenKeyFileReadOnly(t.Context(), path)
	if err != nil {
		t.Errorf("the next start: %v", err)
		return
	}
	if got, _, err := o.OpenAtRest(stored, value); err != nil || string(got) != "secret" {
		t.Errorf("the next start opens %q, %v", got, err)
	}
}

func lines(log *logRecorder) (away, back int) {
	for _, l := range log.got() {
		if strings.HasPrefix(l, "ERROR sealed.file.not_in_place file=key_file ") {
			away++
		}
		if l == "INFO sealed.file.back file=key_file" {
			back++
		}
	}
	return away, back
}

// While the key is not at its path, nothing new is sealed to be stored. Everything else goes
// on, and once the same key is there again, that goes on too.
func TestInPlace(t *testing.T) {
	for name, tt := range map[string]struct {
		do   func(t *testing.T, dir, file string) (undo func() error)
		gone bool
	}{
		"nothing happens": {func(*testing.T, string, string) func() error { return nil }, false},
		"the file is deleted, and a copy put back": {func(t *testing.T, _, file string) func() error {
			b, err := os.ReadFile(file)
			must(t, err, os.Remove(file))
			return func() error { return os.WriteFile(file, b, 0o600) }
		}, true},
		"the folder is moved away": {func(t *testing.T, dir, _ string) func() error {
			must(t, os.Rename(dir, dir+".away"))
			return func() error { return os.Rename(dir+".away", dir) }
		}, true},
		"an empty folder lies over it": {func(t *testing.T, dir, _ string) func() error {
			must(t, os.Rename(dir, dir+".away"), os.Mkdir(dir, 0o700))
			return func() error { return errors.Join(os.Remove(dir), os.Rename(dir+".away", dir)) }
		}, true},
		"a file lies where the folder was": {func(t *testing.T, dir, _ string) func() error {
			must(t, os.Rename(dir, dir+".away"), os.WriteFile(dir, nil, 0o600))
			return func() error { return errors.Join(os.Remove(dir), os.Rename(dir+".away", dir)) }
		}, true},
		"another key is there": {func(t *testing.T, _, file string) func() error {
			must(t, os.Rename(file, file+".old"), os.WriteFile(file, []byte(keyFileText(t, "one key")), 0o600))
			return func() error { return os.Rename(file+".old", file) }
		}, true},
		"another file is there": {func(t *testing.T, _, file string) func() error {
			must(t, os.Rename(file, file+".old"), os.WriteFile(file, []byte("hello"), 0o600))
			return func() error { return os.Rename(file+".old", file) }
		}, true},
		"the same file is overwritten": {func(t *testing.T, _, file string) func() error {
			b, err := os.ReadFile(file)
			later := time.Now().Add(time.Second) // the clock of a file system can stand still that long
			must(t, err, os.WriteFile(file, make([]byte, len(b)), 0o600), os.Chtimes(file, later, later))
			return func() error { return os.WriteFile(file, b, 0o600) }
		}, true},
		"a copy of the file": {func(t *testing.T, _, file string) func() error {
			b, err := os.ReadFile(file)
			must(t, err, os.Remove(file), os.WriteFile(file, b, 0o600))
			return nil
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			f, dir, value, log := madeKey(t)
			undo := tt.do(t, dir, filepath.Join(dir, "sealing.key"))
			derived := f.Sealer().Derive("example/part")
			for range 2 {
				if err := f.InPlace(t.Context()); errors.Is(err, ErrKeyFileGone) != tt.gone || !tt.gone && err != nil {
					t.Errorf("InPlace = %v, want it gone: %v", err, tt.gone)
				} else if err != nil && strings.Contains(err.Error(), dir) {
					t.Errorf("the error names the path: %v", err)
				}
				for _, s := range []*Sealer{f.Sealer(), derived} {
					if v, err := s.SealAtRest(stored, []byte("new")); errors.Is(err, ErrKeyFileGone) != tt.gone || (v == "") != tt.gone {
						t.Errorf("SealAtRest = %q, %v, want it refused: %v", v, err, tt.gone)
					}
				}
			}
			if v, err := f.Sealer().Seal("example/session", []byte("x"), time.Minute); v == "" || err != nil {
				t.Errorf("Seal = %q, %v, want that a sign-in goes on", v, err)
			}
			if got, _, err := f.Sealer().OpenAtRest(stored, value); string(got) != "secret" || err != nil {
				t.Errorf("OpenAtRest = %q, %v, want that what is stored still opens", got, err)
			}
			want := 0
			if tt.gone {
				want = 1
				must(t, undo())
				if err := f.InPlace(t.Context()); err != nil {
					t.Errorf("InPlace, with the key back = %v", err)
				}
				if _, err := f.Sealer().SealAtRest(stored, []byte("new")); err != nil {
					t.Errorf("SealAtRest, with the key back = %v", err)
				}
			}
			if away, back := lines(log); away != want || back != want {
				t.Errorf("the log tells %d times that it went and %d that it came back, want %d", away, back, want)
			}
		})
	}
}

// What nobody can look at is no sign that the key is gone.
func TestInPlace_cannotLook(t *testing.T) {
	f, _, _, log := madeKey(t)
	old := lstatPath
	lstatPath = func(string) (os.FileInfo, error) {
		return nil, &fs.PathError{Op: "lstat", Path: "x", Err: fs.ErrPermission}
	}
	t.Cleanup(func() { lstatPath = old })
	if err := f.InPlace(t.Context()); err == nil || errors.Is(err, ErrKeyFileGone) || !errors.Is(err, fs.ErrPermission) {
		t.Errorf("InPlace = %v, want that it could not look", err)
	}
	if _, err := f.Sealer().SealAtRest(stored, []byte("new")); err != nil {
		t.Errorf("SealAtRest = %v, want nil", err)
	}
	if away, back := lines(log); away+back != 0 {
		t.Errorf("the log says %q", log.got())
	}
}

func TestInPlace_noKey(t *testing.T) {
	f, err := OpenKeyFile(t.Context(), filepath.Join(t.TempDir(), "sealing.key"))
	must(t, err)
	for name, f := range map[string]*KeyFile{"nil": nil, "zero": {}, "before Create": f} {
		if err := f.InPlace(t.Context()); !errors.Is(err, ErrNoKey) {
			t.Errorf("InPlace of a KeyFile that is %s = %v, want ErrNoKey", name, err)
		}
	}
	if err := f.PutBack(t.Context()); !errors.Is(err, ErrNoKey) {
		t.Errorf("PutBack before Create = %v, want ErrNoKey", err)
	}
	if err := (&KeyFile{}).PutBack(t.Context()); !errors.Is(err, filesafe.ErrEmptyPath) {
		t.Errorf("PutBack of the zero KeyFile = %v, want ErrEmptyPath", err)
	}
	must(t, f.Create(t.Context(), nil), f.Close())
	if err := f.InPlace(t.Context()); !errors.Is(err, ErrNoKey) {
		t.Errorf("InPlace after Close = %v, want ErrNoKey", err)
	}
	if err := f.PutBack(t.Context()); !errors.Is(err, fs.ErrClosed) {
		t.Errorf("PutBack after Close = %v, want fs.ErrClosed", err)
	}
}

// A key change writes another file, and no moment of it looks as if the key were gone.
func TestInPlace_whileTheKeyChanges(t *testing.T) {
	f, _, _, log := madeKey(t)
	stop := make(chan struct{})
	var wg, begun sync.WaitGroup
	for range 2 {
		begun.Add(1)
		first := sync.OnceFunc(begun.Done)
		wg.Go(func() {
			defer first()
			for {
				select {
				case <-stop:
					return
				default:
				}
				if _, err := f.Sealer().SealAtRest(stored, []byte("x")); err != nil {
					t.Errorf("SealAtRest during a key change = %v", err)
					return
				}
				first()
			}
		})
	}
	begun.Wait()
	for range 30 {
		must(t, f.rotate(t.Context()), f.retire(t.Context()))
	}
	close(stop)
	wg.Wait()
	if away, _ := lines(log); away != 0 {
		t.Errorf("the log tells %d times that the key went", away)
	}
}

// A key change that ends between the look at the key and the look at its file is no loss.
func TestInPlace_aKeyChangeInBetween(t *testing.T) {
	f, _, _, log := madeKey(t)
	old := lstatPath
	change := sync.OnceFunc(func() { must(t, f.rotate(t.Context()), f.retire(t.Context())) })
	lstatPath = func(p string) (os.FileInfo, error) { change(); return old(p) }
	t.Cleanup(func() { lstatPath = old })
	if err := f.InPlace(t.Context()); err != nil {
		t.Errorf("InPlace = %v, want nil", err)
	}
	if away, _ := lines(log); away != 0 {
		t.Errorf("the log tells %d times that the key went", away)
	}
}

// The key in memory goes back to its path, and the next start opens what was sealed before.
func TestPutBack(t *testing.T) {
	for name, do := range map[string]func(t *testing.T, dir, file string){
		"the file is deleted": func(t *testing.T, _, file string) { must(t, os.Remove(file)) },
		"the file and its lock file are deleted": func(t *testing.T, _, file string) {
			must(t, os.Remove(file), os.Remove(file+".lock"))
		},
		"the folder is deleted":        func(t *testing.T, dir, _ string) { must(t, os.RemoveAll(dir)) },
		"an empty folder lies over it": func(t *testing.T, dir, _ string) { must(t, os.Rename(dir, dir+".away"), os.Mkdir(dir, 0o700)) },
	} {
		for _, keys := range []int{1, 2} {
			t.Run(name, func(t *testing.T) {
				f, dir, value, log := madeKey(t)
				file := filepath.Join(dir, "sealing.key")
				if keys == 2 {
					must(t, f.rotate(t.Context()))
				}
				held := f.Sealer().KeyIDs()
				do(t, dir, file)
				if err := f.PutBack(t.Context()); err != nil {
					t.Fatalf("PutBack = %v", err)
				}
				if got := f.Sealer().KeyIDs(); got != held {
					t.Errorf("the keys are %v, want %v", got, held)
				}
				must(t, f.InPlace(t.Context()), f.PutBack(t.Context()))
				if away, back := lines(log); away != 1 || back != 1 {
					t.Errorf("the log tells %d times that it went and %d that it came back, want 1", away, back)
				}
				nextStart(t, file, value)
				if fi, err := os.Stat(file); err != nil || fi.Mode().Perm() != 0o600 {
					t.Errorf("the file: %v, %v, want 0600", fi, err)
				}
				// The lease holds in the folder that is there now, and so do the key changes.
				short, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
				defer cancel()
				if _, err := OpenKeyFile(short, file); !errors.Is(err, ErrKeyFileInUse) {
					t.Errorf("a second program opens it: %v, want ErrKeyFileInUse", err)
				}
				if keys == 1 {
					must(t, f.rotate(t.Context()))
				}
				must(t, f.retire(t.Context()), f.InPlace(t.Context()), f.Close())
				again, err := OpenKeyFile(t.Context(), file)
				must(t, err)
				must(t, again.Close())
			})
		}
	}
}

// A file that lies there is never replaced, whatever it holds, and a key that is in its place
// is not written again.
func TestPutBack_replacesNothing(t *testing.T) {
	f, dir, _, _ := madeKey(t)
	file := filepath.Join(dir, "sealing.key")
	before, err := os.Stat(file)
	must(t, err, f.PutBack(t.Context()))
	if after, err := os.Stat(file); err != nil || !os.SameFile(before, after) {
		t.Errorf("PutBack wrote a file that was in its place (%v)", err)
	}
	for i, other := range []string{"hello", keyFileText(t, "one key")} {
		later := time.Now().Add(time.Duration(i+1) * time.Second) // the clock of a file system can stand still that long
		must(t, os.WriteFile(file, []byte(other), 0o600), os.Chtimes(file, later, later))
		if err := f.PutBack(t.Context()); !errors.Is(err, ErrKeyFileChanged) {
			t.Errorf("PutBack over another file = %v, want ErrKeyFileChanged", err)
		}
		if got, err := os.ReadFile(file); err != nil || string(got) != other {
			t.Errorf("the other file holds %q now (%v)", got, err)
		}
	}
	must(t, os.Remove(file), os.Symlink(filepath.Join(dir, "none"), file))
	if err := f.PutBack(t.Context()); !errors.Is(err, ErrKeyFileChanged) {
		t.Errorf("PutBack over a link = %v, want ErrKeyFileChanged", err)
	}
}

// Where the key cannot go back, a person takes it elsewhere, and with that text at the path the
// next start opens everything.
func TestSaveTo(t *testing.T) {
	f, dir, value, _ := madeKey(t)
	must(t, f.rotate(t.Context()), os.RemoveAll(dir))
	var out bytes.Buffer
	must(t, f.SaveTo(&out))
	if err := f.InPlace(t.Context()); !errors.Is(err, ErrKeyFileGone) {
		t.Errorf("InPlace = %v, want that the key is still gone from its place", err)
	}
	to := filepath.Join(t.TempDir(), "saved.key")
	must(t, os.WriteFile(to, out.Bytes(), 0o600))
	nextStart(t, to, value)
	again, err := OpenKeyFile(t.Context(), to)
	must(t, err)
	if got, want := again.Sealer().KeyIDs(), f.Sealer().KeyIDs(); got != want {
		t.Errorf("the saved keys are %v, want %v", got, want)
	}
	must(t, again.Close(), f.Close())
	for name, k := range map[string]*KeyFile{"closed": f, "nil": nil, "zero": {}} {
		if err := k.SaveTo(io.Discard); !errors.Is(err, ErrNoKey) {
			t.Errorf("SaveTo of a KeyFile that is %s = %v, want ErrNoKey", name, err)
		}
	}
	other, _, _, _ := madeKey(t)
	r, w := io.Pipe()
	broken := errors.New("nobody reads")
	must(t, r.CloseWithError(broken))
	if err := other.SaveTo(w); !errors.Is(err, broken) {
		t.Errorf("SaveTo that nobody reads = %v, want its error", err)
	}
}

// A folder that was deleted on its server is no error that passes.
func TestInPlace_deletedOnTheServer(t *testing.T) {
	f, _, _, _ := madeKey(t)
	old := lstatPath
	lstatPath = func(string) (os.FileInfo, error) {
		return nil, &fs.PathError{Op: "lstat", Path: "x", Err: syscall.ESTALE}
	}
	t.Cleanup(func() { lstatPath = old })
	if err := f.InPlace(t.Context()); !errors.Is(err, ErrKeyFileGone) {
		t.Errorf("InPlace = %v, want ErrKeyFileGone", err)
	}
}

const container = "1 0 0:50 / / rw - overlay overlay rw\n"

// A key is neither made nor put back where it would be gone with the container.
func TestKeyFile_notMounted(t *testing.T) {
	f, dir, value, _ := madeKey(t)
	must(t, os.RemoveAll(dir))
	other := filepath.Join(t.TempDir(), "keys", "sealing.key")
	fresh, err := OpenKeyFile(t.Context(), other)
	must(t, err)
	t.Cleanup(func() { _ = fresh.Close() })
	t.Run("nothing is mounted", func(t *testing.T) {
		filesafetest.Mounts(t, container)
		for name, err := range map[string]error{"PutBack": f.PutBack(t.Context()), "Create": fresh.Create(t.Context(), nil)} {
			if !errors.Is(err, filesafe.ErrNotMounted) || !strings.Contains(err.Error(), "not mounted") {
				t.Errorf("%s = %v, want ErrNotMounted", name, err)
			}
		}
		for _, d := range []string{dir, filepath.Dir(other)} {
			if _, err := os.Lstat(d); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("something was made all the same: %v", err)
			}
		}
	})
	must(t, f.PutBack(t.Context()), fresh.Create(t.Context(), nil))
	nextStart(t, filepath.Join(dir, "sealing.key"), value)
	t.Run("a key that is there", func(t *testing.T) {
		filesafetest.Mounts(t, container)
		second, err := OpenKeyFile(t.Context(), filepath.Join(t.TempDir(), "sealing.key"))
		must(t, err)
		must(t, os.WriteFile(second.path, []byte(keyFileText(t, "one key")), 0o600))
		if err := second.Create(t.Context(), nil); !errors.Is(err, ErrKeyExists) {
			t.Errorf("Create beside a key in a folder that nobody mounted = %v, want ErrKeyExists", err)
		}
		opened, err := OpenKeyFile(t.Context(), second.path)
		must(t, err)
		must(t, opened.InPlace(t.Context()), opened.Close())
	})
}

// A write that nobody can show durable is no success, and the next call finishes it.
func TestPutBack_notDurable(t *testing.T) {
	f, dir, value, _ := madeKey(t)
	file := filepath.Join(dir, "sealing.key")
	must(t, os.RemoveAll(dir))
	old := writeFileInRoot
	writes := 0
	writeFileInRoot = func(ctx context.Context, root *os.Root, name string, data []byte, opts ...filesafe.WriteOption) (filesafe.Result, error) {
		res, err := old(ctx, root, name, data, opts...)
		if _, serr := f.Sealer().SealAtRest(stored, []byte("new")); !errors.Is(serr, ErrKeyFileGone) {
			t.Errorf("SealAtRest while the file is written = %v, want ErrKeyFileGone", serr)
		}
		if writes++; writes == 1 {
			res.Durable = false
		}
		return res, err
	}
	t.Cleanup(func() { writeFileInRoot = old })
	if err := f.PutBack(t.Context()); !errors.Is(err, ErrNotDurable) {
		t.Fatalf("PutBack on a disk that does not confirm = %v, want ErrNotDurable", err)
	}
	if _, err := f.Sealer().SealAtRest(stored, []byte("new")); !errors.Is(err, ErrKeyFileGone) || !errors.Is(f.InPlace(t.Context()), ErrKeyFileGone) {
		t.Errorf("before the disk has confirmed it, SealAtRest = %v, want ErrKeyFileGone", err)
	}
	if err := f.PutBack(t.Context()); err != nil || writes != 2 {
		t.Errorf("the second PutBack = %v after %d writes, want nil after 2", err, writes)
	}
	nextStart(t, file, value)
	writeFileInRoot = old
	must(t, f.InPlace(t.Context()), f.rotate(t.Context()))
}

// Somebody has put a copy of the file into a new folder. The key is there, but nobody holds
// the lease of that folder, until PutBack takes it.
func TestPutBack_takesTheLeaseOfACopy(t *testing.T) {
	f, dir, value, _ := madeKey(t)
	file := filepath.Join(dir, "sealing.key")
	b, err := os.ReadFile(file)
	must(t, err, os.Rename(dir, dir+".away"), os.Mkdir(dir, 0o700), os.WriteFile(file, b, 0o600), f.InPlace(t.Context()))
	if err := f.rotate(t.Context()); !errors.Is(err, ErrKeyFileChanged) {
		t.Errorf("a key change in a folder that is not its own = %v, want ErrKeyFileChanged", err)
	}
	must(t, f.PutBack(t.Context()))
	short, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	if _, err := OpenKeyFile(short, file); !errors.Is(err, ErrKeyFileInUse) {
		t.Errorf("a second program opens it: %v, want ErrKeyFileInUse", err)
	}
	nextStart(t, file, value)
	must(t, f.rotate(t.Context()))
}

// A PutBack that fails leaves the KeyFile as it was: when the old folder is back, its key can
// be changed as before.
func TestPutBack_failureChangesNothing(t *testing.T) {
	f, dir, value, _ := madeKey(t)
	must(t, os.Rename(dir, dir+".away"))
	old := writeFileInRoot
	full := errors.New("no room")
	writeFileInRoot = func(context.Context, *os.Root, string, []byte, ...filesafe.WriteOption) (filesafe.Result, error) {
		return filesafe.Result{}, full
	}
	err := f.PutBack(t.Context())
	writeFileInRoot = old
	if err == nil {
		t.Fatal("PutBack without room = nil")
	}
	must(t, os.RemoveAll(dir), os.Rename(dir+".away", dir), f.InPlace(t.Context()), f.rotate(t.Context()))
	nextStart(t, filepath.Join(dir, "sealing.key"), value)
	if ids := f.Sealer().KeyIDs(); ids.Previous == "" || slices.Contains([]string{"", ids.Previous}, ids.Current) {
		t.Errorf("the keys after the change are %v", ids)
	}
}
