package safety

import (
	"regexp"
	"strings"
)

var (
	linkScheme = regexp.MustCompile(`(?i)(?:^|[\s(])(?:https?://|www\.)\S+`)
	linkDomain = regexp.MustCompile(`(?i)(?:^|[\s(])(?:[a-z0-9-]+\.)+(?:com|net|org|id|co|io|me|ly|gg|xyz|app|site|link|shop|online|store|tv|cc|to|be|in|my|sg|uk|us|de|info|biz|live|vip|click|pro)(?:/\S*|\b)`)
	phoneRun   = regexp.MustCompile(`\+?\d[\d\s\-().]{7,}\d`)
	handleRef  = regexp.MustCompile(`(?:^|[\s(,;:])@[a-zA-Z0-9_][a-zA-Z0-9_.]{1,30}\b`)
	genderAsk  = regexp.MustCompile(
		`(?i)\b(?:m\s*(?:or|/)\s*f|f\s*(?:or|/)\s*m|male\s*(?:or|/)\s*female|female\s*(?:or|/)\s*male|` +
			`boy\s*(?:or|/)\s*girl|girl\s*(?:or|/)\s*boy|guy\s*(?:or|/)\s*girl|a/?s/?l|` +
			`cowok?\s*(?:atau|apa|/)\s*cewek?|cewek?\s*(?:atau|apa|/)\s*cowok?|` +
			`c(?:o|wo)\s*(?:atau|apa|/)\s*c(?:w|we)|c(?:w|we)\s*(?:atau|apa|/)\s*c(?:o|wo)|` +
			`lk\s*/\s*pr|pr\s*/\s*lk)\b`,
	)
	genderBare = regexp.MustCompile(`(?i)^(?:m|f|asl|cowok?|cewek?|cwo|cwe)\s*\?+$`)
)

// Filtered reports whether a pre-encryption message should be held back
// (links, phone numbers, @usernames, or "m or f" / ASL prompts).
func Filtered(text string) bool {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return false
	}
	if linkScheme.MatchString(trimmed) || linkDomain.MatchString(trimmed) {
		return true
	}
	if hasPhone(trimmed) || handleRef.MatchString(trimmed) {
		return true
	}

	return genderAsk.MatchString(trimmed) || genderBare.MatchString(trimmed)
}

func hasPhone(s string) bool {
	for _, match := range phoneRun.FindAllString(s, -1) {
		digits := 0
		for i := range len(match) {
			if match[i] >= '0' && match[i] <= '9' {
				digits++
			}
		}
		if digits >= 9 {
			return true
		}
		if digits >= 8 && (strings.HasPrefix(match, "+") || strings.HasPrefix(match, "08") || strings.HasPrefix(match, "628")) {
			return true
		}
	}

	return false
}
