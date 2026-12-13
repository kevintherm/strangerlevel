import { expect, test } from '@playwright/test';
import { matchPair, openPhone, sendMessage, startSearch } from './helpers';

test('auto-detects phone language and remembers manual switch', async ({ browser }) => {
  const idPhone = await openPhone(browser, { locale: 'id-ID' });
  const enPhone = await openPhone(browser, { locale: 'en-US' });
  try {
    await expect(idPhone.page.getByRole('button', { name: 'Mulai ngobrol' })).toBeVisible();
    await expect(enPhone.page.getByRole('button', { name: 'Start chatting' })).toBeVisible();

    await enPhone.page.getByRole('button', { name: 'Ganti ke Bahasa Indonesia' }).click();
    await expect(enPhone.page.getByRole('button', { name: 'Mulai ngobrol' })).toBeVisible();

    await enPhone.page.reload();
    await expect(enPhone.page.getByRole('button', { name: 'Mulai ngobrol' })).toBeVisible();
  } finally {
    await Promise.all([idPhone.close(), enPhone.close()]);
  }
});

test('light mode, 18+ gate, blocking ends chat silently and prevents rematch', async ({ browser }) => {
  const [alice, bob] = await Promise.all([
    openPhone(browser, { locale: 'en-US', colorScheme: 'light' }),
    openPhone(browser, { locale: 'en-US', colorScheme: 'light' }),
  ]);
  try {
    const bg = await alice.page.evaluate(() => getComputedStyle(document.documentElement).backgroundColor);
    expect(bg).toBe('rgb(242, 247, 247)'); // #F2F7F7 light mode background

    // First tap shows 18+ gate before searching.
    await alice.page.getByRole('button', { name: 'Start chatting' }).click();
    await expect(alice.page.getByText('Before you start')).toBeVisible();
    await alice.page.getByRole('button', { name: "I'm 18+ and agree to the rules" }).click();

    await startSearch(bob.page);
    await Promise.all([
      expect(alice.page.locator('#chat-input')).toBeVisible({ timeout: 10_000 }),
      expect(bob.page.locator('#chat-input')).toBeVisible({ timeout: 10_000 }),
    ]);

    // Alice blocks Bob from the ⋯ menu (no second confirmation).
    await alice.page.getByRole('button', { name: 'More: report or block' }).click();
    await expect(alice.page.getByText('Something wrong?')).toBeVisible();
    await alice.page.getByRole('button', { name: /^Block/ }).click();

    await expect(alice.page.getByText('You blocked them')).toBeVisible();
    // Bob only ever sees the normal ending, never that he was blocked.
    await expect(bob.page.getByText('The stranger ended the chat')).toBeVisible();
    await expect(bob.page.getByText(/block/i)).toHaveCount(0);

    // Neither can be matched with the other again.
    await alice.page.getByRole('button', { name: 'Find someone new' }).click();
    await bob.page.getByRole('button', { name: 'Find someone new' }).click();
    await expect(alice.page.getByText('Finding a stranger for you…')).toBeVisible();
    await expect(bob.page.getByText('Finding a stranger for you…')).toBeVisible();
    await alice.page.waitForTimeout(600);
    await expect(alice.page.locator('#chat-input')).toHaveCount(0);
    await expect(bob.page.locator('#chat-input')).toHaveCount(0);
  } finally {
    await Promise.all([alice.close(), bob.close()]);
  }
});

test('partner can leave via sheet and the other can still report afterward', async ({ browser }) => {
  const [carol, dave] = await matchPair(browser, { locale: 'en-US', colorScheme: 'light' });
  try {
    await sendMessage(carol.page, 'hello from carol');
    await expect(dave.page.getByText('hello from carol', { exact: true })).toBeVisible();

    // Carol opens the Leave sheet and confirms.
    await carol.page.getByRole('button', { name: 'End chat' }).click();
    await expect(carol.page.getByText('End the chat?')).toBeVisible();
    await carol.page.getByRole('button', { name: 'End chat' }).last().click();

    await expect(carol.page.getByText('You ended the chat')).toBeVisible();
    await expect(dave.page.getByText('The stranger ended the chat')).toBeVisible();

    // Dave reports Carol after the chat already ended.
    await dave.page.getByRole('button', { name: 'More: report or block' }).click();
    await dave.page.getByRole('button', { name: /^Report/ }).click();
    await expect(dave.page.getByText('Why are you reporting?')).toBeVisible();
    await dave.page.getByRole('button', { name: 'Spam or selling' }).click();

    await expect(dave.page.getByText('Report sent')).toBeVisible();
    await expect(dave.page.getByRole('button', { name: 'More: report or block' })).toHaveCount(0);
  } finally {
    await Promise.all([carol.close(), dave.close()]);
  }
});

test('pre-encryption filter holds back links, phones, handles, and m/f', async ({ browser }) => {
  const [alice, bob] = await matchPair(browser, { locale: 'en-US' });
  try {
    await sendMessage(alice.page, 'check https://example.com');
    await expect(alice.page.getByText(/No links, phone numbers/)).toBeVisible();
    await sendMessage(alice.page, 'm or f?');
    await expect(alice.page.getByText(/No links, phone numbers/)).toHaveCount(2);

    // Neither blocked message ever reaches Bob, while normal chat works right after.
    await sendMessage(alice.page, 'hey how is your evening?');
    await expect(bob.page.getByText('hey how is your evening?', { exact: true })).toBeVisible();
    await expect(bob.page.getByText('check https://example.com')).toHaveCount(0);
    await expect(bob.page.getByText('m or f?')).toHaveCount(0);
  } finally {
    await Promise.all([alice.close(), bob.close()]);
  }
});
