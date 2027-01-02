package sqlitestore_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/escarcelle/trial-lib/core/sealed"
	"github.com/escarcelle/trial-lib/sqlitestore"
)

// inFile is a look at a key file with this key, and with the one from before while it is changed.
func inFile(t *testing.T, current [32]byte, previous ...[32]byte) *sealed.Opener {
	t.Helper()
	text := fmt.Sprintf("sealed-key/v1\ncurrent %s %x\n", sealed.New(current).KeyIDs().Current, current)
	for _, k := range previous {
		text += fmt.Sprintf("previous %s %x\n", sealed.New(k).KeyIDs().Current, k)
	}
	p := filepath.Join(t.TempDir(), "keys", "app.key")
	if err := errors.Join(os.Mkdir(filepath.Dir(p), 0o700), os.WriteFile(p, []byte(text), 0o600)); err != nil {
		t.Fatal(err)
	}
	k, err := sealed.OpenKeyFileReadOnly(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// The key file is not what it was when the app started. A command beside the app asks whether a stop
// would lose a key.
func TestStopLosesKey(t *testing.T) {
	c := keyed(t)
	s := create(t, c)
	run(t, db(t, s, "people"), "insert into second values('ada', 'sealed')")
	ours, next, theirs := [32]byte{1}, [32]byte{2}, [32]byte{3}
	for _, tt := range []struct {
		when string
		app  *sealed.Sealer
		file *sealed.Opener
		want bool
	}{
		{"the file is as it was", sealed.New(ours), inFile(t, ours), false},
		{"the file is gone", sealed.New(ours), nil, true},
		{"that of another installation is in its place", sealed.New(ours), inFile(t, theirs), true},
		{"the key is changed, and the file has both", both(t, next, ours), inFile(t, next, ours), false},
		{"the key is changed, and the file has only the new one", both(t, next, ours), inFile(t, next), true},
		{"the key is changed, and the file is the copy from before", both(t, next, ours), inFile(t, ours), true},
		{"the app has the older key, and the right file is back", sealed.New(ours), inFile(t, next, ours), false},
		{"the app has started without a key", &sealed.Sealer{}, nil, false},
		{"the app has started with that of another installation", sealed.New(theirs), nil, false},
	} {
		closed(t, s)
		s = open(t, c)
		if _, err := sqlitestore.StopLosesKey(c, tt.file); err == nil {
			t.Errorf("%s: StopLosesKey() gives an answer before the app has said which key it has", tt.when)
		}
		if _, err := s.CheckKey(t.Context(), tt.app); err != nil {
			t.Fatal(err)
		}
		if tt.file != nil { // the app looks at the file, and goes on with its own
			if _, err := s.CheckKey(t.Context(), tt.file); err != nil {
				t.Fatal(err)
			}
		}
		if got, err := sqlitestore.StopLosesKey(c, tt.file); err != nil || got != tt.want {
			t.Errorf("%s: StopLosesKey() = %t, %v, want %t", tt.when, got, err, tt.want)
		}
	}

	closed(t, s)
	s = open(t, c)
	for _, k := range []*sealed.Sealer{sealed.New(ours), sealed.New(theirs), {}} { // the last two are looks by an app that uses the wrong type
		if _, err := s.CheckKey(t.Context(), k); err != nil {
			t.Fatal(err)
		}
		if got, err := sqlitestore.StopLosesKey(c, nil); err != nil || !got {
			t.Errorf("after a look at %+v: StopLosesKey() = %t, %v, want that the app has its key still", k.KeyIDs(), got, err)
		}
	}
	if err := s.NewKey(t.Context(), sealed.New(theirs)); err != nil {
		t.Fatal(err)
	}
	if got, err := sqlitestore.StopLosesKey(c, inFile(t, ours)); err != nil || !got {
		t.Errorf("after a person goes on with another key: StopLosesKey() = %t, %v, want true", got, err)
	}
}

// The note of an earlier moment says that the app has no key, and the new one cannot be written. Then
// nobody knows, and no command may send somebody to stop the app.
func TestStopLosesKey_withoutAnAnswer(t *testing.T) {
	c := keyed(t)
	s := create(t, c)
	if _, err := s.CheckKey(t.Context(), &sealed.Sealer{}); err != nil {
		t.Fatal(err)
	}
	if got, err := sqlitestore.StopLosesKey(c, nil); err != nil || got {
		t.Fatalf("StopLosesKey() of an app without a key = %t, %v, want false", got, err)
	}
	note := filepath.Join(c.Dir, "keys-held.json")
	for _, text := range []string{"", "{}", `{"ids":null}`, "{"} {
		if err := os.WriteFile(note, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if got, err := sqlitestore.StopLosesKey(c, nil); err == nil {
			t.Errorf("StopLosesKey() with the note %q = %t, want that nobody knows", text, got)
		}
	}
	if err := errors.Join(os.Remove(note), os.MkdirAll(filepath.Join(note, "x"), 0o700)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CheckKey(t.Context(), sealed.New([32]byte{1})); err != nil {
		t.Errorf("CheckKey() error = %v, want that the note holds nobody up", err)
	}
	if got, err := sqlitestore.StopLosesKey(c, nil); err == nil {
		t.Errorf("StopLosesKey() = %t although the key could not be noted", got)
	}
	if err := os.RemoveAll(note); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CheckKey(t.Context(), sealed.New([32]byte{1})); err != nil {
		t.Fatal(err)
	}
	if got, err := sqlitestore.StopLosesKey(c, nil); err != nil || !got {
		t.Errorf("StopLosesKey() once it could be noted = %t, %v, want true", got, err)
	}
}

// A look at the key ends after the store was closed. Its note would speak of an app that has ended.
func TestStopLosesKey_afterAClose(t *testing.T) {
	c := keyed(t)
	s := create(t, c)
	if _, err := s.CheckKey(t.Context(), sealed.New([32]byte{1})); err != nil {
		t.Fatal(err)
	}
	closed(t, s)
	_, _ = s.CheckKey(t.Context(), sealed.New([32]byte{1}))
	if got, err := sqlitestore.StopLosesKey(c, nil); err == nil {
		t.Errorf("StopLosesKey() = %t, want that nobody knows", got)
	}
}
