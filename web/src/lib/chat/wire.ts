import { i18n } from '$lib/i18n/i18n.svelte';
import { plainMessages, type ServerMessage } from '$lib/realtime/protocol';
import { socket } from '$lib/realtime/socket.svelte';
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
    this.#recv = this.#recv.then(() => fn(gen));
  }

  async join(roomId: string, peerKey: string | undefined, fresh: boolean) {
    const gen = this.#gen;
    const pub = await this.#e2e.enter(roomId, peerKey);
    if (gen !== this.#gen || !pub) return;
    socket.send({ t: 'key', key: pub });
    if (fresh) socket.send({ t: 'resume', after: 0 });
  }

  setPeer(key: string) {
    void this.#e2e.setPeer(key);
  }

  async sendSay(id: string, text: string, lastSeq: number, forceEncrypt = false) {
    const gen = this.#gen;
    if (!forceEncrypt && lastSeq < plainMessages) {
      socket.send({ t: 'say', id, text });
      return;
    }
    if (!(await this.#e2e.whenReady()) || gen !== this.#gen) return;
    const box = await this.#e2e.encrypt(text);
    if (gen !== this.#gen) return;
    socket.send({ t: 'say', id, ...box });
  }

  async readText(m: Msg, gen: number): Promise<string | null> {
    if (!m.cipher || !m.iv) return m.text ?? '';
    const ok = await this.#e2e.whenReady();
    if (gen !== this.#gen) return null;
    const plain = ok ? await this.#e2e.decrypt(m.cipher, m.iv) : null;
    if (gen !== this.#gen) return null;
    return plain ?? i18n.t('cantDecrypt');
  }

  reset(clearKey = true) {
    this.#gen++;
    if (clearKey) this.#e2e.clear();
  }

  clearKey() {
    this.#e2e.clear();
  }
}
