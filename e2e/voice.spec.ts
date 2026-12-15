import { expect, test } from '@playwright/test';
import { climbToLevelTwo, openPhone, startSearch, type Phone } from './helpers';

test('voice notes: locked at Lv 1, then recorded, encrypted, sent and played', async ({ browser }) => {
  test.setTimeout(90_000);
  const phones: Phone[] = [];
  try {
    const alice = await openPhone(browser);
    phones.push(alice);
    const bob = await openPhone(browser, { micBlocked: true });
    phones.push(bob);
    await Promise.all([startSearch(alice.page), startSearch(bob.page)]);
    await expect(alice.page.locator('#chat-input')).toBeVisible({ timeout: 10_000 });

    // Lv 1: the mic only says when it opens.
    await alice.page.getByRole('button', { name: 'Voice notes unlock at Lv 2' }).click();
    await expect(alice.page.getByRole('status')).toContainText('Keep talking and it opens on its own.');

    await climbToLevelTwo(alice.page, bob.page);

    // A quick tap only says to hold it.
    const mic = alice.page.getByRole('button', { name: 'Record a voice note' });
    await mic.click();
    await expect(alice.page.getByRole('status').getByText('Hold to record a voice note')).toBeVisible();

    // Alice holds the mic about two seconds and lets go: it sends.
    await mic.hover();
    await alice.page.mouse.down();
    await expect(alice.page.getByRole('timer')).toHaveAccessibleName('Recording, 0:02', { timeout: 5_000 });
    await alice.page.mouse.up();
    await expect(alice.page.locator('#chat-input')).toBeVisible();

    // Bob gets it and plays it.
    const play = bob.page.getByRole('button', { name: /^Play voice note, 0:0[23]$/ });
    await expect(play).toBeVisible({ timeout: 10_000 });
    await play.click();
    await expect(bob.page.getByRole('button', { name: 'Pause voice note' })).toBeVisible();

    // On the wire it is only ciphertext and a length.
    const sent = alice.frames.find((f) => f.dir === 'sent' && f.data.t === 'voice');
    expect(sent?.data.cipher).toBeTruthy();
    expect(sent?.data.iv).toBeTruthy();
    expect(sent?.data.text).toBeUndefined();
    expect(Number(sent?.data.ms)).toBeGreaterThanOrEqual(2_000);
    const got = bob.frames.find((f) => f.dir === 'recv' && f.data.t === 'msg' && f.data.ms);
    expect(got?.data.cipher).toBe(sent?.data.cipher);

    // It counted as a turn.
    const xp = alice.frames.filter((f) => f.dir === 'recv' && f.data.t === 'xp').at(-1);
    expect(xp?.data.turns).toBe(13);

    // Bob's browser blocks the mic: the sheet says how to allow it.
    await bob.page.getByRole('button', { name: 'Record a voice note' }).click();
    const sheet = bob.page.getByRole('dialog', { name: "The mic isn't allowed" });
    await expect(sheet).toBeVisible();
    await sheet.getByRole('button', { name: 'OK' }).click();
    await expect(sheet).toBeHidden();

    // A mic another app holds gets its own explanation.
    const bobMic = bob.page.getByRole('button', { name: 'Record a voice note' });
    await bob.page.evaluate(() => {
      navigator.mediaDevices.getUserMedia = () => Promise.reject(new DOMException('in use', 'NotReadableError'));
    });
    await bobMic.click();
    const busy = bob.page.getByRole('dialog', { name: "The mic can't be used" });
    await busy.getByRole('button', { name: 'OK' }).click();
    await expect(busy).toBeHidden();

    // The browser's prompt went missing: the chat says so, and another tap asks again.
    await bob.page.evaluate(() => {
      let asks = 0;
      navigator.mediaDevices.getUserMedia = () =>
        ++asks === 1 ? new Promise(() => {}) : Promise.reject(new DOMException('blocked', 'NotAllowedError'));
    });
    await bobMic.click();
    await expect(bob.page.getByText('Allow the mic first')).toBeVisible();
    await bobMic.click();
    await expect(sheet).toBeVisible();
    await expect(bob.page.getByText('Allow the mic first')).toBeHidden();
    await sheet.getByRole('button', { name: 'OK' }).click();

    // Sliding left throws it away.
    const box = (await mic.boundingBox())!;
    await mic.hover();
    await alice.page.mouse.down();
    await expect(alice.page.getByRole('timer')).toBeVisible();
    await alice.page.mouse.move(box.x - 120, box.y + box.height / 2, { steps: 6 });
    await expect(alice.page.locator('#chat-input')).toBeVisible();
    await alice.page.mouse.up();

    // Sliding up keeps it recording; then the bin deletes it.
    await mic.hover();
    await alice.page.mouse.down();
    await expect(alice.page.getByRole('timer')).toBeVisible();
    await alice.page.mouse.move(box.x + box.width / 2, box.y - 100, { steps: 6 });
    await alice.page.mouse.up();
    await alice.page.getByRole('button', { name: 'Delete recording' }).click();

    // A keyboard can't hold: Enter records until send.
    await mic.focus();
    await alice.page.keyboard.press('Enter');
    await expect(alice.page.getByRole('timer')).toHaveAccessibleName('Recording, 0:01', { timeout: 5_000 });
    await alice.page.getByRole('button', { name: 'Send voice note' }).click();
    await expect(alice.page.locator('#chat-input')).toBeVisible();

    // Holding send records too, and what's typed stays.
    await alice.page.locator('#chat-input').fill('still here');
    await alice.page.getByRole('button', { name: 'Send' }).hover();
    await alice.page.mouse.down();
    await expect(alice.page.getByRole('timer')).toHaveAccessibleName('Recording, 0:01', { timeout: 5_000 });
    await alice.page.mouse.up();
    await expect(alice.page.locator('#chat-input')).toHaveValue('still here');
    await expect.poll(() => alice.frames.filter((f) => f.dir === 'sent' && f.data.t === 'voice').length).toBe(3);
  } finally {
    await Promise.all(phones.map((p) => p.close()));
  }
});
