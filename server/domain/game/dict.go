package game

import (
	_ "embed"
	"strings"
	"sync"
)

// Lang is the word-game and matchmaking pool language: Indonesian ("id") or
// Global English ("en").
type Lang string

const (
	LangID Lang = "id"
	LangEN Lang = "en"
)

// ParseLang normalizes a language code. Empty or unknown defaults to LangID so
// callers that omit lang stay compatible; "en" selects Global English.
func ParseLang(s string) Lang {
	if s == string(LangEN) {
		return LangEN
	}

	return LangID
}

// kata.txt is the Indonesian word list (~40,700 lemmas; hunspell-id LGPL-3.0,
// see LICENSE-kata.txt).
//
//go:embed kata.txt
var kata string

// words_en.txt is the English word list (~100,000 words; LibreOffice SCOWL
// en_US + en_GB, see LICENSE-words-en.txt).
//
//go:embed words_en.txt
var wordsEN string

var (
	dictID   map[string]bool
	dictEN   map[string]bool
	dictOnce sync.Once
)

func loadDicts() {
	dictOnce.Do(func() {
		dictID = map[string]bool{}
		for _, k := range strings.Fields(kata) {
			dictID[k] = true
		}
		dictEN = map[string]bool{}
		for _, k := range strings.Fields(wordsEN) {
			dictEN[k] = true
		}
	})
}

// Known reports whether the normalized word w is in the Indonesian word list.
func Known(w string) bool {
	return KnownIn(LangID, w)
}

// KnownIn reports whether the normalized word w is in lang's word list.
func KnownIn(lang Lang, w string) bool {
	loadDicts()
	if lang == LangEN {
		return dictEN[w]
	}

	return dictID[w]
}

func wordleAnswersFor(lang Lang) []string {
	if lang == LangEN {
		return wordleAnswersEN
	}

	return wordleAnswers
}
