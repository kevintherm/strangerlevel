import { expect, test, type Page } from '@playwright/test';
import { openPhone, sendMessage, startSearch } from './helpers';

// Google Analytics runs only after a yes on home's banner (AGENTS.md §2,
// "Analytics"). The script is stubbed: the test never reaches Google.

const id = 'G-TEST1234';

/** What the app handed gtag: each call's arguments, as plain arrays. */
const layer = (page: Page) =>
  page.evaluate(() =>
    ((window as unknown as { dataLayer?: IArguments[] }).dataLayer ?? []).map((a) => JSON.stringify(Array.from(a))),
  );

const events = async (page: Page) =>
  (await layer(page)).map((s) => JSON.parse(s) as unknown[]).filter((a) => a[0] === 'event').map((a) => a[1]);

test('without a measurement ID there is no banner and no Privacy link', async ({ browser }) => {
  const phone = await openPhone(browser);
  try {
    await expect(phone.page.getByRole('button', { name: 'Start chatting' })).toBeEnabled();
    await expect(phone.page.getByRole('heading', { name: 'Can we count how the app is used?' })).toHaveCount(0);
    await expect(phone.page.getByRole('button', { name: 'Privacy' })).toHaveCount(0);
    expect(phone.gaLoads).toHaveLength(0);
  } finally {
    await phone.close();
  }
});

test('Google Analytics loads only after a yes, and never carries the chat', async ({ browser }) => {
  const [alice, bob] = await Promise.all([openPhone(browser, { ga: id }), openPhone(browser, { ga: id })]);
  try {
    // Both are asked; nothing loads before an answer.
    for (const p of [alice.page, bob.page]) {
      await expect(p.getByRole('heading', { name: 'Can we count how the app is used?' })).toBeVisible();
    }
    expect(alice.gaLoads).toHaveLength(0);

    await alice.page.getByRole('button', { name: 'Sure', exact: true }).click();
    await bob.page.getByRole('button', { name: 'No', exact: true }).click();
    for (const p of [alice.page, bob.page]) {
      await expect(p.getByRole('heading', { name: 'Can we count how the app is used?' })).toHaveCount(0);
    }
    await expect.poll(() => alice.gaLoads.length).toBe(1);
    expect(alice.gaLoads[0]).toContain(`id=${id}`);
    expect(bob.gaLoads).toHaveLength(0);
    expect(await events(alice.page)).toContain('page_view');

    // Privacy changes the answer: off stops sending, on starts again.
    await alice.page.getByRole('button', { name: 'Privacy' }).click();
    const sheet = alice.page.getByRole('dialog', { name: 'Analytics' });
    const toggle = sheet.getByRole('switch', { name: /Google Analytics/ });
    await expect(toggle).toHaveAttribute('aria-checked', 'true');
    await toggle.click();
    await expect(toggle).toHaveAttribute('aria-checked', 'false');
    expect(await alice.page.evaluate((k) => (window as unknown as Record<string, unknown>)[k], `ga-disable-${id}`)).toBe(true);
    await toggle.click();
    await expect(toggle).toHaveAttribute('aria-checked', 'true');
    await sheet.getByRole('button', { name: 'Done' }).click();

    // The answer stays: no banner after a reload.
    await alice.page.reload();
    await expect(alice.page.getByRole('button', { name: 'Start chatting' })).toBeEnabled({ timeout: 10_000 });
    await expect(alice.page.getByRole('heading', { name: 'Can we count how the app is used?' })).toHaveCount(0);

    // A chat: the events say what happened, never what was said.
    await Promise.all([startSearch(alice.page), startSearch(bob.page)]);
    await expect(alice.page.locator('#chat-input')).toBeVisible({ timeout: 10_000 });
    await sendMessage(alice.page, 'rahasia banget');
    await expect.poll(() => events(alice.page)).toEqual(expect.arrayContaining(['search_start', 'match', 'message_send']));
    const device = String(alice.frames.find((f) => f.dir === 'recv' && f.data.t === 'hello')?.data.device);
    expect(device).toMatch(/^[0-9a-f]{8}$/);
    for (const entry of await layer(alice.page)) {
      expect(entry).not.toContain('rahasia');
      expect(entry).not.toContain(device);
    }
    expect(await bob.page.evaluate(() => 'dataLayer' in window)).toBe(false);
  } finally {
    await Promise.all([alice.close(), bob.close()]);
  }
});
