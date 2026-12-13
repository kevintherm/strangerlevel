// Mirrors server/realtime/protocol.go. Change both together.
// Zero values are left out by the server, so numbers may be missing.

import type { Mood } from '$lib/mood/mood.svelte';

export type Milestone = 'half' | 'level';
export type EndReason = 'left' | 'gone' | 'self' | 'blocked' | 'reported';
export type ReportReason = 'spam' | 'abuse' | 'sexual' | 'minor' | 'other';

export type ServerMessage =
  | { t: 'hello'; device: string }
  | { t: 'pong' }
  | { t: 'reconnect' }
  | { t: 'replaced' }
  | { t: 'waiting'; wide?: boolean }
  | { t: 'room'; room: string; level: number; turns?: number; start?: number; next?: number; country?: string; key?: string; seq?: number; until?: number; wide?: boolean }
  | { t: 'key'; key: string }
  | { t: 'msg'; seq: number; from: 'me' | 'them'; id?: string; text?: string; cipher?: string; iv?: string; ms?: number; at: number; reacts?: Reacted[]; re?: number }
  | { t: 'react'; seq: number; from: 'me' | 'them'; cipher?: string; iv?: string }
  | { t: 'xp'; level: number; turns?: number; start?: number; next?: number; milestone?: Milestone }
  | { t: 'away'; until: number }
  | { t: 'back' }
  | { t: 'ended'; reason: EndReason }
  | { t: 'banned'; until: number }
  | { t: 'error'; reason: 'invalid' | 'slow-down' | 'encrypt' | 'filtered'; id?: string; seq?: number };

/** One person's encrypted reaction to a message. */
export type Reacted = { from: 'me' | 'them'; cipher: string; iv: string };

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
  | { t: 'report'; reason: ReportReason };

/** The longest message the server accepts, in characters. */
export const maxLength = 1000;

/** Voice notes: at least a second, at most a minute (the server allows slack). */
export const minVoiceMs = 1000;
export const maxVoiceMs = 60_000;

/** Plaintext messages sent before end-to-end encryption begins. */
export const plainMessages = 6;
