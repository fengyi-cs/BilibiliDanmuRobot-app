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
    aiTemplateId?: number; // 0 or undefined = no template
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
    aiTemplateId?: number;
};

// AI templates
export type AIProvider = 'openai' | 'qingyunke';

export type AITemplate = {
    id: number;
    name: string;
    provider: string;
    apiUrl: string;
    apiToken: string; // masked as '****' on list/get
    model: string;
    temperature: number;
    maxTokens: number;
    prompt: string;
    memoryEnabled: boolean;
    qpsLimit: number;
    userCooldownSec: number;
    retryCount: number;
    fallbackProvider: string;
    fallbackApiUrl: string;
    fallbackToken: string; // masked
    fallbackText: string;
    createdAt: number;
    updatedAt: number;
};

export type AITemplateForm = {
    name: string;
    provider: string;
    apiUrl: string;
    apiToken: string;
    model: string;
    temperature: number;
    maxTokens: number;
    prompt: string;
    memoryEnabled: boolean;
    qpsLimit: number;
    userCooldownSec: number;
    retryCount: number;
    fallbackProvider: string;
    fallbackApiUrl: string;
    fallbackToken: string;
    fallbackText: string;
};

export type AIHealthReq = {
    provider: string;
    apiUrl: string;
    apiToken: string;
    model: string;
};

export type AIChatReq = {
    provider: string;
    apiUrl: string;
    apiToken: string;
    model: string;
    systemPrompt: string;
    userMessage: string;
};

export type AIHealthResult = {
    latencyMs: number;
};

export type AIChatResult = {
    reply: string;
    latencyMs: number;
};
