import axios from 'axios';
import type { Envelope, InstanceStatus } from './instances';

export interface MonitorOverview {
    total: number;
    running: number;
    stopped: number;
    error: number;
}

const api = axios.create({
    baseURL: '/api/monitor',
    timeout: 5000,
});

export const getMonitorOverview = async () => {
    const response = await api.get<Envelope<MonitorOverview>>('/overview');
    return response.data;
};

export const getMonitorInstances = async () => {
    const response = await api.get<Envelope<InstanceStatus[]>>('/instances');
    return response.data;
};
