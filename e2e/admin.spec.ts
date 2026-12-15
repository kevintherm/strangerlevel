import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { expect, test, type Browser } from '@playwright/test';
import { matchPair, sendMessage } from './helpers';

// A one-time link from `./app admin:link`, against the e2e server's database
// (scripts/e2e-server.sh says where it is).
function adminLink(): string {
  const port = process.env.E2E_PORT ?? '18080';
  const state = readFileSync(join(process.env.TMPDIR ?? tmpdir(), `strangerlevel-e2e-${port}.env`), 'utf8');
  const env = Object.fromEntries(state.trim().split('\n').map((l) => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]));
  const out = execFileSync('./app', ['admin:link'], { cwd: 'server', env: { ...process.env, ...env } }).toString();
  const code = /\/admin\/claim\/([A-Z0-9]+)/.exec(out)?.[1];
  if (!code) throw new Error(`no link in: ${out}`);
  return `/admin/claim/${code}`;
}

async function openAdmin(browser: Browser) {
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 860 }, colorScheme: 'light' });
  const page = await ctx.newPage();
  await page.goto(adminLink());
  await expect(page.getByRole('heading', { name: 'Numbers' })).toBeVisible();
  return { ctx, page };
}

test('a browser without the link is sent home from /admin', async ({ browser }) => {
  const ctx = await browser.newContext();
  try {
    const page = await ctx.newPage();
    await page.goto('/admin');
    await expect(page).toHaveURL(/\/$/);
    await expect(page.getByRole('button', { name: 'Start chatting' })).toBeVisible();
  } finally {
    await ctx.close();
  }
});

test('the admin moves a running chat up a level and back, and both phones see it', async ({ browser }) => {
  const [alice, bob] = await matchPair(browser);
  const admin = await openAdmin(browser);
  try {
    await sendMessage(alice.page, 'hello from alice');
    await expect(bob.page.getByText('hello from alice')).toBeVisible();

    await admin.page.getByRole('link', { name: 'Chats' }).click();
    const panel = admin.page.getByRole('region', { name: 'Selected chat' });
    await expect(panel.getByRole('heading', { name: 'Lv 1' })).toBeVisible();
    await expect(panel.getByText('1 / 12', { exact: true })).toBeVisible();

    await panel.getByRole('button', { name: /^Lv 2/ }).click();
    for (const phone of [alice, bob]) {
      await expect(phone.page.getByText('12 / 40', { exact: true })).toBeVisible();
      await expect(phone.page.getByText('Lv 2')).toBeVisible();
    }
    await expect(panel.getByRole('heading', { name: 'Lv 2' })).toBeVisible();

    await panel.getByRole('button', { name: '+10' }).click();
    await expect(alice.page.getByText('22 / 40', { exact: true })).toBeVisible();

    await panel.getByRole('button', { name: /^Lv 1/ }).click();
    for (const phone of [alice, bob]) {
      await expect(phone.page.getByText('0 / 12', { exact: true })).toBeVisible();
    }

    // Jumping back up to a level already reached must not break messaging.
    await panel.getByRole('button', { name: /^Lv 2/ }).click();
    await expect(alice.page.getByText('12 / 40', { exact: true })).toBeVisible();
    await sendMessage(alice.page, 'still works after re-leveling');
    await expect(bob.page.getByText('still works after re-leveling')).toBeVisible();
    await sendMessage(bob.page, 'loud and clear');
    await expect(alice.page.getByText('loud and clear')).toBeVisible();
  } finally {
    await Promise.all([alice.close(), bob.close(), admin.ctx.close()]);
  }
});

test('the admin bans a reported device from its report, and lifts it', async ({ browser }) => {
  const [alice, bob] = await matchPair(browser);
  const admin = await openAdmin(browser);
  try {
    await sendMessage(bob.page, 'buy my stuff');
    await expect(alice.page.getByText('buy my stuff')).toBeVisible();
    await alice.page.getByRole('button', { name: 'More: report or block' }).click();
    await alice.page.getByRole('button', { name: /^Report/ }).click();
    await alice.page.getByRole('button', { name: 'Spam or selling' }).click();
    await expect(alice.page.getByText('Report sent')).toBeVisible();

    await admin.page.getByRole('link', { name: /^Reports/ }).click();
    const report = admin.page.getByRole('region', { name: 'Selected report' });
    await expect(report.getByText('buy my stuff')).toBeVisible();
    await report.getByRole('button', { name: 'Ban for 30 days' }).click();
    await expect(admin.page.getByText('No reports waiting.')).toBeVisible();

    await bob.page.getByRole('button', { name: 'Find someone new' }).click();
    await expect(bob.page.getByText("You can't chat yet")).toBeVisible();

    await admin.page.getByRole('link', { name: 'Bans' }).click();
    await expect(admin.page.getByText('Report: Spam or selling')).toBeVisible();
    await admin.page.getByRole('button', { name: 'Lift ban' }).click();
    await expect(admin.page.getByText('Nobody is banned right now.')).toBeVisible();
  } finally {
    await Promise.all([alice.close(), bob.close(), admin.ctx.close()]);
  }
});
