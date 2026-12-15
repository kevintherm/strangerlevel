// The admin dashboard's calls to the server (server/handlers/admin). Every
// one answers 404 to anyone who isn't an admin.

export interface DayCount {
  day: string; // YYYY-MM-DD, in WIB
  chats: number;
}

export interface Stats {
  online: number;
  today: number;
  yesterday: number;
  days: DayCount[];
  sums: Record<string, number>; // server/domain/stats names, over the range
}

export interface LiveChat {
  ref: string;
  began: string;
  level: number;
  turns: number;
  start: number;
  next: number;
  moods: string[];
  devices: string[];
  mine: boolean;
}

export interface ReportedMessage {
  from: 'reporter' | 'reported';
  text: string;
  at: string;
}

export interface Report {
  id: number;
  at: string;
  reason: string;
  device: string;
  reporters: number;
  earlier: number;
  status: '' | 'banned' | 'ignored';
  messages: ReportedMessage[];
}

export interface Ban {
  id: number;
  device: string;
  until: string;
  source: 'auto' | 'admin';
  reason: string;
}

/** Thrown when the server says this browser isn't an admin. */
export class NotAdmin extends Error {}

// Laravel's CSRF check passes same-origin requests by Sec-Fetch-Site; over
// plain http (a laptop) it needs the token from the XSRF-TOKEN cookie.
function xsrf(): string {
  const raw = document.cookie.split('; ').find((c) => c.startsWith('XSRF-TOKEN='));
  return raw ? decodeURIComponent(raw.slice('XSRF-TOKEN='.length)) : '';
}

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(`/admin/api/${path}`, {
    method,
    cache: 'no-store',
    headers: { Accept: 'application/json', 'Content-Type': 'application/json', 'X-XSRF-TOKEN': xsrf() },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (res.status === 404 && path === 'me') throw new NotAdmin();
  if (!res.ok) throw new Error(`${method} ${path}: ${res.status}`);
  return res.status === 204 ? (undefined as T) : ((await res.json()) as T);
}

export const api = {
  me: () => call<{ device: string }>('GET', 'me'),
  stats: (days: number) => call<Stats>('GET', `stats?days=${days}`),
  chats: () => call<{ chats: LiveChat[]; levels: number[] }>('GET', 'chats'), // levels: the turns each one starts at
  setTurns: (ref: string, turns: number) => call<void>('POST', `chats/${ref}`, { turns }),
  // banAfter: how many different reporters ban a device on their own.
  reports: (all: boolean) => call<{ reports: Report[]; banAfter: number }>('GET', `reports${all ? '?all=1' : ''}`),
  ban: (id: number) => call<void>('POST', `reports/${id}/ban`),
  ignore: (id: number) => call<void>('POST', `reports/${id}/ignore`),
  bans: () => call<{ bans: Ban[]; banAfter: number }>('GET', 'bans'),
  lift: (id: number) => call<void>('DELETE', `bans/${id}`),
};
