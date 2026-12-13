package mood_test

import (
	"testing"
	"time"

	"app/domain/mood"
)

func TestMoods(t *testing.T) {
	if m, ok := mood.Parse(""); !ok || m != mood.Any {
		t.Errorf("an empty mood is %q, %v", m, ok)
	}
	if _, ok := mood.Parse("angry"); ok {
		t.Error("an unknown mood parsed")
	}
	cases := []struct {
		a, b   mood.Mood
		waited time.Duration
		fits   bool
	}{
		{mood.Deep, mood.Deep, 0, true},
		{mood.Any, mood.Vent, 0, true},
		{mood.Flirt, mood.Any, 0, true},
		{mood.Chill, mood.Deep, 9 * time.Second, false},
		{mood.Chill, mood.Deep, mood.Patience, true},
	}
	for _, c := range cases {
		if got := mood.Fits(c.a, c.b, c.waited, mood.Patience); got != c.fits {
			t.Errorf("Fits(%s, %s, %s) = %v", c.a, c.b, c.waited, got)
		}
	}
}
