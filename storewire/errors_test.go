package storewire_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/escarcelle/trial-lib/core/errcode"
	"github.com/escarcelle/trial-lib/sqlitestore"
	"github.com/escarcelle/trial-lib/storewire"
	"github.com/escarcelle/trial-lib/web/httpwire/httpwiretest"
)

// The owner is held to the source of the sqlitestore this module requires, so a
// new error there fails here.
func TestEveryErrorOfTheStoreHasAnAnswer(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "go", "list", "-m", "-f", "{{.Dir}}", "github.com/escarcelle/trial-lib/sqlitestore")
	cmd.Env = append(os.Environ(), "GOWORK=off")
	dir, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(strings.TrimSpace(string(dir)))
	httpwiretest.Sentinels(t, storewire.Owner())
}

// A save nobody knows of carries the error that led to it, and is never said to
// have done nothing.
func TestAnUnknownSaveIsNeverCalledUndone(t *testing.T) {
	for _, cause := range []error{sqlitestore.ErrFull, sqlitestore.ErrBusy, sqlitestore.ErrDisk, sqlitestore.ErrDamaged, sqlitestore.ErrClosed} {
		err := fmt.Errorf("%w: %w", sqlitestore.ErrUnknown, cause)
		var got errcode.Code
		for _, c := range storewire.Owner().Codes {
			if errors.Is(err, c.Err) {
				got = c.Code
				break
			}
		}
		if got != "outcome_unknown" {
			t.Errorf("%v answers %s, want outcome_unknown", err, got)
		}
	}
}
