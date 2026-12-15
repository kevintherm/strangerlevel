import { deflateSync } from 'node:zlib';
import { expect, test } from '@playwright/test';
import { matchPair } from './helpers';

/** Builds a valid 32x32 RGB PNG in memory so no binary fixture is needed. */
function makePng(r: number, g: number, b: number): Buffer {
  const size = 32;
  const raw = Buffer.alloc((size * 3 + 1) * size);
  for (let y = 0; y < size; y++) {
    const row = y * (size * 3 + 1);
    raw[row] = 0;
    for (let x = 0; x < size; x++) {
      const off = row + 1 + x * 3;
      const alt = (x + y) % 4 === 0;
      raw[off] = alt ? r : 240;
      raw[off + 1] = alt ? g : 240;
      raw[off + 2] = alt ? b : 240;
    }
  }
  const crcTable = new Uint32Array(256);
  for (let n = 0; n < 256; n++) {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    crcTable[n] = c >>> 0;
  }
  const chunk = (type: string, data: Buffer) => {
    const t = Buffer.from(type);
    const len = Buffer.alloc(4);
    len.writeUInt32BE(data.length, 0);
    const body = Buffer.concat([t, data]);
    let crc = 0xffffffff;
    for (const byte of body) crc = crcTable[(crc ^ byte) & 0xff]! ^ (crc >>> 8);
    const cbuf = Buffer.alloc(4);
    cbuf.writeUInt32BE((crc ^ 0xffffffff) >>> 0, 0);
    return Buffer.concat([len, body, cbuf]);
  };
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(size, 0);
  ihdr.writeUInt32BE(size, 4);
  ihdr[8] = 8; // bit depth
  ihdr[9] = 2; // RGB
  return Buffer.concat([
    Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]),
    chunk('IHDR', ihdr),
    chunk('IDAT', deflateSync(raw)),
    chunk('IEND', Buffer.alloc(0)),
  ]);
}

test('symmetric photo unblur stays ? with one side, reveals live when both upload, and reverts on delete', async ({ browser }) => {
  const [alice, bob] = await matchPair(browser);
  try {
    // At Lv 1 with no photo, tapping the avatar explains when it unlocks.
    await alice.page.getByRole('button', { name: 'Profile photo' }).click();
    await expect(alice.page.getByRole('status').getByText('Profile photo opens at Lv 2')).toBeVisible();

    // Only Alice uploads a photo -> strictly symmetric: both still see "?" and /photo/peer is 404.
    const xsrfOf = async (p: typeof alice) => {
      const c = (await p.page.context().cookies()).find((x) => x.name === 'XSRF-TOKEN');
      return c ? decodeURIComponent(c.value) : '';
    };
    const upA = await alice.page.request.post('/photo', {
      headers: { 'Content-Type': 'image/png', 'X-XSRF-TOKEN': await xsrfOf(alice) },
      data: makePng(220, 40, 60),
    });
    expect(upA.status(), await upA.text()).toBe(200);
    expect((await alice.page.request.get('/photo/peer')).status()).toBe(404);
    expect((await bob.page.request.get('/photo/peer')).status()).toBe(404);
    await expect(alice.page.locator('.avatar img')).toHaveCount(0);
    await expect(bob.page.locator('.avatar img')).toHaveCount(0);

    // Bob uploads too -> both headers reveal the server-blurred 256x256 JPEG live.
    const upB = await bob.page.request.post('/photo', {
      headers: { 'Content-Type': 'image/png', 'X-XSRF-TOKEN': await xsrfOf(bob) },
      data: makePng(20, 150, 220),
    });
    expect(upB.ok()).toBe(true);
    for (const phone of [alice, bob]) {
      const img = phone.page.locator('.avatar img');
      await expect(img).toBeVisible();
      await expect.poll(() => img.evaluate((el: HTMLImageElement) => el.naturalWidth)).toBe(256);
    }

    // Alice opens PhotoSheet and removes her photo -> both revert to "?" live.
    await alice.page.getByRole('button', { name: 'Profile photo' }).click();
    const sheet = alice.page.getByRole('dialog', { name: 'Profile photo' });
    await expect(sheet).toBeVisible();
    await sheet.getByRole('button', { name: 'Remove photo' }).click();
    await expect(sheet.getByRole('button', { name: 'Choose photo' })).toBeVisible();
    await sheet.getByRole('button', { name: 'Close' }).click();

    await expect(alice.page.locator('.avatar img')).toHaveCount(0);
    await expect(bob.page.locator('.avatar img')).toHaveCount(0);
    expect((await bob.page.request.get('/photo/peer')).status()).toBe(404);
  } finally {
    await alice.close();
    await bob.close();
  }
});
