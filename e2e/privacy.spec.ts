import { expect, test } from '@playwright/test';
import { openPhone } from './helpers';

test('privacy policy opens from Home, toggles ID/EN, survives reload on /privacy, and returns home', async ({ browser }) => {
  const phone = await openPhone(browser, { locale: 'en-US' });
  try {
    const link = phone.page.getByRole('link', { name: 'Privacy policy' });
    await expect(link).toBeVisible();
    await link.click();

    await expect(phone.page).toHaveURL(/\/privacy$/);
    await expect(phone.page.getByRole('heading', { name: 'Your privacy, in plain words' })).toBeVisible();
    await expect(phone.page.getByText('Stranger chats are encrypted')).toBeVisible();
    await expect(phone.page.getByText('Saved contact chats stay on the server')).toBeVisible();

    // Switch language to Indonesian on /privacy.
    await phone.page.getByRole('button', { name: 'Ganti ke Bahasa Indonesia' }).click();
    await expect(phone.page.getByRole('heading', { name: 'Singkatnya soal datamu' })).toBeVisible();

    // Direct reload on /privacy keeps the Privacy Policy screen open.
    await phone.page.reload();
    await expect(phone.page.getByRole('heading', { name: 'Singkatnya soal datamu' })).toBeVisible();

    // Back returns cleanly to Home at /.
    await phone.page.getByRole('button', { name: 'Balik ke home' }).click();
    await expect(phone.page).toHaveURL(/\/$/);
    await expect(phone.page.getByRole('button', { name: /Mulai ngobrol/ })).toBeVisible();
  } finally {
    await phone.close();
  }
});
