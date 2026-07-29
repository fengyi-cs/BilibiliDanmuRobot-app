import type {
    AxiosAdapter,
    AxiosResponse,
    InternalAxiosRequestConfig,
} from 'axios';

import type {
    AuthStatus,
    BotAccount,
    CreateBotAccountRequest,
    Envelope,
    LoginRequest,
    LoginResponse,
    QrCodeData,
    QrPollData,
} from '../types';

export function isMockEnabled(): boolean {
    return import.meta.env.VITE_USE_MOCK === 'true';
}

type Session = {
    token: string;
    username: string;
    createdAt: number;
};

type BindSession = {
    key: string;
    botAccountId: string;
    createdAt: number;
};

function nowIso(): string {
    return new Date().toISOString();
}

function statusText(status: number): string {
    if (status === 200) return 'OK';
    if (status === 201) return 'Created';
    if (status === 400) return 'Bad Request';
    if (status === 401) return 'Unauthorized';
    if (status === 404) return 'Not Found';
    return 'Error';
}

function makeResponse<T>(
    config: InternalAxiosRequestConfig,
    status: number,
    data: T,
    headers: Record<string, string> = {},
): AxiosResponse<T> {
    return {
        status,
        statusText: statusText(status),
        data,
        headers,
        config,
        request: {},
    };
}

function readJsonBody<T>(config: InternalAxiosRequestConfig): T | null {
    const raw = (config as any).data;
    if (raw == null) return null;
    if (typeof raw === 'string') {
        try {
            return JSON.parse(raw) as T;
        } catch {
            return null;
        }
    }
    if (typeof raw === 'object') return raw as T;
    return null;
}

function getHeader(config: InternalAxiosRequestConfig, name: string): string | undefined {
    const headers: any = (config as any).headers;
    if (!headers) return undefined;

    const lower = name.toLowerCase();

    if (typeof headers.get === 'function') {
        const v = headers.get(name);
        return typeof v === 'string' ? v : undefined;
    }

    for (const k of Object.keys(headers)) {
        if (k.toLowerCase() === lower) {
            const v = headers[k];
            return typeof v === 'string' ? v : undefined;
        }
    }
    return undefined;
}

function getBearerToken(config: InternalAxiosRequestConfig): string | null {
    const auth = getHeader(config, 'authorization');
    if (!auth) return null;
    const m = auth.match(/^Bearer\s+(.+)$/i);
    return m?.[1] ?? null;
}

type MockInstanceState = 'stopped' | 'starting' | 'running' | 'stopping' | 'failed' | 'backoff';

type MockInstanceStatus = {
    roomId: number;
    alias?: string;
    enabled: boolean;
    state: MockInstanceState;
    botAccountId?: string;
    pid?: number;
    restartCount: number;
    backoffSecs: number;
    maxRetries: number;
    lastError?: string;
    backoffUntil?: string;
    lastHeartbeat?: string;
    lastReload?: string;
    updatedAt: string;
    debugMode?: boolean;
    configPendingRestart?: boolean;
    runtime?: {
        roomId: number;
        phase: 'waiting_live' | 'live' | 'debug' | 'stopped';
        liveStatus: 'unknown' | 'offline' | 'live' | 'bypassed';
        debugMode: boolean;
        updatedAt: string;
    };
};

type MockInstanceForm = {
    roomId: number;
    alias: string;
    enabled: boolean;
    botAccountId?: string;
    debugMode?: boolean;
};

