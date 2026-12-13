import type { VoiceNote } from '$lib/voice/pack';

export type SendState = 'sent' | 'sending' | 'failed';

export type Item =
  | { kind: 'msg'; key: string; seq: number; from: 'me' | 'them'; text: string; state: SendState | 'blocked'; re?: number }
  | {
      kind: 'voice';
      key: string;
      seq: number;
      from: 'me' | 'them';
      ms: number;
      peaks: number[];
      url: string; // '' when the audio is gone
      state: SendState;
      note?: VoiceNote; // kept until the server has it, for resending
      re?: number; // the message it replies to
    }
  | { kind: 'level'; key: string; level: number };
