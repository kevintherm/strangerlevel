import type { Item } from '$lib/chat/items';
import { Score } from '$lib/chat/score.svelte';
import type { Talk } from '$lib/chat/talk.svelte';
import type { ServerMessage } from '$lib/realtime/protocol';
import { socket } from '$lib/realtime/socket.svelte';
import { isEmoji, reactions, type Emoji } from '$lib/reactions/reactions.svelte';
import { reply } from '$lib/reply/reply.svelte';
import { player } from '$lib/voice/player.svelte';
import { flatPeaks, pack, unpack, type VoiceNote } from '$lib/voice/pack';
import { contacts } from './contacts.svelte';

type Msg = Extract<ServerMessage, { t: 'msg' }>;
type History = Extract<ServerMessage, { t: 'history' }>;

/**
 * The open contact's chat. Unlike a stranger's, it is kept on the server and
 * isn't encrypted: messages load from its history, older pages on demand,
 * and voice notes download on their own.
 */
class ContactTalk implements Talk {
  id = $state(0);
  items = $state<Item[]>([]);
  score = new Score();
  /** There are older messages to load. */
  more = $state(false);
  loading = $state(false);
  /** The contact was deleted, by either of the two. */
  gone = $state(false);

  constructor() {
    socket.on((m) => this.#receive(m));
    socket.onOpen(() => this.id && this.#reopen());
  }

  open(id: number) {
    this.close();
    [this.id, contacts.open, this.gone, this.loading] = [id, id, false, true];
    const k = contacts.find(id);
    if (k) this.score.set(k.level, k.turns, k.start, k.next);
    socket.send({ t: 'history', contact: id });
  }

  close() {
    player.stop();
    reactions.clear();
    reply.clear();
    for (const i of this.items) if (i.kind === 'voice' && i.url) URL.revokeObjectURL(i.url);
    [this.items, this.id, contacts.open, this.more] = [[], 0, 0, false];
    this.score.reset();
  }

  older() {
    const first = this.items.find((i) => i.kind !== 'level' && i.seq);
    if (!first || first.kind === 'level' || !this.more || this.loading) return;
    this.loading = true;
    socket.send({ t: 'history', contact: this.id, before: first.seq });
  }

  say(text: string) {
    const item: Item = { kind: 'msg', key: crypto.randomUUID(), seq: 0, from: 'me', text, state: 'sending', re: reply.take(), at: Date.now() };
    this.items.push(item);
    this.#send(item);
  }

  sayVoice(note: VoiceNote) {
    const { ms, peaks } = note;
    const item: Item = { kind: 'voice', key: crypto.randomUUID(), seq: 0, from: 'me', ms, peaks, url: URL.createObjectURL(note.audio), state: 'sending', note, re: reply.take(), at: Date.now() };
    this.items.push(item);
    this.#send(item);
  }

  retry(key: string) {
    const item = this.items.find((i) => i.key === key);
    if (item?.kind === 'level' || item?.state !== 'failed') return;
    item.state = 'sending';
    this.#send(item);
  }

  react(seq: number, emoji: Emoji | undefined) {
    reactions.open = reactions.all = 0;
    socket.send({ t: 'react', contact: this.id, seq, text: emoji ?? '' });
  }

  async #send(item: Item) {
    const contact = this.id;
    if (item.kind === 'msg') socket.send({ t: 'say', contact, id: item.key, text: item.text, re: item.re });
    if (item.kind === 'voice' && item.note) {
      const audio = toBase64(await pack(item.note));
      socket.send({ t: 'voice', contact, id: item.key, audio, ms: item.ms, re: item.re });
    }
  }

  #reopen() {
    for (const i of this.items) if (i.kind !== 'level' && i.state === 'sending') this.#send(i);
    socket.send({ t: 'history', contact: this.id });
  }

