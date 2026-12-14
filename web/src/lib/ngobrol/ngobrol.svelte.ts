import { chat } from '$lib/chat/chat.svelte';
import { games } from '$lib/games/games.svelte';
import { socket } from '$lib/realtime/socket.svelte';
import type { GameKind, GameView, Sealed, ServerMessage, TalkView } from '$lib/realtime/protocol';

/** A Ngobrol card in the chat: the live game, or a finished round kept where it was. */
export type TalkCard = { key: string; kind: GameKind; over: boolean; talk: TalkView; kept: boolean };

/**
 * The Ngobrol games (Same Question, This or That, Two Truths and a Lie):
 * cards in the stranger chat. The server runs them; typed answers and lines
 * are sealed here with the room key, so it never reads them.
 */
class Ngobrol {
  /** The composer sends a Same Question answer instead of a message. */
  answering = $state(false);
  /** The Two Truths sheet is open. */
  writing = $state(false);
  /** Opened sealed text, by its cipher. */
  texts = $state<Record<string, string>>({});
  kept = $state<TalkCard[]>([]);

  #room = '';
  #last: TalkCard | null = null;

  constructor() {
    socket.on((m) => this.#receive(m));
  }

  /** The live game's card. */
  get live(): TalkCard | null {
    const v = games.view;
    return v.talk && v.kind ? { key: 'live', kind: v.kind, over: v.phase === 'over', talk: v.talk, kept: false } : null;
  }

  /** The cards that sit under the chat item with this key ('' for the top). */
  at(key: string): TalkCard[] {
    const all = this.live ? [...this.kept, this.live] : this.kept;
    return all.filter((c) => anchor(c.talk.after) === key);
  }

  text(s: Sealed | undefined) {
    return s ? this.texts[s.cipher] : undefined;
  }

  /** The three Two Truths lines, once opened. */
  lines(s: Sealed | undefined): string[] | undefined {
    const raw = this.text(s);
    if (!raw) return undefined;
    try {
      const lines: unknown = JSON.parse(raw);
      return Array.isArray(lines) && lines.length === 3 ? lines.map(String) : undefined;
    } catch {
      return undefined;
    }
  }

  async answer(text: string) {
    const box = await chat.wire.seal(fit(text, 300));
    if (!box) return;
    this.answering = false;
    socket.send({ t: 'game', act: 'answer', ...box });
  }

  async write(lines: string[], lie: number) {
    const box = await chat.wire.seal(JSON.stringify(lines.map((l) => fit(l, 130))));
    if (!box) return;
    this.writing = false;
    socket.send({ t: 'game', act: 'write', ...box, opt: lie });
  }

  next() { socket.send({ t: 'game', act: 'next' }); }
  swap() { socket.send({ t: 'game', act: 'swap' }); }
  stop() { socket.send({ t: 'game', act: 'stop' }); }
  choose(opt: number) { socket.send({ t: 'game', act: 'choose', opt }); }
  lie(opt: number) { socket.send({ t: 'game', act: 'lie', opt }); }

  #receive(m: ServerMessage) {
    switch (m.t) {
      case 'room':
        if (m.room !== this.#room) this.#reset();
        this.#room = m.room;
        break;
      case 'ended':
        this.#keep(null);
        this.answering = this.writing = false;
        break;
      case 'game': this.#game(m.play); break;
    }
  }

  #game(v: GameView) {
    const now = this.live;
    this.#keep(now);
    const t = v.talk;
    for (const s of [t?.mine, t?.theirs, t?.lines]) if (s) void this.#open(s);
    const was = this.#last;
    this.#last = now;
    if (!now || now.kind !== 'same' || now.over || t?.mine) this.answering = false;
    else if (!was || was.kind !== 'same' || was.talk.round !== now.talk.round || was.over) this.answering = true;
    if (!now || now.kind !== 'truths' || !t?.write || t.lines) this.writing = false;
  }

  /** Keeps the card that's leaving, if it has something to show. */
  #keep(next: TalkCard | null) {
    const was = this.#last;
    if (!was || (next && same(was, next))) return;
    const t = was.talk;
    const shows = was.kind === 'same' ? !!t.theirs : was.kind === 'truths' ? t.guess !== -1 : (t.past?.length ?? 0) > 0;
    if (shows) this.kept.push({ ...was, key: crypto.randomUUID(), kept: true });
    if (!next) this.#last = null;
  }

  async #open(s: Sealed) {
    if (s.cipher in this.texts) return;
    this.texts[s.cipher] = (await chat.wire.open(s.cipher, s.iv)) ?? '';
  }

  #reset() {
    this.kept = [];
    this.texts = {};
    this.#last = null;
    this.answering = this.writing = false;
  }
}

/** Whether two views are the same card: the same game, and for Same Question and Two Truths, the same round. */
function same(a: TalkCard, b: TalkCard) {
  if (a.kind !== b.kind || (a.over && !b.over)) return false;
  return a.kind === 'thisor' ? b.talk.round >= a.talk.round : a.talk.round === b.talk.round;
}

/** The key of the last chat item at or before message seq, like the contacts card. */
function anchor(seq: number) {
  const items = chat.items;
  const newer = items.findIndex((i) => i.kind !== 'level' && (i.seq === 0 || i.seq > seq));
  return items[(newer === -1 ? items.length : newer) - 1]?.key ?? '';
}

/** Cuts text to at most max UTF-8 bytes, the limit the server checks. */
function fit(text: string, max: number) {
  const bytes = new TextEncoder();
  let out = text;
  while (bytes.encode(out).length > max) out = [...out].slice(0, -1).join('');
  return out;
}

export const ngobrol = new Ngobrol();
