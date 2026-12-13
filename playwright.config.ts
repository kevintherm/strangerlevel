import { defineConfig } from '@playwright/test';

const port = Number(process.env.E2E_PORT ?? 18080);
const baseURL = `http://127.0.0.1:${port}`;

export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  workers: 1, // tests share one matchmaker queue
  retries: process.env.CI ? 1 : 0,
  timeout: 30_000,
  reporter: 'list',
  use: {
    baseURL,
    viewport: { width: 390, height: 844 },
    locale: 'en-US',
    colorScheme: 'dark',
    trace: 'retain-on-failure',
    // A fake mic that plays a tone, allowed without asking.
    permissions: ['microphone'],
    launchOptions: { args: ['--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream'] },
  },
  webServer: {
    command: 'sh scripts/e2e-server.sh',
    url: `${baseURL}/up`,
    reuseExistingServer: false,
    timeout: 30_000,
  },
});
