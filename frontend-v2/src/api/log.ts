import { client } from './client';
import type { Envelope } from './types';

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

export const listLogFiles = async () => {
  const response = await client.get<Envelope<LogFileInfo[]>>('/logs');
  return response.data;
};

export const getLogContent = async (name: string, tail?: number) => {
  const response = await client.get<Envelope<LogContent>>(`/logs/${encodeURIComponent(name)}`, {
    params: tail ? { tail } : undefined,
  });
  return response.data;
};
