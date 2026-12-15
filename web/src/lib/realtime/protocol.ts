// Mirrors server/realtime/protocol.go. Change both together.
// Zero values are left out by the server, so numbers may be missing.

import type { Mood } from '$lib/mood/mood.svelte';

export type Milestone = 'half' | 'level' | 'mark';
export type EndReason = 'left' | 'gone' | 'self' | 'blocked' | 'reported';
export type ReportReason = 'spam' | 'abuse' | 'sexual' | 'minor' | 'other';
/** Saving each other as contacts, from this phone's side. */
export type OfferState = '' | 'asked' | 'request' | 'closed' | 'saved';

export type ServerMessage =
  | { t: 'hello'; device: string; signed?: boolean }
  | { t: 'pong' }
  | { t: 'reconnect' }
  | { t: 'replaced' }
  | { t: 'waiting'; wide?: boolean }
  | { t: 'room'; room: string; level: number; turns?: number; start?: number; next?: number; country?: string; key?: string; seq?: number; until?: number; wide?: boolean; offer?: OfferState; contact?: number; after?: number }
  | { t: 'key'; key: string }
  | { t: 'msg'; contact?: number; seq: number; from: 'me' | 'them'; id?: string; text?: string; cipher?: string; iv?: string; ms?: number; at: number; reacts?: Reacted[]; re?: number }
  | { t: 'react'; contact?: number; seq: number; from: 'me' | 'them'; cipher?: string; iv?: string; text?: string }
  | { t: 'xp'; contact?: number; level: number; turns?: number; start?: number; next?: number; milestone?: Milestone }
  | { t: 'away'; until: number }
  | { t: 'back' }
  | { t: 'ended'; reason: EndReason }
  | { t: 'banned'; until: number }
  | { t: 'error'; reason: 'invalid' | 'slow-down' | 'encrypt' | 'filtered'; id?: string; seq?: number; contact?: number }
  | { t: 'offer'; offer: OfferState; contact?: number; after?: number }
  | { t: 'contacts'; contacts?: ContactInfo[] }
  | { t: 'history'; contact: number; before?: number; more?: boolean; msgs?: ContactMsg[] }
  | { t: 'forgot'; contact: number }
  | { t: 'signout' }
  | { t: 'game'; play: GameView; reason?: WordRefusal | GuessResult }
  | { t: 'ink'; ink?: Ink; inks?: Ink[] }
  | { t: 'call'; call: CallView }
  | { t: 'signal'; gen: number; signal: string };

type ContactMsg = Extract<ServerMessage, { t: 'msg' }>;

/** One saved contact, as its owner sees it. name is '' for the default one. */
export type ContactInfo = {
  id: number;
  name: string;
  country: string;
  level: number;
  turns: number;
  start: number;
  next: number;
  unread: number;
  at: number;
  last?: ContactMsg;
};

/** One person's encrypted reaction to a message. */
export type Reacted = { from: 'me' | 'them'; cipher?: string; iv?: string; emoji?: string };

export type ClientMessage =
  | { t: 'ping' }
  | { t: 'find'; mood?: Mood }
  | { t: 'cancel' }
  | { t: 'key'; key: string }
  | { t: 'say'; id: string; text: string; re?: number }
  | { t: 'say'; id: string; cipher: string; iv: string; len: number; re?: number }
  | { t: 'voice'; id: string; cipher: string; iv: string; ms: number; re?: number }
  | { t: 'react'; seq: number; cipher?: string; iv?: string }
  | { t: 'resume'; after: number }
  | { t: 'leave' }
  | { t: 'block' }
  | { t: 'report'; reason: ReportReason; contact?: number }
  | { t: 'save' }
  | { t: 'keep'; key: string }
  | { t: 'unsave' }
  | { t: 'contacts' }
  | { t: 'history'; contact: number; before?: number }
  | { t: 'say'; contact: number; id: string; text: string; re?: number }
  | { t: 'voice'; contact: number; id: string; audio: string; ms: number; re?: number }
  | { t: 'react'; contact: number; seq: number; text: string }
  | { t: 'read'; contact: number; seq: number }
  | { t: 'rename'; contact: number; name: string }
  | { t: 'forget'; contact: number }
  | { t: 'block'; contact: number }
  | { t: 'signout' }
  | { t: 'game'; act: 'invite'; game: GameKind }
  | { t: 'game'; act: 'yes' | 'no' | 'cancel' | 'quit' | 'rematch' }
  | { t: 'game'; act: 'guess' | 'word'; text: string }
  | { t: 'game'; act: 'next' | 'swap' | 'stop' }
  | { t: 'game'; act: 'choose' | 'lie' | 'rate' | 'pick' | 'drop'; opt: number }
  | { t: 'game'; act: 'answer'; cipher: string; iv: string }
  | { t: 'game'; act: 'write'; cipher: string; iv: string; opt: number }
  | { t: 'game'; act: 'react'; opt: number; cipher?: string; iv?: string }
  | { t: 'ink'; ink: Ink }
  | { t: 'call'; act: 'ask' | 'voice' | 'yes' | 'no' | 'cancel' | 'end' }
  | { t: 'call'; act: 'restart'; gen: number }
  | { t: 'signal'; gen: number; signal: string };

