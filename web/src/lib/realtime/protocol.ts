// Mirrors server/realtime/protocol.go. Change both together.
// Zero values are left out by the server, so numbers may be missing.

export type Milestone = 'half' | 'level';
export type EndReason = 'left' | 'gone' | 'self' | 'blocked' | 'reported';
export type ReportReason = 'spam' | 'abuse' | 'sexual' | 'minor' | 'other';

export type ServerMessage =
  | { t: 'hello'; device: string }
  | { t: 'pong' }
  | { t: 'reconnect' }
  | { t: 'replaced' }
  | { t: 'waiting' }
  | { t: 'room'; level: number; turns?: number; start?: number; next?: number; country?: string; seq?: number; until?: number }
  | { t: 'msg'; seq: number; from: 'me' | 'them'; id?: string; text: string; at: number }
  | { t: 'xp'; level: number; turns?: number; start?: number; next?: number; milestone?: Milestone }
  | { t: 'away'; until: number }
  | { t: 'back' }
  | { t: 'ended'; reason: EndReason }
  | { t: 'banned'; until: number }
  | { t: 'error'; reason: 'invalid' | 'slow-down'; id?: string };

export type ClientMessage =
  | { t: 'ping' }
  | { t: 'find' }
  | { t: 'cancel' }
  | { t: 'say'; id: string; text: string }
  | { t: 'resume'; after: number }
  | { t: 'leave' }
  | { t: 'block' }
  | { t: 'report'; reason: ReportReason };

/** The longest message the server accepts, in characters. */
export const maxLength = 1000;
