import { expect, test, type Page } from '@playwright/test';
import { openPhone, sendMessage, startSearch, type Phone } from './helpers';

// The server counts at most one turn per 3 seconds (chat.TurnGap), so
// reaching Lv 2 takes real time.
const turnGap = 3_100;

async function climbToLevelTwo(alice: Page, bob: Page) {
  for (let i = 0; i < 12; i++) {
    await sendMessage(i % 2 ? bob : alice, `turn number ${i + 1}`);
    await alice.waitForTimeout(turnGap);
  }
  await expect(alice.getByText('Lv 2')).toBeVisible();
  await expect(bob.getByText('Lv 2')).toBeVisible();
}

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

    // Alice records about two seconds and sends it.
    await alice.page.getByRole('button', { name: 'Record a voice note' }).click();
    await expect(alice.page.getByRole('timer')).toBeVisible();
    await expect(alice.page.getByRole('timer')).toHaveAccessibleName('Recording, 0:02', { timeout: 5_000 });
    await alice.page.getByRole('button', { name: 'Send voice note' }).click();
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
    const mic = bob.page.getByRole('button', { name: 'Record a voice note' });
    await bob.page.evaluate(() => {
      navigator.mediaDevices.getUserMedia = () => Promise.reject(new DOMException('in use', 'NotReadableError'));
    });
    await mic.click();
    const busy = bob.page.getByRole('dialog', { name: "The mic can't be used" });
    await busy.getByRole('button', { name: 'OK' }).click();
    await expect(busy).toBeHidden();

    // The browser's prompt went missing: the chat says so, and another tap asks again.
    await bob.page.evaluate(() => {
      let asks = 0;
      navigator.mediaDevices.getUserMedia = () =>
        ++asks === 1 ? new Promise(() => {}) : Promise.reject(new DOMException('blocked', 'NotAllowedError'));
    });
    await mic.click();
    await expect(bob.page.getByText('Allow the mic first')).toBeVisible();
    await mic.click();
    await expect(sheet).toBeVisible();
    await expect(bob.page.getByText('Allow the mic first')).toBeHidden();
    await sheet.getByRole('button', { name: 'OK' }).click();

    // Deleting a recording sends nothing.
    await alice.page.getByRole('button', { name: 'Record a voice note' }).click();
    await alice.page.getByRole('button', { name: 'Delete recording' }).click();
    await expect(alice.page.locator('#chat-input')).toBeVisible();
    expect(alice.frames.filter((f) => f.dir === 'sent' && f.data.t === 'voice')).toHaveLength(1);
  } finally {
    await Promise.all(phones.map((p) => p.close()));
  }
});
