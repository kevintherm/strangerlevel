package game

import (
	"testing"
	"time"

	"app/domain/chat"
)

var t0 = time.Date(2026, 12, 14, 20, 0, 0, 0, time.UTC)

func zero(int) int { return 0 }

// started is a match of kind k past its count-in, asked for by seat 0.
func started(t *testing.T, k Kind) *Match {
	t.Helper()
	m := Start(k, 0, t0, zero)
	if m.Tick(t0.Add(time.Second)) {
		t.Fatal("the count-in ended early")
	}
	if !m.Tick(t0.Add(CountIn)) || m.Phase != Playing {
		t.Fatalf("after the count-in: %+v", m)
	}

	return m
}

func TestDoodleDuelGivesTheGuesserPointsForSpeedAndTheDrawerHalf(t *testing.T) {
	m := started(t, Doodle)
	now := t0.Add(CountIn)
	if m.Drawer() != 0 || m.Word().ID != Words[0].ID {
		t.Fatalf("round 1: drawer %d, word %+v", m.Drawer(), m.Word())
	}
	if m.Guess(0, "kucing", now) != GuessInvalid {
		t.Fatal("the drawer guessed their own word")
	}
	if m.Guess(1, "kucink", now) != GuessWrong || !m.Guesses()[0].Close {
		t.Fatalf("a near miss: %+v", m.Guesses())
	}
	if m.Guess(1, " Cat ", now.Add(20*time.Second)) != GuessRight {
		t.Fatal("the English name didn't count")
	}
	if m.Points != [2]int{30, 60} || m.Phase != Pause {
		t.Fatalf("after a guess with 40 s left: %v, %s", m.Points, m.Phase)
	}
}

func TestDoodleDuelRunsFourRoundsTakingTurns(t *testing.T) {
	m := started(t, Doodle)
	now := t0.Add(CountIn)
	drawers := []chat.Seat{}
	for m.Phase != Over {
		if m.Phase == Playing {
			drawers = append(drawers, m.Drawer())
		}
		now = m.Until
		m.Tick(now)
	}
	if len(drawers) != DoodleRounds || drawers[0] != 0 || drawers[1] != 1 || drawers[2] != 0 {
		t.Fatalf("drawers: %v", drawers)
	}
	if m.Winner != Tie {
		t.Fatalf("no one guessed anything, winner %d", m.Winner)
	}
}

func TestTheHintShowsTheFirstLetterAtHalfTime(t *testing.T) {
	m := started(t, Doodle)
	if id, en := m.Hint(t0.Add(CountIn)); id != "______" || en != "___" {
		t.Fatalf("hint at the start: %q %q", id, en)
	}
	if id, _ := m.Hint(t0.Add(CountIn + DrawTime/2)); id != "k_____" {
		t.Fatalf("hint at half time: %q", id)
	}
}

func TestWordChainChecksEachWord(t *testing.T) {
	m := started(t, Chain)
	now := t0.Add(CountIn)
	if m.Letter() != 'a' || m.Turn() != 0 {
		t.Fatalf("start: letter %c, turn %d", m.Letter(), m.Turn())
	}
	cases := []struct {
		from chat.Seat
		word string
		want WordResult
	}{
		{1, "anak", WordInvalid},
		{0, "buku", WordLetter},
		{0, "aa", WordShort},
		{0, "abcde", WordUnknown},
		{0, "Anak", WordOK},
		{1, "kucing", WordOK},
		{0, "gajah", WordOK},
		{1, "hujan", WordOK},
		{0, "nanas", WordOK},
		{1, "sapi", WordOK},
		{0, "ikan", WordOK},
		{1, "nanas", WordUsed},
	}
	for _, c := range cases {
		if got := m.Play(c.from, c.word, now); got != c.want {
			t.Fatalf("%d plays %q: %q, want %q", c.from, c.word, got, c.want)
		}
	}
	if m.Points != [2]int{4, 3} {
		t.Fatalf("points: %v", m.Points)
	}
}

func TestWordChainTimeoutsCostLives(t *testing.T) {
	m := started(t, Chain)
	for m.Phase != Over {
		m.Tick(m.Until)
	}
	// Seat 0 started, so its third timeout comes first.
	if m.Winner != 1 || m.Lives(0) != 0 || m.Lives(1) != 1 {
		t.Fatalf("winner %d, lives %d %d", m.Winner, m.Lives(0), m.Lives(1))
	}
}

func TestQuittingLosesAndRematchNeedsBoth(t *testing.T) {
	m := started(t, Chain)
	if !m.Quit(1) || m.Winner != 0 || m.Phase != Over {
		t.Fatalf("after a quit: %+v", m)
	}
	if m.WantRematch(0) || !m.WantRematch(1) {
		t.Fatal("rematch should need both")
	}
}

func TestRecordKeepsWinsAndStreaks(t *testing.T) {
	var r Record
	for _, w := range []int{0, 0, 1, 1, 1, Tie, 0} {
		r.Add(Chain, w)
	}
	r.Add(Doodle, 1)
	if r.Wins != [2]int{3, 4} || r.Each[Chain] != [2]int{3, 3} || r.Each[Doodle] != [2]int{0, 1} || r.StreakOf(1) != 1 || r.StreakOf(0) != 0 {
		t.Fatalf("record: %+v", r)
	}
}

func TestTurnsGetShorter(t *testing.T) {
	if TurnTime(0) != 10*time.Second || TurnTime(60) != 5*time.Second {
		t.Fatal("turn times")
	}
}

func TestExpandedDictionariesWorkPerLanguage(t *testing.T) {
	for _, w := range []string{"ada", "anda", "anggur", "alpukat", "apotek", "antre", "aneka", "dokter", "dompet", "kamar", "santai"} {
		if !KnownIn(LangID, w) {
			t.Fatalf("expected %q in Indonesian dictionary", w)
		}
	}
	if len(dictID) < 30_000 {
		t.Fatalf("ID dictionary has %d words, want >= 30000", len(dictID))
	}
	for _, w := range []string{"apple", "apples", "elephant", "colour", "color", "played", "playing", "music", "water", "friend"} {
		if !KnownIn(LangEN, w) {
			t.Fatalf("expected %q in English dictionary", w)
		}
	}
	if len(dictEN) < 90_000 {
		t.Fatalf("EN dictionary has %d words, want >= 90000", len(dictEN))
	}
	if KnownIn(LangEN, "makan") || KnownIn(LangID, "elephant") {
		t.Fatalf("dictionaries should stay separated by language")
	}
	for _, w := range wordleAnswersEN {
		if !KnownIn(LangEN, w) || len(w) != WordleLen {
			t.Fatalf("invalid EN wordle answer %q", w)
		}
	}

	now := time.Now()
	m := StartLang(Wordle, 0, LangEN, now, func(int) int { return 0 })
	m.Tick(now.Add(CountIn))
	if m.WordleSecret() != wordleAnswersEN[0] {
		t.Fatalf("got secret %q, want %q", m.WordleSecret(), wordleAnswersEN[0])
	}
	if res := m.WordleGuess(0, "makan", now.Add(4*time.Second)); res != WordUnknown {
		t.Fatalf("Indonesian word in EN wordle got %q", res)
	}
	if res := m.WordleGuess(0, wordleAnswersEN[0], now.Add(5*time.Second)); res != WordOK || m.Winner != 0 {
		t.Fatalf("solving EN wordle got res=%q winner=%d", res, m.Winner)
	}
}
