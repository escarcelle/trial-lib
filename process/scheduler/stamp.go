package scheduler

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/escarcelle/trial-lib/core/filesafe"
)

// RunRecord is one completed scheduled run: when it completed and whether it
// succeeded.
type RunRecord struct {
	Time time.Time
	OK   bool
}

// FailurePolicy selects how LastRun treats a last run that completed but
// failed. It is a required parameter so every consumer states the choice
// explicitly.
type FailurePolicy int

const (
	// RetryFailed treats a failed run as leaving the schedule stale, so a
	// restart after a failure fires the startup run again: an operator who
	// fixes a bad configuration and recreates the container gets immediate
	// feedback.
	RetryFailed FailurePolicy = iota
	// CountFailed treats any completed run as holding its slot, leaving the
	// retry to the next due instant. For jobs whose failed passes are
	// themselves expensive enough that a restart must not repeat them early.
	CountFailed
)

// Stamp records when a scheduled run last completed, and whether it
// succeeded, in one file of a directory. On storage that outlives the process, LastRun
// passed as LoopOptions.Last keeps RunLoop's schedule across a restart; see
// ExampleStamp. A record that is lost, torn, dated after now or a link reads as unknown, and
// unknown reads as no run, so it costs one extra startup run and never a
// skipped schedule.
type Stamp struct {
	root *os.Root
	name string
}

// NewStamp returns a Stamp backed by name, one entry of root's directory. The file is created on
// the first Record call; a missing file reads as no run ever recorded. Keep root open while
// the Stamp is in use.
func NewStamp(root *os.Root, name string) *Stamp {
	return &Stamp{root: root, name: name}
}

// Record replaces the stamp with the current time and ok as the last
// completed run. It renames a new file with mode 0600 over the old one, so the app needs to
// write in the directory, and a reader sees the old record or the new one. Single writer by
// contract: no lock. nil means that the record is in place, and not that it outlives a loss of
// power. A failure is an *Error that names no path, and a link or anything else that is no
// regular file is refused as in TryLock.
func (s *Stamp) Record(ok bool) error {
	outcome := "failed"
	if ok {
		outcome = "ok"
	}
	line := time.Now().UTC().Format(time.RFC3339Nano) + " " + outcome + "\n"
	err := checkEntry(s.root, s.name)
	if err == nil {
		_, err = filesafe.WriteFileInRoot(context.Background(), s.root, s.name, []byte(line),
			filesafe.WithDataMode(0o600), filesafe.WithLogger(slog.New(slog.DiscardHandler)))
	}
	if err != nil {
		return fileFault("write stamp file", err)
	}
	return nil
}

// stampMaxBytes bounds a stamp record; a longer file is not one Record
// wrote, so its prefix is never parsed.
const stampMaxBytes = 96

// Last reads the most recent record. known is false when no run was ever
// recorded, or the record is unreadable, torn, malformed, longer than a
// record, a link or dated after now, all of which LastRun answers as no run.
func (s *Stamp) Last() (rec RunRecord, known bool) {
	text, ok := readEntry(s.root, s.name, stampMaxBytes)
	fields := strings.Fields(text)
	if !ok || len(fields) != 2 || (fields[1] != "ok" && fields[1] != "failed") {
		return RunRecord{}, false
	}
	t, err := time.Parse(time.RFC3339Nano, fields[0])
	if err != nil || t.After(time.Now()) {
		return RunRecord{}, false
	}
	return RunRecord{Time: t, OK: fields[1] == "ok"}, true
}

// LastRun answers when the last run that qualifies under policy completed,
// for LoopOptions.Last, and zero when none does: an unknown record never qualifies, and
// RetryFailed discounts a failure. Panics on a FailurePolicy outside the declared constants.
func (s *Stamp) LastRun(policy FailurePolicy) time.Time {
	if policy != RetryFailed && policy != CountFailed {
		panic("scheduler: FailurePolicy outside the declared constants")
	}
	rec, known := s.Last()
	if !known || (policy == RetryFailed && !rec.OK) {
		return time.Time{}
	}
	return rec.Time
}
