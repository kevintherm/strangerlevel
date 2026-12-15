import { expect, type Browser, type BrowserContext, type Page } from '@playwright/test';

export interface Frame {
  dir: 'sent' | 'recv';
  raw: string;
  data: Record<string, unknown>;
}

export interface Phone {
  ctx: BrowserContext;
  page: Page;
  frames: Frame[];
  close: () => Promise<void>;
  /** Google Analytics script loads, when opened with `ga` (stubbed, never fetched). */
  gaLoads: string[];
}

export interface PhoneOptions {
  locale?: string;
  colorScheme?: 'dark' | 'light';
  /** The browser refuses the mic, as when someone blocked it. */
  micBlocked?: boolean;
  /** The server says Google Analytics is set up with this measurement ID. */
  ga?: string;
}

export async function openPhone(browser: Browser, opts: PhoneOptions = {}): Promise<Phone> {
  const ctx = await browser.newContext({
    viewport: { width: 390, height: 844 },
    locale: opts.locale ?? 'en-US',
    colorScheme: opts.colorScheme ?? 'dark',
  });
  if (opts.micBlocked) {
    await ctx.addInitScript(() => {
      navigator.mediaDevices.getUserMedia = () => Promise.reject(new DOMException('blocked', 'NotAllowedError'));
    });
  }
  const gaLoads: string[] = [];
  if (opts.ga) {
    const id = opts.ga;
    await ctx.route('**/online', async (route) => {
      const res = await route.fetch();
      await route.fulfill({ response: res, json: { ...(await res.json()), ga: id } });
    });
    await ctx.route('https://www.googletagmanager.com/**', (route) => {
      gaLoads.push(route.request().url());
      return route.fulfill({ contentType: 'text/javascript', body: '' });
    });
  }
  const page = await ctx.newPage();
  const frames: Frame[] = [];

  page.on('websocket', (ws) => {
    ws.on('framesent', ({ payload }) => record(frames, 'sent', payload));
    ws.on('framereceived', ({ payload }) => record(frames, 'recv', payload));
  });

  await page.goto('/');
  // Wait until the WebSocket opens and enables the CTA.
  const cta = page.getByRole('button', { name: /Start chatting|Mulai ngobrol/ });
  await expect(cta).toBeEnabled({ timeout: 10_000 });

  return { ctx, page, frames, gaLoads, close: () => ctx.close() };
}

export async function startSearch(page: Page) {
  await page.getByRole('button', { name: /Start chatting|Mulai ngobrol/ }).click();
  const agree = page.getByRole('button', { name: /I'm 18\+ and agree|Saya 18\+ dan setuju/ });
  if (await agree.isVisible({ timeout: 1000 }).catch(() => false)) {
    await agree.click();
  }
}

export async function matchPair(browser: Browser, opts: PhoneOptions = {}): Promise<[Phone, Phone]> {
  const [alice, bob] = await Promise.all([openPhone(browser, opts), openPhone(browser, opts)]);
  await Promise.all([startSearch(alice.page), startSearch(bob.page)]);
  await Promise.all([
    expect(alice.page.locator('#chat-input')).toBeVisible({ timeout: 10_000 }),
    expect(bob.page.locator('#chat-input')).toBeVisible({ timeout: 10_000 }),
  ]);
  return [alice, bob];
}

/** Opens the composer's "+" and taps one of its choices (Game, Contact, Video call). */
export async function pick(page: Page, choice: 'Game' | 'Contact' | 'Video call') {
  await page.getByRole('button', { name: 'Game, contact, video call' }).click();
  await page.getByRole('group', { name: 'Game, contact, video call' }).getByRole('button', { name: new RegExp(`^${choice}`) }).click();
}

export async function sendMessage(page: Page, text: string) {
  const input = page.locator('#chat-input');
  await input.fill(text);
  await page.getByRole('button', { name: /Send|Kirim/ }).click();
}

// The server counts at most one turn per 3 seconds (chat.TurnGap), so
// reaching Lv 2 takes real time.
const turnGap = 3_100;

export async function climbToLevelTwo(alice: Page, bob: Page) {
  await climb(alice, bob, 12, 'Lv 2');
}

/** Takes turns until the room has `turns` of them: 40 is Lv 3, about two minutes. */
export async function climb(alice: Page, bob: Page, turns: number, level: string) {
  for (let i = 0; i < turns; i++) {
    await sendMessage(i % 2 ? bob : alice, `turn number ${i + 1}`);
    await alice.waitForTimeout(turnGap);
  }
  await expect(alice.getByText(level)).toBeVisible();
  await expect(bob.getByText(level)).toBeVisible();
}

function record(frames: Frame[], dir: 'sent' | 'recv', payload: string | Buffer) {
  const raw = typeof payload === 'string' ? payload : payload.toString('utf8');
  try {
    frames.push({ dir, raw, data: JSON.parse(raw) as Record<string, unknown> });
  } catch {
    // ignore non-JSON frames
  }
}
