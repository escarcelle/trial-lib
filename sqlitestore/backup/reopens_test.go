package backup_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/escarcelle/trial-lib/sqlitestore"
	"github.com/escarcelle/trial-lib/sqlitestore/backup"
)

// shut closes the store, leads one file to itself, so that nobody can open it, and opens the store
// again. mend puts the file back in its place.
func (a *app) shut(t *testing.T, name string) (mend func()) {
	t.Helper()
	p := filepath.Join(a.c.Store.Dir, name+".db")
	if err := errors.Join(a.set.Close(t.Context()), os.Rename(p, p+"-away"), os.Symlink(p, p)); err != nil {
		t.Fatal(err)
	}
	var err error
	if a.set, err = sqlitestore.Open(t.Context(), a.c.Store); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := os.Rename(p+"-away", p); err != nil {
			t.Fatal(err)
		}
	}
}

// waits runs WaitUntilOpen and says after how long it has returned, by whole minutes.
func (a *app) waits(t *testing.T, ctx context.Context, busy func() bool) (after func() (minutes int, back bool, err error)) { //nolint:revive // the context is that of one try
	t.Helper()
	begun, done := time.Now(), make(chan error, 1)
	go func() {
		err := a.b.WaitUntilOpen(ctx, busy)
		a.ended = time.Now()
		done <- err
	}()
	return func() (int, bool, error) {
		synctest.Wait()
		select {
		case err := <-done:
			return int(a.ended.Sub(begun) / time.Minute), true, err
		default:
			return 0, false, nil
		}
	}
}

// Somebody repairs what kept a file from opening. The app hears of it, ends itself, and a start
// that did not help is not followed by the next one at once.
func TestWaitUntilOpen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var err error
		a := newApp(t, nil)
		mend := a.shut(t, "accounts")
		after := a.waits(t, t.Context(), nil)
		time.Sleep(time.Hour + 30*time.Second) // between two looks
		if _, back, err := after(); back {
			t.Fatalf("WaitUntilOpen() is back with %v, and the file does not open", err)
		}
		a.save(t, "notes", "insert into notes(body) values('meanwhile')") // what is open goes on
		mend()
		time.Sleep(time.Minute)
		a.save(t, "notes", "insert into notes(body) values('in between')") // the other file is never still
		if _, back, _ := after(); back {
			t.Error("WaitUntilOpen() is back after one good look, and a share can come and go")
		}
		time.Sleep(time.Minute)
		if minutes, back, err := after(); !back || err != nil || minutes != 62 {
			t.Errorf("WaitUntilOpen() = %v after %d minutes (back: %t), want two looks after the repair", err, minutes, back)
		}
		if got := a.log.String(); strings.Count(got, "\n") != 1 || !strings.Contains(got, "sqlitestore.files.open_again") || !strings.Contains(got, "accounts") || strings.Contains(got, "notes ") {
			t.Errorf("the log has %s, want one line with the file", got)
		}

		// The start has not helped for long, twice.
		for _, want := range []time.Duration{10 * time.Minute, 20 * time.Minute, 40 * time.Minute, time.Hour, time.Hour} {
			last := a.ended
			a.shut(t, "accounts")()
			after = a.waits(t, t.Context(), nil)
			time.Sleep(want + time.Minute)
			if _, back, err := after(); !back || err != nil || a.ended.Sub(last) < want {
				t.Errorf("WaitUntilOpen() = %v (back: %t) %v after the last end, want %v", err, back, a.ended.Sub(last), want)
			}
		}
		if err := a.set.Close(t.Context()); err != nil {
			t.Fatal(err)
		}
		if a.set, err = sqlitestore.Open(t.Context(), a.c.Store); err != nil { // with every file
			t.Fatal(err)
		}
		ctx, stop := context.WithCancel(t.Context())
		after = a.waits(t, ctx, nil)
		synctest.Wait()
		if _, err := os.Lstat(filepath.Join(a.c.Store.Dir, "started-anew.json")); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("the note of the ends is still there after a start that has helped: %v", err)
		}
		stop()
		after()
	})
}

// The file opens again, and an end would still harm somebody.
func TestWaitUntilOpen_holds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var gone, busy atomic.Bool
		gone.Store(true)
		a := newApp(t, func(c *backup.Config) { c.KeyGone = gone.Load })
		a.shut(t, "accounts")()
		after := a.waits(t, t.Context(), busy.Load)
		time.Sleep(30*time.Minute + 30*time.Second) // between two looks
		if _, back, _ := after(); back {
			t.Fatal("WaitUntilOpen() is back while the app alone has the key")
		}
		busy.Store(true)
		gone.Store(false)
		time.Sleep(30 * time.Minute)
		if _, back, _ := after(); back {
			t.Fatal("WaitUntilOpen() is back while somebody brings a backup back")
		}
		busy.Store(false)
		time.Sleep(time.Minute)
		if minutes, back, err := after(); !back || err != nil || minutes != 61 {
			t.Errorf("WaitUntilOpen() = %v after %d minutes (back: %t), want the next look", err, minutes, back)
		}
	})
}

