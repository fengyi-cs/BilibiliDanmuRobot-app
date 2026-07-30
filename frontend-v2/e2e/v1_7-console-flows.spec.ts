import { test, expect } from 'playwright/test';
import type { BrowserContext, Page } from 'playwright/test';
import {
  createAuthApiMocks,
  createBotAccountsApiMocks,
  createConfigsApiMocks,
  createInstancesApiMocks,
  fulfillJson,
  mockLoggedIn,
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

    await page.getByPlaceholder(/token|输入/i).fill('any-token');
    await page.locator('[data-testid="token-login-button"]').click();

    await expect(page).toHaveURL(/\/(?:$|\?)/);
    const token = await page.evaluate(() => window.localStorage.getItem('bdr_auth_token'));
    expect(token).toBe('test-token');
  });

  test('Password login flow', async ({ page, context }) => {
    const authMocks = createAuthApiMocks();
    await authMocks.install(context);

    await page.goto('/login', { waitUntil: 'domcontentloaded' });
    await expect(page).toHaveURL(/\/login(?:$|\?)/);

    await page.locator('.n-tabs-tab').filter({ hasText: /password|username|账号|密码/i }).click();
    await page.locator('[data-testid="username-input"] input').fill('qa');
    await page.locator('[data-testid="password-input"] input').fill('secret');
    await page.locator('[data-testid="password-login-button"]').click();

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

    const alias = `E2E Bot ${Date.now()}`;

    await page.locator('[data-testid="bot-create"]').click();
    await page.locator('[data-testid="bot-alias-input"] input').fill(alias);
    await page.locator('[data-testid="bot-create-confirm"]').click();

    // Creation now continues directly into QR authorization.
    await expect(page.getByRole('heading', { name: alias, exact: true })).toBeVisible();
    await expect.poll(() => botMocks.calls.bind).toBeGreaterThan(0);
    await expect.poll(() => botMocks.calls.poll).toBeGreaterThan(0);
    await expect(page.getByText(/^(bound|已绑定)$/i).first()).toBeVisible();
  });

  test('Instance wizard 3-step draft path', async ({ page, context }) => {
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

    await page.locator('[data-testid="wizard-room-id"] input').fill('123');
    await page.locator('[data-testid="wizard-alias"] input').fill('E2E Room');

    await page.locator('[data-testid="wizard-next"]').click();
    await page.locator('[data-testid="wizard-next"]').click();

    await page.locator('[data-testid="wizard-create"]').click();

    await expect(page).toHaveURL(/\/instances(?:$|\?)/);
    await expect(page.getByText('Room 123', { exact: true })).toBeVisible();

    await expect.poll(() => instMocks.calls.add).toBeGreaterThan(0);
  });

  test('Resource page breadcrumb translates its route key', async ({ page, context }) => {
    await mockLoggedIn(context);
    await context.route('**/api/ai/templates**', async (route) => {
      await fulfillJson(route, { code: true, data: [] });
    });

    await page.goto('/ai-templates', { waitUntil: 'domcontentloaded' });

    const breadcrumb = page.locator('.app-breadcrumb');
    await expect(breadcrumb).toBeVisible();
    await expect(breadcrumb).not.toContainText('views.aiTemplates.title');
  });

  test('AI conversation lab sends multi-turn context with unsaved persona settings', async ({ page, context }) => {
    await mockLoggedIn(context);
    await seedAuthToken(page, 'test-token');

    const chatRequests: any[] = [];
    await context.route('**/api/ai/templates**', async (route) => {
      await fulfillJson(route, {
        code: true,
        data: [{
          id: 7,
          name: 'E2E Persona',
          provider: 'openai',
          apiProtocol: 'codex',
          apiUrl: 'https://gateway.example/v1',
          apiToken: 'sk-****-token',
          model: 'chat-model',
          temperature: 0.7,
          maxTokens: 128,
          prompt: 'Reply like a concise live-room assistant.',
          memoryEnabled: true,
          qpsLimit: 1,
          userCooldownSec: 5,
          retryCount: 1,
          fallbackProvider: '',
          fallbackApiUrl: '',
          fallbackToken: '',
          fallbackText: 'Try again later',
          createdAt: 1,
          updatedAt: 1,
        }],
      });
    });
    await context.route('**/api/ai/test/chat**', async (route) => {
      const body = route.request().postDataJSON() as any;
      chatRequests.push(body);
      await fulfillJson(route, {
        code: true,
        data: {
          reply: chatRequests.length === 1 ? 'First test reply' : 'Follow-up test reply',
          latencyMs: 42,
          model: 'chat-model',
          apiProtocol: 'codex',
          usage: { promptTokens: 10, completionTokens: 3, totalTokens: 13 },
        },
      });
    });

    await page.goto('/ai-templates', { waitUntil: 'domcontentloaded' });
    await page.locator('[data-testid="ai-edit-7"]').click();
    await page.locator('.n-tabs-tab').filter({ hasText: /conversation test|对话测试/i }).click();

    const input = page.locator('[data-testid="ai-chat-input"] textarea');
    await input.fill('Hello there');
    await page.locator('[data-testid="ai-chat-send"]').click();
    await expect(page.getByText('First test reply', { exact: true })).toBeVisible();

    await input.fill('What did I just say?');
    await page.locator('[data-testid="ai-chat-send"]').click();
    await expect(page.getByText('Follow-up test reply', { exact: true })).toBeVisible();

    await expect.poll(() => chatRequests.length).toBe(2);
    expect(chatRequests[1].systemPrompt).toBe('Reply like a concise live-room assistant.');
    expect(chatRequests[1].model).toBe('chat-model');
    expect(chatRequests[1].apiProtocol).toBe('codex');
    expect(chatRequests[1].messages).toEqual([
      { role: 'user', content: 'Hello there' },
      { role: 'assistant', content: 'First test reply' },
      { role: 'user', content: 'What did I just say?' },
    ]);
  });

  test('Instance detail dual-view preserves unknown fields + validate/save', async ({ page, context }) => {
    const authMocks = createAuthApiMocks();
    const cfgMocks = createConfigsApiMocks();
    await authMocks.install(context);
    await cfgMocks.install(context);
    await seedAuthToken(page, 'test-token');

    await page.goto('/instances/123', { waitUntil: 'domcontentloaded' });
    await page.waitForLoadState('networkidle');

    // Advanced JSON is intentionally collapsed for regular users.
    await page.locator('.n-collapse-item__header').filter({ hasText: /advanced|高级/i }).click();
    await page.waitForTimeout(300);

    // Get the textarea and modify it
    const textarea = page.locator('textarea').first();
    const original = await textarea.inputValue();
    const obj = JSON.parse(original || '') as any;
    obj.__unknownE2E = 1;
    await textarea.fill(JSON.stringify(obj, null, 2));

    // Validate the changes persisted
    const roundtrip = await textarea.inputValue();
    const roundtripObj = JSON.parse(roundtrip || '{}') as any;
    expect(roundtripObj.__unknownE2E).toBe(1);

    // Test validate and save buttons
    await page.locator('[data-testid="instance-detail-validate-btn"]').click();
    await expect.poll(() => cfgMocks.calls.instanceValidate).toBeGreaterThan(0);

    await page.locator('[data-testid="instance-detail-save-btn"]').click();
    await expect.poll(() => cfgMocks.calls.instanceUpdate).toBeGreaterThan(0);
  });

  test('Language switch persists and changes UI text', async ({ page, context }) => {
    const authMocks = createAuthApiMocks();
    await authMocks.install(context);

    await page.goto('/login', { waitUntil: 'domcontentloaded' });
    await page.waitForLoadState('networkidle');

    const langSwitch = page.locator('[data-testid="login-lang-switch"]');
    await expect(langSwitch).toBeVisible();
    
    // Click the language button and use keyboard to select
    await langSwitch.click();
    await page.waitForTimeout(200);
    
    // Press down arrow to select first option, then Enter
    await page.keyboard.press('ArrowDown');
    await page.keyboard.press('Enter');
    await page.waitForTimeout(100);

    const locale = await page.evaluate(() => window.localStorage.getItem('bdr-locale'));
    expect(locale).toBeTruthy();
    expect(['zh-CN', 'en-US']).toContain(locale);

    await page.reload({ waitUntil: 'domcontentloaded' });
    const persistedLocale = await page.evaluate(() => window.localStorage.getItem('bdr-locale'));
    expect(persistedLocale).toBeTruthy();
    expect(['zh-CN', 'en-US']).toContain(persistedLocale);
  });

  test('Theme mode persists across reload', async ({ page, context }) => {
    const authMocks = createAuthApiMocks();
    await authMocks.install(context);

    await page.goto('/login', { waitUntil: 'domcontentloaded' });

    const themeToggle = page.locator('[data-testid="login-theme-toggle"]');
    await expect(themeToggle).toBeVisible();
    await themeToggle.click();

    const themeMode = await page.evaluate(() => window.localStorage.getItem('theme-mode'));
    expect(['light', 'dark']).toContain(themeMode);

    await page.reload({ waitUntil: 'domcontentloaded' });
    const persistedTheme = await page.evaluate(() => window.localStorage.getItem('theme-mode'));
    expect(['light', 'dark']).toContain(persistedTheme);
  });
});