function joinUrl(baseURL: string | undefined, url: string | undefined): string {
    const u = url ?? '';
    if (/^https?:\/\//i.test(u)) return u;

    const base = baseURL ?? '';
    if (!base) return u;

    const baseTrimmed = base.replace(/\/+$/, '');
    if (!u) return baseTrimmed;
    if (u.startsWith('/')) return baseTrimmed + u;
    return baseTrimmed + '/' + u;
}

function normalizePath(pathname: string): string {
    // Make '/api/foo' and '/foo' equivalent.
    if (pathname === '/api') return '/';
    if (pathname.startsWith('/api/')) return pathname.slice('/api'.length);
    return pathname;
}

function getUrlParts(config: InternalAxiosRequestConfig): { pathname: string; query: Record<string, string> } {
    const full = joinUrl((config as any).baseURL, (config as any).url);
    const u = new URL(full || '/', 'http://mock.local');

    const query: Record<string, string> = {};
    u.searchParams.forEach((v, k) => {
        query[k] = v;
    });

    const params = (config as any).params;
    if (params && typeof params === 'object') {
        for (const [k, v] of Object.entries(params)) {
            if (v == null) continue;
            query[k] = String(v);
        }
    }

    return { pathname: normalizePath(u.pathname), query };
}

function envelopeOk<T>(data: T): Envelope<T> {
    return { code: true, data };
}

function envelopeErr(msg: string): Envelope<never> {
    return { code: false, msg } as Envelope<never>;
}

function randomId(prefix: string): string {
    return `${prefix}_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 10)}`;
}

function requireSession(sessions: Map<string, Session>, config: InternalAxiosRequestConfig): Session | null {
    const token = getBearerToken(config);
    if (!token) return null;
    return sessions.get(token) ?? null;
}

export function createMockAdapter(): AxiosAdapter {
    const sessions = new Map<string, Session>();
    const botAccounts: BotAccount[] = [];
    const bindSessions = new Map<string, BindSession>();

    const instances = new Map<number, MockInstanceStatus>();

    const ensureInstance = (roomId: number, patch?: Partial<MockInstanceStatus>): MockInstanceStatus => {
        const existing = instances.get(roomId);
        if (existing) {
            const next = { ...existing, ...patch, updatedAt: nowIso() };
            instances.set(roomId, next);
            return next;
        }

        const created: MockInstanceStatus = {
            roomId,
            alias: patch?.alias,
            enabled: patch?.enabled ?? true,
            state: (patch?.state ?? 'stopped') as MockInstanceState,
            botAccountId: patch?.botAccountId,
            pid: undefined,
            restartCount: patch?.restartCount ?? 0,
            backoffSecs: patch?.backoffSecs ?? 0,
            maxRetries: patch?.maxRetries ?? 0,
            lastError: patch?.lastError,
            backoffUntil: patch?.backoffUntil,
            lastHeartbeat: patch?.lastHeartbeat,
            lastReload: patch?.lastReload,
            debugMode: patch?.debugMode ?? false,
            configPendingRestart: patch?.configPendingRestart,
            runtime: patch?.runtime,
            updatedAt: nowIso(),
        };
        instances.set(roomId, created);
        return created;
    };

    return async (config): Promise<AxiosResponse> => {
        const method = String((config as any).method ?? 'get').toLowerCase();
        const { pathname, query } = getUrlParts(config);

        // Auth: system login
        if (method === 'post' && pathname === '/auth/login') {
            const req = readJsonBody<LoginRequest>(config) ?? ({} as LoginRequest);
            const username = (req as any).username || 'mock';
            const token = randomId('sess');
            sessions.set(token, { token, username, createdAt: Date.now() });

            const resp: Envelope<LoginResponse> = envelopeOk({ sessionToken: token });
            return makeResponse(config, 200, resp);
        }

        if (method === 'get' && pathname === '/auth/status') {
            const token = getBearerToken(config);
            const s = token ? sessions.get(token) : null;
            const data: AuthStatus = s ? { loggedIn: true, username: s.username } : { loggedIn: false };
            return makeResponse(config, 200, envelopeOk(data));
        }

        if (method === 'post' && pathname === '/auth/logout') {
            const token = getBearerToken(config);
            if (token) sessions.delete(token);
            return makeResponse(config, 200, envelopeOk<void>(undefined as any));
        }

        // Legacy QR helpers (kept for current UI; does not create a system session token).
        if (method === 'get' && pathname === '/auth/qrcode') {
            const key = randomId('qr');
            const data: QrCodeData = { url: `mock://qrcode?key=${encodeURIComponent(key)}`, key };
            return makeResponse(config, 200, envelopeOk(data));
        }

        if (method === 'get' && pathname === '/auth/qrcode/poll') {
            const data: QrPollData = { state: 'success' };
            return makeResponse(config, 200, envelopeOk(data));
        }

        // Everything below here requires auth (to mimic backend behavior).
        if (!requireSession(sessions, config)) {
            return makeResponse(config, 401, envelopeErr('unauthorized'));
        }

        // Bot accounts
        if (method === 'get' && pathname === '/bot-accounts') {
            return makeResponse(config, 200, envelopeOk(botAccounts));
        }

        if (method === 'post' && pathname === '/bot-accounts') {
            const req = readJsonBody<CreateBotAccountRequest>(config);
            if (!req || typeof req.alias !== 'string' || !req.alias.trim()) {
                return makeResponse(config, 400, envelopeErr('invalid request'));
            }

            const ts = Date.now();
            const created: BotAccount = {
                id: randomId('bot'),
                alias: req.alias,
                cookieStatus: 'unbound',
                createdAt: ts,
                updatedAt: ts,
            };
            botAccounts.push(created);
            return makeResponse(config, 200, envelopeOk(created));
        }

        {
            const m = pathname.match(/^\/bot-accounts\/([^/]+)$/);
            if (method === 'delete' && m) {
                const id = decodeURIComponent(m[1] as string);
                const idx = botAccounts.findIndex((a) => a.id === id);
                if (idx < 0) return makeResponse(config, 404, envelopeErr('not found'));
                botAccounts.splice(idx, 1);

                for (const [k, v] of bindSessions.entries()) {
                    if (v.botAccountId === id) bindSessions.delete(k);
                }

                return makeResponse(config, 200, envelopeOk<void>(undefined as any));
            }
        }

        {
            const m = pathname.match(/^\/bot-accounts\/([^/]+)\/bind$/);
            if (method === 'post' && m) {
                const id = decodeURIComponent(m[1] as string);
                const acct = botAccounts.find((a) => a.id === id);
                if (!acct) return makeResponse(config, 404, envelopeErr('not found'));

                const key = randomId('bind');
                bindSessions.set(key, { key, botAccountId: id, createdAt: Date.now() });
                const data: QrCodeData = { url: `mock://bot-bind?id=${encodeURIComponent(id)}&key=${encodeURIComponent(key)}`, key };
                return makeResponse(config, 200, envelopeOk(data));
            }
        }

        {
            const m = pathname.match(/^\/bot-accounts\/([^/]+)\/bind\/poll$/);
            if (method === 'get' && m) {
                const id = decodeURIComponent(m[1] as string);
                const key = query.key;
                const bs = key ? bindSessions.get(key) : null;
                if (!key || !bs || bs.botAccountId !== id) {
                    const data: QrPollData = { state: 'pending' };
                    return makeResponse(config, 200, envelopeOk(data));
                }

                const acct = botAccounts.find((a) => a.id === id);
                if (acct) {
                    acct.cookieStatus = 'bound';
                    acct.updatedAt = Date.now();
                }
                bindSessions.delete(key);
                const data: QrPollData = { state: 'success' };
                return makeResponse(config, 200, envelopeOk(data));
            }
        }

        // Instances index
        if (method === 'get' && pathname === '/instances/index') {
            return makeResponse(config, 200, envelopeOk(Array.from(instances.values())));
        }

        if (method === 'post' && pathname === '/instances/index') {
            const req = readJsonBody<MockInstanceForm>(config);
            if (!req || typeof (req as any).roomId !== 'number') {
                return makeResponse(config, 400, envelopeErr('invalid request'));
            }

            ensureInstance(req.roomId, {
                alias: req.alias,
                enabled: req.enabled,
                botAccountId: req.botAccountId,
                debugMode: req.debugMode ?? false,
                state: 'stopped',
                restartCount: 0,
            });
            return makeResponse(config, 200, envelopeOk<void>(undefined as any));
        }

        if (method === 'put' && pathname === '/instances/index') {
            const req = readJsonBody<MockInstanceForm>(config);
            if (!req || typeof (req as any).roomId !== 'number') {
                return makeResponse(config, 400, envelopeErr('invalid request'));
            }

            const patch: Partial<MockInstanceStatus> = {
                alias: req.alias,
                enabled: req.enabled,
                botAccountId: req.botAccountId,
            };
            if (req.debugMode !== undefined) patch.debugMode = req.debugMode;
            ensureInstance(req.roomId, patch);
            return makeResponse(config, 200, envelopeOk<void>(undefined as any));
        }

        if (method === 'delete' && pathname === '/instances/index') {
            const roomIdStr = query.roomId;
            const roomId = roomIdStr ? Number(roomIdStr) : NaN;
            if (!Number.isFinite(roomId)) {
                return makeResponse(config, 400, envelopeErr('invalid roomId'));
            }
            instances.delete(roomId);
            return makeResponse(config, 200, envelopeOk<void>(undefined as any));
        }

        {
            const m = pathname.match(/^\/instances\/(\d+)\/(start|stop|restart)$/);
            if (method === 'post' && m) {
                const roomId = Number(m[1]);
                const action = m[2] as 'start' | 'stop' | 'restart';
                const existing = ensureInstance(roomId);

                let state: MockInstanceState = existing.state;
                let restartCount = existing.restartCount;
                if (action === 'start') state = 'running';
                if (action === 'stop') state = 'stopped';
                if (action === 'restart') {
                    state = 'running';
                    restartCount = restartCount + 1;
                }

                const next = ensureInstance(roomId, {
                    state,
                    restartCount,
                    lastReload: action === 'restart' ? nowIso() : existing.lastReload,
                    lastHeartbeat: nowIso(),
                    lastError: undefined,
                });
                return makeResponse(config, 200, envelopeOk(next));
            }
        }

        return makeResponse(config, 404, envelopeErr(`unhandled route: ${method.toUpperCase()} ${pathname}`));
    };
}
