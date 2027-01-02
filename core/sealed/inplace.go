package sealed

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"

	"github.com/escarcelle/trial-lib/core/filesafe"
)

// keyPlace is where the key of a KeyFile lies, for the look whether it still does.
type keyPlace struct {
	log  *slog.Logger // nil for slog.Default() at each line
	seen atomic.Pointer[seenKey]
	path string
	away atomic.Bool
	// unproven is set while the file at the path is one that PutBack wrote and the disk has
	// not confirmed. A power loss can take it away again.
	unproven atomic.Bool
}

// seenKey is a file that held the key whose id is id when it was last read or written.
type seenKey struct {
	file filesafe.FileIdentity
	id   string
	size int64
}

func (p *keyPlace) saw(fi os.FileInfo, id string) {
	if fi != nil {
		p.seen.Store(&seenKey{file: filesafe.Identify(fi), size: fi.Size(), id: id})
	}
}

// inPlace is nil while the file at the path of s holds the key that seals, ErrKeyFileGone
// while it does not, and another error where nobody can tell. A change between the first two
// is logged once. s has a ring and a path.
func (s *keySource) inPlace(ctx context.Context) error {
	for {
		r := s.ring.Load()
		if r == nil {
			return ErrNoKey // closed meanwhile
		}
		err := s.at.look(ctx, r.keys[0].id)
		if s.ring.Load() != r { // a key change has written a file since
			continue
		}
		if err == nil || errors.Is(err, ErrKeyFileGone) {
			s.at.tell(err != nil)
		}
		return err
	}
}

// look asks for the file's identity alone while that is the one last seen. For any other file
// the key in it counts, since a file that somebody has copied back is another one.
func (p *keyPlace) look(ctx context.Context, id string) error {
	at := keyFileAt(p.path)
	fi, err := lstatPath(p.path)
	if err != nil {
		return p.unreadable(at, err)
	}
	if p.unproven.Load() {
		return at.err(ErrKeyFileGone, "put back, and the disk has not confirmed it", errUnconfirmed)
	}
	if s := p.seen.Load(); s != nil && s.id == id && s.size == fi.Size() && s.file.Matches(fi) {
		return nil
	}
	dir := filepath.Dir(p.path)
	root, err := openDirRoot(dir)
	if err != nil {
		return p.unreadable(keyDirAt(dir), err)
	}
	b := readKeyBytes(ctx, root, at)
	_ = root.Close() // a directory opened read-only: its close loses nothing
	r, err := b.ring()
	switch {
	case b.absent(), errors.Is(err, syscall.ESTALE):
		return at.err(ErrKeyFileGone, "", b.err)
	case errors.Is(err, ErrKeyFileFormat), errors.Is(err, ErrUnsafeKeyFile):
		gone := at.err(ErrKeyFileGone, "another file is in its place", err)
		gone.owner = UnusableReason(err) == reasonWrongOwner
		return gone
	case err != nil:
		return err
	}
	if _, _, ok := r.byID(id); !ok {
		return at.err(ErrKeyFileGone, "another key is in its place", errOtherKey)
	}
	p.saw(b.fi, id)
	return nil
}

func (p *keyPlace) unreadable(at place, err error) error {
	if noDir(err) || errors.Is(err, syscall.ESTALE) { // the folder was deleted on its server
		return keyFileAt(p.path).err(ErrKeyFileGone, "", err)
	}
	return pathErr(at, err)
}

func (p *keyPlace) tell(away bool) {
	if p.away.Swap(away) == away {
		return
	}
	l := p.log
	if l == nil {
		l = slog.Default()
	}
	if away {
		l.Error("sealed.file.not_in_place", "file", reachKeyFile,
			"detail", "no secret can be stored until it is back, and all are lost at the next start without it")
		return
	}
	l.Info("sealed.file.back", "file", reachKeyFile)
}

// gone is ErrKeyFileGone while the key file that s comes from does not hold the key that
// seals, and nil where nobody can tell or s comes from no file.
func (s *keySource) gone() error {
	for s != nil && s.parent != nil {
		s = s.parent
	}
	if s == nil || s.at == nil {
		return nil
	}
	if err := s.inPlace(context.Background()); errors.Is(err, ErrKeyFileGone) {
		return err
	}
	return nil
}

// InPlace answers nil while the file at f's path holds the key that f seals under, so that
// what is stored can be opened after the next start. It answers ErrKeyFileGone while nothing
// is there, or a file with another key: somebody deleted the folder, or its disk went. The
// Sealer goes on from memory then: it opens everything and seals what Seal seals, and
// SealAtRest answers ErrKeyFileGone too. The same file put back counts, and so does a copy of
// it. Any other error says that it could not look. Ask it with the app's other conditions,
// such as once a minute. It answers ErrNoKey where f holds no key.
func (f *KeyFile) InPlace(ctx context.Context) error {
	if f == nil || f.st == nil {
		return ErrNoKey
	}
	return f.st.src.inPlace(ctx)
}

