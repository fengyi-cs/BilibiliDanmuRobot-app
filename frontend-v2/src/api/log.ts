import axios from 'axios';
import type { Envelope } from './instances';

export interface LogFileInfo {
  name: string;
  size: number;
  modTime: number; // unix seconds
}

export interface LogContent {
  name: string;
  content: string;
  lines: number;
}

const api = axios.create({
  baseURL: '/api/logs',
  timeout: 10000,
});

export const listLogFiles = async () => {
  const response = await api.get<Envelope<LogFileInfo[]>>('');
  return response.data;
};

export const getLogContent = async (name: string, tail?: number) => {
  const response = await api.get<Envelope<LogContent>>(`/${encodeURIComponent(name)}`, {
    params: tail ? { tail } : undefined,
  });
  return response.data;
};
