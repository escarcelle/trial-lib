// Package filesafetest builds filesafe's error values for tests of code that
// handles them, and says what is mounted.
package filesafetest

import (
	"testing"

	"github.com/escarcelle/trial-lib/core/filesafe"
	"github.com/escarcelle/trial-lib/core/filesafe/internal/testhook"
)

// WriteError returns a *filesafe.WriteError at phase whose Unwrap returns
// cause and whose Name is "", as a test fake of a failed write.
func WriteError(phase filesafe.WritePhase, cause error) *filesafe.WriteError {
	we := &filesafe.WriteError{Phase: phase}
	testhook.SetWriteCause(we, cause)
	return we
}

// Mounts makes filesafe.CheckMounted read text until the test ends, in the form of
// proc_pid_mountinfo(5), also for a folder below /tmp. A container in which nothing is mounted
// is "1 0 0:50 / / rw - overlay overlay rw\n". No other test may run beside it.
func Mounts(tb testing.TB, text string) {
	tb.Helper()
	old := testhook.Mounts.Swap(&text)
	tb.Cleanup(func() { testhook.Mounts.Store(old) })
}
