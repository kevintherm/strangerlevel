import { expect, test, type Page } from '@playwright/test';
import { openPhone, startSearch, type Phone } from './helpers';

async function pick(page: Page, name: string) {
  const group = page.getByRole('group', { name: 'What are you in the mood for?' });
  await group.getByRole('button', { name }).click();
  await expect(group.getByRole('button', { name })).toHaveAttribute('aria-pressed', 'true');
}

const chatOpen = (p: Phone, timeout = 10_000) => expect(p.page.locator('#chat-input')).toBeVisible({ timeout });

test('mood: picked on home, remembered, sent with find, and the same mood meets', async ({ browser }) => {
  const phones: Phone[] = [];
  try {
    const [alice, bob] = await Promise.all([openPhone(browser), openPhone(browser)]);
    phones.push(alice, bob);

    // Anything is the default; a pick is remembered on the device.
    await expect(alice.page.getByRole('button', { name: 'Anything' })).toHaveAttribute('aria-pressed', 'true');
    await pick(alice.page, 'Deep talk');
    await alice.page.reload();
    await expect(alice.page.getByRole('button', { name: 'Deep talk' })).toHaveAttribute('aria-pressed', 'true');

    await pick(bob.page, 'Deep talk');
    await startSearch(alice.page);
    await startSearch(bob.page);
    await Promise.all([chatOpen(alice), chatOpen(bob)]);

    const find = alice.frames.find((f) => f.dir === 'sent' && f.data.t === 'find');
    expect(find?.data.mood).toBe('deep');
  } finally {
    await Promise.all(phones.map((p) => p.close()));
  }
});

test('mood: different moods still meet once the first has waited 10 seconds', async ({ browser }) => {
  test.setTimeout(30_000);
  const phones: Phone[] = [];
  try {
    const [alice, bob] = await Promise.all([openPhone(browser), openPhone(browser)]);
    phones.push(alice, bob);
    await pick(alice.page, 'Vent');
    await pick(bob.page, 'Flirting');

    await startSearch(alice.page);
    await startSearch(bob.page);
    await expect(bob.page.locator('#chat-input')).toBeHidden(); // not straight away
    await Promise.all([chatOpen(alice, 15_000), chatOpen(bob, 15_000)]);

    // Each chat says, once, that it met outside its mood.
    await expect(alice.page.getByText('Met outside the Vent mood')).toBeVisible();
    await expect(bob.page.getByText('Met outside the Flirting mood')).toBeVisible();
  } finally {
    await Promise.all(phones.map((p) => p.close()));
  }
});

test('mood: alone in a mood, the search says it now looks for anyone', async ({ browser }) => {
  test.setTimeout(30_000);
  const phones: Phone[] = [];
  try {
    const [alice, bob] = await Promise.all([openPhone(browser), openPhone(browser)]);
    phones.push(alice, bob);
    await pick(alice.page, 'Deep talk');
    await startSearch(alice.page);

    const card = alice.page.getByRole('status').filter({ hasText: "No one's in the Deep talk mood right now" });
    await expect(card).toBeHidden();
    await expect(card).toBeVisible({ timeout: 15_000 });

    // Someone in another mood comes along: both chats say they met outside it.
    await pick(bob.page, 'Chill');
    await startSearch(bob.page);
    await Promise.all([chatOpen(alice), chatOpen(bob)]);
    await expect(alice.page.getByText('Met outside the Deep talk mood')).toBeVisible();
    await expect(bob.page.getByText('Met outside the Chill mood')).toBeVisible();
  } finally {
    await Promise.all(phones.map((p) => p.close()));
  }
});
