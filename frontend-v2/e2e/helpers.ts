import type { BrowserContext, Route } from '@playwright/test';

type Json = null | boolean | number | string | Json[] | { [key: string]: Json };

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
  };

  const now = new Date('2026-01-01T00:00:00.000Z').toISOString();

  return {
    calls,
    async install(context: BrowserContext) {
      await context.route('**/api/instances/index', async (route) => {
        calls.index += 1;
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

export function createConfigsApiMocks() {
  const calls = {
    defaultConfig: 0,
    instanceConfig: 0,
  };

  return {
    calls,
    async install(context: BrowserContext) {
      await context.route('**/api/config/default', async (route) => {
        calls.defaultConfig += 1;
        await fulfillJson(route, {
          code: true,
          data: {
            example: true,
            threshold: 3,
            emails: ['qa@example.com'],
          },
        });
      });

      await context.route('**/api/instances/*/config', async (route) => {
        calls.instanceConfig += 1;
        await fulfillJson(route, {
          code: true,
          data: {
            example: true,
            roomSpecific: true,
          },
        });
      });
    },
  };
}
