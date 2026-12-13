import { expect, test } from '@playwright/test';
import { matchPair, sendMessage, type Phone } from './helpers';

test('reactions: hold a message, pick one, both see it, encrypted, kept on reload, taken back', async ({ browser }) => {
  const phones: Phone[] = [];
  try {
    const [alice, bob] = await matchPair(browser);
    phones.push(alice, bob);
    await sendMessage(alice.page, 'halo dari jakarta');
    const message = bob.page.getByText('halo dari jakarta');
    await expect(message).toBeVisible();

    // Bob presses and holds Alice's message.
    await message.hover();
    await bob.page.mouse.down();
    await bob.page.waitForTimeout(600);
    await bob.page.mouse.up();
    // It floats: nothing in the chat moves, and its glass really blurs (the build once dropped it).
    const toolbar = bob.page.getByRole('toolbar', { name: 'Reactions' });
    await expect(toolbar).toBeVisible();
    expect(await toolbar.evaluate((el) => getComputedStyle(el).backdropFilter)).not.toBe('none');
    expect(await toolbar.evaluate((el) => getComputedStyle(el).position)).toBe('absolute');
    await toolbar.getByRole('button', { name: 'Haha' }).click();
    await expect(bob.page.getByRole('toolbar')).toBeHidden();

    await expect(bob.page.getByRole('img', { name: 'You: 😂' })).toBeVisible();
    await expect(alice.page.getByRole('img', { name: 'Stranger: 😂' })).toBeVisible();

    // The server only ever sees ciphertext, and a reaction isn't a turn.
    const sent = bob.frames.find((f) => f.dir === 'sent' && f.data.t === 'react');
    expect(sent?.data.cipher).toBeTruthy();
    expect(sent?.raw).not.toContain('😂');
    const turns = alice.frames.filter((f) => f.dir === 'recv' && f.data.t === 'xp').at(-1)?.data.turns;
    expect(turns).toBe(1);

    // Still there after a reload.
    await alice.page.reload();
    await expect(alice.page.getByRole('img', { name: 'Stranger: 😂' })).toBeVisible();

    // Picking the same one again takes it back (a right click opens it too).
    await message.click({ button: 'right' });
    await bob.page.getByRole('button', { name: 'Haha' }).click();
    await expect(alice.page.getByRole('img', { name: /Stranger/ })).toHaveCount(0);
    await expect(bob.page.getByRole('img', { name: /You/ })).toHaveCount(0);
  } finally {
    await Promise.all(phones.map((p) => p.close()));
  }
});
