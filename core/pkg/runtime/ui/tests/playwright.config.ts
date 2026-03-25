import { defineConfig, devices } from '@playwright/test';

const baseURL = process.env.PLAYWRIGHT_BASE_URL || 'http://localhost:8888';
const headed = process.env.PLAYWRIGHT_HEADED === '1';

export default defineConfig({
  testDir: './tests',
  fullyParallel: !headed, // Sequential when headed (easier to watch)
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: headed ? 1 : undefined, // One worker in headed mode
  reporter: 'list',

  use: {
    baseURL,
    trace: 'on-first-retry',
    headless: !headed,
    // Slow down actions when headed so you can see them
    ...(headed && {
      launchOptions: {
        slowMo: 500, // 500ms delay between actions
      },
    }),
  },

  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],

  webServer: undefined, // Server managed by Go
});
