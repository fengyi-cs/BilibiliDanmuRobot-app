import { client } from './client';
import type { Envelope } from './types';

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

export const getRules = async () => {
    const response = await client.get<Envelope<AlertRule[]>>('/alert/rules');
    return response.data;
};

export const createRule = async (data: RuleForm) => {
    const response = await client.post<Envelope<AlertRule>>('/alert/rules', data);
    return response.data;
};

export const updateRule = async (data: RuleForm) => {
    if (!data.id) {
        throw new Error('Missing rule id');
    }
    const response = await client.put<Envelope<AlertRule>>(`/alert/rules/${data.id}`, data);
    return response.data;
};

export const deleteRule = async (id: number) => {
    const response = await client.delete<Envelope<void>>(`/alert/rules/${id}`);
    return response.data;
};

export const getAlerts = async (limit?: number) => {
    const response = await client.get<Envelope<AlertRecord[]>>('/alert/alerts', {
        params: limit ? { limit } : undefined,
    });
    return response.data;
};

export const ackAlert = async (id: number) => {
    const response = await client.post<Envelope<void>>(`/alert/alerts/${id}/ack`);
    return response.data;
};
