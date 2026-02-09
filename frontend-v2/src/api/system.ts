import { client } from './client';
import type { Envelope } from './types';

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

export const getSystemInfo = async () => {
  const response = await client.get<Envelope<SystemInfo>>('/system/info');
  return response.data;
};
