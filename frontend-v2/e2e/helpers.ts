import type { BrowserContext, Route } from 'playwright/test';

type Json = null | boolean | number | string | Json[] | { [key: string]: Json };

function getRequestUrl(route: Route): URL {
  return new URL(route.request().url());
}

function getHeader(route: Route, name: string): string | undefined {
  // Playwright lowercases header keys.
  const headers = route.request().headers();
  return headers[name.toLowerCase()];
}

async function readJsonBody(route: Route): Promise<unknown> {
  try {
    return route.request().postDataJSON();
  } catch {
    const raw = route.request().postData();
    if (!raw) return undefined;
    try {
      return JSON.parse(raw);
    } catch {
      return undefined;
    }
  }
}

export async function fulfillJson(route: Route, body: Json, status = 200) {
  await route.fulfill({
    status,
    contentType: 'application/json',
    body: JSON.stringify(body),
  });
}

export async function mockLoggedIn(context: BrowserContext) {
  // Be tolerant to trailing slashes / cache-busting query strings.
  await context.route('**/api/auth/status**', async (route) => {
    await fulfillJson(route, { code: true, data: { loggedIn: true } });
  });
}

export function createAuthApiMocks() {
  const calls = {
    status: 0,
    login: 0,
    logout: 0,
  };

  const sessionToken = 'test-token';

  return {
    calls,
    sessionToken,
    async install(context: BrowserContext) {
      await context.route('**/api/auth/status**', async (route) => {
        calls.status += 1;

        const auth = getHeader(route, 'authorization');
        const loggedIn = auth === `Bearer ${sessionToken}`;

        const data: any = loggedIn ? { loggedIn, username: 'qa' } : { loggedIn };
        await fulfillJson(route, { code: true, data });
      });

      await context.route('**/api/auth/login**', async (route) => {
        calls.login += 1;
        await fulfillJson(route, { code: true, data: { sessionToken } });
      });

      await context.route('**/api/auth/logout**', async (route) => {
        calls.logout += 1;
        await fulfillJson(route, { code: true });
      });
    },
  };
}

