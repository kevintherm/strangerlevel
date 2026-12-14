/** What one phone tells the other to connect: its offer or answer, or a network candidate. */
export type Signal = { sdp?: RTCSessionDescriptionInit; ice?: RTCIceCandidateInit };

type Hooks = {
  send: (s: Signal) => void;
  remote: (stream: MediaStream) => void;
  failed: () => void;
};

/**
 * One phone-to-phone connection of a call, for one gen. The phone that
 * asked makes the offer, so the two never offer at once. Video and sound go
 * straight between the phones (or through the relay), encrypted by WebRTC.
 */
export class Peer {
  readonly pc: RTCPeerConnection;
  #early: RTCIceCandidateInit[] = [];
  #hooks: Hooks;

  constructor(
    readonly gen: number,
    offerer: boolean,
    ice: RTCIceServer[],
    local: MediaStream | null,
    hooks: Hooks,
  ) {
    this.#hooks = hooks;
    const pc = new RTCPeerConnection({ iceServers: ice });
    this.pc = pc;
    for (const track of local?.getTracks() ?? []) pc.addTrack(track, local!);
    // Without a camera or mic, still ask for theirs.
    if (!local?.getAudioTracks().length) pc.addTransceiver('audio', { direction: 'recvonly' });
    if (!local?.getVideoTracks().length) pc.addTransceiver('video', { direction: 'recvonly' });

    pc.ontrack = (e) => hooks.remote(e.streams[0] ?? new MediaStream([e.track]));
    pc.onicecandidate = (e) => e.candidate && hooks.send({ ice: e.candidate.toJSON() });
    pc.onconnectionstatechange = () => pc.connectionState === 'failed' && hooks.failed();
    if (offerer) void this.#describe();
  }

  async receive(s: Signal) {
    try {
      if (s.sdp) {
        await this.pc.setRemoteDescription(s.sdp);
        if (s.sdp.type === 'offer') await this.#describe();
        for (const c of this.#early.splice(0)) await this.pc.addIceCandidate(c);
      } else if (s.ice) {
        if (this.pc.remoteDescription) await this.pc.addIceCandidate(s.ice);
        else this.#early.push(s.ice);
      }
    } catch {
      // A broken signal: the connection fails and the call restarts.
    }
  }

  /** Sends another camera's video without reconnecting. */
  replaceVideo(track: MediaStreamTrack) {
    const sender = this.pc.getSenders().find((s) => s.track?.kind === 'video');
    void sender?.replaceTrack(track);
  }

  close() {
    this.pc.close();
  }

  async #describe() {
    await this.pc.setLocalDescription();
    const d = this.pc.localDescription;
    if (d) this.#hooks.send({ sdp: { type: d.type, sdp: d.sdp } });
  }
}
