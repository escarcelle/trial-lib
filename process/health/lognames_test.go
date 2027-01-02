package health_test

import (
	"testing"

	"go.escarcelle.dev/trial-lib/core/slogx/lognames"
)

func TestLogNames(t *testing.T) {
	lognames.Check(t, ".", "docs/status.md", "docs/conditions.md", "docs/file-marker.md")
}
