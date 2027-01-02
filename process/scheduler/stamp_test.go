package scheduler

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// stampAt is a Stamp in a folder of its own, and the path of its file.
func stampAt(t *testing.T) (s *Stamp, path string) {
	t.Helper()
	dir := t.TempDir()
	return NewStamp(rootAt(t, dir), "last-run"), filepath.Join(dir, "last-run")
}

// seedStamp writes a record directly in the stamp's file format, so tests
// control the recorded time (Record always stamps the current time).
func seedStamp(t *testing.T, path string, ts time.Time, outcome string) {
	t.Helper()
	line := ts.UTC().Format(time.RFC3339Nano) + " " + outcome + "\n"
	if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
		t.Fatalf("seeding stamp file: %v", err)
	}
}

func TestStampRecordThenLast(t *testing.T) {
	t.Parallel()
	for _, ok := range []bool{true, false} {
		t.Run(fmt.Sprintf("ok=%v", ok), func(t *testing.T) {
			t.Parallel()
			s, _ := stampAt(t)

			before := time.Now()
			if err := s.Record(ok); err != nil {
				t.Fatalf("Record(%v) = %v, want nil", ok, err)
			}

			rec, known := s.Last()
			if !known {
				t.Fatal("Last() after Record known = false, want true")
			}
			if rec.OK != ok {
				t.Errorf("Last().OK = %v, want %v", rec.OK, ok)
			}
			// The recorded time is written at Record, so it sits between the
			// pre-record timestamp and now (allowing a small clock slack).
			if rec.Time.Before(before.Add(-time.Second)) || rec.Time.After(time.Now().Add(time.Second)) {
				t.Errorf("Last().Time = %s, want near %s", rec.Time, before)
			}
		})
	}
}

func TestStampLastMissingFile(t *testing.T) {
	t.Parallel()
	s, _ := stampAt(t)
	rec, known := s.Last()
	if known {
		t.Error("Last(missing) known = true, want false")
	}
	if !rec.Time.IsZero() || rec.OK {
		t.Errorf("Last(missing) rec = %+v, want zero value", rec)
	}
}

func TestStampLastMalformed(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		content string
	}{
		{name: "empty", content: ""},
		{name: "garbage", content: "not-a-record\n"},
		{name: "time_only", content: "2026-09-02T12:00:00Z\n"},
		{name: "torn_outcome", content: "2026-09-02T12:00:00Z o\n"},
		{name: "unknown_outcome", content: "2026-09-02T12:00:00Z done\n"},
		{name: "extra_field", content: "2026-09-02T12:00:00Z ok trailing-junk\n"},
		{name: "bad_time", content: "yesterday ok\n"},
		{name: "valid_prefix_past_the_cap", content: "2026-09-02T12:00:00Z ok\n" + strings.Repeat(" ", stampMaxBytes)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s, path := stampAt(t)
			if err := os.WriteFile(path, []byte(tc.content), 0o600); err != nil {
				t.Fatalf("seeding stamp file: %v", err)
			}
			rec, known := s.Last()
			if known {
				t.Errorf("Last(%q) known = true, want false", tc.content)
			}
			if !rec.Time.IsZero() || rec.OK {
				t.Errorf("Last(%q) rec = %+v, want zero value", tc.content, rec)
			}
		})
	}
}

// TestStampLastPaddedFile pins that the fixed read buffer is a window, not a
// size requirement: trailing whitespace past the record still parses.
func TestStampLastPaddedFile(t *testing.T) {
	t.Parallel()
	s, path := stampAt(t)
	want := time.Date(2026, 9, 2, 10, 30, 0, 0, time.UTC)
	padded := want.Format(time.RFC3339Nano) + " ok\n   "
	if err := os.WriteFile(path, []byte(padded), 0o600); err != nil {
		t.Fatalf("seeding stamp file: %v", err)
	}

	rec, known := s.Last()
	if !known {
		t.Fatal("Last(padded) known = false, want true")
	}
	if !rec.Time.Equal(want) || !rec.OK {
		t.Errorf("Last(padded) rec = %+v, want {%s true}", rec, want)
	}
}

// TestStampRecordTruncatesStaleTail pins that a shorter record fully replaces
// a longer previous one instead of leaving a stale tail behind.
func TestStampRecordTruncatesStaleTail(t *testing.T) {
	t.Parallel()
	s, path := stampAt(t)
	seed := "2099-12-31T23:59:59.999999999Z failed leftover-stale-tail-bytes\n"
	if err := os.WriteFile(path, []byte(seed), 0o600); err != nil {
		t.Fatalf("seeding stamp file: %v", err)
	}

	if err := s.Record(true); err != nil {
		t.Fatalf("Record over a longer record = %v, want nil", err)
	}

	rec, known := s.Last()
	if !known {
		t.Fatal("Last() after Record over a longer record: known = false, want true (stale tail not truncated)")
	}
	if !rec.OK {
		t.Error("Last().OK = false, want true (the fresh record)")
	}
	if d := time.Since(rec.Time); d < 0 || d > time.Minute {
		t.Errorf("Last().Time = %s (age %s), want a fresh near-now timestamp", rec.Time, d)
	}
}