  #receive(m: ServerMessage) {
    // Opened before the list came (a reload): its level comes with the list.
    const k = m.t === 'contacts' && this.id ? contacts.find(this.id) : undefined;
    if (k && this.score.turns !== k.turns) this.score.set(k.level, k.turns, k.start, k.next);
    if (!this.id || !('contact' in m) || m.contact !== this.id) return;
    switch (m.t) {
      case 'history': this.#history(m); break;
      case 'msg': this.#message(m); break;
      case 'react': reactions.set(m.seq, m.from, isEmoji(m.text) ? m.text : undefined); break;
      case 'xp':
        if (m.milestone === 'level') this.#insert({ kind: 'level', key: `level-${m.level}`, level: m.level });
        this.score.earn(m.level, m.turns ?? 0, m.start ?? 0, m.next ?? 0);
        if (m.milestone) this.score.celebrate(m.milestone);
        break;
      case 'error': {
        const item = this.items.find((i) => i.key === m.id);
        if (item && item.kind !== 'level') item.state = 'failed';
        break;
      }
      case 'forgot': this.gone = true; break;
    }
  }

  #history(m: History) {
    this.loading = false;
    this.more = !!m.more;
    const have = new Set(this.items.map((i) => (i.kind === 'level' ? -1 : i.seq)));
    const fresh = (m.msgs ?? []).filter((x) => !have.has(x.seq)).map((x) => this.#item(x));
    if (m.before) this.items.unshift(...fresh);
    else for (const item of fresh) this.#insert(item);
    for (const item of fresh) if (item.kind === 'voice') void this.#download(item.key, item.seq);
    this.#read();
  }

  #message(m: Msg) {
    const mine = m.from === 'me' ? this.items.find((i) => i.key === m.id) : undefined;
    if (mine && mine.kind !== 'level') {
      [mine.seq, mine.state, mine.at] = [m.seq, 'sent', m.at];
      if (mine.kind === 'voice') mine.note = undefined;
      this.score.said();
    } else if (!this.items.some((i) => i.kind !== 'level' && i.seq === m.seq)) {
      const item = this.#item(m);
      this.#insert(item);
      if (item.kind === 'voice') void this.#download(item.key, item.seq);
      if (m.from === 'them') this.score.heard();
    }
    this.#read();
  }

  #item(m: Msg): Item {
    for (const r of m.reacts ?? []) reactions.set(m.seq, r.from, isEmoji(r.emoji) ? r.emoji : undefined);
    const base = { key: m.from === 'me' && m.id ? m.id : `seq-${m.seq}`, seq: m.seq, from: m.from, re: m.re, at: m.at };
    if (m.ms) return { ...base, kind: 'voice', ms: m.ms, peaks: flatPeaks(), url: '', state: 'loading' };
    return { ...base, kind: 'msg', text: m.text ?? '', state: 'sent' };
  }

  /** Keeps what's still sending at the end. */
  #insert(item: Item) {
    const unsent = this.items.findIndex((i) => i.kind !== 'level' && i.seq === 0);
    this.items.splice(unsent === -1 ? this.items.length : unsent, 0, item);
  }

  async #download(key: string, seq: number) {
    const voice = await fetch(`/voice/${seq}`)
      .then((r) => (r.ok ? r.arrayBuffer() : null))
      .then((b) => b && unpack(new Uint8Array(b)))
      .catch(() => null);
    const item = this.items.find((i) => i.key === key);
    if (item?.kind !== 'voice') return;
    if (voice) [item.url, item.peaks] = [URL.createObjectURL(voice.audio), voice.peaks];
    item.state = 'sent';
  }

  #read() {
    const last = this.items.filter((i) => i.kind !== 'level' && i.seq > 0).at(-1);
    if (!last || last.kind === 'level') return;
    socket.send({ t: 'read', contact: this.id, seq: last.seq });
    const k = contacts.find(this.id);
    if (k) k.unread = 0;
  }
}

function toBase64(bytes: Uint8Array) {
  let s = '';
  for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
  return btoa(s);
}

export const talk = new ContactTalk();
