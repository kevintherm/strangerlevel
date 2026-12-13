import { expect, test } from '@playwright/test';
import { matchPair, sendMessage, type Phone } from './helpers';

// The keyboard takes the bottom of the screen: the header stays, the newest
// message stays in view, and the chat still scrolls up to its first message.
test('keyboard open: header stays, the chat scrolls to its start', async ({ browser }) => {
  const phones: Phone[] = [];
  try {
    const [alice, bob] = await matchPair(browser);
    phones.push(alice, bob);
    // Five each: the server allows a quick burst of five per person.
    const words = ['satu', 'dua', 'tiga', 'empat', 'lima', 'enam', 'tujuh', 'delapan', 'sembilan', 'sepuluh'];
    for (const [i, word] of words.entries()) {
      await sendMessage(i % 2 ? bob.page : alice.page, `pesan ${word}, agak panjang biar layarnya penuh`);
      await expect(alice.page.getByText(`pesan ${word}, agak panjang biar layarnya penuh`)).toBeVisible();
    }
    const page = alice.page;

    const log = page.getByRole('log');
    await expect.poll(() => log.evaluate((el) => el.scrollHeight - el.scrollTop - el.clientHeight)).toBeLessThan(2);
    await page.locator('#chat-input').focus();
    await page.setViewportSize({ width: 390, height: 460 });

    const header = page.getByRole('button', { name: 'More' });
    await expect(header).toBeInViewport();
    await expect(page.getByText('pesan sepuluh,')).toBeInViewport();
    expect(await page.evaluate(() => scrollY)).toBe(0);

    await log.evaluate((el) => el.scrollTo({ top: 0 }));
    await expect(page.getByText('pesan satu,')).toBeInViewport();
    await expect(header).toBeInViewport();
  } finally {
    await Promise.all(phones.map((p) => p.close()));
  }
});
