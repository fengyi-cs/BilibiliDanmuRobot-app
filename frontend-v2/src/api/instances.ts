import axios from 'axios';

export interface Envelope<T> {
    code: boolean;
    msg?: string;
    data?: T;
}

export type InstanceState = "stopped" | "starting" | "running" | "stopping" | "failed" | "backoff";

export interface InstanceStatus {
    roomId: number;
    alias?: string;
    enabled: boolean;
    state: InstanceState;
    pid?: number;
    restartCount: number;
    backoffSecs: number;
    maxRetries: number;
    lastError?: string;
    backoffUntil?: string;
    lastHeartbeat?: string;
    lastReload?: string;
    updatedAt: string;
}

export interface InstanceForm {
    roomId: number;
    alias: string;
    enabled: boolean;
}

const api = axios.create({
    baseURL: '/api/instances',
    timeout: 10000,
});

export const getInstances = async () => {
    const response = await api.get<Envelope<InstanceStatus[]>>('/index');
    return response.data;
};

export const addInstance = async (data: InstanceForm) => {
    const response = await api.post<Envelope<void>>('/index', data);
    return response.data;
};

export const updateInstance = async (data: InstanceForm) => {
    const response = await api.put<Envelope<void>>('/index', data);
    return response.data;
};

export const removeInstance = async (roomId: number) => {
    const response = await api.delete<Envelope<void>>('/index', {
        params: { roomId }
    });
    return response.data;
};

export const startInstance = async (roomId: number) => {
    const response = await api.post<Envelope<InstanceStatus>>(`/${roomId}/start`);
    return response.data;
};

export const stopInstance = async (roomId: number) => {
    const response = await api.post<Envelope<InstanceStatus>>(`/${roomId}/stop`);
    return response.data;
};

export const restartInstance = async (roomId: number) => {
    const response = await api.post<Envelope<InstanceStatus>>(`/${roomId}/restart`);
    return response.data;
};

export const startAllInstances = async () => {
    const response = await api.post<Envelope<InstanceStatus[]>>('/start-all');
    return response.data;
};

export const stopAllInstances = async () => {
    const response = await api.post<Envelope<InstanceStatus[]>>('/stop-all');
    return response.data;
};
