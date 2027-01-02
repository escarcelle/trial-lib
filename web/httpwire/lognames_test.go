package httpwire_test

import (
	"testing"

	"go.escarcelle.dev/trial-lib/core/slogx/lognames"
)

// Each log line has a name, and each name stands on the page.
func TestLogNames(t *testing.T) { lognames.Check(t, ".", "docs/logs.md") }
