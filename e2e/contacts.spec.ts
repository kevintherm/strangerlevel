import { expect, test, type Page } from '@playwright/test';
import { climbToLevelTwo, matchPair, sendMessage } from './helpers';

async function leave(page: Page) {
  await page.getByRole('button', { name: 'End chat' }).first().click();
  await page.getByRole('dialog').getByRole('button', { name: 'End chat' }).click();
  await page.getByRole('button', { name: 'Back to start' }).click();
}

async function expectUnderCard(page: Page, text: string) {
  const card = page.getByRole('heading', { name: "You're contacts now" });
  await expect(card).toBeVisible();
  await expect(page.getByText(text, { exact: true })).toBeVisible();
  const [above, under] = [await card.boundingBox(), await page.getByText(text, { exact: true }).boundingBox()];
  expect(under!.y).toBeGreaterThan(above!.y);
}

const openContacts = (page: Page) => page.getByRole('button', { name: /^Contacts/ }).click();

test('two strangers save each other at Lv 2, then talk again from Contacts', async ({ browser }) => {
  test.setTimeout(120_000);
  const [alice, bob] = await matchPair(browser);
  try {
    const save = (page: Page) => page.getByRole('button', { name: 'Save as contact' });
    await expect(save(alice.page)).toBeHidden();
    await climbToLevelTwo(alice.page, bob.page);

    // Alice asks; the sheet says what it means first.
    await save(alice.page).click();
    const sheet = alice.page.getByRole('dialog', { name: 'Save as contacts?' });
    await expect(sheet.getByText(/kept on the server/)).toBeVisible();
    await sheet.getByRole('button', { name: 'Ask to save contacts' }).click();
    await expect(alice.page.getByRole('heading', { name: 'Waiting for their answer' })).toBeVisible();

    // Bob agrees: both are contacts, and Alice names Bob privately.
    await expect(bob.page.getByRole('heading', { name: 'The stranger wants to save contacts' })).toBeVisible();
    await bob.page.getByRole('button', { name: 'Save', exact: true }).click();
    for (const phone of [alice, bob]) {
      await expect(phone.page.getByRole('heading', { name: "You're contacts now" })).toBeVisible();
      await expect(phone.page.getByRole('button', { name: 'Saved as contact' })).toBeVisible();
    }
    await alice.page.getByLabel('Give them a name').fill('Coffee friend');
    await alice.page.getByRole('button', { name: 'Save', exact: true }).click();
    await expect(alice.page.getByText('Name saved.')).toBeVisible();
    // Once saved, the header shows the contact's name: Alice's at once, Bob's default.
    await expect(alice.page.getByText('Coffee friend', { exact: true })).toBeVisible();
    await expect(bob.page.getByText(/^Acquaintance/).first()).toBeVisible();
    for (const phone of [alice, bob]) await expect(phone.page.getByText('Stranger', { exact: true })).toBeHidden();

    // The card stays where it was asked: later messages go under it, also after a reload.
    await sendMessage(bob.page, 'said after saving');
    for (const phone of [alice, bob]) await expectUnderCard(phone.page, 'said after saving');
    await bob.page.reload();
    await expectUnderCard(bob.page, 'said after saving');

    // The stranger chat ends as usual; Contacts shows up on home.
    await leave(alice.page);
    await bob.page.getByRole('button', { name: 'Back to start' }).click();
    await openContacts(alice.page);
    await expect(alice.page.getByRole('button', { name: /Coffee friend/ })).toBeVisible();
    await expect(alice.page.getByRole('heading', { name: "You're not signed in" })).toBeVisible();
    await expect(alice.page.getByRole('button', { name: 'Sign in with Google' })).toBeHidden();

    // A contact's chat is kept on the server, not end-to-end encrypted.
    await alice.page.getByRole('button', { name: /Coffee friend/ }).click();
    await expect(alice.page.getByText('Contact chats are kept on the server')).toBeVisible();
    // The stranger chat came along, from the first message, encrypted ones included.
    for (const text of ['turn number 1', 'turn number 12', 'said after saving']) {
      await expect(alice.page.locator('[data-seq]').getByText(text, { exact: true })).toHaveCount(1);
    }
    await sendMessage(alice.page, 'hi again, it is me');
    await expect(alice.page.getByText('hi again, it is me')).toBeVisible();
    const sent = alice.frames.find((f) => f.dir === 'sent' && f.data.t === 'say' && f.data.contact);
    expect(sent?.data.text).toBe('hi again, it is me');

    // Bob sees one new message on home, then reads it.
    await expect(bob.page.getByRole('button', { name: 'Contacts, 1 new messages' })).toBeVisible();
    await openContacts(bob.page);
    await bob.page.getByRole('button', { name: /Acquaintance/ }).click();
    await expect(bob.page.getByText('hi again, it is me')).toBeVisible();
    await sendMessage(bob.page, 'nice to see you back');
    await expect(alice.page.getByText('nice to see you back')).toBeVisible();
    // A reply names the contact, not "the stranger".
    await alice.page.locator('[data-seq]').filter({ hasText: 'nice to see you back' }).getByRole('button', { name: 'Reply', exact: true }).focus();
    await alice.page.keyboard.press('Enter');
    await expect(alice.page.getByRole('status').filter({ hasText: 'Replying to Coffee friend' })).toBeVisible();
    await alice.page.keyboard.press('Escape');

    // A reload stays in the chat, and its history comes back from the server.
    await bob.page.reload();
    await expect(bob.page.getByText('hi again, it is me')).toBeVisible();
    await expect(bob.page.getByText('nice to see you back')).toBeVisible();

    // Bob renames Alice; only Bob sees it.
    await bob.page.getByRole('button', { name: 'More for this contact' }).click();
    await bob.page.getByRole('button', { name: /^Rename/ }).click();
    await bob.page.getByLabel('Give them a name').fill('Night owl');
    await bob.page.getByRole('button', { name: 'Save', exact: true }).click();
    await expect(bob.page.getByText('Night owl')).toBeVisible();

    // Alice deletes the contact: gone for both.
    await alice.page.getByRole('button', { name: 'More for this contact' }).click();
    await alice.page.getByRole('button', { name: /^Delete contact/ }).click();
    await expect(alice.page.getByRole('heading', { name: 'No contacts yet' })).toBeVisible();
    await expect(bob.page.getByRole('heading', { name: 'This contact was deleted' })).toBeVisible();
    await expect(bob.page.locator('#chat-input')).toBeHidden();
  } finally {
    await alice.close();
    await bob.close();
  }
});
