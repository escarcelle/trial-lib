package sqlitestore

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/escarcelle/trial-lib/core/filesafe"
	"github.com/escarcelle/trial-lib/core/sealed"
)

// heldName lies beside the live files, for a command that runs beside the app: it must not open the
// store, and has to know whether a stop would lose the key. The name of a key is no secret.
const heldName = "keys-held.json"

type heldKeys struct {
	IDs []string `json:"ids"`
}

// noteHeld keeps which keys of the store the app has in memory. sure is for a key that it goes on
// with. Else names are kept only where nothing is yet: no look at another file may take out a key
// that the app has.
func (s *Set) noteHeld(ctx context.Context, names []string, sure bool) {
	s.holding.Lock()
	defer s.holding.Unlock()
	s.mu.Lock()
	closing := s.closing
	s.mu.Unlock()
	if closing { // the note goes with the store
		return
	}
	if s.holds != nil && (!sure || slices.Equal(*s.holds, names)) {
		return
	}
	s.forgetHeld() // when the new one cannot be written, nobody may go by the old one
	s.holds = nil
	text, err := json.Marshal(heldKeys{append([]string{}, names...)}) // none is [], and null is no answer
	if err == nil {
		_, err = filesafe.WriteFile(ctx, s.in(heldName), text)
	}
	if err != nil {
		s.c.log().Warn("sqlitestore.key.not_noted", "error", plain(err))
		return
	}
	s.holds = &names
}

// forgetHeld takes out what the app before this one has noted.
func (s *Set) forgetHeld() {
	if err := os.Remove(s.in(heldName)); err != nil && !absent(err) {
		s.c.log().Warn("sqlitestore.key.not_noted", "error", plain(err))
	}
}

func held(c *Config) ([]string, error) {
	text, err := os.ReadFile(filepath.Join(c.Dir, heldName))
	if err != nil {
		return nil, plain(err)
	}
	var all heldKeys
	if err = json.Unmarshal(text, &all); err == nil && all.IDs == nil {
		err = errors.New("sqlitestore: the note of the keys names none")
	}
	return all.IDs, err
}

// StopLosesKey is for a command beside the running app. It says that the app has a key of the store
// that the key file lacks, so that a stop of the app would lose it. inFile is what
// [sealed.OpenKeyFileReadOnly] has returned, also nil after an error. While a key is changed there
// are two, and the file has to have both. An error says that nobody knows: the app has not called
// [Set.CheckKey] since it has started. It opens no store.
func StopLosesKey(c Config, inFile *sealed.Opener) (bool, error) {
	has, err := held(&c)
	if err != nil {
		return false, err
	}
	there := keyNames(inFile)
	return slices.ContainsFunc(has, func(id string) bool { return !slices.Contains(there, id) }), nil
}
