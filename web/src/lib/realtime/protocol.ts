// Mirrors server/realtime/protocol.go. Change both together.
// Zero values are left out by the server, so numbers may be missing.

import type { Mood } from '$lib/mood/mood.svelte';
import type { CallView, GameKind, GameView, GuessResult, Ink, Reacted, WordRefusal } from './protocol_live';

export type { CallView, GameKind, GamePhase, GameView, GuessResult, Ink, Named, Pair, QuizView, Reacted, Sealed, TalkView, WordRefusal } from './protocol_live';

export type Milestone = 'half' | 'level' | 'mark';
export type EndReason = 'left' | 'gone' | 'self' | 'blocked' | 'reported';
export type ReportReason = 'spam' | 'abuse' | 'sexual' | 'minor' | 'other';
/** Saving each other as contacts, from this phone's side. */
export type OfferState = '' | 'asked' | 'request' | 'closed' | 'saved';

export type ServerMessage =
  | { t: 'hello'; device: string; signed?: boolean; photo?: boolean }
  | { t: 'pong' }
  | { t: 'reconnect' }
  | { t: 'replaced' }
  | { t: 'waiting'; wide?: boolean }
  | { t: 'room'; room: string; lang?: 'id' | 'en'; level: number; turns?: number; start?: number; next?: number; country?: string; key?: string; seq?: number; until?: number; wide?: boolean; offer?: OfferState; contact?: number; after?: number; peerPhoto?: boolean }
  | { t: 'key'; key: string }
  | { t: 'msg'; contact?: number; seq: number; from: 'me' | 'them'; id?: string; text?: string; cipher?: string; iv?: string; ms?: number; at: number; reacts?: Reacted[]; re?: number }
  | { t: 'react'; contact?: number; seq: number; from: 'me' | 'them'; cipher?: string; iv?: string; text?: string }
  | { t: 'xp'; contact?: number; level: number; turns?: number; start?: number; next?: number; milestone?: Milestone }
  | { t: 'away'; until: number }
  | { t: 'back' }
  | { t: 'ended'; reason: EndReason }
  | { t: 'banned'; until: number }
  | { t: 'error'; reason: 'invalid' | 'slow-down' | 'encrypt' | 'filtered' | 'offline'; id?: string; seq?: number; contact?: number }
  | { t: 'offer'; offer: OfferState; contact?: number; after?: number }
  | { t: 'contacts'; contacts?: ContactInfo[] }
  | { t: 'presence'; contact: number; online: boolean }
  | { t: 'photo'; contact?: number; photo?: boolean; peerPhoto?: boolean }
  | { t: 'history'; contact: number; before?: number; more?: boolean; msgs?: ContactMsg[] }
  | { t: 'forgot'; contact: number }
  | { t: 'signout' }
  | { t: 'game'; contact?: number; play: GameView; reason?: WordRefusal | GuessResult }
  | { t: 'ink'; contact?: number; ink?: Ink; inks?: Ink[] }
  | { t: 'call'; contact?: number; call: CallView }
  | { t: 'signal'; contact?: number; gen: number; signal: string };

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
  online?: boolean;
  photo?: boolean;
  last?: ContactMsg;
};

export type ClientMessage =
  | { t: 'ping' }
  | { t: 'find'; mood?: Mood; lang?: 'id' | 'en' }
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
  | { t: 'game'; contact?: number; act: 'invite'; game: GameKind; lang?: 'id' | 'en' }
  | { t: 'game'; contact?: number; act: 'yes' | 'no' | 'cancel' | 'quit' | 'rematch' }
  | { t: 'game'; contact?: number; act: 'guess' | 'word'; text: string }
  | { t: 'game'; contact?: number; act: 'next' | 'swap' | 'stop' }
  | { t: 'game'; contact?: number; act: 'choose' | 'lie' | 'rate' | 'pick' | 'drop'; opt: number }
  | { t: 'game'; contact?: number; act: 'answer'; cipher?: string; iv?: string; text?: string }
  | { t: 'game'; contact?: number; act: 'write'; cipher?: string; iv?: string; text?: string; opt: number }
  | { t: 'game'; contact?: number; act: 'react'; opt: number; cipher?: string; iv?: string; text?: string }
  | { t: 'ink'; contact?: number; ink: Ink }
  | { t: 'call'; contact?: number; act: 'ask' | 'voice' | 'yes' | 'no' | 'cancel' | 'end' }
  | { t: 'call'; contact?: number; act: 'restart'; gen: number }
  | { t: 'signal'; contact?: number; gen: number; signal: string };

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
