package scheduler

import (
	"errors"
	"os"
	"strings"
	"syscall"
	"time"
)

// Lock is an advisory exclusive lock backed by flock(2). It is the overlap
// guard for a scheduled job: it serializes runs both in-process (a startup run
// racing a tick) and cross-process (an external trigger — a docker exec —
// racing the built-in loop), because flock associates the lock with the open
// file description, so two independent OpenFile calls contend even within one
// process.
type Lock struct {
	f *os.File
}

// TryLock attempts a non-blocking exclusive lock on name, one entry of root's directory, and
// creates it with mode 0600 if there is none. ok is false without error when another holder
// owns the lock; the caller must release an acquired lock with Unlock, also after root is
// closed. See ReadHolder for the timestamp it records. It follows no link: a failure is an
// *Error that names no path, and matches filesafe.ErrSymlinkTarget for a link at the name,
// filesafe.ErrNotRegular for anything else that is no regular file.
//
// Keep root on a directory that only the app's user and root can change, such as one of the
// container's own, below parents nobody else can rename. Who can replace an entry there
// can hand two callers two locks, or have the timestamp written over a file they linked.
func TryLock(root *os.Root, name string) (l *Lock, ok bool, err error) {
	f, err := openEntry(root, name)
	if err != nil {
		return nil, false, fileFault("open lock file", err)
	}
	defer func() {
		if l == nil {
			_ = f.Close()
		}
	}()
	if lockErr := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); lockErr != nil {
		if errors.Is(lockErr, syscall.EWOULDBLOCK) {
			return nil, false, nil
		}
		return nil, false, fileFault("lock lock file", lockErr)
	}
	writeHolder(f)
	return &Lock{f: f}, true, nil
}

// Unlock releases the lock and closes its file, leaving the file in place.
func (l *Lock) Unlock() {
	_ = syscall.Flock(int(l.f.Fd()), syscall.LOCK_UN)
	_ = l.f.Close()
}

// ReadHolder returns the last parseable acquisition timestamp in the lock file called name in
// root's directory, even if nobody holds the lock now. TryLock records it best effort, so
// it can be an earlier holder's. It returns the zero time and false on an
// unreadable, oversized or invalid record, and on a link. It is for observation only and
// never affects locking.
func ReadHolder(root *os.Root, name string) (since time.Time, known bool) {
	text, ok := readEntry(root, name, holderMaxBytes)
	since, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(text))
	if !ok || err != nil {
		return time.Time{}, false
	}
	return since, true
}

// holderMaxBytes bounds a holder line; a longer file is not one writeHolder
// wrote, so its prefix is never parsed.
const holderMaxBytes = 64

// writeHolder records the current UTC time as the lock-acquisition timestamp.
// Truncate-then-write keeps a shorter line from leaving a stale tail.
func writeHolder(f *os.File) {
	line := time.Now().UTC().Format(time.RFC3339Nano) + "\n"
	if err := f.Truncate(0); err != nil {
		return
	}
	_, _ = f.WriteAt([]byte(line), 0)
}
