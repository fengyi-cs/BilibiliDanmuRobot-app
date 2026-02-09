import { client } from './client';
import type { InstanceStatus } from './instances';
import type { Envelope } from './types';

export interface MonitorOverview {
    total: number;
    running: number;
    stopped: number;
    error: number;
}

export const getMonitorOverview = async () => {
    const response = await client.get<Envelope<MonitorOverview>>('/monitor/overview', { timeout: 5000 });
    return response.data;
};

export const getMonitorInstances = async () => {
    const response = await client.get<Envelope<InstanceStatus[]>>('/monitor/instances', { timeout: 5000 });
    return response.data;
};