export function createBotAccountsApiMocks() {
  const calls = {
    list: 0,
    create: 0,
    remove: 0,
    bind: 0,
    poll: 0,
  };

  const seedTime = 1735689600;
  let nextId = 2;

  const items: any[] = [
    {
      id: 'bot-1',
      alias: 'QA Bot',
      cookieStatus: 'unbound',
      createdAt: seedTime,
      updatedAt: seedTime,
    },
  ];

  const bindStateByKey = new Map<
    string,
    {
      botId: string;
      polls: number;
      state: 'pending' | 'scanning' | 'success' | 'expired' | 'error';
    }
  >();

  const findBotById = (id: string) => items.find((it) => it.id === id);

  return {
    calls,
    items,
    async install(context: BrowserContext) {
      // Ordering matters: poll -> bind -> delete -> list/create.
      await context.route('**/api/bot-accounts/*/bind/poll**', async (route) => {
        calls.poll += 1;

        const url = getRequestUrl(route);
        const parts = url.pathname.split('/');
        const botId = parts[parts.indexOf('bot-accounts') + 1] || '';
        const key = url.searchParams.get('key') || '';

        const state = bindStateByKey.get(key);
        if (!state || state.botId !== botId) {
          await fulfillJson(route, { code: true, data: { state: 'expired' } });
          return;
        }

        state.polls += 1;
        if (state.state === 'pending' && state.polls >= 2) state.state = 'scanning';
        if (state.state === 'scanning' && state.polls >= 3) state.state = 'success';

        if (state.state === 'success') {
          const bot = findBotById(botId);
          if (bot) {
            bot.cookieStatus = 'bound';
            bot.biliUid = 10001;
            bot.biliUsername = 'qa-bot';
            bot.updatedAt = seedTime + 1;
          }
        }

        await fulfillJson(route, { code: true, data: { state: state.state } });
      });

      await context.route('**/api/bot-accounts/*/bind**', async (route) => {
        const url = getRequestUrl(route);
        if (!url.pathname.endsWith('/bind')) {
          await route.fallback();
          return;
        }

        calls.bind += 1;
        const parts = url.pathname.split('/');
        const botId = parts[parts.indexOf('bot-accounts') + 1] || '';

        const key = `bind-${botId}-${calls.bind}`;
        bindStateByKey.set(key, { botId, polls: 0, state: 'pending' });

        await fulfillJson(route, {
          code: true,
          data: {
            url: `https://example.invalid/qr/${encodeURIComponent(key)}`,
            key,
          },
        });
      });

      await context.route('**/api/bot-accounts/*', async (route) => {
        const url = getRequestUrl(route);
        if (!/^\/api\/bot-accounts\/[^/]+$/.test(url.pathname)) {
          await route.fallback();
          return;
        }

        const method = route.request().method();
        if (method !== 'DELETE') {
          await fulfillJson(route, { code: false, msg: `Unsupported method: ${method}` }, 405);
          return;
        }

        calls.remove += 1;

        const parts = url.pathname.split('/');
        const id = parts[parts.indexOf('bot-accounts') + 1] || '';

        const idx = items.findIndex((it) => it.id === id);
        if (idx >= 0) items.splice(idx, 1);

        await fulfillJson(route, { code: true });
      });

      await context.route('**/api/bot-accounts**', async (route) => {
        const url = getRequestUrl(route);
        if (url.pathname !== '/api/bot-accounts') {
          await route.fallback();
          return;
        }

        const method = route.request().method();

        if (method === 'GET') {
          calls.list += 1;
          await fulfillJson(route, { code: true, data: items });
          return;
        }

        if (method === 'POST') {
          calls.create += 1;
          const body: any = await readJsonBody(route);
          const alias = String(body?.alias ?? '').trim() || `Bot ${nextId}`;

          const id = `bot-${nextId}`;
          nextId += 1;

          const item = {
            id,
            alias,
            cookieStatus: 'unbound',
            createdAt: seedTime,
            updatedAt: seedTime,
          };
          items.push(item);

          await fulfillJson(route, { code: true, data: item });
          return;
        }

        await fulfillJson(route, { code: false, msg: `Unsupported method: ${method}` }, 405);
      });
    },
  };
}

export function createAlertApiMocks() {
  const calls = {
    rules: 0,
    alerts: 0,
    ack: 0,
  };

  return {
    calls,
    async install(context: BrowserContext) {
      await context.route('**/api/alert/rules', async (route) => {
        calls.rules += 1;
        await fulfillJson(route, {
          code: true,
          data: [
            {
              id: 1,
              name: 'QA Rule',
              kind: 'instance_fail',
              enabled: true,
              threshold: 3,
              unresponsiveSeconds: 60,
              emails: ['qa@example.com'],
              createdAt: 1700000000,
              updatedAt: 1700000000,
            },
          ],
        });
      });

      await context.route('**/api/alert/alerts', async (route) => {
        calls.alerts += 1;
        await fulfillJson(route, {
          code: true,
          data: [
            {
              id: 101,
              ruleId: 1,
              roomId: 1,
              message: 'Instance failure (mock)',
              ackedAt: 0,
              createdAt: 1735689600,
              updatedAt: 1735689600,
            },
          ],
        });
      });

      await context.route('**/api/alert/alerts/*/ack', async (route) => {
        calls.ack += 1;
        await fulfillJson(route, { code: true });
      });
    },
  };
}

export function createLogApiMocks() {
  const calls = {
    list: 0,
    content: 0,
  };

  return {
    calls,
    async install(context: BrowserContext) {
      await context.route('**/api/logs', async (route) => {
        calls.list += 1;
        await fulfillJson(route, {
          code: true,
          data: [
            { name: 'app.log', size: 123, modTime: 1735689600 },
          ],
        });
      });

      await context.route('**/api/logs/*', async (route) => {
        calls.content += 1;
        await fulfillJson(route, {
          code: true,
          data: {
            name: 'app.log',
            content: 'hello\nworld',
            lines: 2,
          },
        });
      });
    },
  };
}

