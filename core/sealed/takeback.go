package sealed

import (
	"context"
	"errors"
	"fmt"
)

// FoundKeyReason says why [KeyFile.TakeBack] does not take the key of a found file.
type FoundKeyReason string

const (
	// FoundKeyInUse is the key that the app seals under now: there is nothing to do.
	FoundKeyInUse FoundKeyReason = "key_in_use"
	// FoundKeyTwoKeys is a found file that is itself half way through a key change. One of
	// its two keys would be left out.
	FoundKeyTwoKeys FoundKeyReason = "two_keys_in_file"
	// FoundKeyRotationOpen is a key file whose own last change is not over, so that its
	// previous key is still needed. Run rotate-key and then RetireKey.
	FoundKeyRotationOpen FoundKeyReason = "rotation_unfinished"
)

// String returns the reason as a log line and a command show it.
func (r FoundKeyReason) String() string { return string(r) }

// FoundKeyError is [KeyFile.TakeBack]'s answer where the found file can be read and its key is
// not taken.
type FoundKeyError struct{ Reason FoundKeyReason }

func (e *FoundKeyError) Error() string {
	return "sealed: the key of the found file was not taken back: " + string(e.Reason)
}

// TakeBack is for a key file that turns up again after the app was given a new key. It keeps
// the key of the file at path, an absolute path, as f's previous key, so that what f's Sealer
// sealed with it opens again at once, beside what the new key has sealed. From then on it is a key change half
// way: RunRotateKey seals the old values anew, and RetireKey lets the found key go. The found
// file is only read, and refused as OpenKeyFileReadOnly refuses one. Where it can be read and
// its key is not taken, the answer is a [*FoundKeyError]. In both cases nothing has changed.
// It answers nil once the key is kept, also when it was before. Until rotate-key has begun,
// another found file takes the place of the one before, for a person who took the wrong one
// first. After ErrNotDurable call it again with the same file.
func (f *KeyFile) TakeBack(ctx context.Context, path string) error {
	if f == nil || f.path == "" {
		return errNoPath
	}
	found, b, err := readKeyFile(ctx, path, f.st.log)
	if err != nil {
		return err
	}
	f.st.opMu.Lock()
	defer f.st.opMu.Unlock()
	live, old := f.Sealer().KeyIDs(), found.keys[0].id
	switch {
	case live.Current == "":
		return ErrNoKey
	case found.n == 2:
		return &FoundKeyError{FoundKeyTwoKeys}
	case live.Current == old:
		return &FoundKeyError{FoundKeyInUse}
	case live.Previous == old:
		return nil
	}
	if err := f.keepFound(ctx, live, old, b.data); err != nil {
		return err
	}
	if err := f.rewrite(ctx, opTakeBack, func(r *ring) (*ring, error) {
		return &ring{keys: [2]ringKey{r.keys[0], found.keys[0]}, n: 2}, nil
	}); err != nil {
		return err
	}
	if f.Sealer().KeyIDs().Previous != old { // it ended the call before, for another found file
		return &FoundKeyError{FoundKeyRotationOpen}
	}
	return nil
}

// keepFound puts data, a file that holds the key old alone, where rotate-key looks for the key
// file from before a change (adopt). It comes before the change, so that a stop in between
// leaves a copy too many and never a change that rotate-key cannot take up. A previous key that
// live has by now goes only where such a copy of it is, and no change needs it.
func (f *KeyFile) keepFound(ctx context.Context, live KeyIDs, old string, data []byte) error {
	d, err := f.openRotationDir(true)
	if err != nil {
		return err
	}
	defer d.Close()
	rec, recorded, err := d.readRecord(ctx)
	switch {
	case errors.Is(err, errRecordFormat):
		return fmt.Errorf("%w: %w", ErrRotationUnknown, err)
	case err != nil:
		return err
	case recorded && rec.state != stateDone && rec.about(live):
		return &FoundKeyError{FoundKeyRotationOpen}
	}
	if live.Previous != "" {
		stays, err2 := d.keeps(ctx, live.Previous)
		if err2 != nil {
			return err2
		}
		if !stays {
			return &FoundKeyError{FoundKeyRotationOpen}
		}
	}
	kept, err := d.keeps(ctx, old)
	if err == nil && !kept {
		err = d.takeCopy(ctx, beforePrefix+old, data, KeyIDs{Current: old})
	}
	return err
}

// keeps reports whether d has the copy of a key file with the key id alone, and has the disk
// confirm it: a write that failed can have left the copy there.
func (d *rotationDir) keeps(ctx context.Context, id string) (bool, error) {
	name := beforePrefix + id
	kept, err := d.checkCopy(ctx, name, KeyIDs{Current: id}, nil)
	if err != nil || !kept {
		return false, err
	}
	if err := syncFound(d.root, name); err != nil {
		return false, d.at(name).err(ErrNotDurable, "", err)
	}
	return true, nil
}
