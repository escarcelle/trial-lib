package sealed

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/escarcelle/trial-lib/core/filesafe"
)

// The store hears of the new key before the file is there, and when it cannot note it, there is
// no file: an old one that turns up then is the right one.
func TestCreate_notesTheKeyFirst(t *testing.T) {
	dir := privateDir(t)
	path := filepath.Join(dir, "sealing.key")
	f := openKeyless(t, path)
	full := errors.New("the disk is full")
	err := f.Create(t.Context(), func(context.Context, *Sealer) error { return full })
	if !errors.Is(err, full) {
		t.Errorf("Create = %v, want the error of the note", err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Lstat = %v, want no file", err)
	}
	checkNoKey(t, f.Sealer())
	checkNoLease(t, path)

	var noted KeyIDs
	on := notDurable(t)
	note := func(_ context.Context, next *Sealer) error {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("Lstat at the note = %v, want no file yet", err)
		}
		noted = next.KeyIDs()
		return nil
	}
	if err := f.Create(t.Context(), note); !errors.Is(err, ErrNotDurable) {
		t.Fatalf("Create = %v, want ErrNotDurable", err)
	}
	*on = false
	if err := f.Create(t.Context(), func(context.Context, *Sealer) error { return errors.New("noted twice") }); err != nil {
		t.Errorf("Create retried over its own file = %v, want nil and no second note", err)
	}
	if got := f.Sealer().KeyIDs(); got != noted || got.Current == "" {
		t.Errorf("KeyIDs = %+v, and the store noted %+v", got, noted)
	}
	if got := fileIDs(t, path); got != noted {
		t.Errorf("the file has %+v, and the store noted %+v", got, noted)
	}
}

// found is an app with a new key, and the file of the key it had before, which has turned up.
type found struct {
	f              *KeyFile
	path, file     string
	before, since  *atRestHolder
	oldID, current string
}

func lostAndFound(t *testing.T) *found {
	t.Helper()
	x := &found{file: filepath.Join(privateDir(t), "found.key"), path: filepath.Join(privateDir(t), "sealing.key")}
	old := createKeyFile(t, x.file)
	x.before = newAtRestHolder(t, old.Sealer(), "before")
	must(t, old.Close())
	x.f = createKeyFile(t, x.path)
	x.since = newAtRestHolder(t, x.f.Sealer(), "since")
	x.oldID, x.current = fileIDs(t, x.file).Current, fileIDs(t, x.path).Current
	return x
}

func (x *found) hooks() map[string]ResealHook {
	return map[string]ResealHook{"before": x.before.hook(), "since": x.since.hook()}
}

func (x *found) wantTaken(t *testing.T) {
	t.Helper()
	want := KeyIDs{Current: x.current, Previous: x.oldID}
	if got := x.f.Sealer().KeyIDs(); got != want {
		t.Fatalf("KeyIDs = %+v, want %+v", got, want)
	}
	if got := fileIDs(t, x.path); got != want {
		t.Fatalf("the key file has %+v, want %+v", got, want)
	}
}

// A found key opens the old values beside the new ones, and goes the way of every previous key.
func TestTakeBack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		x := lostAndFound(t)
		file := readFile(t, x.file)
		for range 2 { // a person may ask twice
			if err := x.f.TakeBack(t.Context(), x.file); err != nil {
				t.Fatal(err)
			}
			x.wantTaken(t)
		}
		if readFile(t, x.file) != file {
			t.Error("the found file was written")
		}
		if got, current, err := x.f.Sealer().OpenAtRest(holderPurpose, x.before.values["before"]); err != nil || current || string(got) != "before" {
			t.Errorf("an old value opens %q, current %v, %v", got, current, err)
		}
		x.since.checkAllCurrent(t, x.f.Sealer())

		x.f = reopen(t, x.f, x.path)
		if code, _, stderr := runRotate(t, x.f, x.hooks()); code != 0 {
			t.Fatalf("rotate-key after it: exit %d, %s", code, stderr)
		}
		x.before.checkAllCurrent(t, x.f.Sealer())
		x.since.checkAllCurrent(t, x.f.Sealer())
		x.f = reopen(t, x.f, x.path)
		pastWait()
		in := RetireInput{KeyFile: x.f, Pending: map[string]PendingCount{"before": zeroCount, "since": zeroCount}}
		if rep, err := RetireKey(t.Context(), in); err != nil || rep.Retired != x.oldID {
			t.Fatalf("RetireKey = %+v, %v; want %s retired", rep, err, x.oldID)
		}
		if got := fileIDs(t, x.path); got != (KeyIDs{Current: x.current}) {
			t.Errorf("the key file has %+v, want %s alone", got, x.current)
		}
	})
}

