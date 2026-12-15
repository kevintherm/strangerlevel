import type { ContactInfo, OfferState, ReportReason, ServerMessage } from '$lib/realtime/protocol';
import { socket } from '$lib/realtime/socket.svelte';

/**
 * The saved contacts, whether this device signed in with Google, and where
 * saving the current stranger stands. The server keeps all of it; this
 * mirrors it, and keeps the list's previews and unread counts current as
 * messages come in.
 */
class Contacts {
  list = $state<ContactInfo[]>([]);
  signed = $state(false);
  /** Google sign-in is set up on the server. */
  google = $state(false);
  /** Saving the current stranger as a contact. */
  offer = $state<OfferState>('');
  saved = $state(0);
  /** The stranger chat's message the ask came after: its card shows there. */
  after = $state(0);
  /** The contact whose chat is open: its messages are read as they come. */
  open = $state(0);

  unread = $derived(this.list.reduce((n, k) => n + k.unread, 0));

  constructor() {
    socket.on((m) => this.#receive(m));
    socket.onOpen(() => socket.send({ t: 'contacts' }));
  }

  find(id: number) {
    return this.list.find((k) => k.id === id);
  }

  /** Asks the server whether Google sign-in is set up, once. */
  checkGoogle() {
    if (this.#asked) return;
    this.#asked = true;
    fetch('/online', { cache: 'no-store' })
      .then((r) => r.json())
      .then((body: { google?: boolean }) => (this.google = !!body.google))
      .catch(() => (this.#asked = false));
  }

  #asked = false;

  save() { socket.send({ t: 'save' }); }
  unsave() { socket.send({ t: 'unsave' }); }
  rename(id: number, name: string) {
    const k = this.find(id);
    if (k) k.name = name;
    socket.send({ t: 'rename', contact: id, name });
  }
  forget(id: number) { socket.send({ t: 'forget', contact: id }); }
  block(id: number) { socket.send({ t: 'block', contact: id }); }
  report(id: number, reason: ReportReason) { socket.send({ t: 'report', contact: id, reason }); }
  signOut() { socket.send({ t: 'signout' }); }

  #receive(m: ServerMessage) {
    switch (m.t) {
      case 'hello': this.signed = !!m.signed; break;
      case 'contacts': this.list = m.contacts ?? []; break;
      case 'presence': {
        const k = this.find(m.contact);
        if (k) k.online = m.online;
        break;
      }
      case 'photo': {
        if (!m.contact) break;
        const k = this.find(m.contact);
        if (k) k.photo = !!m.photo;
        break;
      }
      case 'room':
        [this.offer, this.saved, this.after] = [m.offer ?? '', m.contact ?? 0, m.after ?? 0];
        break;
      case 'offer':
        [this.offer, this.saved, this.after] = [m.offer, m.contact ?? 0, m.after ?? 0];
        if (m.offer === 'saved') socket.send({ t: 'contacts' });
        break;
      case 'msg': {
        const k = m.contact ? this.find(m.contact) : undefined;
        if (!k) break;
        if (!k.last || m.seq >= k.last.seq) [k.last, k.at] = [m, m.at];
        if (m.from === 'them' && m.contact !== this.open) k.unread++;
        this.list.sort((a, b) => b.at - a.at);
        break;
      }
      case 'xp': {
        const k = m.contact ? this.find(m.contact) : undefined;
        if (k) Object.assign(k, { level: m.level, turns: m.turns ?? 0, start: m.start ?? 0, next: m.next ?? 0 });
        break;
      }
      case 'forgot': this.list = this.list.filter((k) => k.id !== m.contact); break;
      case 'signout': location.replace('/?contacts'); break;
    }
  }
}

export const contacts = new Contacts();
