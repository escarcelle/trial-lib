package greeting

import "testing"

func TestFarewellOne(t *testing.T) {
	if got := Farewell("Ada"); got != "Goodbye, Ada!" {
		t.Errorf("Farewell = %q", got)
	}
}
