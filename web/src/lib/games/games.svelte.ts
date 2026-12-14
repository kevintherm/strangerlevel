import { tokens } from '$design';
import { chat } from '$lib/chat/chat.svelte';
import { socket } from '$lib/realtime/socket.svelte';
import type { GameKind, GameView, GuessResult, Pair, ServerMessage, WordRefusal } from '$lib/realtime/protocol';
import { drawing } from './drawing.svelte';

/** A finished game, kept as a card in the chat under the message it followed. */
export type Played = { key: string; kind: GameKind; result: 'win' | 'lose' | 'tie'; points: Pair; wins: Pair; after: string };

const none: GameView = { phase: 'none', points: { me: 0, them: 0 }, wins: { me: 0, them: 0 }, rematch: { me: 0, them: 0 }, lives: { me: 0, them: 0 } };

/**
 * The Lv 3 games of the stranger chat, as the server last sent them. The
 * server runs the game (turns, time, points); this shows it and sends moves.
 */
class Games {
  view = $state<GameView>(none);
  /** The game screen covers the chat. The back arrow uncovers it; the game goes on. */
  shown = $state(false);
  /** When the current phase ends, on this phone's clock. */
  until = $state(0);
  /** Why the last Word Chain word was refused, for a moment. */
  refused = $state<WordRefusal | ''>('');
  played = $state<Played[]>([]);

  #room = '';
  #guesses: string[] = []; // sent, not answered yet
  #refusedTimer: ReturnType<typeof setTimeout> | undefined;

  constructor() {
    socket.on((m) => this.#receive(m));
  }

  /** A game is past the ask and not over yet. */
  get live() {
    return ['versus', 'play', 'pause'].includes(this.view.phase);
  }

  invite(kind: GameKind) { socket.send({ t: 'game', act: 'invite', game: kind }); }
  yes() { socket.send({ t: 'game', act: 'yes' }); }
  no() { socket.send({ t: 'game', act: 'no' }); }
  cancel() { socket.send({ t: 'game', act: 'cancel' }); }
  quit() { socket.send({ t: 'game', act: 'quit' }); }
  rematch() { socket.send({ t: 'game', act: 'rematch' }); }
  /** Everything the guesser types is a guess; one that missed goes in the chat too. */
  guess(text: string) {
    this.#guesses.push(text);
    socket.send({ t: 'game', act: 'guess', text });
  }
  word(text: string) { socket.send({ t: 'game', act: 'word', text }); }

  /** Back to the chat; the result stays there as a card. */
  close() {
    this.shown = false;
  }

  #receive(m: ServerMessage) {
    switch (m.t) {
      case 'room':
        if (m.room !== this.#room) this.#reset();
        this.#room = m.room;
        break;
      case 'ended':
        this.shown = false;
        this.view = none;
        break;
      case 'game': this.#game(m.play, m.reason); break;
      case 'ink':
        if (m.inks) drawing.load(m.inks);
        if (m.ink) drawing.add(m.ink);
        break;
    }
  }

  #game(v: GameView, reason?: WordRefusal | GuessResult) {
    const was = this.view;
    this.view = v;
    this.until = v.left ? Date.now() + v.left : 0;
    if (v.phase === 'versus' && was.phase !== 'versus') this.shown = true;
    if (v.round !== was.round || v.phase === 'versus') drawing.reset();
    if (v.phase === 'over' && was.phase !== 'over' && was.phase !== 'none' && v.kind && v.result) {
      const last = chat.items.at(-1)?.key ?? '';
      this.played.push({ key: crypto.randomUUID(), kind: v.kind, result: v.result, points: v.points, wins: v.wins, after: last });
    }
    if (reason === 'right' || reason === 'missed') this.#guessed(reason);
    else if (reason) this.#refuse(reason);
  }

  #guessed(result: GuessResult) {
    const text = this.#guesses.shift();
    if (text && result === 'missed') chat.say(text);
  }

  #refuse(reason: WordRefusal) {
    this.refused = reason;
    clearTimeout(this.#refusedTimer);
    this.#refusedTimer = setTimeout(() => (this.refused = ''), tokens.duration.hint);
  }

  #reset() {
    this.view = none;
    this.shown = false;
    this.played = [];
    this.refused = '';
    this.#guesses = [];
    drawing.reset();
  }
}

export const games = new Games();
