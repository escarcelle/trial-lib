package sealed

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Whoever has put the wrong file back learns what is wrong with it. The words are those of
// go/health's key_file_gone.
func TestGoneReason(t *testing.T) {
	type look struct {
		user bool // needs that the tests are not run by root
		do   func(t *testing.T, dir, file string) error
	}
	for want, looks := range map[string]map[string]look{
		"": {"in its place": {do: func(*testing.T, string, string) error { return nil }}},
		"missing": {
			"no file":   {do: func(_ *testing.T, _, file string) error { return os.Remove(file) }},
			"no folder": {do: func(_ *testing.T, dir, _ string) error { return os.Rename(dir, dir+".away") }},
			"a file where the folder was": {do: func(_ *testing.T, dir, _ string) error {
				return errors.Join(os.Rename(dir, dir+".away"), os.WriteFile(dir, nil, 0o600))
			}},
		},
		"another_key": {"another installation's": {do: func(t *testing.T, _, file string) error {
			return errors.Join(os.Remove(file), os.WriteFile(file, []byte(keyFileText(t, "one key")), 0o600))
		}}},
		"damaged": {"an empty file": {do: func(_ *testing.T, _, file string) error {
			return errors.Join(os.Remove(file), os.WriteFile(file, nil, 0o600))
		}}},
		"wrong_owner": {"a copy that root made": {do: func(t *testing.T, _, file string) error {
			b, err := os.ReadFile(file)
			stubGeteuid(t, os.Geteuid()+1)
			return errors.Join(err, os.Remove(file), os.WriteFile(file, b, 0o600))
		}}},
		"no_access": {"a folder nobody may enter": {user: true, do: func(t *testing.T, dir, _ string) error {
			t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
			return os.Chmod(dir, 0)
		}}},
		"other": {"a folder in its place": {do: func(_ *testing.T, _, file string) error {
			return errors.Join(os.Remove(file), os.Mkdir(file, 0o700))
		}}},
	} {
		for name, l := range looks {
			t.Run(name, func(t *testing.T) {
				if l.user && os.Geteuid() == 0 {
					t.Skip("root may enter every folder")
				}
				f, dir, _, _ := madeKey(t)
				must(t, l.do(t, dir, filepath.Join(dir, "sealing.key")))
				err := f.InPlace(t.Context())
				if got := GoneReason(err); got != want {
					t.Errorf("GoneReason(%v) = %q, want %q", err, got, want)
				}
			})
		}
	}
	over, cancel := context.WithDeadline(t.Context(), time.Now())
	defer cancel()
	for want, err := range map[string]error{
		"no_answer": fmt.Errorf("the look: %w", over.Err()),
		"no_answer of a folder made anew on its server": keyFileAt("x").err(ErrKeyFileGone, "", syscall.ESTALE),
		"other": keyFileAt("x").err(ErrKeyFileGone, "put back, and the disk has not confirmed it", errUnconfirmed),
	} {
		want, _, _ = strings.Cut(want, " ")
		if got := GoneReason(err); got != want {
			t.Errorf("GoneReason(%v) = %q, want %q", err, got, want)
		}
	}
}
