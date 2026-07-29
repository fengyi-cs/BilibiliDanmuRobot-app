import { client } from './client';
import type { Envelope } from './types';
export type { Envelope } from './types';

export type InstanceState = "stopped" | "starting" | "running" | "stopping" | "failed" | "backoff";

export type RuntimePhase = "waiting_live" | "live" | "debug" | "stopped";

export interface RuntimeState {
    roomId: number;
    phase: RuntimePhase;
    liveStatus: "unknown" | "offline" | "live" | "bypassed";
    debugMode: boolean;
    overrides?: Record<string, { configured: boolean; effective: boolean }>;
    lastConfigSource?: string;
    lastConfigChange?: string;
    updatedAt: string;
}

export interface InstanceStatus {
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
    runtime?: RuntimeState;
}

export interface InstanceForm {
    roomId: number;
    alias: string;
    enabled: boolean;
    botAccountId?: string;
    aiTemplateId?: number; // 0 or undefined = no template
    behaviorProfileId?: number; // 0 or undefined = no profile
    debugMode?: boolean;
}

export const getInstances = async () => {
    const response = await client.get<Envelope<InstanceStatus[]>>('/instances/index');
    return response.data;
};

export const addInstance = async (data: InstanceForm) => {
    const response = await client.post<Envelope<void>>('/instances/index', data);
    return response.data;
};

export const updateInstance = async (data: InstanceForm) => {
    const response = await client.put<Envelope<void>>('/instances/index', data);
    return response.data;
};

export const removeInstance = async (roomId: number) => {
    const response = await client.delete<Envelope<void>>('/instances/index', {
        params: { roomId }
    });
    return response.data;
};

export const startInstance = async (roomId: number) => {
    const response = await client.post<Envelope<InstanceStatus>>(`/instances/${roomId}/start`);
    return response.data;
};

export const stopInstance = async (roomId: number) => {
    const response = await client.post<Envelope<InstanceStatus>>(`/instances/${roomId}/stop`);
    return response.data;
};

export const restartInstance = async (roomId: number) => {
    const response = await client.post<Envelope<InstanceStatus>>(`/instances/${roomId}/restart`);
    return response.data;
};

export const startAllInstances = async () => {
    const response = await client.post<Envelope<InstanceStatus[]>>('/instances/start-all');
    return response.data;
};

export const stopAllInstances = async () => {
    const response = await client.post<Envelope<InstanceStatus[]>>('/instances/stop-all');
    return response.data;
};
