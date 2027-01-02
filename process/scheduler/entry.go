package scheduler

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"strings"
	"syscall"

	"github.com/escarcelle/trial-lib/core/filesafe"
)

// oPath opens a directory for openat(2) alone, so one that may be searched and not read serves
// too. Package syscall does not export it on every Linux architecture.
const oPath = 0x200000

// checkEntry refuses a nil root and a name that is not one entry of its directory. A temp file
// of filesafe is none either, since a sweep removes it.
func checkEntry(root *os.Root, name string) error {
	if root == nil || name == "" || name == "." || name == ".." || strings.Contains(name, "/") || filesafe.IsPackageTemp(name) {
		return fs.ErrInvalid
	}
	return nil
}

// openEntry opens one entry of root's directory for reading and writing, and creates it if there
// is none. The kernel refuses a link at the name: Root.OpenFile follows one inside the directory,
// even with O_NOFOLLOW. O_NONBLOCK keeps a device from holding the call up.
func openEntry(root *os.Root, name string) (*os.File, error) {
	if err := checkEntry(root, name); err != nil {
		return nil, err
	}
	dir, err := root.OpenFile(".", oPath|syscall.O_DIRECTORY, 0)
	if err != nil {
		return nil, err
	}
	defer func() { _ = dir.Close() }()
	const flags = os.O_RDWR | os.O_CREATE | syscall.O_NOFOLLOW | syscall.O_NONBLOCK | syscall.O_CLOEXEC
	fd, err := syscall.Openat(int(dir.Fd()), name, flags, 0o600)
	for errors.Is(err, syscall.EINTR) {
		fd, err = syscall.Openat(int(dir.Fd()), name, flags, 0o600)
	}
	switch {
	case errors.Is(err, syscall.ELOOP):
		return nil, filesafe.ErrSymlinkTarget
	case errors.Is(err, syscall.EISDIR), errors.Is(err, syscall.ENXIO): // a directory, a socket
		return nil, filesafe.ErrNotRegular
	case err != nil:
		return nil, err
	}
	f := os.NewFile(uintptr(fd), name)
	fi, err := f.Stat()
	if err == nil && !fi.Mode().IsRegular() {
		err = filesafe.ErrNotRegular
	}
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

// readEntry reads one entry of root's directory, and answers false for one that is missing, is
// no regular file, cannot be read or is longer than limit. It follows no link.
func readEntry(root *os.Root, name string, limit int) (string, bool) {
	if checkEntry(root, name) != nil {
		return "", false
	}
	f, _, err := filesafe.OpenRegularInRootNoFollow(root, name)
	for range 9 { // a Record that ends between its look and its open puts a new file there
		if !errors.Is(err, filesafe.ErrRaced) {
			break
		}
		f, _, err = filesafe.OpenRegularInRootNoFollow(root, name)
	}
	if err != nil {
		return "", false
	}
	defer func() { _ = f.Close() }()
	buf := make([]byte, limit+1)
	n, err := f.ReadAt(buf, 0)
	return string(buf[:n]), errors.Is(err, io.EOF) // a full buf has met no end
}
