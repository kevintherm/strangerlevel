import type { ClientMessage, ServerMessage } from './protocol';

export type SocketStatus = 'connecting' | 'open' | 'reconnecting';

const maxBackoff = 8000;

/**
 * One WebSocket for the whole app. It reconnects on its own: right away when
 * the server is restarting (a deploy hand-off), with backoff otherwise.
 */
export class Socket {
  status = $state<SocketStatus>('connecting');
  device = $state('');

  #ws: WebSocket | null = null;
  #attempt = 0;
  #listeners = new Set<(m: ServerMessage) => void>();

  connect() {
    const scheme = location.protocol === 'https:' ? 'wss' : 'ws';
    const ws = new WebSocket(`${scheme}://${location.host}/ws`);
    this.#ws = ws;

    ws.onopen = () => {
      this.#attempt = 0;
      this.status = 'open';
    };
    ws.onmessage = (event) => this.#receive(JSON.parse(event.data) as ServerMessage);
    ws.onclose = (event) => {
      this.status = 'reconnecting';
      // 1012 means "service restart": the new copy is already up.
      const delay = event.code === 1012 ? 0 : this.#backoff();
      setTimeout(() => this.connect(), delay);
    };
  }

  send(message: ClientMessage) {
    if (this.#ws?.readyState === WebSocket.OPEN) this.#ws.send(JSON.stringify(message));
  }

  on(listener: (m: ServerMessage) => void) {
    this.#listeners.add(listener);
    return () => this.#listeners.delete(listener);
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
