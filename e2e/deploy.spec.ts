import { execFileSync, spawn, type ChildProcess } from 'node:child_process';
import { mkdtempSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { expect, test } from '@playwright/test';
import { matchPair, sendMessage, type Phone } from './helpers';

// Its own server on its own port, so the test can stop and start it.
const port = 18090;
test.use({ baseURL: `http://127.0.0.1:${port}` });

const env = {
  ...process.env,
  E2E_PORT: String(port),
  E2E_DB: join(mkdtempSync(join(tmpdir(), 'sl-deploy-')), 'e2e.sqlite'),
  E2E_KEY: execFileSync('./server/app', ['key:generate', '--show']).toString().trim(),
};

async function start(): Promise<ChildProcess> {
  const copy = spawn('sh', ['scripts/e2e-server.sh'], { env, stdio: 'ignore' });
  await expect(async () => {
    expect((await fetch(`http://127.0.0.1:${port}/up`)).ok).toBe(true);
  }).toPass({ timeout: 15_000 });
  return copy;
}

async function stop(copy: ChildProcess) {
  const exited = new Promise((done) => copy.once('exit', done));
  copy.kill('SIGTERM');
  await exited;
}

test('a chat carries on through a deploy, even after a reload', async ({ browser }) => {
  let copy = await start();
  const phones: Phone[] = [];
  try {
    const [alice, bob] = await matchPair(browser);
    phones.push(alice, bob);
    await sendMessage(alice.page, 'sebelum deploy');
    await expect(bob.page.getByText('sebelum deploy')).toBeVisible();

    // The old copy saves the room and stops; a new one starts on the same database.
    await stop(copy);
    copy = await start();

    await sendMessage(bob.page, 'sesudah deploy');
    await expect(alice.page.getByText('sesudah deploy')).toBeVisible({ timeout: 10_000 });
    await expect(alice.page.getByText('sebelum deploy')).toBeVisible();

    await bob.page.reload();
    await expect(bob.page.getByText('sebelum deploy')).toBeVisible();
    await expect(bob.page.getByText('sesudah deploy')).toBeVisible();
    await expect(alice.page.getByText(/away|left|ended/i)).toHaveCount(0);
  } finally {
    await Promise.all(phones.map((p) => p.close()));
    await stop(copy);
  }
});
