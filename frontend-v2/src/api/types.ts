// Centralized API contracts for frontend-v2.
// Types only; do not import runtime modules here.

export type Envelope<T> = {
    code: boolean;
    msg?: string;
    data?: T;
};

// Auth
export type LoginMode = 'token' | 'password';

export type LoginRequest = {
    mode: LoginMode;
    token?: string;
    username?: string;
    password?: string;
};

export type LoginResponse = {
    sessionToken: string;
};

export type AuthStatus = {
    loggedIn: boolean;
    username?: string;
};

// Bot accounts
export type BotCookieStatus = 'unbound' | 'bound';

export type BotAccount = {
    id: string;
    alias: string;
    biliUid?: number;
    biliUsername?: string;
    avatarUrl?: string;
    cookieStatus: BotCookieStatus;
    createdAt: number;
    updatedAt: number;
};

export type CreateBotAccountRequest = {
    alias: string;
};

export type QrCodeData = {
    url: string;
    key: string;
};

export type QrPollState = 'pending' | 'scanning' | 'success' | 'expired' | 'error';

export type QrPollData = {
    state: QrPollState;
    code?: number;
    message?: string;
};

// Instances
export type InstanceForm = {
    roomId: number;
    alias: string;
    enabled: boolean;
    botAccountId?: string;
};

export type InstanceState = 'stopped' | 'starting' | 'running' | 'stopping' | 'failed' | 'backoff';

export type InstanceStatus = {
    roomId: number;
    alias?: string;
    enabled: boolean;
    state: InstanceState;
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
};