// A key change of its own that is over does not stand in the way.
func TestTakeBack_afterARotation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		x := lostAndFound(t)
		if code, _, stderr := runRotate(t, x.f, x.hooks2()); code != 0 {
			t.Fatalf("rotate-key: exit %d, %s", code, stderr)
		}
		reason := func(want FoundKeyReason) {
			t.Helper()
			before := treeState(t, x.path)
			err := x.f.TakeBack(t.Context(), x.file)
			if e, ok := errors.AsType[*FoundKeyError](err); !ok || e.Reason != want {
				t.Errorf("TakeBack = %v, want %s", err, want)
			}
			checkTreeUnchanged(t, x.path, before)
		}
		reason(FoundKeyRotationOpen) // the previous key is still there
		pastWait()
		if _, err := RetireKey(t.Context(), RetireInput{KeyFile: x.f, Pending: map[string]PendingCount{"since": zeroCount}}); err != nil {
			t.Fatal(err)
		}
		x.current = fileIDs(t, x.path).Current
		if err := x.f.TakeBack(t.Context(), x.file); err != nil {
			t.Fatal(err)
		}
		x.wantTaken(t)
		// The copy of both keys from the change before has the name that this one needs.
		after := filepath.Join(x.path+rotationSuffix, afterPrefix+x.current)
		must(t, os.Rename(after, after+".aside"))
		if code, _, stderr := runRotate(t, x.f, x.hooks()); code != 0 {
			t.Fatalf("rotate-key after it: exit %d, %s", code, stderr)
		}
		x.before.checkAllCurrent(t, x.f.Sealer())
	})
}

func (x *found) hooks2() map[string]ResealHook {
	return map[string]ResealHook{"since": x.since.hook()}
}

// Whoever took the wrong file first takes the right one after it, also when rotate-key has
// refused in between, and nothing is lost by it.
func TestTakeBack_theWrongOneFirst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		x, wrong := lostAndFound(t), lostAndFound(t)
		must(t, x.f.TakeBack(t.Context(), wrong.file))
		if code, _, stderr := runRotate(t, x.f, x.hooks()); code == 0 || !strings.Contains(stderr, "take it back") {
			t.Errorf("rotate-key with a value that no key opens: exit %d, %s", code, stderr)
		}
		must(t, x.f.TakeBack(t.Context(), x.file))
		x.wantTaken(t)
		if code, _, stderr := runRotate(t, x.f, x.hooks()); code != 0 {
			t.Fatalf("rotate-key after the right one: exit %d, %s", code, stderr)
		}
		x.before.checkAllCurrent(t, x.f.Sealer())

		// From here on the previous key is that of a change, and its place is taken.
		err := x.f.TakeBack(t.Context(), wrong.file)
		if e, ok := errors.AsType[*FoundKeyError](err); !ok || e.Reason != FoundKeyRotationOpen {
			t.Errorf("TakeBack during the change = %v, want %s", err, FoundKeyRotationOpen)
		}
		if err := x.f.TakeBack(t.Context(), x.file); err != nil {
			t.Errorf("TakeBack of the key that is kept already = %v, want nil", err)
		}
		x.wantTaken(t)
	})
}

