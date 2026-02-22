import { test, expect } from 'playwright/test';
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

    // Neutralize onboarding overlay by marking it as completed in localStorage
    await context.addInitScript(() => {
      localStorage.setItem('bdr_onboarding_completed', 'true');
    });

    await page.goto('/', { waitUntil: 'domcontentloaded' });

    await expect(page.locator('[data-testid="dashboard-refresh-btn"]')).toBeVisible();
    await expect(page.locator('[data-testid="dashboard-manage-instances-btn"]')).toBeVisible();

    await page.locator('[data-testid="dashboard-refresh-btn"]').click();
    await expect.poll(() => monitorMocks.calls.overview).toBeGreaterThan(1);
    await expect.poll(() => monitorMocks.calls.instances).toBeGreaterThan(1);
  });

  test('Alerts view renders and Refresh re-fetches data', async ({ page, context }) => {
    await mockLoggedIn(context);
    const alertMocks = createAlertApiMocks();
    await alertMocks.install(context);

    await page.goto('/alerts', { waitUntil: 'domcontentloaded' });

    await expect(page.getByText('QA Rule', { exact: true })).toBeVisible();

    const rulesRefresh = page.locator('[data-testid="alerts-refresh-rules-btn"]');
    await expect(rulesRefresh).toBeVisible();
    await rulesRefresh.click();
    await expect.poll(() => alertMocks.calls.rules).toBeGreaterThan(1);

    await page.locator('.n-tabs-tab').nth(1).click();
    const alertsRefresh = page.locator('[data-testid="alerts-refresh-alerts-btn"]');
    await expect(alertsRefresh).toBeVisible();
    await alertsRefresh.click();
    await expect.poll(() => alertMocks.calls.alerts).toBeGreaterThan(1);
  });

  test('Logs view renders and survives a reload', async ({ page, context }) => {
    await mockLoggedIn(context);
    const logMocks = createLogApiMocks();
    await logMocks.install(context);

    await page.goto('/logs', { waitUntil: 'domcontentloaded' });

    await expect(page.getByRole('button', { name: 'app.log' })).toBeVisible();
    await expect(page.locator('pre.log-viewer')).toContainText('hello');

    await page.reload({ waitUntil: 'domcontentloaded' });
    await expect(page.getByRole('button', { name: 'app.log' })).toBeVisible();
    await expect.poll(() => logMocks.calls.list).toBeGreaterThan(1);
    await expect.poll(() => logMocks.calls.content).toBeGreaterThan(1);
  });

  test('System view renders and survives a reload', async ({ page, context }) => {
    await mockLoggedIn(context);
    const systemMocks = createSystemApiMocks();
    await systemMocks.install(context);

    await page.goto('/system', { waitUntil: 'domcontentloaded' });
    await expect(page.locator('[data-testid="system-refresh-btn"]')).toBeVisible();
    await expect(page.getByText('1.2.3', { exact: true })).toBeVisible();
    await expect(page.getByText('/tmp/data', { exact: true })).toBeVisible();

    await page.reload({ waitUntil: 'domcontentloaded' });
    await expect(page.getByText('1.2.3', { exact: true })).toBeVisible();
    await expect.poll(() => systemMocks.calls.info).toBeGreaterThan(1);
  });

  test('Instances view renders with mocked data', async ({ page, context }) => {
    await mockLoggedIn(context);
    const instMocks = createInstancesApiMocks();
    await instMocks.install(context);

    await page.goto('/instances', { waitUntil: 'domcontentloaded' });
    await expect(page.locator('[data-testid="instances-new-btn"]')).toBeVisible();
    await expect.poll(() => instMocks.calls.index).toBeGreaterThan(0);
  });

  test('Settings view renders default config editor (v1.7 route)', async ({ page, context }) => {
    await mockLoggedIn(context);
    const cfgMocks = createConfigsApiMocks();
    await cfgMocks.install(context);

    await page.goto('/settings', { waitUntil: 'domcontentloaded' });

    await expect(page.locator('[data-testid="settings-refresh-btn"]')).toBeVisible();
    await expect(page.locator('[data-testid="settings-validate-btn"]')).toBeVisible();
    await expect(page.locator('[data-testid="settings-save-btn"]')).toBeVisible();

    await expect.poll(() => cfgMocks.calls.defaultConfig).toBeGreaterThan(0);
  });
});
