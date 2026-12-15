package game

import (
	_ "embed"
	"strings"
	"sync"
)

// kata.txt is the Word Chain / Wordle Duel Indonesian word list (~40,700
// lemmas), combining the app's list with hunspell-id (LGPL-3.0, see
// LICENSE-kata.txt).
//
//go:embed kata.txt
var kata string

var (
	dict     map[string]bool
	dictOnce sync.Once
)

// Known reports whether the normalized word w is in the word list.
func Known(w string) bool {
	dictOnce.Do(func() {
		dict = map[string]bool{}
		for _, k := range strings.Fields(kata) {
			dict[k] = true
		}
	})

	return dict[w]
}
