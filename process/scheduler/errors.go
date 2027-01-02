package scheduler

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"syscall"

	"github.com/escarcelle/trial-lib/core/filesafe"
	"github.com/escarcelle/trial-lib/core/slogx"
)

// cause holds a failed operation's cause behind a pointer. fmt renders an
// interface field's contents, so a cause kept in the error struct itself
// reaches %#v on the pointer, %+v on the dereferenced value and a slog
// handler given either; behind this holder each renders an address.
type cause struct{ err error }

// holdCause puts err behind a cause, nil for a nil err.
func holdCause(err error) *cause {
	if err == nil {
		return nil
	}
	return &cause{err: err}
}

// causeOf is the error c holds, nil for a nil c.
func causeOf(c *cause) error {
	if c == nil {
		return nil
	}
	return c.err
}

// fileFault is the *Error for a file operation that failed. No message names a path, and
// filesafe.FailedName can read the one of a Record that failed.
func fileFault(op string, err error) *Error {
	return &Error{Op: op, cause: holdCause(err)}
}

// namedFault puts the name of one of Exclusive's two files into the Op of err, a fileFault.
func namedFault(err error, name string) error {
	if se, ok := errors.AsType[*Error](err); ok {
		return &Error{Op: se.Op + " " + name, cause: se.cause}
	}
	return err
}

// startFault is the *Error for a Command that did not start, its cause
// reduced by osCause. The context's own error is returned as it is.
func startFault(err error) error {
	if err == context.Canceled || err == context.DeadlineExceeded {
		return err
	}
	return &Error{Op: "start command", cause: holdCause(osCause(err))}
}

// osCause reduces an operating-system error to its syscall.Errno, else to
// what its *fs.PathError, *os.LinkError or *os.SyscallError wraps, so no path
// survives in it.
func osCause(err error) error {
	if errno, ok := errors.AsType[syscall.Errno](err); ok {
		return errno
	}
	for {
		if e, ok := errors.AsType[*fs.PathError](err); ok {
			err = e.Err
		} else if e, ok := errors.AsType[*os.LinkError](err); ok {
			err = e.Err
		} else if e, ok := errors.AsType[*os.SyscallError](err); ok {
			err = e.Err
		} else {
			return err
		}
	}
}

// Error is an operation that failed. Its message holds the fixed operation
// and a classified reason, never a path, a caller's value or a foreign
// error's own text, so it is safe to log as is.
type Error struct {
	cause *cause // the cause, behind Unwrap, so no rendering of this struct carries it
	Op    string // the fixed operation, such as "open lock file"
}

func (e *Error) Error() string {
	msg := "scheduler: " + e.Op
	if reason := reasonOf(causeOf(e.cause)); reason != "" {
		msg += ": " + reason
	}
	return msg
}

// Unwrap returns the cause, so errors.Is matches its sentinels: those of package fs, and
// filesafe's ErrSymlinkTarget and ErrNotRegular. A nil root, or a name that is not one entry
// of a directory, is fs.ErrInvalid.
func (e *Error) Unwrap() error { return causeOf(e.cause) }

// reasonOf is the reason a message renders for err: the operating system's
// own where it has one, else a fixed phrase for a cause this package can
// name, else "". A foreign error's text can hold a path or a caller's value,
// so it never reaches a message.
func reasonOf(err error) string {
	if reason := slogx.Reason(err); reason != "" {
		return reason
	}
	switch {
	case errors.Is(err, os.ErrDeadlineExceeded):
		return "deadline exceeded"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "context deadline exceeded"
	case errors.Is(err, exec.ErrNotFound):
		return "executable not found"
	case errors.Is(err, exec.ErrDot):
		return "executable found only through a relative PATH entry"
	case errors.Is(err, fs.ErrNotExist):
		return "not found"
	case errors.Is(err, fs.ErrPermission):
		return "permission denied"
	case errors.Is(err, fs.ErrExist):
		return "already exists"
	case errors.Is(err, filesafe.ErrSymlinkTarget):
		return "it is a link"
	case errors.Is(err, filesafe.ErrNotRegular):
		return "it is no regular file"
	case errors.Is(err, fs.ErrClosed):
		return "already closed"
	case errors.Is(err, fs.ErrInvalid):
		return "invalid argument"
	}
	return ""
}