func TestStampRecordError(t *testing.T) {
	t.Parallel()
	err := NewStamp(goneRoot(t), "last-run").Record(true)
	if err == nil {
		t.Fatal("Record in a folder that is gone = nil, want an error")
	}
	wantNamedError(t, err, "stamp file", fs.ErrNotExist)
}

// wantPolicyPanic fails the test unless v is the fixed FailurePolicy panic,
// which names no policy value.
func wantPolicyPanic(t *testing.T, v any, call string) {
	t.Helper()
	if v == nil {
		t.Errorf("%s(unknown policy) did not panic", call)
		return
	}
	text := fmt.Sprint(v)
	if want := "scheduler: FailurePolicy outside the declared constants"; text != want {
		t.Errorf("%s(unknown policy) panicked with %q, want %q", call, text, want)
	}
	if strings.Contains(text, "42") {
		t.Errorf("%s(unknown policy) panicked with %q, must not render the policy value", call, text)
	}
}

func TestStampLastRun(t *testing.T) {
	t.Parallel()
	// A synctest bubble's clock reads 2000-01-01T00:00:00Z until it sleeps.
	now := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	past, future := now.Add(-30*time.Minute), now.Add(30*time.Minute)

	tests := []struct {
		name   string
		raw    string // file content; empty for no file
		policy FailurePolicy
		want   time.Time
	}{
		{name: "no record answers zero", policy: RetryFailed},
		{name: "no record answers zero under CountFailed", policy: CountFailed},
		{name: "a malformed record answers zero", raw: "junk\n", policy: CountFailed},
		{name: "an ok run answers its time", raw: line(past, "ok"), policy: RetryFailed, want: past},
		{name: "an ok run answers its time under CountFailed", raw: line(past, "ok"), policy: CountFailed, want: past},
		{name: "RetryFailed discounts a failed run", raw: line(past, "failed"), policy: RetryFailed},
		{name: "CountFailed counts a failed run", raw: line(past, "failed"), policy: CountFailed, want: past},
		{name: "a record at now answers now", raw: line(now, "ok"), policy: RetryFailed, want: now},
		{name: "a future-dated record answers zero", raw: line(future, "ok"), policy: RetryFailed},
		{name: "a future-dated failed record answers zero under CountFailed", raw: line(future, "failed"), policy: CountFailed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s, path := stampAt(t)
			if tc.raw != "" {
				if err := os.WriteFile(path, []byte(tc.raw), 0o600); err != nil {
					t.Fatalf("seeding stamp file: %v", err)
				}
			}
			synctest.Test(t, func(t *testing.T) {
				if got := s.LastRun(tc.policy); !got.Equal(tc.want) {
					t.Errorf("LastRun(%d) over %q = %s, want %s", tc.policy, tc.raw, got, tc.want)
				}
			})
		})
	}
}

// line is one stamp record in the file format Record writes.
func line(at time.Time, outcome string) string {
	return at.UTC().Format(time.RFC3339Nano) + " " + outcome + "\n"
}

// A record dated a day ahead holds up no run: RunLoop begins one at once, as with no record.
func TestStampLastRun_recordFromTheFuture(t *testing.T) {
	t.Parallel()
	s, path := stampAt(t)
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		seedStamp(t, path, start.Add(24*time.Hour), "ok")
		if rec, known := s.Last(); known || rec != (RunRecord{}) {
			t.Errorf("Last = (%+v, %v), want none", rec, known)
		}
		last := s.LastRun(RetryFailed)
		ran, _ := loopRuns(t, LoopOptions{Cadence: Scheduled(time.Hour), Last: last}, 1, 0)
		wantRuns(t, ran, start)
	})
}

func TestStampLastRunUnknownPolicyPanics(t *testing.T) {
	t.Parallel()
	for _, recorded := range []bool{false, true} {
		t.Run(fmt.Sprintf("recorded=%v", recorded), func(t *testing.T) {
			t.Parallel()
			s, path := stampAt(t)
			if recorded {
				seedStamp(t, path, time.Now(), "ok")
			}
			defer func() { wantPolicyPanic(t, recover(), "LastRun") }()
			// The policy is checked before the file, so the programmer error
			// surfaces at first boot, not after the first Record.
			s.LastRun(FailurePolicy(42))
		})
	}
}
