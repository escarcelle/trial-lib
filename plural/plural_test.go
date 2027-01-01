package plural

import "testing"

func TestOf(t *testing.T) {
	if one, two := Of(1, "day"), Of(2, "day"); one != "day" || two != "days" {
		t.Errorf("Of = %q, %q; want day, days", one, two)
	}
}

func TestBoth(t *testing.T) {
	if got := Both("cat"); got != "both cats" {
		t.Errorf("Both(cat) = %q", got)
	}
}

func TestAll(t *testing.T) {
	if got := All("owl"); got != "all owls" {
		t.Errorf("All(owl) = %q, want %q", got, "all owls")
	}
}
