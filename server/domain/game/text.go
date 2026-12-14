package game

import (
	"strings"
	"unicode"
)

// Word is something to draw, named in both languages. A guess in either
// language, or one of the other names, is right.
type Word struct {
	ID  string
	EN  string
	Alt []string
}

// Is reports whether the normalized guess g names w.
func (w Word) Is(g string) bool {
	for _, n := range w.names() {
		if g == n {
			return true
		}
	}

	return false
}

// Near reports whether g is one or two letters off a name of w.
func (w Word) Near(g string) bool {
	for _, n := range w.names() {
		allowed := 1
		if len(n) > 6 {
			allowed = 2
		}
		if distance(g, n) <= allowed {
			return true
		}
	}

	return false
}

func (w Word) names() []string { return append([]string{w.ID, w.EN}, w.Alt...) }

// Normalize lowercases s, keeps letters and single spaces, and trims it.
func Normalize(s string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case unicode.IsLetter(r):
			if space && b.Len() > 0 {
				b.WriteRune(' ')
			}
			b.WriteRune(r)
			space = false
		case unicode.IsSpace(r) || r == '-':
			space = true
		}
	}

	return b.String()
}

// distance is the Levenshtein distance between a and b, in runes.
func distance(a, b string) int {
	x, y := []rune(a), []rune(b)
	prev := make([]int, len(y)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(x); i++ {
		cur := make([]int, len(y)+1)
		cur[0] = i
		for j := 1; j <= len(y); j++ {
			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}

	return prev[len(y)]
}