export function createSystemApiMocks() {
  const calls = {
    info: 0,
  };

  return {
    calls,
    async install(context: BrowserContext) {
      await context.route('**/api/system/info', async (route) => {
        calls.info += 1;
        await fulfillJson(route, {
          code: true,
          data: {
            version: '1.2.3',
            go_version: 'go1.24.0',
            os: 'linux',
            arch: 'amd64',
            num_cpu: 8,
            num_goroutine: 10,
            mem_alloc: 1024,
            mem_sys: 2048,
            uptime: 12.34,
            start_time: 1735689600,
            data_dir: '/tmp/data',
            smtp_configured: true,
          },
        });
      });
    },
  };
}

export function createMonitorApiMocks() {
  const calls = {
    overview: 0,
    instances: 0,
  };

  const now = new Date('2026-01-01T00:00:00.000Z').toISOString();

  return {
    calls,
    async install(context: BrowserContext) {
      await context.route('**/api/monitor/overview', async (route) => {
        calls.overview += 1;
        await fulfillJson(route, {
          code: true,
          data: { total: 1, running: 1, stopped: 0, error: 0 },
        });
      });

      await context.route('**/api/monitor/instances', async (route) => {
        calls.instances += 1;
        await fulfillJson(route, {
          code: true,
          data: [
            {
              roomId: 1,
              alias: 'QA Room',
              enabled: true,
              state: 'running',
              restartCount: 0,
              backoffSecs: 0,
              maxRetries: 3,
              lastError: '',
              updatedAt: now,
            },
          ],
        });
      });
    },
  };
}

export function createInstancesApiMocks() {
  const calls = {
    index: 0,
    add: 0,
    update: 0,
    remove: 0,
  };

  const now = new Date('2026-01-01T00:00:00.000Z').toISOString();

  const instances: any[] = [
    {
      roomId: 1,
      alias: 'QA Room',
      enabled: true,
      state: 'running',
      restartCount: 0,
      backoffSecs: 0,
      maxRetries: 3,
      lastError: '',
      updatedAt: now,
    },
  ];

  return {
    calls,
    instances,
    async install(context: BrowserContext) {
      await context.route('**/api/instances/index**', async (route) => {
        calls.index += 1;

        const method = route.request().method();

        if (method === 'GET') {
          await fulfillJson(route, { code: true, data: instances });
          return;
        }

        if (method === 'POST') {
          calls.add += 1;
          const body: any = await readJsonBody(route);
          const roomId = Number(body?.roomId);
          if (!Number.isFinite(roomId)) {
            await fulfillJson(route, { code: false, msg: 'Invalid roomId' }, 400);
            return;
          }

          const existing = instances.find((it) => it.roomId === roomId);
          if (!existing) {
            instances.push({
              roomId,
              alias: String(body?.alias ?? ''),
              enabled: Boolean(body?.enabled ?? true),
              botAccountId: body?.botAccountId ? String(body.botAccountId) : undefined,
              state: 'stopped',
              restartCount: 0,
              backoffSecs: 0,
              maxRetries: 3,
              lastError: '',
              updatedAt: now,
            });
          }

          await fulfillJson(route, { code: true });
          return;
        }

        if (method === 'PUT') {
          calls.update += 1;
          const body: any = await readJsonBody(route);
          const roomId = Number(body?.roomId);
          if (!Number.isFinite(roomId)) {
            await fulfillJson(route, { code: false, msg: 'Invalid roomId' }, 400);
            return;
          }

          const item = instances.find((it) => it.roomId === roomId);
          if (item) {
            item.alias = String(body?.alias ?? item.alias ?? '');
            item.enabled = Boolean(body?.enabled ?? item.enabled);
            item.botAccountId = body?.botAccountId ? String(body.botAccountId) : undefined;
            item.updatedAt = now;
          }

          await fulfillJson(route, { code: true });
          return;
        }

        if (method === 'DELETE') {
          calls.remove += 1;
          const url = getRequestUrl(route);
          const roomId = Number(url.searchParams.get('roomId'));
          if (Number.isFinite(roomId)) {
            const idx = instances.findIndex((it) => it.roomId === roomId);
            if (idx >= 0) instances.splice(idx, 1);
          }
          await fulfillJson(route, { code: true });
          return;
        }

        await fulfillJson(route, { code: false, msg: `Unsupported method: ${method}` }, 405);
      });
    },
  };
}

