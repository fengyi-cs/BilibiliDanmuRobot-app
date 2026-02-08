import { test, expect } from '@playwright/test';
import {
  createAlertApiMocks,
  createConfigsApiMocks,
  createInstancesApiMocks,
  createLogApiMocks,
  createMonitorApiMocks,
  createSystemApiMocks,
  mockLoggedIn,
} from './helpers';

test.describe('v1.6 web console smoke', () => {
  test('Dashboard view renders and Refresh re-fetches data', async ({ page, context }) => {
    await mockLoggedIn(context);
    const monitorMocks = createMonitorApiMocks();
    await monitorMocks.install(context);

    await page.goto('/', { waitUntil: 'domcontentloaded' });

    // Main elements render.
    await expect(page.getByText('Total Instances', { exact: true })).toBeVisible();
    await expect(page.getByText('Instance Status', { exact: true })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Manage Instances' })).toBeVisible();

    // Basic action: manual refresh triggers another fetch.
    await page.getByRole('button', { name: 'Refresh' }).click();
    await expect.poll(() => monitorMocks.calls.overview).toBeGreaterThan(1);
    await expect.poll(() => monitorMocks.calls.instances).toBeGreaterThan(1);
  });

  test('Alerts view renders and Refresh re-fetches data', async ({ page, context }) => {
    await mockLoggedIn(context);
    const alertMocks = createAlertApiMocks();
    await alertMocks.install(context);

    await page.goto('/alerts', { waitUntil: 'domcontentloaded' });

    // Main elements render.
    await expect(page.getByText('Alert Management', { exact: true })).toBeVisible();
    await expect(page.getByText('Alert Rules', { exact: true })).toBeVisible();
    await expect(page.getByText('Active Alerts', { exact: true })).toBeVisible();

    // Data from mocked API is rendered.
    await expect(page.getByText('QA Rule', { exact: true })).toBeVisible();

    // Basic action: manual refresh triggers another fetch (no fixed sleeps).
    const rulesRefresh = page.locator('button:has-text("Refresh"):visible').first();
    await expect(rulesRefresh).toBeVisible();
    await rulesRefresh.click();
    await expect.poll(() => alertMocks.calls.rules).toBeGreaterThan(1);

    // Switch to Alerts tab and refresh again.
    await page.locator('.n-tabs-tab:has-text("Active Alerts")').click();
    const alertsRefresh = page.locator('button:has-text("Refresh"):visible').first();
    await expect(alertsRefresh).toBeVisible();
    await alertsRefresh.click();
    await expect.poll(() => alertMocks.calls.alerts).toBeGreaterThan(1);
  });

  test('Logs view renders and survives a reload', async ({ page, context }) => {
    await mockLoggedIn(context);
    const logMocks = createLogApiMocks();
    await logMocks.install(context);

    await page.goto('/logs', { waitUntil: 'domcontentloaded' });
    await expect(page.locator('.n-card-header__main:text-is("Logs")')).toBeVisible();


    // Data from mocked API is rendered.
    await expect(page.getByRole('button', { name: 'app.log' })).toBeVisible();
    await expect(page.locator('pre.log-viewer')).toContainText('hello');

    // Basic action: reload should keep the view usable.
    await page.reload({ waitUntil: 'domcontentloaded' });
    await expect(page.locator('.n-card-header__main:text-is("Logs")')).toBeVisible();
    await expect(page.getByRole('button', { name: 'app.log' })).toBeVisible();
    await expect.poll(() => logMocks.calls.list).toBeGreaterThan(1);
    await expect.poll(() => logMocks.calls.content).toBeGreaterThan(1);

  });

  test('System view renders and survives a reload', async ({ page, context }) => {
    await mockLoggedIn(context);
    const systemMocks = createSystemApiMocks();
    await systemMocks.install(context);

    await page.goto('/system', { waitUntil: 'domcontentloaded' });
    await expect(page.locator('.n-card-header__main:text-is("System")')).toBeVisible();
    await expect(page.getByText('1.2.3', { exact: true })).toBeVisible();
    await expect(page.getByText('/tmp/data', { exact: true })).toBeVisible();

    // Basic action: reload should keep the view usable.
    await page.reload({ waitUntil: 'domcontentloaded' });
    await expect(page.locator('.n-card-header__main:text-is("System")')).toBeVisible();
    await expect(page.getByText('1.2.3', { exact: true })).toBeVisible();
    await expect.poll(() => systemMocks.calls.info).toBeGreaterThan(1);
  });

  test('Instances view renders with mocked data', async ({ page, context }) => {
    await mockLoggedIn(context);
    const instMocks = createInstancesApiMocks();
    await instMocks.install(context);

    await page.goto('/instances', { waitUntil: 'domcontentloaded' });
    await expect(page.getByText('Instance Management', { exact: true })).toBeVisible();
    await expect(page.getByRole('button', { name: 'New Instance' })).toBeVisible();
    await expect.poll(() => instMocks.calls.index).toBeGreaterThan(0);
  });

  test('Configs view renders with mocked data', async ({ page, context }) => {
    await mockLoggedIn(context);
    const instMocks = createInstancesApiMocks();
    const cfgMocks = createConfigsApiMocks();
    await instMocks.install(context);
    await cfgMocks.install(context);

    await page.goto('/configs', { waitUntil: 'domcontentloaded' });
    await expect(page.locator('.n-card-header__main:text-is("Target")')).toBeVisible();
    await expect(page.getByText('Default Config', { exact: true })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Save' })).toBeVisible();

    await expect.poll(() => instMocks.calls.index).toBeGreaterThan(0);
    await expect.poll(() => cfgMocks.calls.defaultConfig).toBeGreaterThan(0);
  });
});
