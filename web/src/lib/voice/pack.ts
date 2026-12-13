// A voice note travels as one encrypted bundle: a 4-byte header length, a
// small JSON header (audio type and waveform), then the audio itself. All of
// it is encrypted on the phone, so the server sees only its size and length.

/** Bars in a voice note's waveform. */
export const waveBars = 28;

export interface VoiceNote {
  audio: Blob;
  ms: number;
  peaks: number[]; // waveBars levels, 0 to 1
}

interface Header {
  m: string; // MIME type
  p: number[]; // peaks, 0 to 100
}

export async function pack(note: VoiceNote): Promise<Uint8Array<ArrayBuffer>> {
  const header = new TextEncoder().encode(
    JSON.stringify({ m: note.audio.type, p: note.peaks.map((p) => Math.round(p * 100)) } satisfies Header),
  );
  const audio = new Uint8Array(await note.audio.arrayBuffer());
  const out = new Uint8Array(4 + header.length + audio.length);
  new DataView(out.buffer).setUint32(0, header.length);
  out.set(header, 4);
  out.set(audio, 4 + header.length);
  return out;
}

export function unpack(bytes: Uint8Array): { audio: Blob; peaks: number[] } | null {
  try {
    const size = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength).getUint32(0);
    const header = JSON.parse(new TextDecoder().decode(bytes.subarray(4, 4 + size))) as Header;
    const peaks = Array.from({ length: waveBars }, (_, i) => clamp((header.p?.[i] ?? 0) / 100));
    return { audio: new Blob([bytes.slice(4 + size)], { type: String(header.m) }), peaks };
  } catch {
    return null;
  }
}

/** Squeezes levels sampled while recording into waveBars peaks, loudest at 1. */
export function toPeaks(levels: number[]): number[] {
  const peaks = Array.from({ length: waveBars }, (_, i) => {
    const from = Math.floor((i * levels.length) / waveBars);
    const to = Math.max(from + 1, Math.floor(((i + 1) * levels.length) / waveBars));
    return Math.max(0, ...levels.slice(from, to));
  });
  const top = Math.max(...peaks) || 1;
  return peaks.map((p) => clamp(p / top));
}

/** A flat waveform, for a voice note whose audio is gone. */
export const flatPeaks = () => Array<number>(waveBars).fill(0.2);

function clamp(n: number) {
  return Number.isFinite(n) ? Math.min(1, Math.max(0, n)) : 0;
}
