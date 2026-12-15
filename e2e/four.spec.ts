import { expect, test } from '@playwright/test';

test('Four in a Row drops discs, switches turns, allows chatting, and finishes on win', async ({ browser }) => {
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, locale: 'en-US' });
  const page = await ctx.newPage();
  const sent: Record<string, unknown>[] = [];
  const base = {
    kind: 'four',
    phase: 'play',
    left: 20_000,
    points: { me: 0, them: 0 },
    wins: { me: 0, them: 0 },
    each: { four: { me: 1, them: 0 } },
    rematch: { me: 0, them: 0 },
    lives: { me: 0, them: 0 },
  };
  let send!: (x: Record<string, unknown>) => void;
  await page.routeWebSocket(/\/ws$/, (ws) => {
    send = (x) => ws.send(JSON.stringify(x));
    ws.send(JSON.stringify({ t: 'hello', device: 'test-dev' }));
    ws.onMessage((raw) => {
      const m = JSON.parse(String(raw)) as Record<string, unknown>;
      sent.push(m);
      if (m.t === 'find') {
        ws.send(JSON.stringify({ t: 'room', room: 'r-four', level: 4, turns: 120, start: 100, next: 150, country: 'ID' }));
      } else if (m.t === 'key') {
        ws.send(JSON.stringify({ t: 'key', key: m.key }));
      } else if (m.t === 'game' && m.act === 'invite' && m.game === 'four') {
        send({ t: 'game', play: { ...base, phase: 'versus', left: 3000 } });
        send({ t: 'game', play: { ...base, turn: true, four: { board: '0'.repeat(42), moves: 0, last: -1 } } });
      } else if (m.t === 'game' && m.act === 'drop') {
        const col = Number(m.opt);
        const cells = '0'.repeat(42).split('');
        cells[5 * 7 + col] = '1';
        send({ t: 'game', play: { ...base, turn: false, four: { board: cells.join(''), moves: 1, last: col } } });
      }
    });
  });

  try {
    await page.goto('/');
    await page.getByRole('button', { name: 'Start chatting' }).click();
    await page.getByRole('button', { name: /I'm 18\+ and agree/ }).click();
    await expect(page.locator('#chat-input')).toBeVisible();

    await page.getByRole('button', { name: 'Play a game' }).click();
    await page.getByRole('button', { name: /Four in a Row/ }).click();

    await expect(page.getByRole('status').filter({ hasText: 'Your turn' })).toBeVisible();
    const col4 = page.getByRole('button', { name: 'Drop in column 4' });
    await col4.click();

    expect(sent.some((m) => m.t === 'game' && m.act === 'drop' && m.opt === 3)).toBe(true);
    await expect(page.getByText('Move 1')).toBeVisible();
    await expect(page.getByRole('status').filter({ hasText: 'Their turn' })).toBeVisible();
    await expect(col4).toBeDisabled();

    // Waiting player can still chat from the dock.
    await page.locator('#game-input').fill('watch column 4');
    await page.locator('#game-input').press('Enter');
    expect(sent.some((m) => m.t === 'say')).toBe(true);
    // Your own message pops over the game too, not only theirs.
    await expect(page.getByRole('status').filter({ hasText: 'You' }).getByText('watch column 4')).toBeVisible();

    // Winning ends the match and shows the result screen.
    send({
      t: 'game',
      play: { ...base, phase: 'over', result: 'win', wins: { me: 1, them: 0 }, each: { four: { me: 2, them: 0 } } },
    });
    await expect(page.getByRole('heading', { name: 'You won!' })).toBeVisible();
  } finally {
    await ctx.close();
  }
});
