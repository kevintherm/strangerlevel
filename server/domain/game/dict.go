package game

import (
	_ "embed"
	"strings"
	"sync"
)

// kata.txt is the Word Chain word list: common Indonesian root words,
// written for this app. Words with affixes aren't in it, so the game asks
// for kata dasar.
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
