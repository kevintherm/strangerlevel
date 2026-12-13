import { tokens } from '$design';
import type { EndReason, Milestone, ReportReason, ServerMessage } from '$lib/realtime/protocol';
import { socket } from '$lib/realtime/socket.svelte';
import { ChatWire } from './wire';

export type Phase = 'idle' | 'searching' | 'chat' | 'ended';

export type Item =
  | {
      kind: 'msg';
      key: string;
      seq: number;
      from: 'me' | 'them';
      text: string;
      state: 'sent' | 'sending' | 'failed' | 'blocked';
    }
  | { kind: 'level'; key: string; level: number };

/**
 * The chat as this phone sees it. The server decides everything (matches,
 * turns, levels); this only mirrors it and keeps what the person typed
 * while offline, resending it when the socket is back.
 */
class Chat {
  phase = $state<Phase>('idle');
  items = $state<Item[]>([]);
  level = $state(1);
  turns = $state(0);
  start = $state(0);
  next = $state(0);
  country = $state('');
  awayUntil = $state(0);
  ended = $state<EndReason | ''>('');
  milestone = $state<Milestone | ''>('');
  /** When this chat started, as this phone saw it. */
  startedAt = $state(0);
  /** Set when the server refused to look because this device is banned. */
  bannedUntil = $state(0);

  #lastSeq = 0;
  #wire = new ChatWire();
  #milestoneTimer: ReturnType<typeof setTimeout> | undefined;

  constructor() {
    socket.on((m) => this.#receive(m));
    socket.onOpen(() => this.#reopen());
  }

  find() {
    this.#reset();
    this.phase = 'searching';
    socket.send({ t: 'find' });
  }

  cancel() {
    this.phase = 'idle';
    socket.send({ t: 'cancel' });
  }

  leave() { socket.send({ t: 'leave' }); }
  block() { socket.send({ t: 'block' }); }
  report(reason: ReportReason) { socket.send({ t: 'report', reason }); }

  home() {
    this.#reset();
    this.phase = 'idle';
  }

  findNew() {
    if (this.phase === 'chat') this.leave();
    this.find();
  }

  say(text: string) {
    const key = crypto.randomUUID();
    this.items.push({ kind: 'msg', key, seq: 0, from: 'me', text, state: 'sending' });
    void this.#wire.sendSay(key, text, this.#lastSeq);
  }

  retry(key: string) {
    const item = this.items.find((i) => i.key === key);
    if (item?.kind !== 'msg' || item.state !== 'failed') return;
    item.state = 'sending';
    void this.#wire.sendSay(key, item.text, this.#lastSeq);
  }

  #reopen() {
    if (this.phase === 'searching') socket.send({ t: 'find' });
    if (this.phase !== 'chat') return;
    socket.send({ t: 'resume', after: this.#lastSeq });
    for (const item of this.items) {
      if (item.kind === 'msg' && item.state === 'sending') void this.#wire.sendSay(item.key, item.text, this.#lastSeq);
    }
  }

  #receive(m: ServerMessage) {
    switch (m.t) {
      case 'waiting':
        if (this.phase !== 'chat') this.phase = 'searching';
        break;
      case 'room': {
        const fresh = this.phase !== 'chat';
        if (fresh) {
          this.#reset(false);
          this.startedAt = Date.now();
        }
        this.phase = 'chat';
        this.ended = '';
        this.#score(m.level, m.turns, m.start, m.next);
        this.country = m.country ?? '';
        this.awayUntil = m.until ?? 0;
        void this.#wire.join(m.room, m.key, fresh);
        break;
      }
      case 'key':
        this.#wire.setPeer(m.key);
        break;
      case 'msg':
        this.#wire.enqueue((gen) => this.#message(m, gen));
        break;
      case 'xp':
        this.#wire.enqueue((gen) => {
          if (gen !== this.#wire.gen) return;
          if (m.milestone === 'level') this.#insert({ kind: 'level', key: `level-${m.level}`, level: m.level });
          this.#score(m.level, m.turns, m.start, m.next);
          if (m.milestone) this.#celebrate(m.milestone);
        });
        break;
      case 'away': this.awayUntil = m.until; break;
      case 'back': this.awayUntil = 0; break;
      case 'ended':
        if (this.phase === 'searching') break;
        this.phase = 'ended';
        this.ended = m.reason;
        this.awayUntil = 0;
        this.#wire.clearKey();
        break;
      case 'banned':
        this.phase = 'idle';
        this.bannedUntil = m.until;
        break;
      case 'error': {
        const item = this.items.find((i) => i.key === m.id);
        if (item?.kind !== 'msg') break;
        if (m.reason === 'encrypt') void this.#wire.sendSay(item.key, item.text, this.#lastSeq, true);
        else if (m.reason === 'filtered') item.state = 'blocked';
        else item.state = 'failed';
        break;
      }
    }
  }

  async #message(m: Extract<ServerMessage, { t: 'msg' }>, gen: number) {
    if (gen !== this.#wire.gen || m.seq <= this.#lastSeq) return;
    const mine = this.items.find((i) => i.key === m.id);
    if (m.from === 'me' && mine?.kind === 'msg') {
      this.#lastSeq = m.seq;
      mine.seq = m.seq;
      mine.state = 'sent';
      return;
    }
    const text = await this.#wire.readText(m, gen);
    if (text === null || gen !== this.#wire.gen) return;
    this.#lastSeq = m.seq;
    this.#insert({ kind: 'msg', key: m.id ?? `seq-${m.seq}`, seq: m.seq, from: m.from, text, state: 'sent' });
  }

  #insert(item: Item) {
    const unsent = this.items.findIndex((i) => i.kind === 'msg' && i.state === 'sending');
    this.items.splice(unsent === -1 ? this.items.length : unsent, 0, item);
  }

  #score(level: number, turns = 0, start = 0, next = 0) {
    this.level = level;
    this.turns = turns;
    this.start = start;
    this.next = next;
  }

  #celebrate(milestone: Milestone) {
    this.milestone = milestone;
    clearTimeout(this.#milestoneTimer);
    this.#milestoneTimer = setTimeout(() => (this.milestone = ''), tokens.duration.milestone);
  }

  #reset(clearKey = true) {
    this.#wire.reset(clearKey);
    this.items = [];
    this.#lastSeq = 0;
    this.#score(1);
    this.country = '';
    this.awayUntil = 0;
    this.ended = '';
    this.milestone = '';
  }
}

export const chat = new Chat();