// Somebody copies the lost file back, and that takes minutes. Nobody else may write into it meanwhile.
func TestWaitUntilOpen_aCopyUnderWay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newApp(t, nil)
		live := filepath.Join(a.c.Store.Dir, "accounts.db")
		if err := a.set.Close(t.Context()); err != nil {
			t.Fatal(err)
		}
		whole, err := os.ReadFile(live)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(live); err != nil {
			t.Fatal(err)
		}
		if a.set, err = sqlitestore.Open(t.Context(), a.c.Store); err != nil {
			t.Fatal(err)
		}
		after := a.waits(t, t.Context(), nil)
		time.Sleep(5*time.Minute + 30*time.Second)
		f, err := os.Create(live)
		if err != nil {
			t.Fatal(err)
		}
		const pieces = 8
		for n := range pieces {
			if _, err := f.Write(whole[n*len(whole)/pieces : (n+1)*len(whole)/pieces]); err != nil {
				t.Fatal(err)
			}
			if _, back, _ := after(); back {
				t.Fatalf("WaitUntilOpen() is back after %d of %d pieces", n+1, pieces)
			}
			time.Sleep(time.Minute)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		if now, err := os.ReadFile(live); err != nil || !bytes.Equal(now, whole) {
			t.Errorf("the copy is not what was copied, %v: somebody has written into it", err)
		}
		time.Sleep(time.Minute)
		if _, back, err := after(); !back || err != nil {
			t.Errorf("WaitUntilOpen() = %v (back: %t), want the end once the copy is still", err, back)
		}
	})
}

// The note of an end cannot be written. An app that does not heal would start anew for ever.
func TestWaitUntilOpen_withoutItsNote(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newApp(t, nil)
		a.shut(t, "accounts")()
		if err := os.MkdirAll(filepath.Join(a.c.Store.Dir, "started-anew.json", "x"), 0o700); err != nil {
			t.Fatal(err)
		}
		ctx, stop := context.WithCancel(t.Context())
		after := a.waits(t, ctx, nil)
		time.Sleep(time.Hour)
		if _, back, err := after(); back {
			t.Fatalf("WaitUntilOpen() is back with %v, and nobody could note it", err)
		}
		stop()
		after()
		if got := a.log.String(); strings.Count(got, "sqlitestore.files.end_not_noted") != 1 {
			t.Errorf("the log has %s, want one line on the note", got)
		}
	})
}

// The files open again at the moment in which somebody asks for a restore, and the look into the
// folder for the backups takes long.
func TestWaitUntilOpen_whileSomebodyAsks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var first atomic.Bool
		slow := make(chan struct{})
		a := newApp(t, func(c *backup.Config) {
			c.KeyGone = func() bool {
				if first.CompareAndSwap(true, false) {
					<-slow
				}
				return false
			}
		})
		made := a.run(t, backup.ByHand)
		a.shut(t, "accounts")()
		first.Store(true)
		asked := make(chan error, 1)
		go func() { asked <- a.b.Ask(t.Context(), backup.Choice{Names: []string{made[0].Name}}) }()
		synctest.Wait()
		after := a.waits(t, t.Context(), nil)
		time.Sleep(10 * time.Minute)
		if _, back, _ := after(); back {
			t.Error("WaitUntilOpen() is back and cuts off whoever asks")
		}
		close(slow)
		if err := <-asked; err != nil {
			t.Errorf("Ask() error = %v", err)
		}
		time.Sleep(2 * time.Minute)
		if _, back, err := after(); !back || err != nil {
			t.Errorf("WaitUntilOpen() after that = %v (back: %t), want the end", err, back)
		}
	})
}

// The app starts the wait in any case. With all files open it ends with the app.
func TestWaitUntilOpen_nothingIsWrong(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newApp(t, nil)
		ctx, stop := context.WithCancel(t.Context())
		after := a.waits(t, ctx, nil)
		time.Sleep(time.Hour)
		if _, back, err := after(); back {
			t.Fatalf("WaitUntilOpen() is back with %v, and every file is open", err)
		}
		stop()
		if _, back, err := after(); !back || !errors.Is(err, context.Canceled) {
			t.Errorf("WaitUntilOpen() at the end of the app = %v (back: %t), want %v", err, back, context.Canceled)
		}
	})
}

// The store did not open at all, so the app has no set.
func TestWaitUntilOpen_withoutASet(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newApp(t, nil)
		dir := a.c.Store.Dir
		if err := errors.Join(a.set.Close(t.Context()), os.Rename(dir, dir+"-away"), os.Symlink(dir, dir)); err != nil {
			t.Fatal(err)
		}
		if a.set, _ = sqlitestore.Open(t.Context(), a.c.Store); a.set != nil {
			t.Fatal("the store has opened")
		}
		after := a.waits(t, t.Context(), nil)
		time.Sleep(time.Hour)
		if err := errors.Join(os.Remove(dir), os.Rename(dir+"-away", dir)); err != nil {
			t.Fatal(err)
		}
		time.Sleep(12 * time.Minute)
		if minutes, back, err := after(); !back || err != nil || minutes < 60 {
			t.Errorf("WaitUntilOpen() = %v after %d minutes (back: %t), want that the folder is back", err, minutes, back)
		}
		set, err := sqlitestore.Open(t.Context(), a.c.Store)
		if err != nil {
			t.Fatalf("Open() after that error = %v, want that nobody holds the store", err)
		}
		a.set = set
	})
}
