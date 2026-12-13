import { maxVoiceMs, minVoiceMs } from '$lib/realtime/protocol';
import { toPeaks, type VoiceNote } from './pack';

const types = ['audio/webm;codecs=opus', 'audio/mp4', 'audio/ogg;codecs=opus', 'audio/webm'];
const sampleEvery = 100; // ms between level samples
const liveBars = 30;

/**
 * Records one voice note at a time. A tap starts it; it stops itself at a
 * minute and waits there to be sent or deleted.
 */
class Recorder {
  state = $state<'idle' | 'starting' | 'recording' | 'full'>('idle');
  elapsed = $state(0);
  /** The latest levels, 0 to 1, oldest first, for the live waveform. */
  live = $state<number[]>(Array(liveBars).fill(0));
  /** The browser refused the mic: the chat shows how to allow it. */
  denied = $state(false);

  #stream: MediaStream | null = null;
  #media: MediaRecorder | null = null;
  #audio: AudioContext | null = null;
  #analyser: AnalyserNode | null = null;
  #timer: ReturnType<typeof setInterval> | undefined;
  #levels: number[] = [];
  #startedAt = 0;
  #done: Promise<Blob> = Promise.resolve(new Blob());

  async start() {
    if (this.state !== 'idle') return;
    this.state = 'starting';
    let stream: MediaStream;
    try {
      stream = await navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: true, noiseSuppression: true } });
    } catch {
      this.state = 'idle';
      this.denied = true;
      return;
    }
    if (this.state !== 'starting') return stream.getTracks().forEach((t) => t.stop());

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
    this.elapsed = 0;
    this.live = Array(liveBars).fill(0);
  }
}

export const recorder = new Recorder();
