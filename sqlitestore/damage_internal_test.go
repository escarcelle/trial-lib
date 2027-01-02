package sqlitestore

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/escarcelle/trial-lib/sqlitestore/internal/testhook"
)

// A read says that the file is damaged, and the check of the whole file finds nothing. It reads all of
// it, so a page that asks each second must not start one each time.
func TestSuspect_onceAnHour(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		part := Part{Name: "app", Steps: []Step{{SQL: "create table notes(body text not null) strict"}}}
		s, err := Create(t.Context(), Config{Dir: filepath.Join(t.TempDir(), "live"), Version: "1", Logger: slog.New(slog.DiscardHandler), Files: []File{{Name: "app", Parts: []Part{part}}}})
		if err != nil {
			t.Fatal(err)
		}
		d := s.dbs["app"]
		defer testhook.Set(d, testhook.Hooks{Read: func() error { return ErrDamaged }})()
		checked := func() time.Time {
			t.Helper()
			if err := d.Read(t.Context(), func(context.Context, *Tx) error { return nil }); !errors.Is(err, ErrDamaged) {
				t.Fatalf("Read() error = %v, want %v", err, ErrDamaged)
			}
			synctest.Wait()
			d.mu.Lock()
			defer d.mu.Unlock()
			return d.suspected
		}
		first := checked()
		if !first.Equal(time.Now()) {
			t.Fatalf("the first check began at %v, want now", first)
		}
		for range 59 {
			time.Sleep(time.Minute)
			if again := checked(); !again.Equal(first) {
				t.Fatalf("another check %v after the first, which has found nothing", again.Sub(first))
			}
		}
		time.Sleep(2 * time.Minute)
		if again := checked(); again.Equal(first) {
			t.Error("no other check after an hour")
		}
		if err := s.Close(t.Context()); err != nil {
			t.Fatal(err)
		}
	})
}