// The folder of a key file that was lost stays behind with the record of its last change,
// which says nothing of the new one.
func TestTakeBack_theRecordOfTheLostFile(t *testing.T) {
	for name, state := range map[string][]string{
		"sealed anew":  {"new %s", "rotated 7", "ttl 7", "state resealed", "hook a"},
		"done":         {"new %s", "rotated 7", "ttl 7", "state done", "hook a"},
		"never landed": {"state rotating"},
	} {
		t.Run(name, func(t *testing.T) {
			x := lostAndFound(t)
			_, other := recordIDs()
			lines := []string{"sealed rotation 1", "old " + other}
			for _, l := range state {
				lines = append(lines, strings.Replace(l, "%s", x.oldID, 1))
			}
			placeCopy(t, x.path, recordName, recordText(lines...))
			must(t, x.f.TakeBack(t.Context(), x.file))
			x.wantTaken(t)
			if code, _, stderr := runRotate(t, x.f, x.hooks()); code != 0 {
				t.Fatalf("rotate-key: exit %d, %s", code, stderr)
			}
			x.before.checkAllCurrent(t, x.f.Sealer())
		})
	}
}

// Of a file with two keys, the page says how to take the one that sealed last.
func TestTakeBack_oneKeyOfTwo(t *testing.T) {
	x := lostAndFound(t)
	old := openKeyFile(t, x.file)
	must(t, old.rotate(t.Context()))
	x.before = newAtRestHolder(t, old.Sealer(), "before")
	must(t, old.Close())
	one := filepath.Join(filepath.Dir(x.file), "one.key")
	head := strings.SplitAfterN(readFile(t, x.file), "\n", 3) // head -n 2
	must(t, os.WriteFile(one, []byte(head[0]+head[1]), 0o600))
	x.oldID = fileIDs(t, one).Current
	must(t, x.f.TakeBack(t.Context(), one))
	x.wantTaken(t)
	if _, _, err := x.f.Sealer().OpenAtRest(holderPurpose, x.before.values["before"]); err != nil {
		t.Errorf("what the lost file sealed last: %v", err)
	}
}