export function createConfigsApiMocks() {
  const calls = {
    defaultConfig: 0,
    instanceConfig: 0,
    defaultUpdate: 0,
    defaultValidate: 0,
    defaultHistory: 0,
    defaultRollback: 0,
    instanceUpdate: 0,
    instanceValidate: 0,
    instanceHistory: 0,
    instanceRollback: 0,
  };

  const seedTime = '2026-01-01T00:00:00.000Z';
  let defaultConfig: Record<string, unknown> = {
    example: true,
    threshold: 3,
    emails: ['qa@example.com'],
  };

  const instanceConfigs = new Map<number, Record<string, unknown>>();

  return {
    calls,
    async install(context: BrowserContext) {
      await context.route('**/api/config/default/validate**', async (route) => {
        calls.defaultValidate += 1;
        await fulfillJson(route, { code: true });
      });

      await context.route('**/api/config/default/history**', async (route) => {
        calls.defaultHistory += 1;
        await fulfillJson(route, {
          code: true,
          data: [
            { name: 'seed', time: seedTime },
            { name: 'latest', time: seedTime },
          ],
        });
      });

      await context.route('**/api/config/default/rollback**', async (route) => {
        calls.defaultRollback += 1;
        await fulfillJson(route, { code: true });
      });

      await context.route('**/api/config/default**', async (route) => {
        calls.defaultConfig += 1;

        const method = route.request().method();
        if (method === 'GET') {
          await fulfillJson(route, { code: true, data: defaultConfig as any });
          return;
        }

        if (method === 'PUT') {
          calls.defaultUpdate += 1;
          const body = await readJsonBody(route);
          if (body && typeof body === 'object') {
            defaultConfig = body as Record<string, unknown>;
          }
          await fulfillJson(route, { code: true });
          return;
        }

        await fulfillJson(route, { code: false, msg: `Unsupported method: ${method}` }, 405);
      });

      await context.route('**/api/instances/*/validate**', async (route) => {
        calls.instanceValidate += 1;
        await fulfillJson(route, { code: true });
      });

      await context.route('**/api/instances/*/history**', async (route) => {
        calls.instanceHistory += 1;
        await fulfillJson(route, {
          code: true,
          data: [
            { name: 'seed', time: seedTime },
            { name: 'latest', time: seedTime },
          ],
        });
      });

      await context.route('**/api/instances/*/rollback**', async (route) => {
        calls.instanceRollback += 1;
        await fulfillJson(route, { code: true });
      });

      await context.route('**/api/instances/*/config**', async (route) => {
        calls.instanceConfig += 1;

        const url = getRequestUrl(route);
        const parts = url.pathname.split('/');
        const roomIdRaw = parts[parts.indexOf('instances') + 1] || '';
        const roomId = Number(roomIdRaw);

        const method = route.request().method();
        const current =
          (Number.isFinite(roomId) && instanceConfigs.get(roomId)) ||
          ({ example: true, roomSpecific: true } as Record<string, unknown>);

        if (method === 'GET') {
          await fulfillJson(route, { code: true, data: current as any });
          return;
        }

        if (method === 'PUT') {
          calls.instanceUpdate += 1;
          const body = await readJsonBody(route);
          if (Number.isFinite(roomId) && body && typeof body === 'object') {
            instanceConfigs.set(roomId, body as Record<string, unknown>);
          }
          await fulfillJson(route, { code: true });
          return;
        }

        await fulfillJson(route, { code: false, msg: `Unsupported method: ${method}` }, 405);
      });
    },
  };
}
