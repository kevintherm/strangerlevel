package realtime

import (
	"crypto/sha256"
	"encoding/hex"
)

// Message is every frame on the socket, both ways. The web app's
// web/src/lib/realtime/protocol.ts mirrors this file; change them together.
type Message struct {
	Type      string  `json:"t"`
	Device    string  `json:"device,omitempty"`
	ID        string  `json:"id,omitempty"`        // the sender's own ID for a message
	Room      string  `json:"room,omitempty"`      // random ID for this chat, sent in room
	Key       string  `json:"key,omitempty"`       // base64 uncompressed P-256 public key
	Text      string  `json:"text,omitempty"`      // plaintext message (first chat.Plain messages)
	Cipher    string  `json:"cipher,omitempty"`    // base64 AES-GCM ciphertext after chat.Plain
	IV        string  `json:"iv,omitempty"`        // base64 12-byte AES-GCM nonce
	Len       int     `json:"len,omitempty"`       // trimmed rune length of an encrypted message
	Ms        int     `json:"ms,omitempty"`        // a voice note's length; cipher is its audio
	Seq       int     `json:"seq,omitempty"`       // a message's number in its room
	After     int     `json:"after,omitempty"`     // resume: the last seq the phone has; room, offer: the message the ask came after
	From      string  `json:"from,omitempty"`      // "me" or "them"
	At        int64   `json:"at,omitempty"`        // Unix milliseconds
	Level     int     `json:"level,omitempty"`     // the room's level
	Turns     int     `json:"turns,omitempty"`     // counted turns so far
	Next      int     `json:"next,omitempty"`      // turns that reach the next level
	Country   string  `json:"country,omitempty"`   // the partner's country code
	Until     int64   `json:"until,omitempty"`     // the partner's seat is held until
	Reason    string  `json:"reason,omitempty"`    // why a chat ended or a message failed
	Start     int     `json:"start,omitempty"`     // room, xp: the turn count this level began at
	Milestone string  `json:"milestone,omitempty"` // xp: "half", "level" or "mark"
	Reacts    []React `json:"reacts,omitempty"`    // msg: the reactions it has so far
	Mood      string  `json:"mood,omitempty"`      // find: what to talk about (mood.Mood); empty is any
	Lang      string  `json:"lang,omitempty"`      // find/room/game: "id" (Indonesian) or "en" (Global)
	Re        int     `json:"re,omitempty"`        // say, voice, msg: the seq of the message it replies to
	Wide      bool    `json:"wide,omitempty"`      // waiting, room: no one in your mood, so anyone

	Offer     string        `json:"offer,omitempty"`     // room, offer: saving each other (contact.State)
	Contact   int           `json:"contact,omitempty"`   // the contact a message is about
	Contacts  []ContactInfo `json:"contacts,omitempty"`  // contacts: the whole list
	Msgs      []Message     `json:"msgs,omitempty"`      // history: oldest first
	Before    int           `json:"before,omitempty"`    // history: older than this seq; 0 for the newest
	More      bool          `json:"more,omitempty"`      // history: there are older ones
	Name      string        `json:"name,omitempty"`      // rename: the private name
	Audio     string        `json:"audio,omitempty"`     // voice to a contact: the base64 bundle, not encrypted
	Signed    bool          `json:"signed,omitempty"`    // hello: signed in with Google
	Online    bool          `json:"online,omitempty"`    // presence: whether a contact is online right now
	Photo     bool          `json:"photo,omitempty"`     // hello/photo: own photo (or contact symmetric photo)
	PeerPhoto bool          `json:"peerPhoto,omitempty"` // room/photo: both stranger chat seats have photos

	// Lv 3 games (game_view.go).
	Act  string    `json:"act,omitempty"`  // game: invite, yes, no, cancel, quit, guess, word, rematch; Ngobrol: answer, next, choose, write, lie, swap, stop
	Game string    `json:"game,omitempty"` // game invite: which (game.Kind)
	Opt  int       `json:"opt,omitempty"`  // game choose: 0 or 1; write: which line is the lie; lie: the guess
	Play *GameView `json:"play,omitempty"` // game: where the game stands, as you see it
	Ink  *Ink      `json:"ink,omitempty"`  // ink: a piece of the Doodle Duel drawing
	Inks []Ink     `json:"inks,omitempty"` // ink: the round's drawing so far, after a reconnect

	// Lv 4 video call (room_call.go).
	Call   *CallView `json:"call,omitempty"`   // call: where the call stands, as you see it
	Signal string    `json:"signal,omitempty"` // signal: what one phone says to connect, passed on unread
	Gen    int       `json:"gen,omitempty"`    // call restart, signal: which connection of the call
}

