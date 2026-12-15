import { anchor } from '$lib/chat/anchor';
import { chat } from '$lib/chat/chat.svelte';
import { games } from '$lib/games/games.svelte';
import { socket } from '$lib/realtime/socket.svelte';
import type { GameKind, GameView, Sealed, ServerMessage, TalkView } from '$lib/realtime/protocol';
import { answers } from './answers.svelte';

/** A Ngobrol card in the chat: the live game, or a finished round kept where it was. */
export type TalkCard = { key: string; kind: GameKind; over: boolean; talk: TalkView; kept: boolean };

/**
 * The Ngobrol games (Same Question, This or That, Two Truths and a Lie):
 * cards in the chat. Sealed with the room key in stranger chats; plain in contacts.
 */
class Ngobrol {
  answering = $state(false);
  writing = $state(false);
  texts = $state<Record<string, string>>({});
  kept = $state<TalkCard[]>([]);

  #room = '';
  #last: TalkCard | null = null;

  constructor() {
    socket.on((m) => this.#receive(m));
  }

  get #scope() {
    return games.contact ? { contact: games.contact } : {};
  }

  get live(): TalkCard | null {
    const v = games.view;
    return v.talk && v.kind ? { key: 'live', kind: v.kind, over: v.phase === 'over', talk: v.talk, kept: false } : null;
  }

  at(key: string): TalkCard[] {
    const all = this.live ? [...this.kept, this.live] : this.kept;
    return all.filter((c) => anchor(c.talk.after) === key);
  }

  text(s: Sealed | undefined) {
    return s ? this.texts[s.cipher] : undefined;
  }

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
    const clean = fit(text, 300);
    if (games.contact) {
      this.answering = false;
      return socket.send({ t: 'game', contact: games.contact, act: 'answer', text: clean });
    }
    const box = await chat.wire.seal(clean);
    if (!box) return;
    this.answering = false;
    socket.send({ t: 'game', act: 'answer', ...box });
  }

  async write(lines: string[], lie: number) {
    const payload = JSON.stringify(lines.map((l) => fit(l, 130)));
    if (games.contact) {
      this.writing = false;
      return socket.send({ t: 'game', contact: games.contact, act: 'write', text: payload, opt: lie });
    }
    const box = await chat.wire.seal(payload);
    if (!box) return;
    this.writing = false;
    socket.send({ t: 'game', act: 'write', ...box, opt: lie });
  }

  next() { socket.send({ t: 'game', ...this.#scope, act: 'next' }); }
  swap() { socket.send({ t: 'game', ...this.#scope, act: 'swap' }); }
  stop() { socket.send({ t: 'game', ...this.#scope, act: 'stop' }); }
  choose(opt: number) { socket.send({ t: 'game', ...this.#scope, act: 'choose', opt }); }
  rate(opt: number) { socket.send({ t: 'game', ...this.#scope, act: 'rate', opt }); }
  lie(opt: number) { socket.send({ t: 'game', ...this.#scope, act: 'lie', opt }); }

  reset() {
    this.#reset();
  }

  #receive(m: ServerMessage) {
    switch (m.t) {
      case 'room':
        if (games.contact) break;
        if (m.room !== this.#room) this.#reset();
        this.#room = m.room;
        break;
      case 'ended':
        if (games.contact) break;
        this.#keep(null);
        this.answering = this.writing = false;
        break;
      case 'game':
        if ((m.contact ?? 0) === games.contact) this.#game(m.play);
        break;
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

  #keep(next: TalkCard | null) {
    const was = this.#last;
    if (!was || (next && same(was, next))) return;
    const t = was.talk;
    const shows =
      was.kind === 'same' ? !!t.theirs
      : was.kind === 'truths' ? t.guess !== -1
      : was.kind === 'rate' ? (t.rated?.length ?? 0) > 0
      : (t.past?.length ?? 0) > 0;
    if (shows) this.kept.push({ ...was, key: crypto.randomUUID(), kept: true });
    if (!next) this.#last = null;
  }

  async #open(s: Sealed) {
    if (s.cipher in this.texts) return;
    if (!s.iv) {
      this.texts[s.cipher] = s.cipher;
      return;
    }
    this.texts[s.cipher] = (await chat.wire.open(s.cipher, s.iv)) ?? '';
  }

  #reset() {
    this.kept = [];
    this.texts = {};
    answers.clear();
    this.#last = null;
    this.answering = this.writing = false;
  }
}

function same(a: TalkCard, b: TalkCard) {
  if (a.kind !== b.kind || (a.over && !b.over)) return false;
  return a.kind === 'thisor' || a.kind === 'rate' ? b.talk.round >= a.talk.round : a.talk.round === b.talk.round;
}

function fit(text: string, max: number) {
  const bytes = new TextEncoder();
  let out = text;
  while (bytes.encode(out).length > max) out = [...out].slice(0, -1).join('');
  return out;
}

export const ngobrol = new Ngobrol();
