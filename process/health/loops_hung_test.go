package health

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// hangs is an app with one loop that turns and one, as given, that has just stopped.
type hangs struct {
	log    *lockedLog
	status *Status
	sweep  *Loop
	ended  chan error
}

func appThatHangs(t *testing.T, lease, step time.Duration, keep func(string) bool) *hangs {
	t.Helper()
	log, buf := newLockedLog()
	status := NewStatus(WithLogger(discard))
	l, err := NewLoops(status, LoopsOptions{Logger: log, Tick: time.Second, KeepRunning: keep})
	if err != nil {
		t.Fatal(err)
	}
	added, err := l.AddAll(
		LoopSpec{ID: "events", Lease: Lease{Interval: 10 * time.Second, Cycles: 3}, Step: 10 * time.Second},
		LoopSpec{ID: "sweep", Lease: Lease{Interval: time.Second, Floor: lease}, Step: step},
	)
	if err != nil {
		t.Fatal(err)
	}
	events, sweep := added[0], added[1]
	ctx, cancel := context.WithCancel(t.Context())
	h := &hangs{log: buf, status: status, sweep: sweep, ended: make(chan error, 1)}
	t.Cleanup(cancel)
	go func() { h.ended <- l.Run(ctx) }()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-events.C():
				events.Beat()
			}
		}
	}()
	synctest.Wait()
	return h
}

func (h *hangs) running() bool {
	synctest.Wait()
	return len(h.ended) == 0
}

// A loop that has not beaten for twice its step ends Run, never before ten minutes, and the
// line says what every loop was doing.
func TestLoopsHung(t *testing.T) {
	for name, c := range map[string]struct{ lease, step, lives time.Duration }{
		"a long step":                  {2 * time.Hour, time.Hour, 2 * time.Hour},
		"a short step":                 {time.Minute, time.Minute, 10 * time.Minute},
		"a short step in a long lease": {3 * time.Hour, 6 * time.Minute, 12 * time.Minute},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h := appThatHangs(t, c.lease, c.step, nil)
				time.Sleep(c.lives)
				if !h.running() {
					t.Fatalf("Run ended before %s: %v", c.lives, <-h.ended)
				}
				time.Sleep(5 * time.Second)
				if h.running() {
					t.Fatalf("Run goes on after %s", c.lives)
				}
				err, ok := errors.AsType[*HungLoopError](<-h.ended)
				if !ok || err.ID != "sweep" || h.status.Healthy() {
					t.Errorf("Run = %v with the Status healthy %v, want the loop sweep and false", err, h.status.Healthy())
				}
				lines := h.log.msgs(t, eventLoopHung)
				if len(lines) != 1 {
					t.Fatalf("%d lines, want 1", len(lines))
				}
				loops, _ := lines[0]["loops"].(map[string]any)
				if lines[0]["level"] != slog.LevelError.String() || lines[0]["loop_id"] != "sweep" || lines[0]["code"] != codeLoopHung || len(loops) != 2 {
					t.Errorf("the line: %v", lines[0])
				}
				if ago, err := time.ParseDuration(loops["events"].(string)); err != nil || ago > 10*time.Second {
					t.Errorf("the loop that turns is %v ago, %v", loops["events"], err)
				}
			})
		})
	}
}

// A loop whose app has named no step is logged once for each time it hangs, and nothing ends.
func TestLoopsHung_withoutAStep(t *testing.T) {
	for name, c := range map[string]struct{ lease, lives time.Duration }{
		"a long lease":  {time.Hour, 2 * time.Hour},
		"a short lease": {time.Minute, 10 * time.Minute},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h := appThatHangs(t, c.lease, 0, func(id string) bool {
					t.Errorf("KeepRunning is asked for %s, which ends nothing", id)
					return false
				})
				for want := 1; want <= 2; want++ {
					time.Sleep(c.lives)
					if got := len(h.log.msgs(t, eventLoopHung)); got != want-1 {
						t.Errorf("before %s: %d lines, want %d", c.lives, got, want-1)
					}
					time.Sleep(c.lives + 3*time.Second)
					if !h.running() {
						t.Fatalf("Run = %v, want it to go on", <-h.ended)
					}
					if got := len(h.log.msgs(t, eventLoopHung)); got != want {
						t.Errorf("%d lines, want %d", got, want)
					}
					h.sweep.Beat()
				}
			})
		})
	}
}

// KeepRunning holds the end up for as long as it says true.
func TestLoopsHung_keepRunning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var asked, done atomic.Int64
		h := appThatHangs(t, time.Minute, time.Minute, func(id string) bool {
			if asked.Add(1); id != "sweep" {
				t.Errorf("asked for the loop %s, want sweep", id)
			}
			return done.Load() == 0
		})
		time.Sleep(10 * time.Minute)
		if n := asked.Load(); n != 0 {
			t.Errorf("asked %d times before the loop hangs", n)
		}
		time.Sleep(time.Hour)
		if !h.running() {
			t.Fatalf("Run = %v, want it to go on", <-h.ended)
		}
		lines := h.log.msgs(t, eventLoopHung)
		if len(lines) != 1 || !strings.Contains(lines[0]["detail"].(string), "goes on") {
			t.Errorf("the lines %v, want one that says the app goes on", lines)
		}
		done.Store(1)
		time.Sleep(2 * time.Second)
		if h.running() {
			t.Fatal("Run goes on though nothing keeps it any more")
		}
		if lines = h.log.msgs(t, eventLoopHung); len(lines) != 2 || !strings.Contains(lines[1]["detail"].(string), "told to end") {
			t.Errorf("the lines %v, want a second that says the app ends", lines)
		}
	})
}

