import { blockedBy, type Blocked } from '$lib/components/allow';

/** Why the camera couldn't open: the browser blocked it, or it's busy or missing. */
export type CamProblem = '' | 'blocked' | 'missing';

/**
 * This phone's camera and mic for a video call. Muting and turning the
 * camera off keep the tracks and only stop sending them, so the other side
 * doesn't have to reconnect.
 */
class Media {
  stream = $state<MediaStream | null>(null);
  micOn = $state(true);
  camOn = $state(true);
  facing = $state<'user' | 'environment'>('user');
  problem = $state<CamProblem>('');
  /** Blocked: by the browser for this site, or by the phone for the whole browser. */
  blocked = $state<Blocked>('site');

  /** Opens the camera and mic. False if the browser said no. */
  async open(): Promise<boolean> {
    if (this.stream) return true;
    if (!navigator.mediaDevices?.getUserMedia) {
      this.problem = 'missing'; // an insecure page has no camera at all
      return false;
    }
    try {
      this.#set(await navigator.mediaDevices.getUserMedia({ audio: voice, video: this.#video() }));
      return true;
    } catch (err) {
      const name = err instanceof DOMException ? err.name : '';
      const refused = name === 'NotAllowedError' || name === 'SecurityError';
      if (refused) this.blocked = await blockedBy('camera');
      this.problem = refused ? 'blocked' : 'missing';
      return false;
    }
  }

  /** Joins with the mic only, or with nothing if that's blocked too: they can still be seen and heard. */
  async withoutCamera() {
    this.problem = '';
    let stream = new MediaStream();
    try {
      stream = await navigator.mediaDevices.getUserMedia({ audio: voice });
    } catch {
      // listen only
    }
    this.#set(stream);
    this.camOn = false;
  }

  /** Opens only the mic for live voice during games. False if blocked or missing. */
  async openAudio(): Promise<boolean> {
    if (this.stream) return true;
    if (!navigator.mediaDevices?.getUserMedia) {
      this.problem = 'missing';
      return false;
    }
    try {
      this.#set(await navigator.mediaDevices.getUserMedia({ audio: voice }));
      this.camOn = false;
      return true;
    } catch (err) {
      const name = err instanceof DOMException ? err.name : '';
      const refused = name === 'NotAllowedError' || name === 'SecurityError';
      if (refused) this.blocked = await blockedBy('microphone');
      this.problem = refused ? 'blocked' : 'missing';
      return false;
    }
  }

  get hasCamera() {
    return !!this.stream?.getVideoTracks().length;
  }

  toggleMic() {
    this.micOn = !this.micOn;
    this.stream?.getAudioTracks().forEach((t) => (t.enabled = this.micOn));
  }

  toggleCam() {
    if (!this.hasCamera) return;
    this.camOn = !this.camOn;
    this.stream?.getVideoTracks().forEach((t) => (t.enabled = this.camOn));
  }

  /** Switches between the front and back camera; returns the new track to send. */
  async flip(): Promise<MediaStreamTrack | null> {
    const stream = this.stream;
    if (!stream || !this.hasCamera) return null;
    const facing = this.facing === 'user' ? 'environment' : 'user';
    try {
      const fresh = await navigator.mediaDevices.getUserMedia({ video: { ...this.#video(), facingMode: facing } });
      const track = fresh.getVideoTracks()[0];
      if (!track) return null;
      stream.getVideoTracks().forEach((t) => {
        t.stop();
        stream.removeTrack(t);
      });
      track.enabled = this.camOn;
      stream.addTrack(track);
      this.facing = facing;
      this.stream = new MediaStream(stream.getTracks()); // a new object, so the preview redraws
      return track;
    } catch {
      return null; // one camera only
    }
  }

  close() {
    this.stream?.getTracks().forEach((t) => t.stop());
    this.stream = null;
    this.micOn = true;
    this.camOn = true;
    this.facing = 'user';
  }

  #set(stream: MediaStream) {
    this.stream = stream;
    this.micOn = true;
    this.camOn = true;
  }

  #video(): MediaTrackConstraints {
    return { facingMode: this.facing, width: { ideal: 720 }, height: { ideal: 1280 } };
  }
}

const voice: MediaTrackConstraints = { echoCancellation: true, noiseSuppression: true };

export const media = new Media();
