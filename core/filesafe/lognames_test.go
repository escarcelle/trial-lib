package filesafe_test

import (
	"testing"

	"go.escarcelle.dev/core/slogx/lognames"
)

func TestLogNames(t *testing.T) { lognames.Check(t, ".", "docs/logs.md") }
