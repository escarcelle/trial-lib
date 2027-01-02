package health

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// defaultLoopsTick is the Tick a zero LoopsOptions.Tick means.
const defaultLoopsTick = 5 * time.Second

// hangsAfter is how long a loop has to be still at least before it counts as hung: a slow disk
// or a call that waits for its end is no reason to end an app.
const hangsAfter = 10 * time.Minute

// loopsLeaseCycles is how many of its own ticks the owner may miss before
// the lease Loops.Lease returns runs out.
const loopsLeaseCycles = 3

// The events Loops logs, part of the module's API: an alert may key on them,
// so a rename waits for a major release.
const (
	eventLoopStalled = "health.loop.stalled"
	eventLoopResumed = "health.loop.resumed"
	eventLoopHung    = "health.loop.hung"
	codeLoopStalled  = "loop_stalled"
	codeLoopHung     = "loop_hung"
)

// HungLoopError is [Loops.Run]'s answer when it ends because a loop hangs.
type HungLoopError struct {
	// ID is the loop's.
	ID string
}

func (e *HungLoopError) Error() string {
	return "health: the loop " + e.ID + " hangs"
}

// Loops owns a Status for a service with several event-driven loops: once
// NewLoops has it, Loops is its only writer. Every tick it sets the Status
// healthy only while every loop beat within its lease and every
// LoopsOptions.Also signal is healthy, and logs each loop that stalls or
// resumes, so a stopped loop names itself. docs/status.md, "Several work
// loops", says how a level verdict and a per-pass beat move into it. A Loops
// is safe for concurrent use; the zero Loops is not usable.
type Loops struct {
	status *Status
	logger *slog.Logger
	also   []Signal
	ids    map[string]struct{}
	loops  []*Loop
	tick   time.Duration
	mu     sync.Mutex
	run    bool
	stays  func(id string) bool
}

// LoopsOptions configures NewLoops.
type LoopsOptions struct {
	// Logger receives the loop events; nil means slog.Default at the time of
	// each line.
	Logger *slog.Logger
	// Also holds level verdicts ANDed into every Set, values that turn false
	// by themselves when their cause fails, such as a supervisor's last
	// ping; a per-pass beat is a loop instead. A nil entry is refused.
	Also []Signal
	// Tick is how often the owner sets the Status, and so how late it reads
	// a stall. Zero means 5 seconds; a negative Tick is refused.
	Tick time.Duration
	// KeepRunning is asked with the ID of a loop that hangs right before Run would end for it,
	// and on every Tick after that. Run goes on for as long as it says true. Use it where an end
	// would lose what only the app's memory holds. It answers from memory itself: a call that
	// waits holds up the Status. One that panics keeps Run going. Nil never does.
	KeepRunning func(id string) bool
}

// NewLoops returns the owner of status's verdict. It refuses a nil status, a
// negative Tick or a nil Also entry, and sets nothing until Run.
func NewLoops(status *Status, o LoopsOptions) (*Loops, error) {
	if status == nil {
		return nil, errors.New("health: NewLoops with a nil Status")
	}
	if o.Tick < 0 {
		return nil, errors.New("health: NewLoops with a negative Tick")
	}
	for i, s := range o.Also {
		if s == nil {
			return nil, fmt.Errorf("health: NewLoops with a nil Also[%d]", i)
		}
	}
	tick := o.Tick
	if tick == 0 {
		tick = defaultLoopsTick
	}
	return &Loops{
		status: status,
		logger: o.Logger,
		also:   slices.Clone(o.Also),
		ids:    map[string]struct{}{},
		tick:   tick,
		stays:  o.KeepRunning,
	}, nil
}

// LoopSpec is one loop for Loops.AddAll.
type LoopSpec struct {
	// ID is the loop's constant name, logged as loop_id: one or more bytes
	// from a-z, 0-9 and _, the grammar of an errcode.Code, and unique in the
	// Loops.
	ID string
	// Lease is the loop's deadline. Its Duration must be longer than its
	// Interval, the beat tick C delivers, or a turning loop would read stale
	// between beats.
	Lease Lease
	// Step is the longest time between two beats, at work or waiting, for a loop that beats
	// after each step of its work and on C while it waits. It makes Run end when the loop has
	// not beaten for twice as long, and for ten minutes at least. It is from the Lease's
	// Interval to its Duration. With zero, as for a loop that works on a mounted folder, a loop
	// that hangs is logged alone, after twice the Duration.
	Step time.Duration
}

// Add registers one loop before Run. It is AddAll of one LoopSpec without a Step, with the
// same refusals.
func (l *Loops) Add(id string, lease Lease) (*Loop, error) {
	loops, err := l.AddAll(LoopSpec{ID: id, Lease: lease})
	if err != nil {
		return nil, err
	}
	return loops[0], nil
}

