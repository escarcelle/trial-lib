package httpserver_test

import (
	"testing"

	"github.com/escarcelle/trial-lib/core/slogx/lognames"
)

func TestLogNames(t *testing.T) { lognames.Check(t, ".", "docs/logs.md") }
