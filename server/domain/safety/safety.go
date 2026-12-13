// Package safety holds the rules for blocks, reports and bans. AGENTS.md §2
// "Safety and law" is the source of these numbers; change both together.
package safety

import "time"

// Reasons a person can pick when reporting someone.
const (
	Spam   = "spam"   // spam or selling
	Abuse  = "abuse"  // rude or threatening
	Sexual = "sexual" // sexual content
	Minor  = "minor"  // seems under 18
	Other  = "other"
)

const (
	// BanAfter reports from different devices within BanWindow ban a device.
	BanAfter  = 3
	BanWindow = 24 * time.Hour
	BanFor    = 30 * 24 * time.Hour

	// KeepReports is how long a report and its messages are kept.
	KeepReports = 30 * 24 * time.Hour
)

// ValidReason reports whether reason is one a person can pick.
func ValidReason(reason string) bool {
	switch reason {
	case Spam, Abuse, Sexual, Minor, Other:
		return true
	}

	return false
}

// ShouldBan reports whether this many different reporters within BanWindow
// are enough to ban the device they reported.
func ShouldBan(reporters int) bool {
	return reporters >= BanAfter
}