// What cannot be taken changes no file, and says why.
func TestTakeBack_refuses(t *testing.T) {
	for name, c := range map[string]struct {
		make func(t *testing.T, x *found) string // the path that is asked for
		want FoundKeyReason
		is   error
	}{
		"the key in use": {make: func(t *testing.T, x *found) string {
			copied := filepath.Join(privateDir(t), "copy.key")
			must(t, os.WriteFile(copied, []byte(readFile(t, x.path)), 0o600))
			return copied
		}, want: FoundKeyInUse},
		"its own path": {make: func(_ *testing.T, x *found) string { return x.path }, want: FoundKeyInUse},
		"two keys": {make: func(t *testing.T, x *found) string {
			old := openKeyFile(t, x.file)
			must(t, old.rotate(t.Context()), old.Close())
			return x.file
		}, want: FoundKeyTwoKeys},
		"a previous key without its copy": {make: func(t *testing.T, x *found) string {
			must(t, x.f.rotate(t.Context())) // by another program, which keeps no copy
			x.current = fileIDs(t, x.path).Current
			return x.file
		}, want: FoundKeyRotationOpen},
		"a change that never landed": {make: func(t *testing.T, x *found) string {
			placeCopy(t, x.path, recordName, recordText("sealed rotation 1", "old "+x.current, "state rotating"))
			return x.file
		}, want: FoundKeyRotationOpen},
		"a record nobody can read": {make: func(t *testing.T, x *found) string {
			placeCopy(t, x.path, recordName, "sealed rotation 9\n")
			return x.file
		}, is: ErrRotationUnknown},
		"another file as the copy": {make: func(t *testing.T, x *found) string {
			placeCopy(t, x.path, beforePrefix+x.oldID, otherKeyFile(t))
			return x.file
		}, is: ErrCopyMismatch},
		"no file":       {make: func(t *testing.T, _ *found) string { return filepath.Join(privateDir(t), "none.key") }, is: ErrNoKey},
		"no key file":   {make: func(t *testing.T, _ *found) string { return writeKeyFile(t, privateDir(t), "a letter\n", 0o600) }, is: ErrKeyFileFormat},
		"no whole path": {make: func(*testing.T, *found) string { return "found.key" }, is: filesafe.ErrUnsafePath},
	} {
		t.Run(name, func(t *testing.T) {
			x := lostAndFound(t)
			path := c.make(t, x)
			must(t, os.MkdirAll(x.path+rotationSuffix, 0o700)) // what is made before a look into it is no change
			before := treeState(t, x.path)
			err := x.f.TakeBack(t.Context(), path)
			e, ok := errors.AsType[*FoundKeyError](err)
			if c.is != nil && (ok || !errors.Is(err, c.is)) || c.is == nil && (!ok || e.Reason != c.want) {
				t.Errorf("TakeBack = %v, want %s%v", err, c.want, c.is)
			}
			checkTreeUnchanged(t, x.path, before)
			if got := x.f.Sealer().KeyIDs(); got != fileIDs(t, x.path) || got.Current != x.current {
				t.Errorf("KeyIDs = %+v, want those of the file", got)
			}
		})
	}
	x := lostAndFound(t)
	keyless := openKeyless(t, filepath.Join(privateDir(t), "none.key"))
	must(t, x.f.Close())
	for name, f := range map[string]*KeyFile{"no key": keyless, "closed": x.f} {
		if err := f.TakeBack(t.Context(), x.file); !errors.Is(err, ErrNoKey) {
			t.Errorf("%s: TakeBack = %v, want ErrNoKey", name, err)
		}
	}
	if err := (*KeyFile)(nil).TakeBack(t.Context(), x.file); err == nil {
		t.Error("TakeBack of no KeyFile answers nil")
	}
}

// A disk that fails leaves the app as it was, and the next try ends it, whether the copy or the
// key file was the write that failed. What a failed try has written is not taken for the key of
// another file.
func TestTakeBack_notDurable(t *testing.T) {
	for name, fail := range map[string]func(t *testing.T, x *found) *bool{
		"the copy":     func(t *testing.T, _ *found) *bool { return notDurable(t) },
		"the key file": func(t *testing.T, x *found) *bool { return renameFails(t, x.path, true) },
	} {
		t.Run(name, func(t *testing.T) {
			x, other := lostAndFound(t), lostAndFound(t)
			on := fail(t, x)
			if err := x.f.TakeBack(t.Context(), x.file); !errors.Is(err, ErrNotDurable) {
				t.Fatalf("TakeBack = %v, want ErrNotDurable", err)
			}
			checkSeals(t, x.f.Sealer(), KeyIDs{Current: x.current})
			*on = false
			if name == "the copy" {
				sync := syncDirInRoot
				syncDirInRoot = func(*os.Root, string, ...filesafe.SyncDirOption) (filesafe.SyncDirResult, error) {
					return filesafe.SyncDirResult{}, nil
				}
				if err := x.f.TakeBack(t.Context(), x.file); !errors.Is(err, ErrNotDurable) {
					t.Errorf("TakeBack over a copy that the disk does not confirm = %v, want ErrNotDurable", err)
				}
				syncDirInRoot = sync
				checkSeals(t, x.f.Sealer(), KeyIDs{Current: x.current})
			}
			if name == "the key file" {
				err := x.f.TakeBack(t.Context(), other.file)
				if e, ok := errors.AsType[*FoundKeyError](err); !ok || e.Reason != FoundKeyRotationOpen {
					t.Errorf("TakeBack of another file = %v, want %s: it ended the one before", err, FoundKeyRotationOpen)
				}
			}
			if err := x.f.TakeBack(t.Context(), x.file); err != nil {
				t.Fatal(err)
			}
			x.wantTaken(t)
		})
	}
}
