import { expect, test } from 'playwright/test';

import { fulfillJson, mockLoggedIn } from './helpers';

test('welcome and gift scripts can be configured and saved together', async ({ page, context }) => {
  await mockLoggedIn(context);

  let saved: Record<string, unknown> | undefined;
  await context.route('**/api/behavior/profiles**', async (route) => {
    const method = route.request().method();
    if (method === 'POST') {
      saved = route.request().postDataJSON() as Record<string, unknown>;
      await fulfillJson(route, {
        code: true,
        data: { id: 1, createdAt: 1, updatedAt: 1, ...saved },
      });
      return;
    }
    await fulfillJson(route, {
      code: true,
      data: saved ? [{ id: 1, createdAt: 1, updatedAt: 1, ...saved }] : [],
    });
  });

  await page.goto('/behavior-profiles', { waitUntil: 'domcontentloaded' });
  await page.locator('[data-testid="create-profile"]').click();

  const editor = page.locator('.profile-editor-modal');
  const editorContent = editor.locator('.n-card-content');
  const editorFooter = editor.locator('.n-card__footer');
  await expect(editorFooter.locator('[data-testid="cancel-profile"]')).toBeVisible();
  await expect(editorFooter.locator('[data-testid="save-profile"]')).toBeVisible();
  await expect(editorContent).toHaveCSS('min-height', '0px');
  await expect(editorContent).toHaveCSS('overflow-y', 'auto');
  await expect(editor).not.toHaveClass(/fade-in-scale-up-transition-enter/);

  const editorBox = await editor.boundingBox();
  const footerBox = await editorFooter.boundingBox();
  expect(editorBox).not.toBeNull();
  expect(footerBox).not.toBeNull();
  expect(footerBox!.y + footerBox!.height).toBeLessThanOrEqual(
    editorBox!.y + editorBox!.height + 1,
  );

  await page.locator('[data-testid="profile-name"] input').fill('直播间常用话术');

  const welcomeSwitch = page
    .locator('.n-form-item')
    .filter({ has: page.getByText('欢迎普通进场用户', { exact: true }) })
    .getByRole('switch');
  await welcomeSwitch.click();

  const giftSwitch = page
    .locator('.n-form-item')
    .filter({ has: page.getByText('礼物答谢', { exact: true }) })
    .getByRole('switch');
  await giftSwitch.click();

  const giftTemplate = page
    .locator('.n-form-item')
    .filter({ has: page.getByText('礼物答谢模板', { exact: true }) })
    .locator('textarea');
  await giftTemplate.fill('谢谢{{.Username}}送来的{{.GiftSummary}}');

  await page.locator('[data-testid="save-profile"]').click();
  await expect.poll(() => saved).toBeTruthy();
  expect(saved).toMatchObject({
    name: '直播间常用话术',
    entryMsg: 'off',
    interactWord: true,
    welcomeDanmu: ['欢迎 {user}，你来啦～'],
    thanksGift: true,
    thanksGiftTemplate: '谢谢{{.Username}}送来的{{.GiftSummary}}',
  });
  await expect(page.getByText('直播间常用话术', { exact: true })).toBeVisible();

  // Reopen the saved archive through the edit flow. The actions must be real
  // descendants of Naive UI's double-underscore card footer, not just visible
  // elsewhere in the modal.
  await page.locator('[data-testid="edit-profile-1"]').click();
  await expect(
    editor.locator('.n-card__footer [data-testid="cancel-profile"]'),
  ).toBeVisible();
  await expect(
    editor.locator('.n-card__footer [data-testid="save-profile"]'),
  ).toBeVisible();
});

test('legacy profiles with null collections and PascalCase cron keep editor actions', async ({ page, context }) => {
  await mockLoggedIn(context);

  await context.route('**/api/behavior/profiles**', async (route) => {
    await fulfillJson(route, {
      code: true,
      data: [{
        id: 517861,
        name: '猴屁股话术（517861）',
        createdAt: 1,
        updatedAt: 1,
        welcomeDanmuByTime: null,
        cronDanmu: true,
        cronDanmuList: [{
          Cron: '*/2 * * * *',
          Random: true,
          Danmu: ['旧定时弹幕'],
        }],
      }],
    });
  });

  const consoleErrors: string[] = [];
  page.on('console', (message) => {
    if (message.type() === 'error') consoleErrors.push(message.text());
  });

  await page.goto('/behavior-profiles', { waitUntil: 'domcontentloaded' });
  await page.locator('[data-testid="edit-profile-517861"]').click();

  const footer = page.locator('.profile-editor-modal .n-card__footer');
  await expect(footer.locator('[data-testid="cancel-profile"]')).toBeVisible();
  await expect(footer.locator('[data-testid="save-profile"]')).toBeVisible();
  await expect(footer.locator('[data-testid="save-profile"]')).toBeEnabled();
  expect(consoleErrors).toEqual([]);
});
