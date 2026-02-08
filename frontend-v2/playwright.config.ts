import { defineConfig, devices } from '@playwright/test';
import fs from 'node:fs';
import path from 'node:path';

const baseURL =
  process.env.PLAYWRIGHT_TEST_BASE_URL ||
  process.env.E2E_BASE_URL ||
  'http://127.0.0.1:5173';

// Keep parity with repo root config. When running in environments without
// Playwright system deps, a local extracted lib dir can be used.
const repoRoot = path.join(__dirname, '..', '..', '..');
const localLibDir = path.join(
  repoRoot,
  '.playwright-deps',
  'root',
  'usr',
  'lib',
  'x86_64-linux-gnu'
);

const launchEnv = fs.existsSync(localLibDir)
  ? {
      ...process.env,
      LD_LIBRARY_PATH: `${localLibDir}${process.env.LD_LIBRARY_PATH ? `:${process.env.LD_LIBRARY_PATH}` : ''}`,
    }
  : undefined;

// If the caller provides an explicit baseURL, assume the server is managed externally.
const shouldStartWebServer =
  !process.env.PLAYWRIGHT_TEST_BASE_URL && !process.env.E2E_BASE_URL;

export default defineConfig({
  testDir: './e2e',
  testMatch: /.*\.spec\.ts/,
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  workers: process.env.CI ? 1 : undefined,
  reporter: 'list',
  use: {
    baseURL,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    ...(launchEnv ? { launchOptions: { env: launchEnv } } : {}),
  },
  webServer: shouldStartWebServer
    ? {
        command: 'npm run dev -- --host 127.0.0.1 --port 5173 --strictPort',
        url: baseURL,
        cwd: __dirname,
        reuseExistingServer: !process.env.CI,
        timeout: 120_000,
      }
    : undefined,
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],
});
