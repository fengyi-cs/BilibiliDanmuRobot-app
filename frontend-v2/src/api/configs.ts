import axios from 'axios';

export interface Envelope<T> {
    code: boolean;
    msg?: string;
    data?: T;
}

export type ConfigData = Record<string, unknown>;

export interface HistoryItem {
    name: string;
    time: string;
}

const api = axios.create({
    baseURL: '/api',
    timeout: 10000,
});

export const getDefaultConfig = async (): Promise<Envelope<ConfigData>> => {
    const response = await api.get<Envelope<ConfigData>>('/config/default');
    return response.data;
};

export const updateDefaultConfig = async (config: ConfigData): Promise<Envelope<void>> => {
    const response = await api.put<Envelope<void>>('/config/default', config);
    return response.data;
};

export const validateDefaultConfig = async (config: ConfigData): Promise<Envelope<void>> => {
    const response = await api.post<Envelope<void>>('/config/default/validate', config);
    return response.data;
};

export const getDefaultHistory = async (): Promise<Envelope<HistoryItem[]>> => {
    const response = await api.get<Envelope<HistoryItem[]>>('/config/default/history');
    return response.data;
};

export const rollbackDefaultConfig = async (name: string): Promise<Envelope<void>> => {
    const response = await api.post<Envelope<void>>('/config/default/rollback', { name });
    return response.data;
};

export const getInstanceConfig = async (roomId: number): Promise<Envelope<ConfigData>> => {
    const response = await api.get<Envelope<ConfigData>>(`/instances/${roomId}/config`);
    return response.data;
};

export const updateInstanceConfig = async (roomId: number, config: ConfigData): Promise<Envelope<void>> => {
    const response = await api.put<Envelope<void>>(`/instances/${roomId}/config`, config);
    return response.data;
};

export const validateInstanceConfig = async (roomId: number, config: ConfigData): Promise<Envelope<void>> => {
    const response = await api.post<Envelope<void>>(`/instances/${roomId}/validate`, config);
    return response.data;
};

export const getInstanceHistory = async (roomId: number): Promise<Envelope<HistoryItem[]>> => {
    const response = await api.get<Envelope<HistoryItem[]>>(`/instances/${roomId}/history`);
    return response.data;
};

export const rollbackInstanceConfig = async (roomId: number, name: string): Promise<Envelope<void>> => {
    const response = await api.post<Envelope<void>>(`/instances/${roomId}/rollback`, { name });
    return response.data;
};
