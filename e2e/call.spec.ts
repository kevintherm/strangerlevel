import { expect, test, type Page } from '@playwright/test';
import { climb, matchPair, sendMessage } from './helpers';

// Reaching Lv 4 takes 100 turns, a turn at most every 3 seconds: over five
// minutes. So this runs only when asked: E2E_SLOW=1 npm run e2e.
test.skip(!process.env.E2E_SLOW, 'climbs to Lv 4; run with E2E_SLOW=1');

const shots = process.env.E2E_SHOTS;
const shot = async (page: Page, name: string) => {
  if (!shots) return;
  await page.waitForTimeout(400);
  await page.screenshot({ path: `${shots}/${name}.png` });
};

/** Whether the phone shows a playing video with real frames. */
const playing = (page: Page, mine: boolean) =>
  page.evaluate(
    (mine) =>
      [...document.querySelectorAll('video')].some(
        (v) => v.classList.contains('mine') === mine && v.videoWidth > 0 && !v.paused,
      ),
    mine,
  );

test('two strangers at Lv 4 video call, blurred until they look', async ({ browser }) => {
  test.setTimeout(480_000);
  const [alice, bob] = await matchPair(browser);
  try {
    // Locked below Lv 4: the button only says when calls open.
    await alice.page.getByRole('button', { name: 'Video calls open at Lv 4' }).click();
    await expect(alice.page.getByRole('status').getByText('Video calls open at Lv 4')).toBeVisible();

    await climb(alice.page, bob.page, 100, 'Lv 4');
    await expect(alice.page.getByText('Top level', { exact: true })).toBeVisible();

    // Alice asks; she sees her own camera while it rings.
    await alice.page.getByRole('button', { name: 'Video call', exact: true }).click();
    await shot(alice.page, 'ask');
    await alice.page.getByRole('button', { name: 'Ask for a video call' }).click();
    await expect(alice.page.getByText("This is what they'll see.")).toBeVisible();
    await expect.poll(() => playing(alice.page, true)).toBe(true);
    await shot(alice.page, 'ringing');

    // Bob is asked in the chat and picks up.
    await expect(bob.page.getByRole('heading', { name: 'They want to video call' })).toBeVisible();
    await shot(bob.page, 'asked');
    await bob.page.getByRole('button', { name: 'Pick up' }).click();

    // Connected: both see the other blurred, until they choose to look.
    for (const p of [alice.page, bob.page]) {
      await expect(p.getByRole('button', { name: 'Show the video' })).toBeVisible({ timeout: 15_000 });
      await expect.poll(() => playing(p, false), { timeout: 15_000 }).toBe(true);
    }
    await shot(bob.page, 'blurred');
    await bob.page.getByRole('button', { name: 'Show the video' }).click();
    await expect(bob.page.locator('video.veiled')).toHaveCount(0);
    await shot(bob.page, 'call');

    // The chat goes on over the call.
    await alice.page.getByRole('button', { name: 'Write a message' }).click();
    await alice.page.locator('#call-text').fill('hai dari video');
    await alice.page.locator('#call-text').press('Enter');
    await expect(bob.page.getByText('Message from them')).toBeVisible();
    await shot(bob.page, 'message');

    // Bob goes back to the chat; the call goes on behind it.
    await bob.page.getByRole('button', { name: 'Back to the chat, the call keeps going' }).click();
    await expect(bob.page.getByText('On a video call')).toBeVisible();
    await sendMessage(bob.page, 'aku liat chat bentar');
    await shot(bob.page, 'behind');
    await bob.page.getByRole('button', { name: 'Back', exact: true }).click();
    await expect(bob.page.getByRole('toolbar', { name: 'Call controls' })).toBeVisible();

    // Alice hangs up: both chats keep a card of the call.
    await alice.page.getByRole('button', { name: 'End the call' }).click();
    for (const p of [alice.page, bob.page]) {
      await expect(p.getByRole('region', { name: 'Video call' })).toHaveCount(1);
      await expect(p.getByText('How long you talked')).toBeVisible();
      await expect(p.getByRole('button', { name: 'Call again' })).toBeVisible();
    }
    await shot(alice.page, 'ended');
  } finally {
    await alice.close();
    await bob.close();
  }
});
