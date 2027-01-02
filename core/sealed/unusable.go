package sealed

import (
	"context"
	"errors"
	"io/fs"
	"syscall"

	"github.com/escarcelle/trial-lib/core/filesafe"
)

const reasonWrongOwner = "wrong_owner"

// UnusableReason says in one word why a key file that lies at its path could not be opened,
// from the error of OpenKeyFile or OpenKeyFileReadOnly, for the fact "reason" of go/health's
// condition key_file_unusable. Each word asks a person for another step:
//
//   - "damaged": the file holds no key, as an empty one.
//   - "wrong_owner": the file, the folder it lies in, or the lock file beside it belongs to
//     another user than the app's, as a copy that root has made.
//   - "no_access": the app may not read it, or may not write in its folder.
//   - "other": anything else, such as another program that holds it, or a disk that fails.
//
// It is "" for nil, and for ErrNoKey, which says that no file is there.
func UnusableReason(err error) string {
	var of *Error
	switch {
	case err == nil || errors.Is(err, ErrNoKey):
		return ""
	case errors.Is(err, ErrKeyFileFormat):
		return "damaged"
	case errors.As(err, &of) && of.owner, errors.Is(err, filesafe.ErrNotOwned):
		return reasonWrongOwner
	case errors.Is(err, fs.ErrPermission):
		return "no_access"
	}
	return "other"
}

// What InPlace found at the path, where no other cause says it.
var (
	errOtherKey    = errors.New("another key")
	errUnconfirmed = errors.New("not confirmed")
)

// GoneReason says in one word why the key file is not in its place while the app runs, from
// the error of InPlace, for the fact "reason" of go/health's condition key_file_gone. Somebody
// who has just put the file back reads what is still wrong with it, and does not restart the
// app, which would lose the key:
//
//   - "missing": nothing lies at the path, as the app sees it.
//   - "another_key": a key file with another key, such as that of another installation.
//   - "damaged": a file that no key can be read out of.
//   - "wrong_owner": a file that belongs to another user than the app's.
//   - "no_access": the app may not read the file or enter its folder.
//   - "no_answer": a share whose folder was deleted or made anew on its server, and a deadline
//     that is over. InPlace waits as long as a share that hangs, so run it beside a deadline of
//     your own for this word, and hand that context's error over.
//   - "other": anything else, such as a link or a folder in its place, or a file of PutBack that
//     the disk has not confirmed.
//
// It is "" for nil, and for ErrNoKey. "no_access" and "no_answer" can come with an error that is
// not ErrKeyFileGone: a condition that stands goes on until InPlace answers nil.
func GoneReason(err error) string {
	reason := UnusableReason(err)
	switch {
	case reason != "other":
	case errors.Is(err, errOtherKey):
		return "another_key"
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, syscall.ESTALE):
		return "no_answer"
	case errors.Is(err, ErrKeyFileGone) && !errors.Is(err, ErrUnsafeKeyFile) && !errors.Is(err, errUnconfirmed):
		return "missing"
	}
	return reason
}
