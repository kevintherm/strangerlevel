import { expect, test, type Page } from '@playwright/test';
import { climb, matchPair } from './helpers';

const shots = process.env.E2E_SHOTS;
const shot = async (page: Page, name: string) => {
  if (!shots) return;
  await page.waitForTimeout(400);
  await page.screenshot({ path: `${shots}/${name}.png` });
};

/** Opens the game sheet and asks for a Ngobrol game; the other says yes. */
async function ask(asker: Page, other: Page, game: string) {
  await asker.getByRole('button', { name: 'Play a game' }).click();
  await asker.getByRole('dialog', { name: 'Play together' }).getByRole('button', { name: new RegExp(game) }).click();
  await other.getByRole('button', { name: 'Play', exact: true }).click();
}

test('Ngobrol cards: Same Question, This or That, Two Truths and a Lie', async ({ browser }) => {
  test.setTimeout(240_000);
  const [alice, bob] = await matchPair(browser);
  try {
    await climb(alice.page, bob.page, 40, 'Lv 3');

    // Same Question: the field answers it; the answer goes out sealed.
    await ask(alice.page, bob.page, 'Same Question');
    const card = (p: Page) => p.getByRole('region', { name: 'Same Question' });
    for (const p of [alice.page, bob.page]) await expect(card(p)).toBeVisible();
    await expect(alice.page.getByText('Answer Same Question')).toBeVisible();
    await alice.page.getByRole('textbox', { name: 'Your answer' }).fill('sleep until noon');
    await alice.page.getByRole('textbox', { name: 'Your answer' }).press('Enter');
    await expect(card(bob.page).getByText('Answered')).toBeVisible();
    await expect(bob.page.getByText('sleep until noon')).toHaveCount(0);
    const sent = alice.frames.find((f) => f.dir === 'sent' && f.data.act === 'answer');
    expect(sent?.data.cipher).toBeTruthy();
    expect(sent?.raw).not.toContain('noon');
    await shot(bob.page, 'same');

    await bob.page.getByRole('textbox', { name: 'Your answer' }).fill('same, but with horror films');
    await bob.page.getByRole('textbox', { name: 'Your answer' }).press('Enter');
    for (const p of [alice.page, bob.page]) {
      await expect(card(p).getByText('sleep until noon')).toBeVisible();
      await expect(card(p).getByText('same, but with horror films')).toBeVisible();
    }
    await shot(alice.page, 'same-reveal');
    // The chat goes on under the card; then stop.
    await bob.page.getByRole('textbox', { name: 'Message' }).fill('horror at 2pm is safest');
    await bob.page.getByRole('textbox', { name: 'Message' }).press('Enter');
    await expect(alice.page.getByText('horror at 2pm is safest')).toBeVisible();
    await card(alice.page).getByRole('button', { name: 'Stop' }).click();

    // This or That: five picks, then how many matched.
    await ask(bob.page, alice.page, 'This or That');
    const pick = (p: Page) => p.getByRole('region', { name: 'This or That' });
    for (let i = 0; i < 5; i++) {
      await pick(alice.page).getByRole('button', { pressed: false }).first().click();
      await expect(pick(bob.page).getByText('They picked.')).toBeVisible();
      await pick(bob.page).getByRole('button', { pressed: false }).first().click();
      if (i === 1) await shot(alice.page, 'thisor');
    }
    for (const p of [alice.page, bob.page]) await expect(pick(p).getByText('5 / 5')).toBeVisible();
    await shot(bob.page, 'thisor-score');

    // Two Truths: Alice writes, Bob taps the lie, then it's Bob's turn.
    await ask(alice.page, bob.page, 'Two Truths and a Lie');
    const truths = (p: Page) => p.getByRole('region', { name: 'Two Truths and a Lie' }).last();
    await truths(alice.page).getByRole('button', { name: 'Write' }).click();
    const sheet = alice.page.getByRole('dialog', { name: 'Two Truths and a Lie' });
    await sheet.getByRole('textbox', { name: 'Thing 1' }).fill('I missed a plane twice');
    await sheet.getByRole('textbox', { name: 'Thing 2' }).fill('I have never taken a train');
    await sheet.getByRole('textbox', { name: 'Thing 3' }).fill('My cat is called Pak RT');
    await sheet.getByRole('button', { name: 'Thing 2 is the lie' }).click();
    await shot(alice.page, 'truths-sheet');
    await sheet.getByRole('button', { name: 'Send' }).click();
    const lines = truths(bob.page).getByRole('list', { name: '3 things about them' });
    await expect(lines.getByText('My cat is called Pak RT')).toBeVisible();
    await expect(truths(bob.page).getByText('Lie', { exact: true })).toHaveCount(0);
    await lines.getByRole('button', { name: /never taken a train/ }).click();
    await expect(truths(bob.page).getByText('Spotted!')).toBeVisible();
    await expect(truths(alice.page).getByText('They spotted it')).toBeVisible();
    await shot(bob.page, 'truths');
    await truths(bob.page).getByRole('button', { name: 'Your turn to write' }).click();
    await expect(truths(bob.page).getByRole('button', { name: 'Write' })).toBeVisible();
    await expect(truths(alice.page).getByText("They're writing 3 things about themselves")).toBeVisible();
    // The finished round stays in the chat above.
    await expect(alice.page.getByText('I missed a plane twice')).toBeVisible();
  } finally {
    await Promise.all([alice.close(), bob.close()]);
  }
});
