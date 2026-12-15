import { blockedBy, type Blocked } from '$lib/components/allow';
import { tokens } from '$design';
import { maxVoiceMs, minVoiceMs } from '$lib/realtime/protocol';
import { toPeaks, type VoiceNote } from './pack';

const types = ['audio/webm;codecs=opus', 'audio/mp4', 'audio/ogg;codecs=opus', 'audio/webm'];
const sampleEvery = 100; // ms between level samples
const liveBars = 30;

/**
 * Records one voice note at a time, while the button is held or, once
 * locked, until sent or deleted. It stops itself at a minute and waits there.
 */
class Recorder {
  state = $state<'idle' | 'starting' | 'recording' | 'full'>('idle');
  elapsed = $state(0);
  /** The latest levels, 0 to 1, oldest first, for the live waveform. */
  live = $state<number[]>(Array(liveBars).fill(0));
  /** Why the mic can't record: the browser refused it, or it's busy or missing. The chat explains. */
  problem = $state<'' | 'denied' | 'busy'>('');
  /** Refused: by the browser for this site, or by the phone for the whole browser. */
  blocked = $state<Blocked>('site');
  /** The browser is slow to answer its mic prompt: the chat says where to look. */
  waiting = $state(false);

  #stream: MediaStream | null = null;
  #media: MediaRecorder | null = null;
  #audio: AudioContext | null = null;
  #analyser: AnalyserNode | null = null;
  #timer: ReturnType<typeof setInterval> | undefined;
  #levels: number[] = [];
  #startedAt = 0;
  #done: Promise<Blob> = Promise.resolve(new Blob());
  #asks = 0;
  #drop = false;

  // A tap while the browser hasn't answered asks again: some browsers fold
  // their prompt away, and the mic would look dead. The latest ask wins.
  async start() {
    if (this.state === 'recording' || this.state === 'full') return;
    const ask = ++this.#asks;
    this.#drop = false;
    this.state = 'starting';
    setTimeout(() => (this.waiting = this.state === 'starting' && ask === this.#asks), tokens.duration.micWait);
    let stream: MediaStream;
    try {
      stream = await navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: true, noiseSuppression: true } });
    } catch (e) {
      if (ask !== this.#asks || this.state !== 'starting') return;
      this.#clear();
      const refused = !(e instanceof DOMException) || e.name === 'NotAllowedError' || e.name === 'SecurityError';
      if (refused) this.blocked = await blockedBy('microphone');
      this.problem = refused ? 'denied' : 'busy';
      return;
    }
    if (ask !== this.#asks || this.state !== 'starting') return stream.getTracks().forEach((t) => t.stop());
    if (this.#drop) {
      stream.getTracks().forEach((t) => t.stop());
      return this.#clear();
    }
    this.waiting = false;
    try {
      this.#record(stream);
    } catch {
      // The phone can't record this way after all: let go of the mic.
      stream.getTracks().forEach((t) => t.stop());
      this.#halt();
      this.#clear();
      this.problem = 'busy';
    }
  }

  #record(stream: MediaStream) {
    const mimeType = types.find((t) => MediaRecorder.isTypeSupported(t));
    const media = new MediaRecorder(stream, { mimeType, audioBitsPerSecond: 32_000 });
    const chunks: Blob[] = [];
    media.ondataavailable = (e) => chunks.push(e.data);
    this.#done = new Promise((resolve) => {
      media.onstop = () => resolve(new Blob(chunks, { type: media.mimeType || mimeType }));
    });
    media.start();

    this.#audio = new AudioContext();
    this.#analyser = this.#audio.createAnalyser();
    this.#analyser.fftSize = 512;
    this.#audio.createMediaStreamSource(stream).connect(this.#analyser);
    void this.#audio.resume();

    this.#stream = stream;
    this.#media = media;
    this.#levels = [];
    this.#startedAt = performance.now();
    this.elapsed = 0;
    this.state = 'recording';
    this.#timer = setInterval(() => this.#sample(), sampleEvery);
  }

  /** Let go before the mic opened: keep the browser's prompt, but record nothing once it answers. */
  drop() {
    if (this.state === 'starting') this.#drop = true;
    else this.cancel();
  }

  cancel() {
    this.#halt();
    this.#clear();
  }

  /** Stops and hands over the voice note, or null when it is under a second. */
  async finish(): Promise<VoiceNote | null> {
    if (this.state !== 'recording' && this.state !== 'full') return null;
    const ms = Math.min(maxVoiceMs, Math.round(this.state === 'full' ? this.elapsed : performance.now() - this.#startedAt));
    const peaks = toPeaks(this.#levels);
    this.#halt();
    const audio = await this.#done;
    this.#clear();
    return ms < minVoiceMs || !audio.size ? null : { audio, ms, peaks };
  }

  #sample() {
    this.elapsed = Math.min(maxVoiceMs, performance.now() - this.#startedAt);
    const level = this.#level();
    this.#levels.push(level);
    this.live = [...this.live.slice(1 - liveBars), level];
    if (this.elapsed >= maxVoiceMs) {
      this.#halt();
      this.state = 'full';
    }
  }

  /** How loud the mic is right now, 0 to 1. */
  #level() {
    if (!this.#analyser) return 0;
    const data = new Float32Array(this.#analyser.fftSize);
    this.#analyser.getFloatTimeDomainData(data);
    let sum = 0;
    for (const v of data) sum += v * v;
    return Math.min(1, Math.sqrt(sum / data.length) * 4);
  }

  #halt() {
    clearInterval(this.#timer);
    if (this.#media?.state === 'recording') this.#media.stop();
    this.#stream?.getTracks().forEach((t) => t.stop());
    void this.#audio?.close();
    this.#media = this.#stream = this.#audio = this.#analyser = null;
  }

  #clear() {
    this.state = 'idle';
    this.waiting = false;
    this.elapsed = 0;
    this.live = Array(liveBars).fill(0);
  }
}

export const recorder = new Recorder();
