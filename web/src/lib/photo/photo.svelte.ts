import { socket } from '$lib/realtime/socket.svelte';
import type { ServerMessage } from '$lib/realtime/protocol';

/**
 * Symmetric profile photo state (Lv 1–4 progressive server-side unblur).
 * A partner's photo is only visible when both people have uploaded one.
 */
function xsrf(): string {
  const raw = document.cookie.split('; ').find((c) => c.startsWith('XSRF-TOKEN='));
  return raw ? decodeURIComponent(raw.slice('XSRF-TOKEN='.length)) : '';
}

class Photo {
  /** Whether this device/account currently has a photo uploaded. */
  has = $state(false);
  /** Whether both people in the active stranger chat have photos. */
  peer = $state(false);
  /** Bumped on upload/delete/reveal changes to refresh image URLs. */
  ver = $state(0);
  busy = $state(false);
  error = $state<'invalid' | 'large' | 'failed' | ''>('');

  constructor() {
    socket.on((m) => this.#receive(m));
  }

  meUrl() {
    return this.has ? `/photo/me?v=${this.ver}` : '';
  }

  peerUrl(level: number) {
    return this.peer ? `/photo/peer?lv=${level}&v=${this.ver}` : '';
  }

  contactUrl(id: number, level: number, both: boolean) {
    return both ? `/photo/contact/${id}?lv=${level}&v=${this.ver}` : '';
  }

  async upload(file: File) {
    this.error = '';
    if (file.size > 2 * 1024 * 1024) {
      this.error = 'large';
      return false;
    }
    this.busy = true;
    try {
      const res = await fetch('/photo', {
        method: 'POST',
        headers: { 'Content-Type': file.type || 'application/octet-stream', 'X-XSRF-TOKEN': xsrf() },
        body: file,
      });
      if (!res.ok) {
        this.error = res.status === 413 ? 'large' : 'invalid';
        return false;
      }
      this.has = true;
      this.ver++;
      return true;
    } catch {
      this.error = 'failed';
      return false;
    } finally {
      this.busy = false;
    }
  }

  async remove() {
    this.error = '';
    this.busy = true;
    try {
      const res = await fetch('/photo', { method: 'DELETE', headers: { 'X-XSRF-TOKEN': xsrf() } });
      if (!res.ok) {
        this.error = 'failed';
        return false;
      }
      this.has = false;
      this.peer = false;
      this.ver++;
      return true;
    } catch {
      this.error = 'failed';
      return false;
    } finally {
      this.busy = false;
    }
  }

  #receive(m: ServerMessage) {
    switch (m.t) {
      case 'hello':
        this.has = !!m.photo;
        this.ver++;
        break;
      case 'room':
        this.peer = !!m.peerPhoto;
        this.ver++;
        break;
      case 'ended':
        this.peer = false;
        break;
      case 'photo':
        if (!m.contact) {
          this.has = !!m.photo;
          if (m.peerPhoto !== undefined) this.peer = m.peerPhoto;
        }
        this.ver++;
        break;
    }
  }
}

export const photo = new Photo();