// PutBack writes the keys that f holds to its path again, for an app whose key file went away
// while it ran (InPlace), when a person asks for it. It answers nil once the file is durable,
// and at once where it is in its place under f's lease. It makes a missing folder, one level,
// and takes the lease anew in a folder that is another one now, also where somebody has put a
// copy of the file into it. It never replaces another key: with one at the path, or with any
// other file, it answers ErrKeyFileChanged. In a folder that goes with the container, or that
// was deleted on the machine under the container, it writes nothing and answers
// filesafe.ErrNotMounted: SaveTo is the way out then. After ErrNotDurable, call it again:
// until it answers nil, InPlace and SealAtRest go on to answer ErrKeyFileGone.
func (f *KeyFile) PutBack(ctx context.Context) error {
	if f == nil || f.path == "" {
		return errNoPath
	}
	st := f.st
	st.mu.Lock()
	defer st.mu.Unlock()
	held := st.src.load()
	switch {
	case f.closingBegun():
		return f.closedErr()
	case held == nil:
		return ErrNoKey
	}
	_, perr := checkPinned(st.root, filepath.Dir(f.path))
	covered, cerr := leaseCovers(st.src.lease)
	same := perr == nil && cerr == nil && covered
	if err := st.src.inPlace(ctx); err == nil && same || err != nil && !errors.Is(err, ErrKeyFileGone) {
		return f.unlessClosing(err)
	}
	if err := f.stays(); err != nil {
		return f.unlessClosing(err)
	}
	return f.putBack(ctx, held, same)
}

// putBack writes held under the lease of the folder that the path names now, which is f's own
// where same. f keeps the folder and the lease it had until the file is written, so a failure
// leaves f as it was.
func (f *KeyFile) putBack(ctx context.Context, held *ring, same bool) error {
	st := f.st
	root, lease, pending := st.root, st.src.lease, st.pending
	if !same {
		dir := filepath.Dir(f.path)
		fresh, _, err := openPrivateDir(dir)
		if err != nil {
			return f.unlessClosing(dirErr(keyDirAt(dir), err))
		}
		if err := f.takeKeyDir(ctx, dir, fresh); err != nil {
			_ = fresh.Close()
			return f.unlessClosing(err)
		}
	}
	st.pending = pendingWrite{}
	unproven := st.src.at.unproven.Swap(true) // from the rename on, the file can be seen
	b := readKeyBytes(ctx, st.root, keyFileAt(f.path))
	r, err := b.ring()
	switch {
	case b.absent():
		err = f.write(ctx, opPutBack, held, nil, false)
	case err == nil && r.ids() == held.ids(): // a copy, or PutBack's own that nobody could show durable
		err = f.write(ctx, opPutBack, held, &b, true)
	default:
		err = f.unlessClosing(keyFileAt(f.path).err(ErrKeyFileChanged, "another file is in its place", err))
	}
	switch {
	case err == nil:
		st.src.at.tell(false)
	case !st.pending.set():
		st.src.at.unproven.Store(unproven)
	}
	switch written := err == nil || st.pending.set(); {
	case same && !written:
		st.pending = pending
	case !same && written:
		releaseLease(lease)
		_ = root.Close() // a directory opened read-only: its close loses nothing
	case !same:
		releaseLease(st.src.lease)
		_ = st.root.Close()
		st.root, st.src.lease, st.pending = root, lease, pending
	}
	return err
}

// SaveTo writes the keys that f holds to w, as the text of a key file, for a person who cannot
// get the key back into its place before the app stops (PutBack): the output of a command on
// the server, which needs no room in the container. Saved at f's path while the app is
// stopped, at 0600 and owned by its user, that text opens everything. It is the key to all
// that is stored: give w to nobody who could not read the key file, never to a page or a call
// of an API, and log that it was asked for. f does not change. It answers ErrNoKey where f
// holds no key, and w's own error.
func (f *KeyFile) SaveTo(w io.Writer) error {
	if f == nil || f.st == nil {
		return ErrNoKey
	}
	held := f.st.src.load()
	if held == nil {
		return ErrNoKey
	}
	_, err := w.Write(encodeKeyFile(held))
	return err
}

// stays refuses a folder that goes with the container, for a key that is not there yet. What
// is there is not shut away, and where nobody can tell, nothing is refused.
func (f *KeyFile) stays() error {
	dir := filepath.Dir(f.path)
	err := checkMounted(dir)
	if !errors.Is(err, filesafe.ErrNotMounted) {
		return nil
	}
	if _, lerr := lstatPath(f.path); !noDir(lerr) {
		return nil
	}
	return keyDirAt(dir).err(nil, "", err)
}
