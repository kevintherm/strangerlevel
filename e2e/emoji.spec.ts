import { expect, test } from '@playwright/test';
import { matchPair, sendMessage, type Phone } from './helpers';

test('every emoji: "+" opens the sheet, search in either language, recent first, long emoji', async ({ browser }) => {
  const phones: Phone[] = [];
  try {
    const [alice, bob] = await matchPair(browser);
    phones.push(alice, bob);
    await sendMessage(alice.page, 'halo dari jakarta');
    const message = bob.page.getByText('halo dari jakarta');
    await expect(message).toBeVisible();

    // "+" swaps the picker for the sheet.
    await message.click({ button: 'right' });
    await bob.page.getByRole('button', { name: 'All emoji' }).click();
    await expect(bob.page.getByRole('toolbar', { name: 'Reactions' })).toBeHidden();
    const sheet = bob.page.getByRole('dialog', { name: 'All emoji' });
    await expect(sheet.getByRole('button', { name: 'grinning face', exact: true })).toBeVisible();

    // A tab jumps to its group.
    await sheet.getByRole('button', { name: 'Food & drink' }).click();
    await expect(sheet.getByRole('button', { name: 'Food & drink' })).toHaveAttribute('aria-current', 'true');

    // Indonesian words find it too.
    await sheet.getByRole('searchbox').fill('kucing');
    await sheet.getByRole('button', { name: 'cat face', exact: true }).click();
    await expect(sheet).toBeHidden();
    await expect(bob.page.getByRole('img', { name: 'You: 🐱' })).toBeVisible();
    await expect(alice.page.getByRole('img', { name: 'Stranger: 🐱' })).toBeVisible();

    // Next time it's in "Recently used", marked as the current one.
    await message.click({ button: 'right' });
    await bob.page.getByRole('button', { name: 'All emoji' }).click();
    await expect(sheet.getByRole('heading', { name: 'Recently used' })).toBeVisible();
    await expect(sheet.getByRole('button', { name: 'cat face', exact: true }).first()).toHaveAttribute('aria-pressed', 'true');

    // A flag is several code points; it still fits, and stays encrypted.
    await sheet.getByRole('searchbox').fill('indonesia');
    await sheet.getByRole('button', { name: 'flag Indonesia', exact: true }).click();
    await expect(alice.page.getByRole('img', { name: 'Stranger: 🇮🇩' })).toBeVisible();
    const sent = bob.frames.filter((f) => f.dir === 'sent' && f.data.t === 'react');
    expect(sent.every((f) => !f.raw.includes('🇮🇩') && !f.raw.includes('🐱'))).toBe(true);

    // Escape closes it without reacting.
    await message.click({ button: 'right' });
    await bob.page.getByRole('button', { name: 'All emoji' }).click();
    await expect(sheet).toBeVisible();
    await bob.page.keyboard.press('Escape');
    await expect(sheet).toBeHidden();
    await expect(alice.page.getByRole('img', { name: 'Stranger: 🇮🇩' })).toBeVisible();
  } finally {
    await Promise.all(phones.map((p) => p.close()));
  }
});
