import { expect, test } from '@playwright/test';
import { pick } from './helpers';

test('saved contacts show live presence, refuse offline invites, and run games & calls when online', async ({ browser }) => {
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, locale: 'en-US' });
  const page = await ctx.newPage();
  const sent: Record<string, unknown>[] = [];
  let send!: (x: Record<string, unknown>) => void;

  const contact = {
    id: 7,
    name: 'Mila',
    country: 'ID',
    level: 4,
    turns: 110,
    start: 100,
    next: 150,
    unread: 0,
    at: Date.now(),
    online: false,
  };

  const basePlay = {
    kind: 'wordle',
    phase: 'play',
    left: 90_000,
    points: { me: 0, them: 0 },
    wins: { me: 0, them: 0 },
    rematch: { me: 0, them: 0 },
    lives: { me: 0, them: 0 },
    wordle: { mine: [], theirs: [] },
  };

  await page.routeWebSocket(/\/ws$/, (ws) => {
    send = (x) => ws.send(JSON.stringify(x));
    ws.send(JSON.stringify({ t: 'hello', device: 'test-dev' }));
    ws.onMessage((raw) => {
      const m = JSON.parse(String(raw)) as Record<string, unknown>;
      sent.push(m);
      if (m.t === 'contacts') {
        send({ t: 'contacts', contacts: [contact] });
      } else if (m.t === 'history' && m.contact === 7) {
        send({ t: 'history', contact: 7, more: false, msgs: [] });
      } else if (m.t === 'game' && m.contact === 7 && m.act === 'invite' && m.game === 'wordle') {
        send({ t: 'game', contact: 7, play: { ...basePlay, phase: 'versus', left: 3000 } });
        send({ t: 'game', contact: 7, play: basePlay });
      }
    });
  });

  try {
    await page.goto('/?contacts');
    await page.getByRole('button', { name: /Mila/ }).click();
    await expect(page.getByText('Offline', { exact: true })).toBeVisible();

    // "+" tray in a contact chat has only Game and Video call (no Contact tile).
    await page.getByRole('button', { name: 'Game, contact, video call' }).click();
    const tray = page.locator('#composer-tray');
    await expect(tray.getByRole('button', { name: /Game/ })).toBeVisible();
    await expect(tray.getByRole('button', { name: /Video call/ })).toBeVisible();
    await expect(tray.getByRole('button', { name: /Contact/ })).toHaveCount(0);

    // Offline contact refuses game invite with a friendly toast.
    await tray.getByRole('button', { name: /Game/ }).click();
    await expect(page.getByRole('status').getByText('Not online right now')).toBeVisible();

    // Contact comes online -> header updates and Wordle Duel launches scoped to contact 7.
    send({ t: 'presence', contact: 7, online: true });
    await expect(page.getByText('Online', { exact: true })).toBeVisible();

    await pick(page, 'Game');
    await page.getByRole('button', { name: /Wordle Duel/ }).click();
    await expect(page.getByRole('group', { name: 'Wordle Duel' }).first()).toBeVisible();
    expect(sent.some((m) => m.t === 'game' && m.contact === 7 && m.act === 'invite' && m.game === 'wordle')).toBe(true);

    // Minimize game -> incoming Lv 4 video call renders RingCard inside contact chat.
    await page.getByRole('button', { name: 'Back to the chat' }).click();
    send({ t: 'call', contact: 7, call: { state: 'ringing', by: 'them', gen: 1 } });
    await expect(page.getByRole('heading', { name: 'They want to video call' })).toBeVisible();
  } finally {
    await ctx.close();
  }
});
