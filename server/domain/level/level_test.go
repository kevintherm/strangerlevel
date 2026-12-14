package level_test

import (
	"testing"

	"app/domain/level"
)

func TestEachLevelUnlocksOnlyItsFeatures(t *testing.T) {
	cases := []struct {
		at      level.Level
		allowed []level.Feature
		locked  []level.Feature
	}{
		{level.Strangers, []level.Feature{level.Text, level.Reactions}, []level.Feature{level.Voice, level.Games, level.Video}},
		{level.Acquaintances, []level.Feature{level.Text, level.Voice}, []level.Feature{level.Games, level.Video}},
		{level.Friends, []level.Feature{level.Voice, level.Games}, []level.Feature{level.Video}},
		{level.Close, []level.Feature{level.Text, level.Voice, level.Games, level.Video}, nil},
	}

	for _, tc := range cases {
		for _, f := range tc.allowed {
			if !tc.at.Allows(f) {
				t.Errorf("level %d should allow %s", tc.at, f)
			}
		}
		for _, f := range tc.locked {
			if tc.at.Allows(f) {
				t.Errorf("level %d should not allow %s", tc.at, f)
			}
		}
	}
}

func TestUnknownFeaturesStayLocked(t *testing.T) {
	if level.Max.Allows("teleport") {
		t.Error("an unknown feature must never be allowed")
	}
}

func TestValid(t *testing.T) {
	for _, l := range []level.Level{0, 5, -1} {
		if l.Valid() {
			t.Errorf("level %d should be invalid", l)
		}
	}
	if !level.Strangers.Valid() || !level.Max.Valid() {
		t.Error("levels 1 to 4 should be valid")
	}
}

func TestForUsesTheThresholds(t *testing.T) {
	cases := map[int]level.Level{
		0: level.Strangers, 11: level.Strangers,
		12: level.Acquaintances, 39: level.Acquaintances,
		40: level.Friends, 99: level.Friends,
		100: level.Close, 5000: level.Close,
	}
	for turns, want := range cases {
		if got := level.For(turns); got != want {
			t.Errorf("For(%d) = %d, want %d", turns, got, want)
		}
	}
}

func TestMilestones(t *testing.T) {
	cases := []struct {
		before, after int
		want          string
	}{
		{0, 1, ""},
		{5, 6, level.MilestoneHalf}, // halfway to 12
		{6, 7, ""},
		{11, 12, level.MilestoneLevel},
		{25, 26, level.MilestoneHalf}, // halfway from 12 to 40
		{99, 100, level.MilestoneLevel},
		{100, 101, ""},
		{149, 150, level.MilestoneMark}, // every 50 turns past Lv 4
		{150, 151, ""},
		{199, 200, level.MilestoneMark},
	}
	for _, tc := range cases {
		if got := level.Milestone(tc.before, tc.after); got != tc.want {
			t.Errorf("Milestone(%d, %d) = %q, want %q", tc.before, tc.after, got, tc.want)
		}
	}
}
