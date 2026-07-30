import { test, expect } from 'playwright/test';
import { fulfillJson, mockLoggedIn } from './helpers';

test.describe('live-room command access and manual', () => {
  test('manual documents viewer and management commands', async ({ page, context }) => {
    await mockLoggedIn(context);

    await page.goto('/manual', { waitUntil: 'domcontentloaded' });

    await expect(page.getByRole('heading', { name: /直播间指令用户手册|Live-room Command Manual/i })).toBeVisible();
    for (const command of ['关闭欢迎弹幕', '开启欢迎弹幕', '关闭礼物感谢', '开启礼物感谢', '关闭关键词回复', '开启关键词回复', '关闭定时弹幕', '开启定时弹幕']) {
      await expect(page.getByText(command, { exact: true })).toBeVisible();
    }
    await expect(page.getByText(/查看<机器人名字>配置|View <bot name> config/i)).toBeVisible();
    await expect(page.getByText(/写回.*绑定的话术档案|written back to the bound Behavior Profile/i).first()).toBeVisible();
  });

  test('room command access saves additional UID in room config', async ({ page, context }) => {
    await mockLoggedIn(context);
    let savedConfig: Record<string, unknown> | null = null;

    await context.route('**/api/instances/index**', (route) => fulfillJson(route, {
      code: true,
      data: [{ roomId: 123, alias: 'QA Room', enabled: false, state: 'stopped', restartCount: 0, backoffSecs: 0, maxRetries: 3, updatedAt: new Date().toISOString() }],
    }));
    await context.route('**/api/ai/templates**', (route) => fulfillJson(route, { code: true, data: [] }));
    await context.route('**/api/behavior/profiles**', (route) => fulfillJson(route, { code: true, data: [] }));
    await context.route('**/api/bot-accounts**', (route) => fulfillJson(route, { code: true, data: [] }));
    await context.route('**/api/instances/123/config**', async (route) => {
      if (route.request().method() === 'PUT') {
        savedConfig = route.request().postDataJSON() as Record<string, unknown>;
        await fulfillJson(route, { code: true, data: savedConfig });
        return;
      }
      await fulfillJson(route, { code: true, data: { RoomId: 123, LotteryEnable: true } });
    });

    await page.goto('/instances/123', { waitUntil: 'domcontentloaded' });
    const editor = page.locator('[data-testid="instance-detail-command-allowed-uids"]');
    await expect(editor).toBeVisible();
    await editor.getByRole('button').click();
    await editor.locator('input').fill('87654321');
    await page.locator('[data-testid="instance-detail-save-command-access"]').click();

    await expect.poll(() => savedConfig).not.toBeNull();
    expect(savedConfig?.CommandAllowedUIDs).toEqual([87654321]);
  });
});
