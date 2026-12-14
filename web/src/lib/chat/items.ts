import type { VoiceNote } from '$lib/voice/pack';

// loading: a contact's voice note, while its audio downloads.
export type SendState = 'sent' | 'sending' | 'failed' | 'loading';

export type Item =
  | { kind: 'msg'; key: string; seq: number; from: 'me' | 'them'; text: string; state: SendState | 'blocked'; re?: number; at?: number }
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
      at?: number; // when it was sent, in a contact's chat
    }
  | { kind: 'level'; key: string; level: number };
