package account_test

import (
	"testing"

	"go.escarcelle.dev/access"
	"go.escarcelle.dev/access/accesstest"
	"go.escarcelle.dev/access/account"
)

func TestAuthStoreOfNilIsRefused(t *testing.T) {
	t.Parallel()
	var typed *accesstest.MemStore
	for name, s := range map[string]account.Store{"nil": nil, "a nil pointer": typed} {
		if a, err := access.New(account.AuthStore(s), access.Config{}); err == nil || a != nil {
			t.Errorf("access.New over AuthStore of %s = (%v, %v), want it refused", name, a, err)
		}
	}
}
