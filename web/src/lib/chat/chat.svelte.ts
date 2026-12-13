import { tokens } from '$design';
import type { EndReason, Milestone, ReportReason, ServerMessage } from '$lib/realtime/protocol';
import { socket } from '$lib/realtime/socket.svelte';

export type Phase = 'idle' | 'searching' | 'chat' | 'ended';

export type Item =
  | { kind: 'msg'; key: string; seq: number; from: 'me' | 'them'; text: string; state: 'sent' | 'sending' | 'failed' }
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

  leave() {
    socket.send({ t: 'leave' });
  }

  /** Blocks the partner, during the chat or after it ended. */
  block() {
    socket.send({ t: 'block' });
  }

  /** Reports the partner, which also blocks them. */
  report(reason: ReportReason) {
    socket.send({ t: 'report', reason });
  }

  /** Back to the home screen once a chat has ended. */
  home() {
    this.#reset();
    this.phase = 'idle';
  }

  /** Leaves this chat and looks for someone new right away. */
  findNew() {
    if (this.phase === 'chat') this.leave();
    this.find();
  }

  say(text: string) {
    const key = crypto.randomUUID();
    this.items.push({ kind: 'msg', key, seq: 0, from: 'me', text, state: 'sending' });
    socket.send({ t: 'say', id: key, text });
  }

  retry(key: string) {
    const item = this.items.find((i) => i.key === key);
    if (item?.kind !== 'msg' || item.state !== 'failed') return;
    item.state = 'sending';
    socket.send({ t: 'say', id: key, text: item.text });
  }

  #reopen() {
    if (this.phase === 'searching') socket.send({ t: 'find' });
    if (this.phase !== 'chat') return;

    socket.send({ t: 'resume', after: this.#lastSeq });
    for (const item of this.items) {
      if (item.kind === 'msg' && item.state === 'sending') socket.send({ t: 'say', id: item.key, text: item.text });
    }
  }

  #receive(m: ServerMessage) {
    switch (m.t) {
      case 'waiting':
        if (this.phase !== 'chat') this.phase = 'searching';
        break;
      case 'room':
        // A new match, or this tab was reloaded mid-chat: fetch what it missed.
        if (this.phase !== 'chat') {
          this.#reset();
          this.startedAt = Date.now();
          socket.send({ t: 'resume', after: 0 });
        }
        this.phase = 'chat';
        this.ended = '';
        this.#score(m.level, m.turns, m.start, m.next);
        this.country = m.country ?? '';
        this.awayUntil = m.until ?? 0;
        break;
      case 'msg':
        this.#message(m);
        break;
      case 'xp':
        if (m.milestone === 'level') this.#insert({ kind: 'level', key: `level-${m.level}`, level: m.level });
        this.#score(m.level, m.turns, m.start, m.next);
        if (m.milestone) this.#celebrate(m.milestone);
        break;
      case 'away':
        this.awayUntil = m.until;
        break;
      case 'back':
        this.awayUntil = 0;
        break;
      case 'ended':
        // After "find someone new", the old chat's end arrives late: ignore it.
        if (this.phase === 'searching') break;
        this.phase = 'ended';
        this.ended = m.reason;
        this.awayUntil = 0;
        break;
      case 'banned':
        this.phase = 'idle';
        this.bannedUntil = m.until;
        break;
      case 'error': {
        const item = this.items.find((i) => i.key === m.id);
        if (item?.kind === 'msg') item.state = 'failed';
        break;
      }
    }
  }

  #message(m: Extract<ServerMessage, { t: 'msg' }>) {
    if (m.seq <= this.#lastSeq) return;
    this.#lastSeq = m.seq;

    const mine = this.items.find((i) => i.key === m.id);
    if (m.from === 'me' && mine?.kind === 'msg') {
      mine.seq = m.seq;
      mine.state = 'sent';
      return;
    }
    this.#insert({ kind: 'msg', key: m.id ?? `seq-${m.seq}`, seq: m.seq, from: m.from, text: m.text, state: 'sent' });
  }

  /** Adds item after everything the server confirmed, before unsent messages. */
  #insert(item: Item) {
    const unsent = this.items.findIndex((i) => i.kind === 'msg' && i.state !== 'sent');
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

  #reset() {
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
