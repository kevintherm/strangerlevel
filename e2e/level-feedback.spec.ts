import { expect, test } from '@playwright/test';
import { matchPair, sendMessage } from './helpers';

test('the level bar shows from the start and pops a +1 when a turn counts', async ({ browser }) => {
  const [alice, bob] = await matchPair(browser);
  try {
    for (const phone of [alice, bob]) {
      await expect(phone.page.getByRole('progressbar', { name: 'XP to the next level' })).toBeVisible();
      await expect(phone.page.getByText('0 / 12', { exact: true })).toBeVisible();
    }

    await sendMessage(alice.page, 'hello there stranger');
    await expect(bob.page.getByText('hello there stranger')).toBeVisible();
    for (const phone of [alice, bob]) {
      await expect(phone.page.getByRole('progressbar', { name: 'XP to the next level' })).toHaveAttribute('aria-valuenow', '1');
      await expect(phone.page.getByText('1 / 12', { exact: true })).toBeVisible();
      await expect(phone.page.getByText('+1', { exact: true })).toBeAttached();
    }
  } finally {
    await alice.close();
    await bob.close();
  }
});

test('talking alone gets a tip once, saying why XP stopped', async ({ browser }) => {
  const [alice, bob] = await matchPair(browser);
  try {
    const tip = alice.page.getByText('XP grows again when they reply');
    for (const [i, text] of ['one from alice', 'two from alice', 'three from alice'].entries()) {
      await expect(tip).toBeHidden();
      await sendMessage(alice.page, text);
      await expect(bob.page.getByText(text)).toBeVisible();
      if (i < 2) await expect(alice.page.getByText(text)).toBeVisible();
    }
    await expect(tip).toBeVisible();
    await expect(bob.page.getByText('XP grows again when they reply')).toBeHidden();

    // Once per chat: it fades, and another run of messages doesn't bring it back.
    await expect(tip).toBeHidden({ timeout: 5000 });
    await sendMessage(alice.page, 'four from alice');
    await expect(bob.page.getByText('four from alice')).toBeVisible();
    await expect(tip).toBeHidden();
  } finally {
    await alice.close();
    await bob.close();
  }
});

test('the chat says where end-to-end encryption starts, and why', async ({ browser }) => {
  const [alice, bob] = await matchPair(browser);
  try {
    for (const phone of [alice, bob]) {
      await expect(phone.page.getByText("The first 6 messages aren't encrypted")).toBeVisible();
    }
    const note = (page: typeof alice.page) => page.getByRole('button', { name: /End-to-end encrypted from here/ });

    for (let i = 1; i <= 6; i++) {
      const [from, to] = i % 2 ? [alice, bob] : [bob, alice];
      await expect(note(from.page)).toBeHidden();
      await sendMessage(from.page, `plain number ${i}`);
      await expect(to.page.getByText(`plain number ${i}`)).toBeVisible();
    }
    for (const phone of [alice, bob]) await expect(note(phone.page)).toBeVisible();

    // The notice sits right after the 6th message, before the 7th.
    await sendMessage(alice.page, 'secret number 7');
    await expect(bob.page.getByText('secret number 7')).toBeVisible();
    const order = await bob.page.getByRole('log').innerText();
    expect(order.indexOf('plain number 6')).toBeLessThan(order.indexOf('End-to-end encrypted from here'));
    expect(order.indexOf('End-to-end encrypted from here')).toBeLessThan(order.indexOf('secret number 7'));

    await note(bob.page).click();
    const sheet = bob.page.getByRole('dialog', { name: 'End-to-end encrypted' });
    await expect(sheet).toBeVisible();
    await expect(sheet.getByText(/so we can check them if someone reports/)).toBeVisible();
    await sheet.getByRole('button', { name: 'Got it' }).click();
    await expect(sheet).toBeHidden();
  } finally {
    await alice.close();
    await bob.close();
  }
});

test('past Lv 4 the turn count keeps going and celebrates every 50 turns', async ({ browser }) => {
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, locale: 'en-US' });
  const page = await ctx.newPage();
  let sendServer!: (m: Record<string, unknown>) => void;
  await page.routeWebSocket(/\/ws$/, (ws) => {
    sendServer = (m) => ws.send(JSON.stringify(m));
    ws.send(JSON.stringify({ t: 'hello', device: 'test-dev' }));
    ws.onMessage((raw) => {
      const m = JSON.parse(String(raw)) as { t: string };
      if (m.t === 'find') {
        ws.send(JSON.stringify({ t: 'room', room: 'r-beyond', level: 4, turns: 149, start: 100, next: 150, country: 'ID' }));
      }
    });
  });
  try {
    await page.goto('/');
    await page.getByRole('button', { name: 'Start chatting' }).click();
    await page.getByRole('button', { name: /I'm 18\+ and agree/ }).click();
    await expect(page.getByText('Lv 4', { exact: true })).toBeVisible();
    await expect(page.getByText('149', { exact: true })).toBeVisible();
    const bar = page.getByRole('progressbar', { name: 'To 150 turns' });
    await expect(bar).toHaveAttribute('aria-valuenow', '149');

    sendServer({ t: 'xp', level: 4, turns: 150, start: 150, next: 200, milestone: 'mark' });
    await expect(page.getByText('150', { exact: true })).toBeVisible();
    await expect(page.getByText('+1', { exact: true })).toBeAttached();
    await expect(page.getByRole('status').getByText('150 turns together')).toBeVisible();
    await expect(page.getByRole('progressbar', { name: 'To 200 turns' })).toHaveAttribute('aria-valuenow', '150');
  } finally {
    await ctx.close();
  }
});
