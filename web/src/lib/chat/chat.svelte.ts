import type { EndReason, ReportReason, ServerMessage } from '$lib/realtime/protocol';
import { mood } from '$lib/mood/mood.svelte';
import { socket } from '$lib/realtime/socket.svelte';
import { reactions, type Emoji } from '$lib/reactions/reactions.svelte';
import { reply } from '$lib/reply/reply.svelte';
import { player } from '$lib/voice/player.svelte';
import type { VoiceNote } from '$lib/voice/pack';
import type { Item } from './items';
import { score } from './score.svelte';
import { ChatWire } from './wire';

export type Phase = 'idle' | 'searching' | 'chat' | 'ended';
export type { Item };

/**
 * The chat as this phone sees it. The server decides everything (matches,
 * turns, levels); this only mirrors it and keeps what the person typed
 * while offline, resending it when the socket is back.
 */
class Chat {
  phase = $state<Phase>('idle');
  items = $state<Item[]>([]);
  country = $state('');
  awayUntil = $state(0);
  ended = $state<EndReason | ''>('');
  /** When this chat started, as this phone saw it. */
  startedAt = $state(0);
  /** Set when the server refused to look because this device is banned. */
  bannedUntil = $state(0);
  /** No one in this person's mood came: while searching, it's looking for anyone; in a chat, they met that way. */
  wide = $state(false);

