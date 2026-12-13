package chat

// ValidReply reports whether a new message may quote message re, given the
// last message number so far. Zero is no quote. The quoted message may have
// been forgotten since: each phone draws the quote from its own copy.
func ValidReply(re, last int) bool {
	return re >= 0 && re <= last
}

// Quote marks message seq as a reply to message re, and returns it.
func (l *Log) Quote(seq, re int) Entry {
	for i := range l.entries {
		if l.entries[i].Seq == seq {
			l.entries[i].Re = re
			return l.entries[i]
		}
	}

	return Entry{}
}
