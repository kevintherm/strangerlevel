import { expect, test } from '@playwright/test';

test('Wordle Duel plays with backspace/clear/enter and minimizable in-game chat', async ({ browser }) => {
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, locale: 'en-US' });
  const page = await ctx.newPage();
  const sent: Record<string, unknown>[] = [];
  const base = {
    kind: 'wordle',
    phase: 'play',
    left: 90_000,
    points: { me: 0, them: 0 },
    wins: { me: 0, them: 0 },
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
        ws.send(JSON.stringify({ t: 'room', room: 'r-wordle', level: 4, turns: 120, start: 100, next: 150, country: 'ID' }));
      } else if (m.t === 'key') {
        ws.send(JSON.stringify({ t: 'key', key: m.key }));
      } else if (m.t === 'game' && m.act === 'invite' && m.game === 'wordle') {
        send({ t: 'game', play: { ...base, phase: 'versus', left: 3000 } });
        send({ t: 'game', play: { ...base, wordle: { mine: [], theirs: [] } } });
      } else if (m.t === 'game' && m.act === 'word') {
        const w = String(m.text);
        if (w === 'kamar') {
          send({
            t: 'game',
            play: {
              ...base,
              phase: 'pause',
              result: 'win',
              wordle: { mine: [{ w: 'bukan', m: 'xxyyx' }, { w: 'kamar', m: 'ggggg' }], theirs: ['gxxxx'], answer: 'kamar' },
            },
          });
        } else {
          send({
            t: 'game',
            play: { ...base, wordle: { mine: [{ w, m: 'xxyyx' }], theirs: ['gxxxx'] } },
          });
        }
      }
    });
  });

  try {
    await page.goto('/');
    await page.getByRole('button', { name: 'Start chatting' }).click();
    await page.getByRole('button', { name: /I'm 18\+ and agree/ }).click();
    await expect(page.locator('#chat-input')).toBeVisible();

    await page.getByRole('button', { name: 'Game, contact, video call' }).click();
    await page.getByRole('button', { name: /^Game/ }).click();
    await page.getByRole('button', { name: /Wordle Duel/ }).click();

    await expect(page.getByText('Guess 1 / 6')).toBeVisible();
    // Type, backspace one letter, then Clear wipes whole row.
    for (const k of ['B', 'U', 'K']) await page.getByRole('button', { name: k, exact: true }).click();
    await page.getByRole('button', { name: 'Delete letter' }).click();
    await page.getByRole('button', { name: 'Clear' }).click();
    await expect(page.getByRole('button', { name: 'Clear' })).toBeDisabled();

    // Enter a 5-letter guess.
    for (const k of ['B', 'U', 'K', 'A', 'N']) await page.getByRole('button', { name: k, exact: true }).click();
    await page.getByRole('button', { name: 'Enter' }).click();
    expect(sent.some((m) => m.t === 'game' && m.act === 'word' && m.text === 'bukan')).toBe(true);
    await expect(page.getByText('Guess 2 / 6')).toBeVisible();

    // Partner message arrives while minimized -> opens minimizable chat -> reply -> minimize.
    send({ t: 'msg', seq: 1, from: 'them', text: 'almost got it!', at: Date.now() });
    await expect(page.getByRole('button', { name: /almost got it!/ })).toBeVisible();
    await page.getByRole('button', { name: /almost got it!/ }).click();

    const win = page.getByRole('dialog', { name: 'In-game chat' });
    await expect(win).toBeVisible();
    await win.locator('#mini-chat-input').fill('good luck!');
    await win.getByRole('button', { name: 'Send' }).click();
    expect(sent.some((m) => m.t === 'say')).toBe(true);
    await win.getByRole('button', { name: 'Minimize chat' }).click();
    await expect(win).toBeHidden();

    // Solve the word via Enter.
    for (const k of ['K', 'A', 'M', 'A', 'R']) await page.getByRole('button', { name: k, exact: true }).click();
    await page.getByRole('button', { name: 'Enter' }).click();
    await expect(page.getByText('The word: KAMAR')).toBeVisible();
  } finally {
    await ctx.close();
  }
});