  #lastSeq = 0;
  #wire = new ChatWire();
  get wire() { return this.#wire; }

  constructor() {
    socket.on((m) => this.#receive(m));
    socket.onOpen(() => this.#reopen());
  }

  find() {
    this.#reset();
    this.phase = 'searching';
    socket.send({ t: 'find', mood: mood.current });
  }

  cancel() { this.phase = 'idle'; socket.send({ t: 'cancel' }); }
  leave() { socket.send({ t: 'leave' }); }
  block() { socket.send({ t: 'block' }); }
  report(reason: ReportReason) { socket.send({ t: 'report', reason }); }
  react(seq: number, emoji: Emoji | undefined) { reactions.open = reactions.all = 0; void this.#wire.sendReact(seq, emoji); }

  home() { this.#reset(); this.phase = 'idle'; }

  findNew() {
    if (this.phase === 'chat') this.leave();
    this.find();
  }

  say(text: string) {
    const key = crypto.randomUUID();
    const re = reply.take();
    this.items.push({ kind: 'msg', key, seq: 0, from: 'me', text, state: 'sending', re });
    void this.#wire.sendSay(key, text, re, this.#lastSeq);
  }

  sayVoice(note: VoiceNote) {
    const key = crypto.randomUUID();
    const { ms, peaks } = note;
    const re = reply.take();
    this.items.push({ kind: 'voice', key, seq: 0, from: 'me', ms, peaks, url: URL.createObjectURL(note.audio), state: 'sending', note, re });
    void this.#wire.sendVoice(key, note, re);
  }

  retry(key: string) {
    const item = this.items.find((i) => i.key === key);
    if (item?.kind === 'level' || item?.state !== 'failed') return;
    item.state = 'sending';
    this.#resend(item);
  }

  #resend(item: Item) {
    if (item.kind === 'msg') void this.#wire.sendSay(item.key, item.text, item.re, this.#lastSeq);
    if (item.kind === 'voice' && item.note) void this.#wire.sendVoice(item.key, item.note, item.re);
  }

  #reopen() {
    if (this.phase === 'searching') socket.send({ t: 'find', mood: mood.current });
    if (this.phase !== 'chat') return;
    socket.send({ t: 'resume', after: this.#lastSeq });
    for (const item of this.items) if (item.kind !== 'level' && item.state === 'sending') this.#resend(item);
  }

  #receive(m: ServerMessage) {
    if ('contact' in m && m.contact && m.t !== 'room' && m.t !== 'offer') return; // a contact's chat: contacts/talk.svelte.ts
    switch (m.t) {
      case 'waiting':
        if (this.phase === 'chat') break;
        this.phase = 'searching';
        this.wide = !!m.wide;
        break;
      case 'room': {
        const fresh = this.phase !== 'chat';
        if (fresh) {
          this.#reset(false);
          this.startedAt = Date.now();
        }
        this.phase = 'chat';
        this.ended = '';
        score.set(m.level, m.turns, m.start, m.next);
        this.country = m.country ?? '';
        this.awayUntil = m.until ?? 0;
        this.wide = !!m.wide;
        void this.#wire.join(m.room, m.key, fresh).then(() => void (m.offer === 'saved' && this.#wire.keep()));
        break;
      }
      case 'key': this.#wire.setPeer(m.key); break;
      case 'offer': if (m.offer === 'saved') void this.#wire.keep(); break;
      case 'msg': this.#wire.enqueue((gen) => this.#message(m, gen)); break;
      case 'react': this.#wire.enqueue((gen) => this.#wire.readReact(m.seq, m, gen)); break;
      case 'xp':
        this.#wire.enqueue((gen) => {
          if (gen !== this.#wire.gen) return;
          if (m.milestone === 'level' && !this.items.some((i) => i.key === `level-${m.level}`)) this.#insert({ kind: 'level', key: `level-${m.level}`, level: m.level });
          score.earn(m.level, m.turns, m.start, m.next);
          if (m.milestone) score.celebrate(m.milestone);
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
      case 'banned': [this.phase, this.bannedUntil] = ['idle', m.until]; break;
      case 'error': {
        const item = this.items.find((i) => i.key === m.id);
        if (item?.kind === 'voice') item.state = 'failed';
        if (item?.kind !== 'msg') break;
        if (m.reason === 'encrypt') void this.#wire.sendSay(item.key, item.text, item.re, this.#lastSeq, true);
        else if (m.reason === 'filtered') item.state = 'blocked';
        else item.state = 'failed';
        break;
      }
    }
  }

  async #message(m: Extract<ServerMessage, { t: 'msg' }>, gen: number) {
    if (gen !== this.#wire.gen || m.seq <= this.#lastSeq) return;
    for (const r of m.reacts ?? []) void this.#wire.readReact(m.seq, r, gen);
    const mine = this.items.find((i) => i.key === m.id);
    if (m.from === 'me' && mine && mine.kind !== 'level') {
      this.#lastSeq = m.seq;
      mine.seq = m.seq;
      mine.state = 'sent';
      if (mine.kind === 'voice') mine.note = undefined;
      return score.said();
    }
    if (m.ms) return this.#voice(m, gen);
    const text = await this.#wire.readText(m, gen);
    if (text === null || gen !== this.#wire.gen) return;
    this.#lastSeq = m.seq;
    this.#insert({ kind: 'msg', key: m.id ?? `seq-${m.seq}`, seq: m.seq, from: m.from, text, state: 'sent', re: m.re });
  }

  async #voice(m: Extract<ServerMessage, { t: 'msg' }>, gen: number) {
    const voice = await this.#wire.readVoice(m, gen);
    if (!voice || gen !== this.#wire.gen) return;
    this.#lastSeq = m.seq;
    const key = m.id ?? `seq-${m.seq}`;
    this.#insert({ kind: 'voice', key, seq: m.seq, from: m.from, ms: m.ms ?? 0, ...voice, state: 'sent', re: m.re });
  }

  #insert(item: Item) {
    if (item.kind !== 'level' && item.from === 'them') score.heard();
    const unsent = this.items.findIndex((i) => i.kind !== 'level' && i.state === 'sending');
    this.items.splice(unsent === -1 ? this.items.length : unsent, 0, item);
  }

  #reset(clearKey = true) {
    this.#wire.reset(clearKey);
    player.stop();
    reactions.clear();
    reply.clear();
    for (const i of this.items) if (i.kind === 'voice' && i.url) URL.revokeObjectURL(i.url);
    this.items = [];
    this.#lastSeq = 0;
    score.reset();
    this.country = '';
    this.awayUntil = 0;
    this.ended = '';
    this.wide = false;
  }
}

export const chat = new Chat();
