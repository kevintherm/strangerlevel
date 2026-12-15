import { anchor } from '$lib/chat/anchor';
import { tip } from '$lib/chat/tip.svelte';
import { socket } from '$lib/realtime/socket.svelte';
import type { CallView, ServerMessage } from '$lib/realtime/protocol';
import { media } from './media.svelte';
import { Peer, type Signal } from './peer';

const none: CallView = { state: '' };

/**
 * Video calls (Lv 4) and live game voice (Lv 3), scoped to either the stranger
 * chat (contact === 0) or an open saved contact (contact > 0).
 */
class Call {
  contact = $state(0);
  view = $state<CallView>(none);
  shown = $state(false);
  blurred = $state(true);
  since = $state(0);
  remote = $state<MediaStream | null>(null);
  writing = $state(false);
  sheet = $state<'' | 'ask' | 'camera'>('');
  lockTip = $state(false);

  #peer: Peer | null = null;
  #early: { gen: number; s: Signal }[] = [];
  #then: 'ask' | 'yes' = 'ask';
  #room = '';
  #tipTimer: ReturnType<typeof setTimeout> | undefined;

  constructor() {
    socket.on((m) => this.#receive(m));
  }

  /** Switch calls between the stranger chat (0) and an open contact chat. */
  useContact(id: number) {
    if (this.contact === id) return;
    if (this.contact && (this.ringing || this.live)) this.end();
    this.contact = id;
    this.#reset();
  }

  get ringing() { return this.view.state === 'ringing'; }
  get live() { return this.view.state === 'live'; }
  get audioOnly() { return !!this.view.audio; }
  get #scope() { return this.contact ? { contact: this.contact } : {}; }

  past(key: string) {
    return (this.view.past ?? []).map((p, i) => ({ ...p, i })).filter((p) => anchor(p.after) === key);
  }

  locked(ms: number) {
    this.lockTip = true;
    clearTimeout(this.#tipTimer);
    this.#tipTimer = setTimeout(() => (this.lockTip = false), ms);
  }

  async ask() { await this.#join('ask'); }
  async yes() { await this.#join('yes'); }
  async askVoice() { if (await media.openAudio()) socket.send({ t: 'call', ...this.#scope, act: 'voice' }); }
  async yesVoice() { if (await media.openAudio()) socket.send({ t: 'call', ...this.#scope, act: 'yes' }); }
  no() { socket.send({ t: 'call', ...this.#scope, act: 'no' }); }
  cancel() { socket.send({ t: 'call', ...this.#scope, act: 'cancel' }); }
  end() { socket.send({ t: 'call', ...this.#scope, act: 'end' }); }

  async withoutCamera() {
    this.sheet = '';
    await media.withoutCamera();
    this.#act(this.#then);
  }

  async flip() {
    const track = await media.flip();
    if (track) this.#peer?.replaceVideo(track);
  }

  async #join(act: 'ask' | 'yes') {
    this.sheet = '';
    if (!(await media.open())) {
      this.#then = act;
      this.sheet = 'camera';
      return;
    }
    this.#act(act);
  }

  #act(act: 'ask' | 'yes') {
    socket.send({ t: 'call', ...this.#scope, act });
    this.shown = true;
  }

  #receive(m: ServerMessage) {
    switch (m.t) {
      case 'room':
        if (this.contact) break;
        if (m.room !== this.#room) this.#reset();
        this.#room = m.room;
        break;
      case 'ended':
        if (!this.contact) this.#stop();
        break;
      case 'error':
        if (m.reason === 'offline' && m.contact && m.contact === this.contact) {
          this.#stop();
          tip.show('offline');
        }
        break;
      case 'call':
        if ((m.contact ?? 0) === this.contact) this.#view(m.call);
        break;
      case 'signal':
        if ((m.contact ?? 0) === this.contact) this.#signal(m.gen, m.signal);
        break;
    }
  }

  #view(v: CallView) {
    const was = this.view;
    this.view = v;
    if (v.state === '') return this.#stop();
    if (v.state === 'ringing' && v.by === 'them' && was.state !== 'ringing') navigator.vibrate?.([200, 100, 200]);
    if (v.state === 'ringing' && v.by === 'me' && !media.stream) {
      if (v.audio) void media.openAudio();
      else {
        void media.open();
        this.shown = true;
      }
    }
    if (v.state !== 'live') return;
    this.since = Date.now() - (v.ms ?? 0);
    if (was.state === 'ringing' && !v.audio) {
      this.shown = true;
      this.blurred = true;
    }
    if (this.#peer?.gen === v.gen) return;
    if (was.state === '' || !media.stream) void this.#rejoin(v.gen ?? 0, !!v.audio);
    else this.#connect(v);
  }

  async #rejoin(gen: number, audio = false) {
    if (audio) {
      await media.openAudio();
    } else {
      this.shown = true;
      if (!(await media.open())) await media.withoutCamera();
    }
    socket.send({ t: 'call', ...this.#scope, act: 'restart', gen });
  }

  #connect(v: CallView) {
    this.#peer?.close();
    this.remote = null;
    const gen = v.gen ?? 0;
    const offerer = v.by === 'me';
    const scope = this.#scope;
    this.#peer = new Peer(gen, offerer, v.ice ?? [], media.stream, {
      send: (s) => socket.send({ t: 'signal', ...scope, gen, signal: JSON.stringify(s) }),
      remote: (stream) => (this.remote = new MediaStream(stream.getTracks())),
      failed: () => offerer && this.live && socket.send({ t: 'call', ...scope, act: 'restart', gen }),
    });
    const early = this.#early.filter((e) => e.gen === gen);
    this.#early = [];
    for (const e of early) void this.#peer.receive(e.s);
  }

  #signal(gen: number, raw: string) {
    let s: Signal;
    try {
      s = JSON.parse(raw) as Signal;
    } catch {
      return;
    }
    if (this.#peer?.gen === gen) void this.#peer.receive(s);
    else if (!this.#peer || this.#peer.gen < gen) this.#early = [...this.#early, { gen, s }].slice(-50);
  }

  #stop() {
    this.#peer?.close();
    this.#peer = null;
    this.#early = [];
    media.close();
    this.remote = null;
    this.shown = this.writing = false;
    this.blurred = true;
  }

  #reset() {
    this.#stop();
    this.view = none;
    this.sheet = '';
  }
}

export const call = new Call();
