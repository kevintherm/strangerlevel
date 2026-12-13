// Mirrors server/realtime/protocol.go. Change both together.
export type ServerMessage =
  | { t: 'hello'; device: string }
  | { t: 'pong' }
  | { t: 'reconnect' };

export type ClientMessage = { t: 'ping' };
