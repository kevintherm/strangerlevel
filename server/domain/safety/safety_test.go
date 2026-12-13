package safety

import "testing"

func TestOnlyTheListedReasonsAreValid(t *testing.T) {
	for _, r := range []string{Spam, Abuse, Sexual, Minor, Other} {
		if !ValidReason(r) {
			t.Errorf("%q should be valid", r)
		}
	}
	for _, r := range []string{"", "SPAM", "boring"} {
		if ValidReason(r) {
			t.Errorf("%q should be refused", r)
		}
	}
}

func TestThreeReportersBan(t *testing.T) {
	if ShouldBan(2) {
		t.Error("two reporters must not ban")
	}
	if !ShouldBan(3) {
		t.Error("three reporters must ban")
	}
}
