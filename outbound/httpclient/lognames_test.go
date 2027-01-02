package httpclient_test

import (
	"testing"

	"go.escarcelle.dev/trial-lib/core/slogx/lognames"
)

func TestLogNames(t *testing.T) { lognames.Check(t, ".", "docs/retries.md") }
