import { tokens } from '$design';
import { chat } from '$lib/chat/chat.svelte';
import { talking } from '$lib/chat/talk.svelte';
import { tip } from '$lib/chat/tip.svelte';
import { i18n } from '$lib/i18n/i18n.svelte';
import { isEmoji, type Emoji } from '$lib/reactions/reactions.svelte';
import { socket } from '$lib/realtime/socket.svelte';
import type { GameKind, GameView, GuessResult, Ink, Pair, ServerMessage, WordRefusal } from '$lib/realtime/protocol';
import { drawing } from './drawing.svelte';

/** A finished game, kept as a card in the chat under the message it followed. */
export type Played = { key: string; kind: GameKind; result: 'win' | 'lose' | 'tie'; points: Pair; wins: Pair; after: string };

const none: GameView = { phase: 'none', points: { me: 0, them: 0 }, wins: { me: 0, them: 0 }, rematch: { me: 0, them: 0 }, lives: { me: 0, them: 0 } };

/**
 * The Lv 3 games of the active chat (stranger chat when contact === 0, or a
 * saved contact when contact > 0). The server runs turns, time and points.
 */
class Games {
  contact = $state(0);
  view = $state<GameView>(none);
  shown = $state(false);
  until = $state(0);
  refused = $state<WordRefusal | ''>('');
  played = $state<Played[]>([]);
  wordEmoji = $state<Record<string, Emoji>>({});
  burst = $state<{ idx: number; emoji: Emoji; n: number } | null>(null);

  #room = '';
  #guesses: string[] = [];
  #seenReacts = new Map<number, string>();
  #refusedTimer: ReturnType<typeof setTimeout> | undefined;
  #burstTimer: ReturnType<typeof setTimeout> | undefined;
  #burstSeq = 0;

  constructor() {
    socket.on((m) => this.#receive(m));
  }

  /** Switch games between the stranger chat (0) and an open contact chat. */
  useContact(id: number) {
    if (this.contact === id) return;
    this.contact = id;
    this.#reset();
  }

  get live() {
    return ['versus', 'play', 'pause'].includes(this.view.phase);
  }

  get #scope() {
    return this.contact ? { contact: this.contact } : {};
  }

  invite(kind: GameKind) { socket.send({ t: 'game', ...this.#scope, act: 'invite', game: kind, lang: i18n.lang }); }
  yes() { socket.send({ t: 'game', ...this.#scope, act: 'yes' }); }
  no() { socket.send({ t: 'game', ...this.#scope, act: 'no' }); }
  cancel() { socket.send({ t: 'game', ...this.#scope, act: 'cancel' }); }
  quit() { socket.send({ t: 'game', ...this.#scope, act: 'quit' }); }
  rematch() { socket.send({ t: 'game', ...this.#scope, act: 'rematch' }); }
  guess(text: string) {
    this.#guesses.push(text);
    socket.send({ t: 'game', ...this.#scope, act: 'guess', text });
  }
  word(text: string) { socket.send({ t: 'game', ...this.#scope, act: 'word', text }); }
  pick(opt: number) { socket.send({ t: 'game', ...this.#scope, act: 'pick', opt }); }
  drop(opt: number) { socket.send({ t: 'game', ...this.#scope, act: 'drop', opt }); }
  ink(ink: Ink) { socket.send({ t: 'ink', ...this.#scope, ink }); }

  async reactWord(opt: number, emoji: Emoji | undefined) {
    if (this.contact) return socket.send({ t: 'game', contact: this.contact, act: 'react', opt, text: emoji ?? '' });
    if (!emoji) return socket.send({ t: 'game', act: 'react', opt });
    const box = await chat.wire.seal(emoji);
    if (box) socket.send({ t: 'game', act: 'react', opt, ...box });
  }

  close() {
    this.shown = false;
  }

  #receive(m: ServerMessage) {
    switch (m.t) {
      case 'room':
        if (this.contact) break;
        if (m.room !== this.#room) this.#reset();
        this.#room = m.room;
        break;
      case 'ended':
        if (this.contact) break;
        this.shown = false;
        this.view = none;
        break;
      case 'error':
        if (m.reason === 'offline' && m.contact && m.contact === this.contact) tip.show('offline');
        break;
      case 'game':
        if ((m.contact ?? 0) === this.contact) this.#game(m.play, m.reason);
        break;
      case 'ink':
        if ((m.contact ?? 0) !== this.contact) break;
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
    if (v.round !== was.round || v.phase === 'versus') {
      drawing.reset();
      if (v.phase === 'versus') this.#seenReacts.clear();
    }
    if (v.kind === 'chain' && v.words) this.#openWordReacts(v.words);
    if (v.phase === 'over' && was.phase !== 'over' && was.phase !== 'none' && v.kind && v.result) {
      const last = talking.now.items.at(-1)?.key ?? '';
      this.played.push({ key: crypto.randomUUID(), kind: v.kind, result: v.result, points: v.points, wins: v.wins, after: last });
    }
    if (reason === 'right' || reason === 'missed') this.#guessed(reason);
    else if (reason) this.#refuse(reason);
  }

  #guessed(result: GuessResult) {
    const text = this.#guesses.shift();
    if (text && result === 'missed') talking.now.say(text);
  }

  #refuse(reason: WordRefusal) {
    this.refused = reason;
    clearTimeout(this.#refusedTimer);
    this.#refusedTimer = setTimeout(() => (this.refused = ''), tokens.duration.hint);
  }

  #openWordReacts(words: NonNullable<GameView['words']>) {
    words.forEach((w, idx) => {
      for (const r of w.reacts ?? []) {
        if (!r.cipher) continue;
        const fresh = w.me && r.from === 'them' && this.#seenReacts.get(idx) !== r.cipher;
        if (fresh) this.#seenReacts.set(idx, r.cipher);
        if (!r.iv && isEmoji(r.cipher)) {
          this.wordEmoji[r.cipher] = r.cipher;
          if (fresh) this.#popBurst(idx, r.cipher);
        } else if (r.iv) {
          void this.#decryptWordReact(idx, r.cipher, r.iv, !!fresh);
        }
      }
    });
  }

  async #decryptWordReact(idx: number, cipher: string, iv: string, pop: boolean) {
    let emoji: Emoji | undefined = this.wordEmoji[cipher];
    if (!emoji) {
      const plain = await chat.wire.open(cipher, iv);
      if (!isEmoji(plain)) return;
      this.wordEmoji[cipher] = emoji = plain;
    }
    if (pop) this.#popBurst(idx, emoji);
  }

  #popBurst(idx: number, emoji: Emoji) {
    this.burst = { idx, emoji, n: ++this.#burstSeq };
    clearTimeout(this.#burstTimer);
    this.#burstTimer = setTimeout(() => (this.burst = null), tokens.duration.gain);
  }

  #reset() {
    this.view = none;
    this.shown = false;
    this.played = [];
    this.refused = '';
    this.wordEmoji = {};
    this.burst = null;
    this.#seenReacts.clear();
    this.#guesses = [];
    drawing.reset();
  }
}

export const games = new Games();
