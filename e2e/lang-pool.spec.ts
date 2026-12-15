import { expect, test } from '@playwright/test';
import { openPhone } from './helpers';

test('Indonesian and Global (EN) pools stay strictly separated until switching language', async ({ browser }) => {
  const indo = await openPhone(browser, { locale: 'id-ID' });
  const global = await openPhone(browser, { locale: 'en-US' });
  try {
    // Indonesian user starts searching (sends lang: 'id').
    await indo.page.getByRole('button', { name: /Mulai ngobrol/ }).click();
    await indo.page.getByRole('button', { name: /Saya 18\+ dan setuju/ }).click();
    await expect(indo.page.getByRole('button', { name: 'Batal' })).toBeVisible();

    // Global English user starts searching (sends lang: 'en').
    await global.page.getByRole('button', { name: /Start chatting/ }).click();
    await global.page.getByRole('button', { name: /I'm 18\+ and agree/ }).click();
    await expect(global.page.getByRole('button', { name: 'Cancel' })).toBeVisible();

    // Confirm both sent their respective pool language and stay waiting (never match each other).
    expect(indo.frames.some((f) => f.dir === 'sent' && f.data.t === 'find' && f.data.lang === 'id')).toBe(true);
    expect(global.frames.some((f) => f.dir === 'sent' && f.data.t === 'find' && f.data.lang === 'en')).toBe(true);
    await indo.page.waitForTimeout(800);
    await expect(indo.page.locator('#chat-input')).toBeHidden();
    await expect(global.page.locator('#chat-input')).toBeHidden();

    // Indonesian user cancels, switches to EN via the top-bar toggle, and matches the Global user.
    await indo.page.getByRole('button', { name: 'Batal' }).click();
    await indo.page.getByRole('button', { name: 'Ganti ke English' }).click();
    await indo.page.getByRole('button', { name: /Start chatting/ }).click();

    await expect(indo.page.locator('#chat-input')).toBeVisible({ timeout: 5_000 });
    await expect(global.page.locator('#chat-input')).toBeVisible({ timeout: 5_000 });
    expect(indo.frames.some((f) => f.dir === 'recv' && f.data.t === 'room' && f.data.lang === 'en')).toBe(true);
    expect(global.frames.some((f) => f.dir === 'recv' && f.data.t === 'room' && f.data.lang === 'en')).toBe(true);
  } finally {
    await indo.close();
    await global.close();
  }
});
