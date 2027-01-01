package greeting

import "testing"

func TestFarewellAll(t *testing.T) {
	if got := FarewellAll("owl"); got != "Goodbye, all owls!" {
		t.Errorf("FarewellAll(owl) = %q, want %q", got, "Goodbye, all owls!")
	}
}
