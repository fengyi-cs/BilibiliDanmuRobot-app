import axios from 'axios';
import type { Envelope } from './instances';

export type AlertKind = 'instance_fail' | 'unresponsive';

export interface AlertRule {
    id: number;
    name: string;
    kind: AlertKind;
    enabled: boolean;
    threshold: number;
    unresponsiveSeconds: number;
    emails: string[];
    createdAt?: number;
    updatedAt?: number;
}

export interface AlertRecord {
    id: number;
    ruleId: number;
    roomId: number;
    message: string;
    ackedAt: number;
    createdAt: number;
    updatedAt: number;
}

export interface RuleForm {
    id?: number;
    name: string;
    kind: AlertKind;
    enabled: boolean;
    threshold: number;
    unresponsiveSeconds: number;
    emails: string[];
}

const api = axios.create({
    baseURL: '/api/alert',
    timeout: 10000,
});

export const getRules = async () => {
    const response = await api.get<Envelope<AlertRule[]>>('/rules');
    return response.data;
};

export const createRule = async (data: RuleForm) => {
    const response = await api.post<Envelope<AlertRule>>('/rules', data);
    return response.data;
};

export const updateRule = async (data: RuleForm) => {
    if (!data.id) {
        throw new Error('Missing rule id');
    }
    const response = await api.put<Envelope<AlertRule>>(`/rules/${data.id}`, data);
    return response.data;
};

export const deleteRule = async (id: number) => {
    const response = await api.delete<Envelope<void>>(`/rules/${id}`);
    return response.data;
};

export const getAlerts = async (limit?: number) => {
    const response = await api.get<Envelope<AlertRecord[]>>('/alerts', {
        params: limit ? { limit } : undefined,
    });
    return response.data;
};

export const ackAlert = async (id: number) => {
    const response = await api.post<Envelope<void>>(`/alerts/${id}/ack`);
    return response.data;
};
