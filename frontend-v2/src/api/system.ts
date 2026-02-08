import axios from 'axios';
import type { Envelope } from './instances';

export interface SystemInfo {
  version: string;
  go_version: string;
  os: string;
  arch: string;
  num_cpu: number;
  num_goroutine: number;
  mem_alloc: number;
  mem_sys: number;
  uptime: number;
  start_time: number;
  data_dir: string;
  smtp_configured: boolean;
}

const api = axios.create({
  baseURL: '/api/system',
  timeout: 10000,
});

export const getSystemInfo = async () => {
  const response = await api.get<Envelope<SystemInfo>>('/info');
  return response.data;
};