// AddAll registers every spec's loop before Run, all or none, and returns the
// loops in spec order. It refuses the whole batch, registering nothing, when a
// spec breaks LoopSpec's rules, an id repeats within specs or is already
// taken, or Run has begun. Zero specs register nothing and return no loops,
// and are still refused once Run has begun. The after-Run refusal names no
// loop, since it refuses the batch as a whole.
func (l *Loops) AddAll(specs ...LoopSpec) ([]*Loop, error) {
	leases := make([]time.Duration, len(specs))
	for i, sp := range specs {
		if !validLoopID(sp.ID) {
			return nil, fmt.Errorf("health: loop id %q outside a-z, 0-9 and _", sp.ID)
		}
		d := sp.Lease.Duration()
		switch {
		case d <= 0:
			return nil, fmt.Errorf("health: loop %s with a lease whose Duration is not positive", sp.ID)
		case d <= sp.Lease.Interval:
			return nil, fmt.Errorf("health: loop %s with a lease no longer than its Interval", sp.ID)
		case sp.Step != 0 && (sp.Step < sp.Lease.Interval || sp.Step > d):
			return nil, fmt.Errorf("health: loop %s with a Step that is not from its Interval to its lease", sp.ID)
		}
		leases[i] = d
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.run {
		return nil, errors.New("health: a loop registered after Run began")
	}
	batch := make(map[string]struct{}, len(specs))
	for _, sp := range specs {
		_, taken := l.ids[sp.ID]
		_, repeated := batch[sp.ID]
		if taken || repeated {
			return nil, fmt.Errorf("health: loop %s registered twice", sp.ID)
		}
		batch[sp.ID] = struct{}{}
	}
	// Tickers start only once nothing can refuse the batch, so a refusal
	// leaves none running.
	loops := make([]*Loop, len(specs))
	for i, sp := range specs {
		l.ids[sp.ID] = struct{}{}
		loops[i] = &Loop{id: sp.ID, lease: leases[i], step: sp.Step, ticker: time.NewTicker(sp.Lease.Interval)}
	}
	l.loops = append(l.loops, loops...)
	return loops, nil
}

// validLoopID reports whether id is in errcode.Code's grammar, checked here
// so health keeps to the standard library.
func validLoopID(id string) bool {
	if id == "" {
		return false
	}
	for i := range len(id) {
		switch b := id[i]; {
		case b >= 'a' && b <= 'z', b >= '0' && b <= '9', b == '_':
		default:
			return false
		}
	}
	return true
}

// Run sets the Status at once and then on every Tick until ctx ends, then
// stops every loop's C and returns ctx.Err(). It blocks in the caller's
// goroutine and starts none. Each loop's lease counts from Run's start until
// its first Beat. Call BeginDrain on the Status before ending ctx, so the
// shutdown reads unhealthy at once rather than when the owner's lease runs
// out. A second Run is refused.
//
// Run logs a loop that hangs, with how long ago each of them last beat. For one with a
// LoopSpec.Step it returns a [*HungLoopError], unless LoopsOptions.KeepRunning holds that up.
// Give Run to core/lifecycle as a part, and the app ends by its ordinary stop then.
func (l *Loops) Run(ctx context.Context) error {
	l.mu.Lock()
	if l.run {
		l.mu.Unlock()
		return errors.New("health: a second Loops.Run")
	}
	l.run = true
	loops := l.loops
	l.mu.Unlock()

	defer func() {
		for _, lp := range loops {
			lp.ticker.Stop()
		}
	}()
	start := now()
	for _, lp := range loops {
		lp.arm(start)
	}
	stalled := make([]time.Time, len(loops))
	watch := make([]stillness, len(loops))
	l.set(loops, stalled)
	t := time.NewTicker(l.tick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			l.set(loops, stalled)
			if err := l.findHung(loops, watch); err != nil {
				return err
			}
		}
	}
}

// stillness is how many ticks in a row found a loop at the same beat. Ticks are counted and no
// time: an app that was frozen as a whole, by docker pause or by a log that blocks, misses them
// and is not ended for it.
type stillness struct {
	at    *time.Time
	ticks int
}

// findHung logs a loop that hangs, once, and returns it when the app is to end for it.
func (l *Loops) findHung(loops []*Loop, watch []stillness) error {
	for i, lp := range loops {
		w := &watch[i]
		if last := lp.last.Load(); last != w.at {
			*w = stillness{at: last}
			continue
		}
		w.ticks++
		// Halves, so that the longest lease does not wrap. Two ticks at least, since one can
		// come at once after the app was frozen.
		half := max(cmp.Or(lp.step, lp.lease), hangsAfter/2)
		over := w.ticks - 2*(int(half/l.tick)+1)
		if over < 0 {
			continue
		}
		ends := lp.step > 0 && !l.kept(lp.id)
		if over > 0 && !ends || lp.last.Load() != w.at { // it can have moved while the app was asked
			continue
		}
		detail := "This loop has not moved for a long time. Look at what it works with, such as a disk or a share that does not answer. Start the app again when that is well."
		switch {
		case !ends && lp.step > 0:
			detail = "This loop has not moved for a long time. The app goes on without it, because an end now would do harm. Look at what else it reports before you start it again."
		case ends:
			detail = "This loop has not moved for a long time. The app is told to end, so that it can be started again."
		}
		wrote := now()
		l.log().Error(eventLoopHung, "loop_id", lp.id, "code", codeLoopHung, "loops", turns(loops), "detail", detail)
		switch {
		case !ends:
		case since(wrote) > l.tick: // the log blocked, and it can have held the loop up too
			*w = stillness{}
		default:
			l.status.Set(false) // a lease longer than twice the step still holds
			return &HungLoopError{ID: lp.id}
		}
	}
	return nil
}

