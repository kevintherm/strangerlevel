// End-to-end encryption for one chat room: ECDH P-256 key agreement, HKDF-SHA-256
// key derivation bound to the room ID, and AES-256-GCM per message. The keypair
// lives in localStorage, so a reload or a closed tab can still read the chat it
// rejoins. It's removed when the chat ends or the next one starts.

const storageKey = 'sl.e2e';
const ecdh = { name: 'ECDH', namedCurve: 'P-256' } as const;
const encoder = new TextEncoder();
const decoder = new TextDecoder();
const hkdfInfo = encoder.encode('strangerlevel-e2e-v1');

interface SavedRoom {
  room: string;
  pub: string;
  priv: JsonWebKey;
  peer?: string;
}

export class RoomCrypto {
  #room = '';
  #pub = '';
  #priv: CryptoKey | null = null;
  #peer = '';
  #aes: CryptoKey | null = null;
  #entering: Promise<string> | null = null;
  #waiters: Array<(ready: boolean) => void> = [];

  /** Joins or restores roomId, returning this tab's base64 public key. */
  enter(roomId: string, peerKey?: string): Promise<string> {
    if (this.#room === roomId && this.#pub) {
      if (peerKey && peerKey !== this.#peer) void this.setPeer(peerKey);
      return Promise.resolve(this.#pub);
    }
    this.#resetState();
    this.#room = roomId;
    this.#entering = this.#init(roomId, peerKey);
    return this.#entering;
  }

  /** Stores the partner's public key and derives the shared AES-GCM key. */
  async setPeer(peerKey: string) {
    if (!peerKey || peerKey === this.#peer) return;
    const room = this.#room;
    if (this.#entering) await this.#entering;
    if (this.#room !== room || !this.#priv) return;
    await this.#derive(room, peerKey);
  }

  /** Resolves true once the room key is derived, or false if the room cleared. */
  whenReady(): Promise<boolean> {
    if (this.#aes) return Promise.resolve(true);
    return new Promise((resolve) => this.#waiters.push(resolve));
  }

  async encrypt(text: string): Promise<{ cipher: string; iv: string; len: number }> {
    const box = await this.encryptBytes(encoder.encode(text));
    return { ...box, len: [...text.trim()].length };
  }

  async decrypt(cipher: string, iv: string): Promise<string | null> {
    const bytes = await this.decryptBytes(cipher, iv);
    return bytes && decoder.decode(bytes);
  }

  /** Encrypts raw bytes, such as a voice note, with the room ID as AAD. */
  async encryptBytes(plain: Uint8Array<ArrayBuffer>): Promise<{ cipher: string; iv: string }> {
    if (!this.#aes) throw new Error('room key not ready');
    const iv = crypto.getRandomValues(new Uint8Array(12));
    const aad = encoder.encode(this.#room);
    const buf = await crypto.subtle.encrypt({ name: 'AES-GCM', iv, additionalData: aad }, this.#aes, plain);
    return { cipher: toBase64(new Uint8Array(buf)), iv: toBase64(iv) };
  }

  async decryptBytes(cipher: string, iv: string): Promise<Uint8Array | null> {
    if (!this.#aes) return null;
    try {
      const aad = encoder.encode(this.#room);
      const buf = await crypto.subtle.decrypt(
        { name: 'AES-GCM', iv: fromBase64(iv), additionalData: aad },
        this.#aes,
        fromBase64(cipher),
      );
      return new Uint8Array(buf);
    } catch {
      return null;
    }
  }

  /** The room key, base64, or null before it's derived. */
  async exportKey(): Promise<string | null> {
    return this.#aes && toBase64(new Uint8Array(await crypto.subtle.exportKey('raw', this.#aes)));
  }

  clear() {
    this.#resetState();
    try {
      localStorage.removeItem(storageKey);
    } catch {
      // storage disabled
    }
  }

  async #init(roomId: string, peerKey?: string): Promise<string> {
    const saved = loadSaved(roomId);
    let peer = peerKey ?? saved?.peer ?? '';

    if (saved) {
      this.#priv = await crypto.subtle.importKey('jwk', saved.priv, ecdh, true, ['deriveBits']);
      this.#pub = saved.pub;
    } else {
      const pair = await crypto.subtle.generateKey(ecdh, true, ['deriveBits']);
      const rawPub = new Uint8Array(await crypto.subtle.exportKey('raw', pair.publicKey));
      const priv = await crypto.subtle.exportKey('jwk', pair.privateKey);
      if (this.#room !== roomId) return '';
      this.#priv = pair.privateKey;
      this.#pub = toBase64(rawPub);
      saveRoom({ room: roomId, pub: this.#pub, priv, peer: peer || undefined });
    }

    if (peer && this.#room === roomId) await this.#derive(roomId, peer);
    return this.#pub;
  }

  async #derive(roomId: string, peerKey: string) {
    if (!this.#priv) return;
    const imported = await crypto.subtle.importKey('raw', fromBase64(peerKey), ecdh, false, []);
    const bits = await crypto.subtle.deriveBits({ name: 'ECDH', public: imported }, this.#priv, 256);
    const base = await crypto.subtle.importKey('raw', bits, 'HKDF', false, ['deriveKey']);
    const aes = await crypto.subtle.deriveKey(
      { name: 'HKDF', hash: 'SHA-256', salt: encoder.encode(roomId), info: hkdfInfo },
      base,
      { name: 'AES-GCM', length: 256 },
      true, // exportable: once two save each other, the chat goes to the server (keep)
      ['encrypt', 'decrypt'],
    );
    if (this.#room !== roomId) return;
    this.#peer = peerKey;
    this.#aes = aes;
    const saved = loadSaved(roomId);
    if (saved && saved.peer !== peerKey) saveRoom({ ...saved, peer: peerKey });
    this.#flush(true);
  }

  #resetState() {
    this.#flush(false);
    this.#room = '';
    this.#pub = '';
    this.#priv = null;
    this.#peer = '';
    this.#aes = null;
    this.#entering = null;
  }

  #flush(ready: boolean) {
    const list = this.#waiters;
    this.#waiters = [];
    for (const resolve of list) resolve(ready);
  }
}

function loadSaved(roomId: string): SavedRoom | null {
  try {
    const raw = localStorage.getItem(storageKey);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as SavedRoom;
    return parsed.room === roomId && parsed.pub && parsed.priv ? parsed : null;
  } catch {
    return null;
  }
}

function saveRoom(data: SavedRoom) {
  try {
    localStorage.setItem(storageKey, JSON.stringify(data));
  } catch {
    // storage full or unavailable
  }
}

function toBase64(bytes: Uint8Array): string {
  let out = '';
  // In chunks: a voice note is hundreds of kilobytes.
  for (let i = 0; i < bytes.length; i += 0x8000) out += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
  return btoa(out);
}

function fromBase64(encoded: string): Uint8Array<ArrayBuffer> {
  const bin = atob(encoded);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}