// React is one person's encrypted reaction, inside a msg.
type React struct {
	From   string `json:"from"`
	Cipher string `json:"cipher,omitempty"`
	IV     string `json:"iv,omitempty"`
	Emoji  string `json:"emoji,omitempty"` // in a contact's chat, which isn't encrypted
}

// Phone to server.
const (
	TypePing   = "ping"
	TypeFind   = "find"   // look for a stranger: mood
	TypeCancel = "cancel" // stop looking
	TypeSay    = "say"    // send a message: id, text (or cipher, iv, len), re
	TypeVoice  = "voice"  // send a voice note from Lv 2: id, cipher, iv, ms, re
	TypeKey    = "key"    // share this phone's ECDH public key: key
	TypeReact  = "react"  // react to message seq: cipher, iv (both empty takes it back)
	TypeResume = "resume" // after reconnecting: after
	TypeLeave  = "leave"  // end the chat on purpose
	TypeBlock  = "block"  // end the chat and never meet again; also after it ended
	TypeReport = "report" // block, plus a report: reason

	// Saving each other in a chat from Lv 2. Then, with contact set, say,
	// voice, react, block and report work on a contact's chat.
	TypeSave     = "save"     // ask to save each other, or say yes to their ask
	TypeUnsave   = "unsave"   // take your ask back, or say no
	TypeContacts = "contacts" // the list of contacts; also server to phone
	TypeHistory  = "history"  // contact, before; also server to phone: msgs, more
	TypeRead     = "read"     // contact, seq: seen up to here
	TypeRename   = "rename"   // contact, name
	TypeForget   = "forget"   // contact: delete it for both
	TypeKeep     = "keep"     // once saved, the room key (key): the chat goes into the contact's history
	TypeSignOut  = "signout"  // unlink this device from its Google account

	// Lv 3 games, both ways. To the server, game carries act (and game for
	// an invite, text for a guess or a word); from it, play, plus reason
	// when your word was refused (game.WordResult).
	TypeGame = "game"
	TypeInk  = "ink" // the drawer's strokes, passed to the guesser

	// Lv 4 video call, both ways. To the server, call carries act: ask, yes,
	// no, cancel, end, or restart (with gen); from it, call. A signal goes
	// to the other phone as it is.
	TypeCall   = "call"
	TypeSignal = "signal"
)

// Server to phone.
const (
	TypeHello     = "hello"
	TypePong      = "pong"
	TypeReconnect = "reconnect" // the server is restarting: reconnect now
	TypeReplaced  = "replaced"  // this device opened the app in another tab
	TypeWaiting   = "waiting"   // in the queue; again with wide once it opens to anyone
	TypeRoom      = "room"      // the chat's state, on match and on reconnect
	TypeMsg       = "msg"       // a message: seq, from, id (own only), text or cipher, ms (voice), at
	TypeXP        = "xp"        // level, turns, next, milestone
	TypeReacted   = "react"     // seq, from, cipher, iv: a reaction set or taken back
	TypeAway      = "away"      // the partner dropped; held until
	TypeBack      = "back"      // the partner is back
	TypeEnded     = "ended"     // reason: left, gone, self, blocked or reported
	TypeBanned    = "banned"    // in reply to find: until
	TypeOffer     = "offer"     // offer, contact: where saving each other stands
	TypeForgot    = "forgot"    // contact: deleted, by either of the two
	TypePresence  = "presence"  // contact, online: a saved contact came online or went offline
	TypePhoto     = "photo"     // photo, peerPhoto, contact: photo reveal status changed
	TypeError     = "error"     // reason: invalid, slow-down or no-room; id
)

// Reasons.
const (
	EndedLeft = "left" // the partner ended it
	EndedGone = "gone" // the partner didn't come back in time
	EndedSelf = "self" // you ended it

	// What a Doodle Duel guess did, to the guesser: a missed one goes in the chat.
	GuessHit    = "right"
	GuessMissed = "missed"

	// You blocked or reported them. Their partner only ever hears "left".
	EndedBlocked  = "blocked"
	EndedReported = "reported"

	ErrInvalid  = "invalid"
	ErrSlowDown = "slow-down"
	ErrEncrypt  = "encrypt"  // past chat.Plain: encrypt the message and resend
	ErrFiltered = "filtered" // held back before encryption starts (links, phones, @handles, m/f)
	ErrOffline  = "offline"  // contact isn't online right now for a game or call
)

// fingerprint lets a phone recognise its own device ID without the server
// ever sending the ID itself, which the HttpOnly cookie keeps from scripts.
func fingerprint(device string) string {
	sum := sha256.Sum256([]byte(device))

	return hex.EncodeToString(sum[:4])
}
