/** Types for Lv 3 games and Lv 4 video calls (re-exported from protocol.ts). */

export type Reacted = { from: 'me' | 'them'; cipher?: string; iv?: string; emoji?: string };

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
export type GuessResult = 'right' | 'missed';
export type WordRefusal = 'invalid' | 'letter' | 'short' | 'used' | 'unknown';
export type Pair = { me: number; them: number };
export type Named = { id: string; en: string };

/** A game as this phone sees it. Only the drawer gets the word while drawing. */
export type GameView = {
  kind?: GameKind;
  lang?: 'id' | 'en';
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
