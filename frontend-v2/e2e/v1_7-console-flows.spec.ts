import { test, expect } from '@playwright/test';
import type { BrowserContext, Page } from '@playwright/test';
import {
  createAuthApiMocks,
  createBotAccountsApiMocks,
  createConfigsApiMocks,
  createInstancesApiMocks,
} from './helpers';

async function seedAuthToken(page: Page, token = 'test-token') {
  await page.addInitScript((value: string) => {
    window.localStorage.setItem('bdr_auth_token', value);
  }, token);
}

async function clampIntervals(context: BrowserContext, maxMs = 50) {
  await context.addInitScript((ms: number) => {
    const maxDelay = typeof ms === 'number' ? ms : 50;
    const originalSetInterval = window.setInterval;
    // Clamp polling intervals to keep E2E deterministic and fast.
    window.setInterval = ((handler: TimerHandler, timeout?: number, ...args: any[]) => {
      const t = typeof timeout === 'number' && Number.isFinite(timeout) ? timeout : 0;
      return originalSetInterval(handler, Math.min(t, maxDelay), ...args);
    }) as any;
  }, maxMs);
}

test.describe('v1.7 web console flows (mocked API)', () => {
  test('Token login flow', async ({ page, context }) => {
    const authMocks = createAuthApiMocks();
    await authMocks.install(context);

    await page.goto('/login', { waitUntil: 'domcontentloaded' });
    await expect(page).toHaveURL(/\/login(?:$|\?)/);

    await expect(page.locator('.n-tabs-tab:has-text("Server Token")')).toBeVisible();
    await page.getByPlaceholder(/输入服务器 token/).fill('any-token');
    await page.locator('button:has-text("登录"):visible:not([disabled])').click();

    await expect(page).toHaveURL(/\/(?:$|\?)/);
    const token = await page.evaluate(() => window.localStorage.getItem('bdr_auth_token'));
    expect(token).toBe('test-token');
  });

  test('Password login flow', async ({ page, context }) => {
    const authMocks = createAuthApiMocks();
    await authMocks.install(context);

    await page.goto('/login', { waitUntil: 'domcontentloaded' });
    await expect(page).toHaveURL(/\/login(?:$|\?)/);

    await page.locator('.n-tabs-tab:has-text("Username / Password")').click();
    await page.getByPlaceholder('Username').fill('qa');
    await page.getByPlaceholder('Password').fill('secret');
    await page.locator('button:has-text("登录"):visible:not([disabled])').click();

    await expect(page).toHaveURL(/\/(?:$|\?)/);
    const token = await page.evaluate(() => window.localStorage.getItem('bdr_auth_token'));
    expect(token).toBe('test-token');
  });

  test('Bot account CRUD + bind', async ({ page, context }) => {
    await clampIntervals(context, 50);

    const authMocks = createAuthApiMocks();
    const botMocks = createBotAccountsApiMocks();
    await authMocks.install(context);
    await botMocks.install(context);
    await seedAuthToken(page, 'test-token');

    await page.goto('/bot-accounts', { waitUntil: 'domcontentloaded' });
    await expect(page.locator('.n-card-header__main:text-is("Bot Accounts")')).toBeVisible();

    const alias = `E2E Bot ${Date.now()}`;

    await page.getByRole('button', { name: 'New Bot Account' }).click();
    await expect(page.locator('.n-modal .n-card-header__main:text-is("New Bot Account")')).toBeVisible();
    await page.getByPlaceholder('Alias (required)').fill(alias);
    await page.getByRole('button', { name: 'Confirm' }).click();

    await expect(page.getByText(alias, { exact: true })).toBeVisible();

    const table = page.locator('.n-data-table');
    const row = table.locator(`.n-data-table-tr:has-text("${alias}")`);
    await row.locator('button:has-text("Bind")').click();

    // Bind flow completes via mocked poll -> success and refreshes table.
    await expect(row.locator('.n-tag:has-text("bound")')).toBeVisible();
  });

  test('Instance wizard 4-step happy path', async ({ page, context }) => {
    const authMocks = createAuthApiMocks();
    const botMocks = createBotAccountsApiMocks();
    const instMocks = createInstancesApiMocks();
    const cfgMocks = createConfigsApiMocks();
    await authMocks.install(context);
    await botMocks.install(context);
    await instMocks.install(context);
    await cfgMocks.install(context);
    await seedAuthToken(page, 'test-token');

    await page.goto('/instances/new', { waitUntil: 'domcontentloaded' });
    await expect(page.getByText('Create Instance Wizard', { exact: true })).toBeVisible();

    await page.locator('input[placeholder="Enter Bilibili Room ID"]').fill('123');
    await page.getByPlaceholder('Optional Friendly Name').fill('E2E Room');

    await page.getByRole('button', { name: 'Next' }).click();
    await page.getByRole('button', { name: 'Next' }).click();
    await page.getByRole('button', { name: 'Next' }).click();

    await page.getByRole('button', { name: 'Create Instance' }).click();

    // Wizard navigates back to Instances list.
    await expect(page).toHaveURL(/\/instances(?:$|\?)/);
    await expect(page.getByText('Instance Management', { exact: true })).toBeVisible();
    await expect(page.getByRole('button', { name: '123' })).toBeVisible();

    await expect.poll(() => instMocks.calls.add).toBeGreaterThan(0);
    await expect.poll(() => cfgMocks.calls.instanceUpdate).toBeGreaterThan(0);
  });

  test('Instance detail dual-view preserves unknown fields + validate/save', async ({ page, context }) => {
    const authMocks = createAuthApiMocks();
    const cfgMocks = createConfigsApiMocks();
    await authMocks.install(context);
    await cfgMocks.install(context);
    await seedAuthToken(page, 'test-token');

    await page.goto('/instances/123', { waitUntil: 'domcontentloaded' });
    await expect(page.getByText('Instance Configuration (Room 123)', { exact: true })).toBeVisible();

    // Scope to the view-switcher tabs inside InstanceDetail.
    const viewTabs = page.locator('.instance-detail-page .n-tabs').first();
    await viewTabs.locator('.n-tabs-tab:has-text("JSON")').click();
    const textarea = page.getByPlaceholder('Enter JSON configuration...');

    const original = await textarea.inputValue();
    const obj = JSON.parse(original || '{}') as any;
    obj.__unknownE2E = 1;
    await textarea.fill(JSON.stringify(obj, null, 2));

    await viewTabs.locator('.n-tabs-tab:has-text("Form")').click();
    await viewTabs.locator('.n-tabs-tab:has-text("JSON")').click();

    const roundtrip = await textarea.inputValue();
    const roundtripObj = JSON.parse(roundtrip || '{}') as any;
    expect(roundtripObj.__unknownE2E).toBe(1);

    await page.getByRole('button', { name: 'Validate' }).click();
    await expect.poll(() => cfgMocks.calls.instanceValidate).toBeGreaterThan(0);

    await page.getByRole('button', { name: 'Save' }).click();
    await expect.poll(() => cfgMocks.calls.instanceUpdate).toBeGreaterThan(0);
  });
});