// kept asks the app whether it has to go on for a loop that hangs. An app that panics over it
// goes on, which loses nothing.
func (l *Loops) kept(id string) (stays bool) {
	if l.stays == nil {
		return false
	}
	defer func() { stays = recover() != nil || stays }()
	return l.stays(id)
}

// turns says how long ago each loop last beat.
func turns(loops []*Loop) map[string]string {
	ago := make(map[string]string, len(loops))
	for _, lp := range loops {
		ago[lp.id] = since(*lp.last.Load()).Round(time.Second).String()
	}
	return ago
}

// set reads every loop and Also signal, records the Status's verdict, logs
// each loop that stalled or resumed since the last read, and then writes the
// Status's own lines, so a log write that blocks never holds this tick's
// verdict back. stalled[i] is when loop i was first read stale, zero while
// it holds its lease.
func (l *Loops) set(loops []*Loop, stalled []time.Time) {
	ok := true
	var events []loopEvent
	for i, lp := range loops {
		healthy := lp.Healthy()
		switch {
		case !healthy && stalled[i].IsZero():
			stalled[i] = now()
			events = append(events, loopEvent{id: lp.id})
		case healthy && !stalled[i].IsZero():
			events = append(events, loopEvent{id: lp.id, resumed: true, after: since(stalled[i])})
			stalled[i] = time.Time{}
		}
		ok = ok && healthy
	}
	for _, s := range l.also {
		if !s.Healthy() {
			ok = false
		}
	}
	lines := l.status.record(ok)
	for _, e := range events {
		if e.resumed {
			l.log().Info(eventLoopResumed, "loop_id", e.id, "duration", e.after)
		} else {
			l.log().Warn(eventLoopStalled, "loop_id", e.id, "code", codeLoopStalled)
		}
	}
	l.status.emit(lines)
}

// loopEvent is a loop's stall, or its resume after a stall that lasted after.
type loopEvent struct {
	id      string
	after   time.Duration
	resumed bool
}

func (l *Loops) log() *slog.Logger {
	if l.logger != nil {
		return l.logger
	}
	return slog.Default()
}

// Lease is the owner's own lease, three of its Ticks, for the Status's Fresh
// on /healthz and WithMaxAge in the healthcheck, so an owner that stopped
// setting the Status fails too.
func (l *Loops) Lease() Lease {
	return Lease{Interval: l.tick, Cycles: loopsLeaseCycles}
}

// Loop is one loop Loops.Add or Loops.AddAll registered. It is a Signal: list
// it in a Check with a reason that names the loop. The zero Loop is not usable
// and reads unhealthy; use the one Add or AddAll returns.
type Loop struct {
	ticker *time.Ticker
	last   atomic.Pointer[time.Time]
	id     string
	lease  time.Duration
	step   time.Duration
}

var _ Signal = (*Loop)(nil)

// C delivers the loop's beat tick, every Interval of its lease. An
// event-driven loop selects on it in the same wait that receives its events
// and beats after every wake, so an idle loop still beats and only a loop
// that stopped turning goes stale. A per-pass loop beats after each pass and
// never reads C. C stops delivering once Run returns, so a loop also selects
// on the context that ends Run.
func (lp *Loop) C() <-chan time.Time { return lp.ticker.C }

// Beat records a turn of the loop. Call it after every wake of the loop's
// wait, an event or a tick of C, or after each pass of a per-pass loop.
func (lp *Loop) Beat() {
	t := now()
	lp.last.Store(&t)
}

// arm counts the lease from Run's start unless the loop beat at or after it,
// so a Beat that lands while Run starts is never overwritten.
func (lp *Loop) arm(start time.Time) {
	for {
		prev := lp.last.Load()
		if prev != nil && !prev.Before(start) {
			return
		}
		if lp.last.CompareAndSwap(prev, &start) {
			return
		}
	}
}

// Healthy reports whether the loop's last Beat, or Run's start when that is
// later, is within its lease. Before Run starts, a loop that has not beaten
// is unhealthy, and so is a nil or zero Loop at any time.
func (lp *Loop) Healthy() bool {
	if lp == nil {
		return false
	}
	last := lp.last.Load()
	return last != nil && lp.lease > 0 && !stale(now().Sub(*last), lp.lease)
}

// heldAt reports whether lp, whose last beat was last, holds its lease at
// the time at.
func (lp *Loop) heldAt(last *time.Time, at time.Time) bool {
	return lp != nil && last != nil && lp.lease > 0 && !stale(at.Sub(*last), lp.lease)
}
