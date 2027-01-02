package backup

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"github.com/escarcelle/trial-lib/sqlitestore"
)

const (
	lookEvery = time.Minute
	// lookLeast is how often at least an app looks that has no set. Each look is a whole start then,
	// which can copy every file for an update.
	lookLeast = 10 * time.Minute
	// againAfter and againMost are for how long an app is not started anew once more.
	againAfter = 10 * time.Minute
	againMost  = time.Hour
)

// startedName lies beside the live files. What it says is from the process before.
const startedName = "started-anew.json"

type startedAnew struct {
	At    time.Time `json:"at"`
	Times int       `json:"times"` // in a row, with no start between them that has opened every file
}

// WaitUntilOpen returns nil once a start can open what did not open, such as after somebody has
// made room on the disk, given a file its rights back or put it back in its place. It is for an app
// that stays up without its store: it ends then, and is started anew. Start it beside
// [Backups.Nights]. While every file is open it waits for the end of ctx, whose error it returns.
//
// It looks once a minute, and nobody may have touched the files for that minute. Where the disk or
// the rights were in the way it opens the file by the code of a start, and closes it again. Any other
// file it leaves alone and returns when somebody has changed it, for an opening would harm a copy
// that is not complete.
//
// It does not return while [Config.KeyGone] says true, for the end would lose the key, nor while
// busy does, such as while somebody takes a backup back. Nil is never. When a start has not
// helped, the next end comes ten minutes after the one before, then 20, up to an hour.
func (b *Backups) WaitUntilOpen(ctx context.Context, busy func() bool) error {
	stays := func() bool { return busy != nil && busy() || !b.mayEnd() }
	w := waiting{begun: time.Now(), first: b.traces(), pause: lookEvery}
	for wait := time.Duration(0); ; wait = w.pause {
		if err := sleep(ctx, wait); err != nil {
			return err
		}
		w.last, w.now = w.now, b.traces()
		closed := b.closed()
		switch {
		case len(closed) == 0:
			w.calm(b)
			continue
		case stays() || w.startedLately(b) || !w.mended(ctx, b, closed):
			continue
		case stays() || !w.note(ctx, b) || stays(): // the look can have taken a while
			continue
		}
		b.c.log().Info("sqlitestore.files.open_again", "files", slices.Sorted(maps.Keys(closed)))
		return nil
	}
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// waiting is what one call of [Backups.WaitUntilOpen] knows.
type waiting struct {
	begun            time.Time
	first, last, now map[string]trace // how the files were at the first look, at the one before, and are
	pause            time.Duration    // until the next look
	quiet            bool             // every file is open, and no note of an earlier end is left
	told             bool             // that the note cannot be written
	tries            int              // whole starts that have failed
}

// still says that nobody has touched the file since the look before.
func (w *waiting) still(name string) bool { return w.last != nil && w.now[name].same(w.last[name]) }

// trace is how a file and its log look from outside. One that is not there is nil.
type trace struct{ file, log fs.FileInfo }

func (b *Backups) traces() map[string]trace {
	all := map[string]trace{}
	for _, f := range b.c.Store.Files {
		p := filepath.Join(b.c.Store.Dir, f.Name+".db")
		var t trace
		t.file, _ = os.Lstat(p)
		t.log, _ = os.Lstat(p + "-wal")
		all[f.Name] = t
	}
	return all
}

func (t trace) same(o trace) bool { return unchanged(t.file, o.file) && unchanged(t.log, o.log) }

func unchanged(a, b fs.FileInfo) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Size() == b.Size() && a.ModTime().Equal(b.ModTime()) && changed(a) == changed(b)
}

// changed is when the system last noted a change. A file from a copy that keeps the old time has a
// new one.
func changed(st fs.FileInfo) syscall.Timespec {
	sys, _ := st.Sys().(*syscall.Stat_t)
	return sys.Ctim
}

// closed are the files that did not open, and why. Without a set nobody has said why.
func (b *Backups) closed() map[string]error {
	all, set := map[string]error{}, b.c.Open()
	for _, f := range b.c.Store.Files {
		if set == nil {
			all[f.Name] = nil
		} else if _, err := set.DB(f.Name); err != nil && !errors.Is(err, sqlitestore.ErrClosed) {
			all[f.Name] = err
		}
	}
	return all
}

// mended says that a start is worth it: it would open these files, or somebody has changed them.
func (w *waiting) mended(ctx context.Context, b *Backups, closed map[string]error) bool {
	w.pause = lookEvery
	set := b.c.Open()
	for name, err := range closed {
		if set != nil && !w.opens(ctx, set, name, err) || set == nil && !w.still(name) {
			return false
		}
	}
	if set != nil {
		return true
	}
	if b.startNow(ctx) == nil {
		return true
	}
	w.tries++
	w.pause = doubled(lookEvery, w.tries, lookLeast)
	return false
}

// opens is mended for one file, where the others can be open.
func (w *waiting) opens(ctx context.Context, set *sqlitestore.Set, name string, closed error) bool {
	why, _ := sqlitestore.Unreadable(name, time.Time{}, closed).Facts.Text("reason")
	switch why {
	case "next_start": // it opens, and has missed an update
		return true
	case "no_access", "full", "read_only", "other":
		return w.still(name) && set.OpensNow(ctx, name) == nil
	default:
		return w.still(name) && !w.now[name].same(w.first[name])
	}
}

// doubled is d, twice as much for each time, and most at most.
func doubled(d time.Duration, times int, most time.Duration) time.Duration {
	for range times {
		d = min(2*d, most)
	}
	return d
}

// startNow does what a start does, and closes the store again.
func (b *Backups) startNow(ctx context.Context) error {
	set, err := sqlitestore.Open(ctx, b.c.Store)
	if err != nil {
		return err
	}
	for _, f := range b.c.Store.Files {
		_, e := set.DB(f.Name)
		err = errors.Join(err, e)
	}
	return errors.Join(err, set.Close(context.WithoutCancel(ctx)))
}

func (b *Backups) startedFile() string { return filepath.Join(b.c.Store.Dir, startedName) }

func (b *Backups) lastStarted() (last startedAnew) {
	if text, err := os.ReadFile(b.startedFile()); err != nil || json.Unmarshal(text, &last) != nil {
		return startedAnew{}
	}
	return last
}

// startedLately says that an end like this one was a moment ago. After a clock was set back the time
// counts from the begin of this wait.
func (w *waiting) startedLately(b *Backups) bool {
	last := b.lastStarted()
	if last.Times == 0 {
		return false
	}
	since := time.Since(last.At)
	if since < 0 {
		since = time.Since(w.begun)
	}
	return since < doubled(againAfter, last.Times-1, againMost)
}

// note writes the end down. Without it an app that does not heal would start anew for ever.
func (w *waiting) note(ctx context.Context, b *Backups) bool {
	text, err := json.Marshal(startedAnew{time.Now(), b.lastStarted().Times + 1})
	if err == nil {
		err = keep(ctx, b.startedFile(), text)
	}
	if err != nil && !w.told {
		b.c.log().Warn("sqlitestore.files.end_not_noted", "error", err)
	}
	w.told = err != nil
	return err == nil
}

// calm is for a start that has opened every file: the ends before it have helped.
func (w *waiting) calm(b *Backups) {
	if w.quiet {
		return
	}
	if _, err := os.Lstat(b.startedFile()); err == nil {
		_ = forget(b.startedFile())
	}
	w.quiet = true
}