/** The Lv 4 video call (server/realtime/room_call.go). by: who asked; that phone makes the offer. */
export type CallView = {
  state: '' | 'ringing' | 'live';
  audio?: boolean;
  by?: 'me' | 'them';
  ms?: number;
  gen?: number;
  past?: { after: number; ms: number }[];
  ice?: RTCIceServer[];
};

/** Lv 3 games (server/realtime/game_view.go). */
export type GameKind = 'doodle' | 'chain' | 'quiz' | 'four' | 'wordle' | 'same' | 'thisor' | 'truths' | 'rate';
export type GamePhase = 'none' | 'asked' | 'versus' | 'play' | 'pause' | 'over' | 'talk';
/** What a Doodle Duel guess did, sent to the guesser. */
export type GuessResult = 'right' | 'missed';
export type WordRefusal = 'invalid' | 'letter' | 'short' | 'used' | 'unknown';
export type Pair = { me: number; them: number };
export type Named = { id: string; en: string };

/** A game as this phone sees it. Only the drawer gets the word while drawing. */
export type GameView = {
  kind?: GameKind;
  phase: GamePhase;
  by?: 'me' | 'them';
  left?: number;
  points: Pair;
  wins: Pair;
  each?: Partial<Record<GameKind, Pair>>;
  streak?: number;
  result?: 'win' | 'lose' | 'tie';
  rematch: Pair;
  round?: number;
  rounds?: number;
  draw?: boolean;
  word?: Named;
  hint?: Named;
  guesses?: { text: string; close?: boolean }[];
  solved?: boolean;
  words?: { w: string; me?: boolean; reacts?: Reacted[] }[];
  letter?: string;
  turn?: boolean;
  lives: Pair;
  quiz?: QuizView;
  four?: { board: string; moves: number; last: number; win?: number[] };
  wordle?: { mine?: { w: string; m: string }[]; theirs?: string[]; answer?: string };
  talk?: TalkView;
};

/** One Quiz Duel question (server/realtime/game_view.go). */
export type QuizView = {
  cat: Named;
  q: Named;
  options: Named[];
  choice: number;
  them?: boolean;
  answer: number;
};

/** Text sealed with the room key; the server passes it on unread. */
export type Sealed = { cipher: string; iv: string };

/** A Ngobrol game on a card in the chat (server/realtime/talk_view.go). */
export type TalkView = {
  round: number;
  rounds?: number;
  /** The card sits under the message with this seq. */
  after: number;
  question?: Named;
  options?: Named[];
  answered: Pair;
  mine?: Sealed;
  theirs?: Sealed;
  mineRef?: number;
  theirRef?: number;
  next: Pair;
  choice: number;
  past?: { options: [Named, Named]; mine: number; theirs: number; alike: boolean; ref?: number }[];
  rated?: { thing: Named; mine: number; theirs: number; ref?: number }[];
  alike: number;
  write?: boolean;
  lines?: Sealed;
  lineRefs?: number[];
  lie: number;
  guess: number;
};

/** A piece of a drawing: points (x, y on a 0–1000 square) of stroke s, or undo s, or clear. */
export type Ink = { s: number; c?: number; w?: number; p?: number[]; undo?: boolean; clear?: boolean };

/** Ngobrol: the longest Same Question answer and Two Truths line, in characters (the server counts bytes). */
export const maxAnswer = 100;
export const maxLine = 90;

/** The longest message the server accepts, in characters. */
export const maxLength = 1000;

/** Voice notes: at least a second, at most a minute (the server allows slack). */
export const minVoiceMs = 1000;
export const maxVoiceMs = 60_000;

/** Plaintext messages sent before end-to-end encryption begins. */
export const plainMessages = 6;
