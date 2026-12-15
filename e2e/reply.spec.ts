import { expect, test, type Locator, type Page } from '@playwright/test';
import { matchPair, sendMessage, type Phone } from './helpers';

// Drags a message sideways, the way a thumb would: right by default, left when by < 0.
async function swipe(page: Page, message: Locator, by = 110) {
  await page.waitForTimeout(400); // the list settles after the reply bar opens or closes
  const box = await message.boundingBox();
  if (!box) throw new Error('message not on screen');
  const y = box.y + box.height / 2;
  const x0 = by < 0 ? box.x + box.width - 20 : box.x + 20;
  await page.mouse.move(x0, y);
  await page.mouse.down();
  for (let x = 1; x <= 10; x++) await page.mouse.move(x0 + (by * x) / 10, y);
  await page.mouse.up();
}

const bubble = (p: Phone, text: string) => p.page.locator('p.bubble', { hasText: text }).last();

test('swipe to reply: quote, cancel, keyboard, and only the number goes to the server', async ({ browser }) => {
  test.setTimeout(60_000);
  const [alice, bob] = await matchPair(browser);
  try {
    await sendMessage(alice.page, 'halo dari jakarta');
    await expect(bubble(bob, 'halo dari jakarta')).toBeVisible();

    // Your own message swipes the other way: right does nothing, left replies.
    const mineBar = alice.page.getByRole('status').filter({ hasText: 'Replying to yourself' });
    await swipe(alice.page, bubble(alice, 'halo dari jakarta'));
    await expect(mineBar).toBeHidden();
    await swipe(alice.page, bubble(alice, 'halo dari jakarta'), -110);
    await expect(mineBar).toContainText('halo dari jakarta');
    await alice.page.getByRole('button', { name: 'Cancel reply' }).click();

    // A short drag doesn't reply; a long one does, and × takes it back.
    await swipe(bob.page, bubble(bob, 'halo dari jakarta'), 30);
    const bar = bob.page.getByRole('status').filter({ hasText: 'Replying to the stranger' });
    await expect(bar).toBeHidden();
    await swipe(bob.page, bubble(bob, 'halo dari jakarta'));
    await expect(bar).toContainText('halo dari jakarta');
    await expect(bob.page.locator('#chat-input')).toBeFocused();
    await bob.page.getByRole('button', { name: 'Cancel reply' }).click();
    await expect(bar).toBeHidden();

    await swipe(bob.page, bubble(bob, 'halo dari jakarta'));
    await expect(bar).toBeVisible();
    await sendMessage(bob.page, 'halo juga, dari bekasi');
    await expect(bar).toBeHidden();
    const say = bob.frames.find((f) => f.dir === 'sent' && f.data.t === 'say' && f.data.text === 'halo juga, dari bekasi');
    expect(say?.data.re).toBe(1);

    // Both phones show the quote, drawn from their own copy.
    const quoteOnAlice = bubble(alice, 'halo juga, dari bekasi').getByRole('button');
    await expect(quoteOnAlice).toHaveText(/You\s*halo dari jakarta/);
    await expect(bubble(bob, 'halo juga, dari bekasi').getByRole('button')).toHaveText(/Stranger\s*halo dari jakarta/);
    await quoteOnAlice.click();

    // Into the encrypted part of the chat (the first 6 are plain).
    for (const [p, text] of [[alice, 'tiga'], [bob, 'empat'], [alice, 'lima'], [bob, 'enam'], [alice, 'tujuh rahasia']] as const) {
      await sendMessage(p.page, text);
      await expect(bubble(p === alice ? bob : alice, text)).toBeVisible();
    }

    // Keyboards reply through a hidden button by each message.
    await bob.page.locator('[data-seq="7"]').getByRole('button', { name: 'Reply', exact: true }).focus();
    await bob.page.keyboard.press('Enter');
    await expect(bar).toContainText('tujuh rahasia');
    await sendMessage(bob.page, 'delapan, balesan rahasia');
    await expect(bubble(alice, 'delapan, balesan rahasia').getByRole('button')).toHaveText(/You\s*tujuh rahasia/);

    const secret = bob.frames.filter((f) => f.dir === 'sent' && f.data.t === 'say').at(-1);
    expect(secret?.data.re).toBe(7);
    expect(secret?.data.cipher).toBeTruthy();
    expect(secret?.raw).not.toContain('tujuh');
    expect(secret?.raw).not.toContain('delapan');
  } finally {
    await Promise.all([alice.close(), bob.close()]);
  }
});
