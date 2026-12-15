import { i18n } from '$lib/i18n/i18n.svelte';
import { plainMessages, type ServerMessage } from '$lib/realtime/protocol';
import { socket } from '$lib/realtime/socket.svelte';
import { isEmoji, reactions, type Emoji } from '$lib/reactions/reactions.svelte';
import { flatPeaks, pack, unpack, type VoiceNote } from '$lib/voice/pack';
import { RoomCrypto } from './e2e';

type Msg = Extract<ServerMessage, { t: 'msg' }>;

/**
 * Bridges the chat store with RoomCrypto and the WebSocket: handles key
 * exchange on room entry, encrypts outgoing messages past plainMessages,
 * and serializes incoming decryptions so messages stay in order.
 */
export class ChatWire {
  #e2e = new RoomCrypto();
  #gen = 0;
  #recv = Promise.resolve();

  get gen() {
    return this.#gen;
  }

  /** Enqueues fn so async decryptions and XP events apply in arrival order. */
  enqueue(fn: (gen: number) => void | Promise<void>) {
    const gen = this.#gen;
    this.#recv = this.#recv.then(() => fn(gen)).catch(() => {});
  }

  async join(roomId: string, peerKey: string | undefined, fresh: boolean) {
    const gen = this.#gen;
    const pub = await this.#e2e.enter(roomId, peerKey);
    if (gen !== this.#gen || !pub) return;
    socket.send({ t: 'key', key: pub });
    if (fresh) socket.send({ t: 'resume', after: 0 });
  }

  /** Seals game text (a Ngobrol answer) with the room key; null if keys aren't ready. */
  async seal(text: string): Promise<{ cipher: string; iv: string } | null> {
    if (!(await this.#e2e.whenReady())) return null;
    const { cipher, iv } = await this.#e2e.encrypt(text);
    return { cipher, iv };
  }

  async open(cipher: string, iv: string): Promise<string | null> {
    return (await this.#e2e.whenReady()) ? this.#e2e.decrypt(cipher, iv) : null;
  }

  /** Once both saved: hands the server the room key, so the chat goes into the contact's history. */
  async keep() {
    const gen = this.#gen;
    if (!(await this.#e2e.whenReady()) || gen !== this.#gen) return;
    const key = await this.#e2e.exportKey();
    if (key && gen === this.#gen) socket.send({ t: 'keep', key });
  }

  setPeer(key: string) {
    void this.#e2e.setPeer(key);
  }

  /** re is the message it replies to: only its number goes out, never its text. */
  async sendSay(id: string, text: string, re: number | undefined, lastSeq: number, forceEncrypt = false) {
    const gen = this.#gen;
    if (!forceEncrypt && lastSeq < plainMessages) {
      socket.send({ t: 'say', id, text, re });
      return;
    }
    if (!(await this.#e2e.whenReady()) || gen !== this.#gen) return;
    const box = await this.#e2e.encrypt(text);
    if (gen !== this.#gen) return;
    socket.send({ t: 'say', id, ...box, re });
  }

  async readText(m: Msg, gen: number): Promise<string | null> {
    if (!m.cipher || !m.iv) return m.text ?? '';
    const ok = await this.#e2e.whenReady();
    if (gen !== this.#gen) return null;
    const plain = ok ? await this.#e2e.decrypt(m.cipher, m.iv) : null;
    if (gen !== this.#gen) return null;
    return plain ?? i18n.t('cantDecrypt');
  }

  /** Voice notes are always encrypted: they unlock long after plainMessages. */
  async sendVoice(id: string, note: VoiceNote, re?: number) {
    const gen = this.#gen;
    if (!(await this.#e2e.whenReady()) || gen !== this.#gen) return;
    const box = await this.#e2e.encryptBytes(await pack(note));
    if (gen !== this.#gen) return;
    socket.send({ t: 'voice', id, ...box, ms: note.ms, re });
  }

  /** A received voice note as a playable URL, '' when its audio is gone. */
  async readVoice(m: Msg, gen: number): Promise<{ url: string; peaks: number[] } | null> {
    const gone = { url: '', peaks: flatPeaks() };
    if (!m.cipher || !m.iv) return gone;
    const ok = await this.#e2e.whenReady();
    if (gen !== this.#gen) return null;
    const bytes = ok ? await this.#e2e.decryptBytes(m.cipher, m.iv) : null;
    if (gen !== this.#gen) return null;
    const voice = bytes && unpack(bytes);
    return voice ? { url: URL.createObjectURL(voice.audio), peaks: voice.peaks } : gone;
  }

  /** Reactions are always encrypted: the server never knows which one it is. */
  async sendReact(seq: number, emoji: Emoji | undefined) {
    if (!emoji) return socket.send({ t: 'react', seq });
    const gen = this.#gen;
    if (!(await this.#e2e.whenReady()) || gen !== this.#gen) return;
    const { cipher, iv } = await this.#e2e.encrypt(emoji);
    if (gen === this.#gen) socket.send({ t: 'react', seq, cipher, iv });
  }

  /** Shows a received reaction; one taken back, or unreadable, clears it. */
  async readReact(seq: number, r: { from: 'me' | 'them'; cipher?: string; iv?: string }, gen: number) {
    let plain: string | null = null;
    if (r.cipher && r.iv && (await this.#e2e.whenReady()) && gen === this.#gen) {
      plain = await this.#e2e.decrypt(r.cipher, r.iv);
    }
    if (gen === this.#gen) reactions.set(seq, r.from, isEmoji(plain) ? plain : undefined);
  }

  reset(clearKey = true) {
    this.#gen++;
    this.#recv = Promise.resolve();
    if (clearKey) this.#e2e.clear();
  }

  clearKey() {
    this.#e2e.clear();
  }
}
