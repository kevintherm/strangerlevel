import { expect, test } from '@playwright/test';
import { matchPair, sendMessage } from './helpers';

test('matches two phones, encrypts after 6 messages on the wire, and decrypts after reload', async ({ browser }) => {
  const [alice, bob] = await matchPair(browser);
  try {
    // Both phones exchange ECDH P-256 public keys on entering the room.
    await expect.poll(() => alice.frames.some((f) => f.dir === 'sent' && f.data.t === 'key')).toBe(true);
    await expect.poll(() => bob.frames.some((f) => f.dir === 'sent' && f.data.t === 'key')).toBe(true);
    await expect.poll(() => alice.frames.some((f) => f.dir === 'recv' && f.data.t === 'key')).toBe(true);
    await expect.poll(() => bob.frames.some((f) => f.dir === 'recv' && f.data.t === 'key')).toBe(true);

    // First 6 messages travel as plaintext (reportable pre-encryption window).
    const plainTexts = ['plain one', 'plain two', 'plain three', 'plain four', 'plain five', 'plain six'];
    for (let i = 0; i < plainTexts.length; i++) {
      const sender = i % 2 === 0 ? alice : bob;
      const receiver = i % 2 === 0 ? bob : alice;
      await sendMessage(sender.page, plainTexts[i]);
      await expect(receiver.page.getByText(plainTexts[i], { exact: true })).toBeVisible();
    }

    // Message #7 and #8 MUST be end-to-end encrypted on the wire.
    const secret7 = 'top secret seven 777';
    const secret8 = 'top secret eight 888';
    await sendMessage(alice.page, secret7);
    await expect(bob.page.getByText(secret7, { exact: true })).toBeVisible();

    await sendMessage(bob.page, secret8);
    await expect(alice.page.getByText(secret8, { exact: true })).toBeVisible();

    // Assert plaintext secrets NEVER appear in any WebSocket frame, and seq 7/8 carry cipher+iv.
    for (const phone of [alice, bob]) {
      await expect
        .poll(() => phone.frames.filter((f) => f.dir === 'recv' && f.data.t === 'msg' && Number(f.data.seq) >= 7).length)
        .toBeGreaterThanOrEqual(2);
      for (const frame of phone.frames) {
        expect(frame.raw).not.toContain(secret7);
        expect(frame.raw).not.toContain(secret8);
      }
      const encrypted = phone.frames.filter(
        (f) => f.dir === 'recv' && f.data.t === 'msg' && Number(f.data.seq) >= 7,
      );
      for (const f of encrypted) {
        expect(typeof f.data.cipher).toBe('string');
        expect(typeof f.data.iv).toBe('string');
        expect(f.data.text).toBeUndefined();
      }
    }

    // Reload Alice's tab mid-chat: localStorage restores the room key so she
    // still reads all plaintext AND encrypted messages, and can keep chatting.
    await alice.page.reload();
    await expect(alice.page.locator('#chat-input')).toBeVisible({ timeout: 10_000 });
    await expect(alice.page.getByText('plain one', { exact: true })).toBeVisible();
    await expect(alice.page.getByText(secret7, { exact: true })).toBeVisible();
    await expect(alice.page.getByText(secret8, { exact: true })).toBeVisible();

    const secret9 = 'still encrypted after reload 999';
    await sendMessage(alice.page, secret9);
    await expect(bob.page.getByText(secret9, { exact: true })).toBeVisible();
    for (const f of alice.frames) expect(f.raw).not.toContain(secret9);
    for (const f of bob.frames) expect(f.raw).not.toContain(secret9);

    // Close her tab and open the app again: the rejoined chat still reads.
    await alice.page.close();
    const reopened = await alice.ctx.newPage();
    await reopened.goto('/');
    await expect(reopened.getByText(secret7, { exact: true })).toBeVisible({ timeout: 10_000 });
    await expect(reopened.getByText(secret9, { exact: true })).toBeVisible();
  } finally {
    await Promise.all([alice.close(), bob.close()]);
  }
});

test('opening a second tab replaces the first tab with code 4001', async ({ browser }) => {
  const [alice, bob] = await matchPair(browser);
  try {
    const secondTab = await alice.ctx.newPage();
    await secondTab.goto('/');

    await expect(alice.page.getByText('Open in another tab')).toBeVisible({ timeout: 10_000 });
    await expect(alice.page.getByRole('button', { name: 'Use it here' })).toBeVisible();
    await expect(secondTab.locator('#chat-input')).toBeVisible({ timeout: 10_000 });
  } finally {
    await Promise.all([alice.close(), bob.close()]);
  }
});
