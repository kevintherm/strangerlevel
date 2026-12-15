import { anchor } from '$lib/chat/anchor';
import { socket } from '$lib/realtime/socket.svelte';
import type { CallView, ServerMessage } from '$lib/realtime/protocol';
import { media } from './media.svelte';
import { Peer, type Signal } from './peer';

const none: CallView = { state: '' };

/**
 * The Lv 4 video call of the stranger chat. The server keeps who asked and
 * whether it's ringing or live, and passes on what the phones say to
 * connect; the video goes phone to phone.
 */
class Call {
  view = $state<CallView>(none);
  /** The call screen covers the chat. The down arrow uncovers it; the call goes on. */
  shown = $state(false);
  /** Their video stays blurred until this phone chooses to see it. */
  blurred = $state(true);
  /** When the live call started, on this phone's clock. */
  since = $state(0);
  remote = $state<MediaStream | null>(null);
  /** The message field over the call is open. */
  writing = $state(false);
  /** The sheet the chat shows: asking, or the camera wouldn't open. */
  sheet = $state<'' | 'ask' | 'camera'>('');
  /** The locked camera button was tapped below Lv 4. */
  lockTip = $state(false);

  #peer: Peer | null = null;
  #early: { gen: number; s: Signal }[] = [];
  #then: 'ask' | 'yes' = 'ask'; // what joining without the camera goes on to do
  #room = '';
  #tipTimer: ReturnType<typeof setTimeout> | undefined;

  constructor() {
    socket.on((m) => this.#receive(m));
  }

  get ringing() { return this.view.state === 'ringing'; }
  get live() { return this.view.state === 'live'; }
  get audioOnly() { return !!this.view.audio; }

  /** Finished calls whose cards sit under the chat item with this key ('' for the top). */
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
  async askVoice() { if (await media.openAudio()) socket.send({ t: 'call', act: 'voice' }); }
  async yesVoice() { if (await media.openAudio()) socket.send({ t: 'call', act: 'yes' }); }
  no() { socket.send({ t: 'call', act: 'no' }); }
  cancel() { socket.send({ t: 'call', act: 'cancel' }); }
  end() { socket.send({ t: 'call', act: 'end' }); }

  /** After the camera sheet: go on with the mic only. */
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
    socket.send({ t: 'call', act });
    this.shown = true;
  }

  #receive(m: ServerMessage) {
    switch (m.t) {
      case 'room':
        if (m.room !== this.#room) this.#reset();
        this.#room = m.room;
        break;
      case 'ended': this.#stop(); break;
      case 'call': this.#view(m.call); break;
      case 'signal': this.#signal(m.gen, m.signal); break;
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
        void media.open(); // back after a reload: the preview again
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

  /** Back in a live call after a reload: both phones start a new connection. */
  async #rejoin(gen: number, audio = false) {
    if (audio) {
      await media.openAudio();
    } else {
      this.shown = true;
      if (!(await media.open())) await media.withoutCamera();
    }
    socket.send({ t: 'call', act: 'restart', gen });
  }

  #connect(v: CallView) {
    this.#peer?.close();
    this.remote = null;
    const gen = v.gen ?? 0;
    const offerer = v.by === 'me';
    this.#peer = new Peer(gen, offerer, v.ice ?? [], media.stream, {
      send: (s) => socket.send({ t: 'signal', gen, signal: JSON.stringify(s) }),
      remote: (stream) => (this.remote = new MediaStream(stream.getTracks())), // a new object for each track, so the screen redraws
      // The one who asked starts over, so the two don't both ask.
      failed: () => offerer && this.live && socket.send({ t: 'call', act: 'restart', gen }),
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
