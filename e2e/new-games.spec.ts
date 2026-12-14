import { expect, test, type Page } from '@playwright/test';

async function enterRoom(page: Page, onMsg: (m: Record<string, unknown>, send: (x: Record<string, unknown>) => void) => void) {
  let send!: (x: Record<string, unknown>) => void;
  await page.routeWebSocket(/\/ws$/, (ws) => {
    send = (x) => ws.send(JSON.stringify(x));
    ws.send(JSON.stringify({ t: 'hello', device: 'test-dev' }));
    ws.onMessage((raw) => {
      const m = JSON.parse(String(raw)) as Record<string, unknown>;
      if (m.t === 'find') {
        ws.send(JSON.stringify({ t: 'room', room: 'r-games', level: 4, turns: 120, start: 100, next: 150, country: 'ID' }));
      } else if (m.t === 'key') {
        ws.send(JSON.stringify({ t: 'key', key: m.key }));
      } else {
        onMsg(m, send);
      }
    });
  });
  await page.goto('/');
  await page.getByRole('button', { name: 'Start chatting' }).click();
  await page.getByRole('button', { name: /I'm 18\+ and agree/ }).click();
  await expect(page.locator('#chat-input')).toBeVisible();
  return send;
}

test('Rate It card opens from game list, accepts 1-10 ratings, and shows revealed rounds', async ({ browser }) => {
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, locale: 'en-US' });
  const page = await ctx.newPage();
  const sent: Record<string, unknown>[] = [];
  const base = {
    kind: 'rate',
    phase: 'talk',
    points: { me: 0, them: 0 },
    wins: { me: 0, them: 0 },
    rematch: { me: 0, them: 0 },
    lives: { me: 0, them: 0 },
  };
  await enterRoom(page, (m, reply) => {
    sent.push(m);
    if (m.t === 'game' && m.act === 'invite' && m.game === 'rate') {
      reply({
        t: 'game',
        play: {
          ...base,
          talk: {
            round: 2,
            rounds: 5,
            after: 0,
            question: { id: 'Durian', en: 'Durian' },
            answered: { me: 0, them: 1 },
            next: { me: 0, them: 0 },
            choice: -1,
            rated: [{ thing: { id: 'Pantai', en: 'The beach' }, mine: 8, theirs: 9, ref: -1 }],
            alike: 0,
            lie: -1,
            guess: -1,
          },
        },
      });
    } else if (m.t === 'game' && m.act === 'rate') {
      reply({
        t: 'game',
        play: {
          ...base,
          talk: {
            round: 3,
            rounds: 5,
            after: 0,
            question: { id: 'Kopi hitam', en: 'Black coffee' },
            answered: { me: 0, them: 0 },
            next: { me: 0, them: 0 },
            choice: -1,
            rated: [
              { thing: { id: 'Pantai', en: 'The beach' }, mine: 8, theirs: 9, ref: -1 },
              { thing: { id: 'Durian', en: 'Durian' }, mine: Number(m.opt), theirs: 6, ref: -2 },
            ],
            alike: 0,
            lie: -1,
            guess: -1,
          },
        },
      });
    }
  });
  try {
    await page.getByRole('button', { name: 'Play a game' }).click();
    await page.getByRole('button', { name: /Rate It/ }).click();

    const card = page.getByRole('region', { name: 'Rate It' });
    await expect(card.getByText('Durian')).toBeVisible();
    await expect(card.getByText('They picked')).toBeVisible();
    await expect(card.getByText('The beach')).toBeVisible();
    await expect(card.getByText('You 8')).toBeVisible();
    await expect(card.getByText('Them 9')).toBeVisible();

    await card.getByRole('radio', { name: '3', exact: true }).click();
    await expect(card.getByText('Black coffee')).toBeVisible();
    await expect(card.getByText('You 3')).toBeVisible();
    await expect(card.getByText('Them 6')).toBeVisible();
    expect(sent.some((m) => m.t === 'game' && m.act === 'rate' && m.opt === 3)).toBe(true);
  } finally {
    await ctx.close();
  }
});