// A loop that moves again while KeepRunning holds the app is no reason to end it later.
func TestLoopsHung_movesAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var done atomic.Int64
		h := appThatHangs(t, time.Minute, time.Minute, func(string) bool { return done.Load() == 0 })
		time.Sleep(time.Hour)
		h.sweep.Beat()
		time.Sleep(2 * time.Second)
		done.Store(1)
		time.Sleep(9 * time.Minute)
		if !h.running() {
			t.Errorf("Run = %v, want it to go on", <-h.ended)
		}
	})
}

// A loop that moves while the app is asked goes on, and so does an app that panics over it.
func TestLoopsHung_keepRunningItself(t *testing.T) {
	for name, c := range map[string]struct {
		keep  func(h *atomic.Pointer[hangs]) bool
		lines int
	}{
		"beats meanwhile": {func(h *atomic.Pointer[hangs]) bool { h.Load().sweep.Beat(); return false }, 0},
		"panics":          {func(*atomic.Pointer[hangs]) bool { panic("made up") }, 1},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var app atomic.Pointer[hangs]
				h := appThatHangs(t, time.Minute, time.Minute, func(string) bool { return c.keep(&app) })
				app.Store(h)
				time.Sleep(15 * time.Minute)
				if !h.running() {
					t.Fatalf("Run = %v, want it to go on", <-h.ended)
				}
				if got := len(h.log.msgs(t, eventLoopHung)); got != c.lines {
					t.Errorf("%d lines, want %d", got, c.lines)
				}
			})
		})
	}
}

// The longest time there is reads as that, doubled too.
func TestLoopsHung_aStepWithoutEnd(t *testing.T) {
	for name, step := range map[string]time.Duration{"with a step": maxDuration, "half of it": maxDuration / 2, "without one": 0} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h := appThatHangs(t, maxDuration, step, nil)
				time.Sleep(20 * time.Minute)
				if got := len(h.log.msgs(t, eventLoopHung)); got != 0 || !h.running() {
					t.Errorf("%d lines, running %v; want none, and Run going on", got, h.running())
				}
			})
		})
	}
}

// A tick that waited while the app was frozen comes before the loop can beat again. So one
// tick alone ends nothing, however long the ticks are.
func TestLoopsHung_oneLongTick(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l, err := NewLoops(NewStatus(WithLogger(discard)), LoopsOptions{Logger: discard, Tick: 15 * time.Minute})
		if err != nil {
			t.Fatal(err)
		}
		added, err := l.AddAll(LoopSpec{ID: "sweep", Lease: Lease{Interval: time.Second, Floor: time.Minute}, Step: time.Minute})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		ended := make(chan error, 1)
		go func() { ended <- l.Run(ctx) }()
		time.Sleep(14 * time.Minute)
		added[0].Beat()
		time.Sleep(17 * time.Minute)
		if synctest.Wait(); len(ended) != 0 {
			t.Fatalf("Run = %v after one tick at the same beat, want it to go on", <-ended)
		}
		time.Sleep(15 * time.Minute)
		if synctest.Wait(); len(ended) != 1 {
			t.Error("Run goes on after two ticks at the same beat")
		}
	})
}

// An app that was frozen for hours, as by docker pause, goes on, also when a loop was late at
// that moment.
func TestLoopsHung_frozen(t *testing.T) {
	var slept atomic.Int64
	old := now
	now = func() time.Time { return old().Add(time.Duration(slept.Load())) }
	t.Cleanup(func() { now = old })
	for name, before := range map[string]time.Duration{"all on time": 0, "one late": 70 * time.Second} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				slept.Store(0)
				h := appThatHangs(t, time.Minute, time.Minute, nil)
				time.Sleep(before)
				slept.Store(int64(5 * time.Hour))
				time.Sleep(3 * time.Second)
				h.sweep.Beat()
				time.Sleep(50 * time.Second)
				if !h.running() {
					t.Errorf("Run = %v, want it to go on", <-h.ended)
				}
			})
		})
	}
}

// slowLog is a log that takes its time over the first line of a name, as with a full pipe.
type slowLog struct {
	slog.Handler
	over string
	done *atomic.Bool
}

func (slowLog) Enabled(context.Context, slog.Level) bool { return true }

func (h slowLog) Handle(ctx context.Context, r slog.Record) error {
	if r.Message == h.over && !h.done.Swap(true) {
		time.Sleep(15 * time.Minute)
	}
	return h.Handler.Handle(ctx, r)
}

// What the watch itself waited for is not held against a loop that has long moved on, or that
// waited for the same log.
func TestLoopsHung_aLogThatBlocks(t *testing.T) {
	for over, c := range map[string]struct{ lease, still time.Duration }{
		eventLoopStalled: {time.Minute, 17 * time.Minute},
		eventLoopHung:    {3 * time.Hour, 26 * time.Minute},
	} {
		t.Run(over, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				l, err := NewLoops(NewStatus(WithLogger(discard)), LoopsOptions{Logger: slog.New(slowLog{discard.Handler(), over, new(atomic.Bool)}), Tick: time.Second})
				if err != nil {
					t.Fatal(err)
				}
				added, err := l.AddAll(LoopSpec{ID: "sweep", Lease: Lease{Interval: time.Second, Floor: c.lease}, Step: time.Minute})
				if err != nil {
					t.Fatal(err)
				}
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				ended := make(chan error, 1)
				go func() { ended <- l.Run(ctx) }()
				time.Sleep(c.still) // the line about it took until a minute ago
				for range 60 {
					added[0].Beat()
					time.Sleep(30 * time.Second)
				}
				if synctest.Wait(); len(ended) != 0 {
					t.Errorf("Run = %v, want it to go on", <-ended)
				}
			})
		})
	}
}
