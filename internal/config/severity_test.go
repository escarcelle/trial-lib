package config_test

import (
	"testing"

	"go.escarcelle.dev/potence/internal/config"
	"go.escarcelle.dev/potence/internal/vocab"
)

// The severity a resolution sets for a code is its key for the code, then its
// key for the code's family, and nothing when it names neither.
func TestResolved_SeverityPrefersTheCodeOverItsFamily(t *testing.T) {
	t.Parallel()

	resolved, err := config.Resolve(fromRepository(`{"target": {"kind": "library"}, "severity": {"PT9005": "warn", "PT14": "allow", "PT10": "warn", "PT1002": "deny"}}`))
	if err != nil {
		t.Fatalf("Setup: Resolve() = %v", err)
	}
	for _, tc := range []struct {
		code  string
		want  vocab.Severity
		named bool
	}{
		{code: "PT9005", want: vocab.Warn, named: true},
		{code: "PT1401", want: vocab.Allow, named: true},
		{code: "PT1002", want: vocab.Deny, named: true},
		{code: "PT1001", want: vocab.Warn, named: true},
		{code: "PT1501"},
	} {
		got, named := resolved.Severity(tc.code)
		if got != tc.want || named != tc.named {
			t.Errorf("Severity(%q) = %q, %t, want %q, %t", tc.code, got, named, tc.want, tc.named)
		}
	}
}
