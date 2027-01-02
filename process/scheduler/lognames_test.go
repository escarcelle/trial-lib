package scheduler_test

import (
	"testing"

	"go.escarcelle.dev/trial-lib/core/slogx/lognames"
)

func TestLogNames(t *testing.T) {
	lognames.Check(t, ".", "docs/coordination.md", "docs/scheduling.md", "docs/trigger.md")
}
