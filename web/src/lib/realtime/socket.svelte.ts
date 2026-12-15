import type { ClientMessage, ServerMessage } from './protocol';

export type SocketStatus = 'connecting' | 'open' | 'reconnecting' | 'replaced';

const maxBackoff = 8000;
const serviceRestart = 1012; // a deploy: the new copy is already up
const replaced = 4001; // this device opened the app in another tab

/**
 * One WebSocket for the whole app. It reconnects on its own: right away when
 * the server is restarting, with backoff otherwise. It stays closed when
 * another tab took over, until the person asks to use this one.
 */
export class Socket {
  status = $state<SocketStatus>('connecting');
  device = $state('');

  #ws: WebSocket | null = null;
  #attempt = 0;
  #listeners = new Set<(m: ServerMessage) => void>();
  #openers = new Set<() => void>();
  #senders = new Set<(m: ClientMessage) => void>();

  connect() {
    const scheme = location.protocol === 'https:' ? 'wss' : 'ws';
    const ws = new WebSocket(`${scheme}://${location.host}/ws`);
    this.#ws = ws;

    ws.onopen = () => {
      this.#attempt = 0;
      this.status = 'open';
      for (const opened of this.#openers) opened();
    };
    ws.onmessage = (event) => this.#receive(JSON.parse(event.data) as ServerMessage);
    ws.onclose = (event) => {
      if (event.code === replaced) {
        this.status = 'replaced';
        return;
      }
      this.status = 'reconnecting';
      const delay = event.code === serviceRestart ? 0 : this.#backoff();
      setTimeout(() => this.connect(), delay);
    };
  }

  /** Sends m now, or drops it while offline: callers resend on open. */
  send(message: ClientMessage) {
    if (this.#ws?.readyState !== WebSocket.OPEN) return;
    this.#ws.send(JSON.stringify(message));
    for (const sent of this.#senders) sent(message);
  }

  /** Runs sent after each message that went out (analytics reads only its type). */
  onSend(sent: (m: ClientMessage) => void) {
    this.#senders.add(sent);
    return () => this.#senders.delete(sent);
  }

  on(listener: (m: ServerMessage) => void) {
    this.#listeners.add(listener);
    return () => this.#listeners.delete(listener);
  }

  /** Runs opened every time the socket (re)opens. */
  onOpen(opened: () => void) {
    this.#openers.add(opened);
    return () => this.#openers.delete(opened);
  }

  #receive(message: ServerMessage) {
    if (message.t === 'hello') this.device = message.device;
    for (const listener of this.#listeners) listener(message);
  }

  #backoff() {
    const delay = Math.min(maxBackoff, 500 * 2 ** this.#attempt++);
    return delay / 2 + Math.random() * (delay / 2);
  }
}

export const socket = new Socket();
