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
    behaviorProfileId?: number; // 0 or undefined = no profile
    debugMode?: boolean;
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
    behaviorProfileId?: number;
    debugMode?: boolean;
    configPendingRestart?: boolean;
    runtime?: {
        roomId: number;
        phase: 'waiting_live' | 'live' | 'debug' | 'stopped';
        liveStatus: 'unknown' | 'offline' | 'live' | 'bypassed';
        debugMode: boolean;
        overrides?: Record<string, { configured: boolean; effective: boolean }>;
        lastConfigSource?: string;
        lastConfigChange?: string;
        updatedAt: string;
    };
};

// AI templates
export type AIProvider = 'openai' | 'qingyunke';
export type AIAPIProtocol = 'auto' | 'openai' | 'codex' | 'claude' | 'gemini';

export type AITemplate = {
    id: number;
    name: string;
    provider: string;
    apiProtocol: AIAPIProtocol;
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
    apiProtocol: AIAPIProtocol;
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

// Behavior profiles (reusable robot behavior templates)
export type CronDanmuItem = {
    cron: string;
    random: boolean;
    danmu: string[];
};

export type WelcomeDanmuByTimeItem = {
    enabled: boolean;
    key: string;
    random: boolean;
    danmu: string[];
};

// Behavior fields shared between the stored profile and its create/update form.
export type BehaviorProfileFields = {
    // General
    danmuLen: number;
    entryMsg: string;
    pkNotice: boolean;
    showBlockMsg: boolean;
    goodbyeInfo: string;
    // Keyword reply
    keywordReply: boolean;
    keywordReplyList: Record<string, string>;
    // Robot / talk
    talkRobotCmd: string;
    fuzzyMatchCmd: boolean;
    robotName: string;
    // Welcome / interaction
    interactWord: boolean;
    welcomeUseAt: boolean;
    welcomeDanmu: string[];
    interactWordByTime: boolean;
    welcomeDanmuByTime: WelcomeDanmuByTimeItem[];
    entryEffect: boolean;
    welcomeHighWealthy: boolean;
    welcomeHighWealthyLevel: number;
    thanksFocus: boolean;
    thanksShare: boolean;
    interactSelf: boolean;
    interactAnchor: boolean;
    focusDanmu: string[];
    welcomeSwitch: boolean;
    welcomeString: Record<string, string>;
    welcomeBlacklistWide: string[];
    welcomeBlacklist: string[];
    // Gift thanks
    thanksGift: boolean;
    thanksGiftTimeout: number;
    thanksBlindBoxTimeout: number;
    thanksMinCost: number;
    blindBoxProfitLossStat: boolean;
    thanksGiftUseAt: boolean;
    thanksGiftTemplate: string;
    thanksGiftAtTemplate: string;
    thanksGiftBossTemplate: string;
    // Cron danmu
    cronDanmu: boolean;
    cronDanmuList: CronDanmuItem[];
    // Draw / sign-in
    drawByLot: boolean;
    drawLotsList: string[];
    signInEnable: boolean;
    danmuCntEnable: boolean;
    blindBoxStat: boolean;
};

export type BehaviorProfile = BehaviorProfileFields & {
    id: number;
    name: string;
    createdAt: number;
    updatedAt: number;
};

export type BehaviorProfileForm = BehaviorProfileFields & {
    name: string;
};

export type AIHealthReq = {
    templateId?: number;
    provider: string;
    apiProtocol: AIAPIProtocol;
    apiUrl: string;
    apiToken: string;
    model: string;
};

export type AIChatMessage = {
    role: 'user' | 'assistant';
    content: string;
};

export type AIChatReq = {
    templateId?: number;
    provider: string;
    apiProtocol: AIAPIProtocol;
    apiUrl: string;
    apiToken: string;
    model: string;
    systemPrompt: string;
    messages: AIChatMessage[];
    temperature: number;
    maxTokens: number;
};

export type AIHealthResult = {
    latencyMs: number;
    apiUrl?: string;
    model?: string;
    models?: string[];
    modelsError?: string;
    apiProtocol?: AIAPIProtocol;
};

export type AIModelsResult = {
    apiUrl: string;
    apiProtocol: AIAPIProtocol;
    modelsEndpoint: string;
    models: string[];
    latencyMs: number;
};

export type AIChatResult = {
    reply: string;
    latencyMs: number;
    model: string;
    apiProtocol?: AIAPIProtocol;
    usage: {
        promptTokens: number;
        completionTokens: number;
        totalTokens: number;
    };
};
