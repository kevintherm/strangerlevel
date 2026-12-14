import { expect, test, type Page } from '@playwright/test';
import { climb, matchPair } from './helpers';

const shots = process.env.E2E_SHOTS;
const shot = async (page: Page, name: string) => {
  if (!shots) return;
  await page.waitForTimeout(400);
  await page.screenshot({ path: `${shots}/${name}.png` });
};

async function draw(page: Page) {
  const paper = page.getByRole('img', { name: 'Your drawing' });
  const box = (await paper.boundingBox())!;
  await page.mouse.move(box.x + 60, box.y + 60);
  await page.mouse.down();
  for (let i = 1; i <= 12; i++) await page.mouse.move(box.x + 60 + i * 18, box.y + 60 + i * 12);
  await page.mouse.up();
}

test('two friends play Doodle Duel at Lv 3, and the chat goes on', async ({ browser }) => {
  test.setTimeout(240_000);
  const [alice, bob] = await matchPair(browser);
  try {
    // Locked below Lv 3: the button only says when games open.
    await alice.page.getByRole('button', { name: 'Games open at Lv 3' }).click();
    await expect(alice.page.getByRole('status').getByText('Games open at Lv 3')).toBeVisible();

    await climb(alice.page, bob.page, 40, 'Lv 3');

    // Alice picks Doodle Duel; Bob is asked first.
    await alice.page.getByRole('button', { name: 'Play a game' }).click();
    const sheet = alice.page.getByRole('dialog', { name: 'Play together' });
    await shot(alice.page, 'sheet');
    await sheet.getByRole('button', { name: /Doodle Duel/ }).click();
    await expect(alice.page.getByRole('heading', { name: 'You asked to play Doodle Duel' })).toBeVisible();
    await expect(bob.page.getByRole('heading', { name: 'They want to play Doodle Duel' })).toBeVisible();
    await bob.page.getByRole('button', { name: 'Play', exact: true }).click();

    // Versus, then the game: Alice draws first and sees the word; Bob doesn't.
    for (const p of [alice.page, bob.page]) await expect(p.getByText('Starts in')).toBeVisible();
    await shot(bob.page, 'versus');
    await expect(alice.page.getByText('Draw this')).toBeVisible({ timeout: 6000 });
    await expect(bob.page.getByText('Guess the drawing')).toBeVisible();

    await draw(alice.page);
    await expect.poll(() => bob.frames.some((f) => f.dir === 'recv' && f.data.t === 'ink')).toBe(true);
    await shot(alice.page, 'draw');

    // A wrong guess shows to both, and goes in the chat; the drawer's word is right.
    const guess = bob.page.getByRole('textbox', { name: 'A guess or a message' });
    await guess.fill('zzzz');
    await guess.press('Enter');
    await expect(alice.page.getByRole('region', { name: 'Doodle Duel' }).getByText('zzzz')).toBeVisible();
    await expect(alice.page.getByRole('log', { includeHidden: true }).getByText('zzzz')).toHaveCount(1); // the chat is under the game
    await shot(bob.page, 'guess');

    // The chat goes on: Alice's message pops over Bob's game.
    await alice.page.getByRole('textbox', { name: 'Message' }).fill('susah gambarnya');
    await alice.page.getByRole('textbox', { name: 'Message' }).press('Enter');
    await expect(bob.page.getByRole('status').getByText('susah gambarnya')).toBeVisible();

    const play = alice.frames.findLast((f) => f.dir === 'recv' && f.data.t === 'game');
    const word = (play!.data.play as { word: { en: string } }).word.en;
    await guess.fill(word);
    await guess.press('Enter');
    for (const p of [alice.page, bob.page]) await expect(p.getByText('Guessed!')).toBeVisible();

    // Back to the chat: the game goes on, and Bob can stop it.
    await bob.page.getByRole('button', { name: 'Back to the chat' }).click();
    await expect(bob.page.getByRole('heading', { name: 'Playing Doodle Duel' })).toBeVisible();
    await bob.page.getByRole('button', { name: 'Stop' }).click();

    // Stopping counts as a loss: Alice won, and the result stays in Bob's chat.
    await expect(alice.page.getByRole('heading', { name: 'You won!' })).toBeVisible();
    await expect(alice.page.getByRole('region', { name: 'Doodle Duel' }).getByText('1 – 0')).toBeVisible();
    await shot(alice.page, 'result');
    await expect(bob.page.getByRole('region', { name: 'Doodle Duel' }).getByText('They won')).toBeVisible();

    // Rematch from the result; Bob sees that Alice wants one.
    await alice.page.getByRole('button', { name: 'Rematch' }).click();
    await expect(alice.page.getByText('Waiting for them to rematch')).toBeVisible();
    await bob.page.getByRole('button', { name: 'Rematch' }).click();
    for (const p of [alice.page, bob.page]) await expect(p.getByText('Starts in')).toBeVisible();

    // Bob stops the rematch from the chat, then Alice asks for Word Chain.
    await bob.page.getByRole('button', { name: 'Back to the chat' }).click();
    await bob.page.getByRole('button', { name: 'Stop' }).click();
    await alice.page.getByRole('button', { name: 'Back to chatting' }).click();
    await alice.page.getByRole('button', { name: 'Play a game' }).click();
    await alice.page.getByRole('dialog', { name: 'Play together' }).getByRole('button', { name: /Word Chain/ }).click();
    await bob.page.getByRole('button', { name: 'Play', exact: true }).click();
    await expect(alice.page.getByText('Your turn')).toBeVisible({ timeout: 6000 });
    await expect(bob.page.getByText('Their turn')).toBeVisible();

    // A word that doesn't start with the letter is refused; a right one passes the turn.
    const field = alice.page.getByRole('textbox', { name: 'Your word' });
    await field.fill('qqq');
    await field.press('Enter');
    await expect(alice.page.getByText('It has to start with that letter.')).toBeVisible();
    const start = alice.frames.findLast((f) => f.dir === 'recv' && f.data.t === 'game');
    const letter = (start!.data.play as { letter: string }).letter;
    const first: Record<string, string> = { a: 'anak', b: 'buku', d: 'dapur', k: 'kucing', m: 'makan', p: 'pintu', s: 'sapi', t: 'topi' };
    await field.fill(first[letter]!);
    await field.press('Enter');
    await expect(bob.page.getByText('Your turn')).toBeVisible();
    await expect(bob.page.getByRole('list', { name: 'Words so far' }).getByRole('listitem')).toHaveCount(1);
    await shot(bob.page, 'chain');
  } finally {
    await Promise.all([alice.close(), bob.close()]);
  }
});
