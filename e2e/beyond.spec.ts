import { expect, test } from '@playwright/test';

// Fast browser E2E checks for Ngobrol answer react/reply and Word Chain word
// reactions (climbing 40 real turns to Lv 3 takes ~2 minutes, covered in
// games.spec.ts and ngobrol.spec.ts; here we drive the real Svelte client and
// Web Crypto directly through a mock room socket).

async function enterMockRoom(page: import('@playwright/test').Page, onMsg: (m: Record<string, unknown>, send: (x: Record<string, unknown>) => void) => void) {
  let send!: (x: Record<string, unknown>) => void;
  await page.routeWebSocket(/\/ws$/, (ws) => {
    send = (x) => ws.send(JSON.stringify(x));
    ws.send(JSON.stringify({ t: 'hello', device: 'test-dev' }));
    ws.onMessage((raw) => {
      const m = JSON.parse(String(raw)) as Record<string, unknown>;
      if (m.t === 'find') {
        ws.send(JSON.stringify({ t: 'room', room: 'r-react', level: 4, turns: 128, start: 100, next: 150, country: 'ID' }));
      } else if (m.t === 'key') {
        // Echo our own public key back as peer key so Web Crypto derives a valid AES-GCM key.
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

test('reacting and replying to a Ngobrol revealed answer works in the chat', async ({ browser }) => {
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, locale: 'en-US' });
  const page = await ctx.newPage();
  const sent: Record<string, unknown>[] = [];
  let seq = 6;
  const send = await enterMockRoom(page, (m, reply) => {
    sent.push(m);
    if (m.t === 'game' && m.act === 'answer') {
      // Reveal both answers using the same sealed ciphertext (same room key!).
      reply({
        t: 'game',
        play: {
          kind: 'same',
          phase: 'talk',
          points: { me: 0, them: 0 },
          wins: { me: 0, them: 0 },
          rematch: { me: 0, them: 0 },
          lives: { me: 0, them: 0 },
          talk: {
            round: 1,
            rounds: 5,
            after: 0,
            question: { id: 'Hal kecil apa?', en: 'What small thing makes your day?' },
            answered: { me: 1, them: 1 },
            mine: { cipher: m.cipher, iv: m.iv },
            theirs: { cipher: m.cipher, iv: m.iv },
            mineRef: -1,
            theirRef: -2,
            next: { me: 0, them: 0 },
            choice: -1,
            alike: 0,
            lie: -1,
            guess: -1,
          },
        },
      });
    } else if (m.t === 'react') {
      reply({ t: 'react', seq: m.seq, from: 'me', cipher: m.cipher, iv: m.iv });
    } else if (m.t === 'say') {
      seq++;
      reply({ t: 'msg', seq, from: 'me', id: m.id, text: m.text, cipher: m.cipher, iv: m.iv, re: m.re, at: Date.now() });
    }
  });
  try {
    send({
      t: 'game',
      play: {
        kind: 'same',
        phase: 'talk',
        points: { me: 0, them: 0 },
        wins: { me: 0, them: 0 },
        rematch: { me: 0, them: 0 },
        lives: { me: 0, them: 0 },
        talk: {
          round: 1,
          rounds: 5,
          after: 0,
          question: { id: 'Hal kecil apa?', en: 'What small thing makes your day?' },
          answered: { me: 0, them: 1 },
          next: { me: 0, them: 0 },
          choice: -1,
          alike: 0,
          lie: -1,
          guess: -1,
        },
      },
    });
    await page.locator('#chat-input').fill('A stray cat visiting every evening');
    await page.getByRole('button', { name: 'Send' }).click();

    const theirBox = page.locator('[data-seq="-2"]');
    await expect(theirBox.getByText('A stray cat visiting every evening')).toBeVisible();

    // React to their answer via right-click/hold (encrypted on the wire).
    await theirBox.getByText('A stray cat visiting every evening').click({ button: 'right' });
    await page.getByRole('toolbar', { name: 'Reactions' }).getByRole('button', { name: 'Love' }).click();
    await expect(theirBox.getByRole('img', { name: 'You: ❤️' })).toBeVisible();
    expect(sent.some((m) => m.t === 'react' && m.seq === -2 && typeof m.cipher === 'string')).toBe(true);

    // Reply to their answer via the keyboard Reply button and verify composer bar + sent quote.
    await theirBox.getByRole('button', { name: 'Reply' }).focus();
    await page.keyboard.press('Enter');
    await expect(page.getByText('Replying to their answer')).toBeVisible();
    await page.locator('#chat-input').fill('so cute, what color?');
    await page.getByRole('button', { name: 'Send' }).click();

    await expect(page.getByText('so cute, what color?')).toBeVisible();
    await expect(page.getByText('Their answer', { exact: true })).toBeVisible();
    expect(sent.some((m) => m.t === 'say' && m.re === -2)).toBe(true);
  } finally {
    await ctx.close();
  }
});

test('tapping partner word in Word Chain sends an encrypted quick reaction', async ({ browser }) => {
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, locale: 'en-US' });
  const page = await ctx.newPage();
  const sent: Record<string, unknown>[] = [];
  const basePlay = {
    kind: 'chain',
    phase: 'play',
    left: 9000,
    points: { me: 1, them: 1 },
    wins: { me: 0, them: 0 },
    rematch: { me: 0, them: 0 },
    lives: { me: 3, them: 3 },
    letter: 'a',
    turn: true,
    words: [{ w: 'makan', me: true }, { w: 'nangka', me: false }],
  };
  const send = await enterMockRoom(page, (m, reply) => {
    sent.push(m);
    if (m.t === 'game' && m.act === 'react') {
      reply({
        t: 'game',
        play: {
          ...basePlay,
          words: [
            { w: 'makan', me: true },
            { w: 'nangka', me: false, reacts: [{ from: 'me', cipher: m.cipher, iv: m.iv }] },
          ],
        },
      });
    }
  });
  try {
    // Enter versus first so GameScreen opens automatically, then switch to play.
    send({ t: 'game', play: { ...basePlay, phase: 'versus' } });
    send({ t: 'game', play: basePlay });

    // First-time Word Chain intro opens once, dismisses, and can be reopened via "?".
    const intro = page.getByRole('dialog', { name: 'How to play Word Chain' });
    await expect(intro).toBeVisible();
    await intro.getByRole('button', { name: "Got it, let's play" }).click();
    await expect(intro).toBeHidden();
    await page.getByRole('button', { name: 'How to play' }).click();
    await expect(intro).toBeVisible();
    await intro.getByRole('button', { name: "Got it, let's play" }).click();

    const wordBtn = page.getByRole('button', { name: 'NANGKA' });
    await expect(wordBtn).toBeVisible();
    await wordBtn.click();

    const bar = page.getByRole('toolbar', { name: 'React to their word' });
    await expect(bar).toBeVisible();
    await bar.getByRole('button', { name: 'Fire' }).click();

    await expect(page.getByRole('img', { name: 'You: 🔥' })).toBeVisible();
    expect(sent.some((m) => m.t === 'game' && m.act === 'react' && m.opt === 1 && typeof m.cipher === 'string')).toBe(true);
  } finally {
    await ctx.close();
  }
});
