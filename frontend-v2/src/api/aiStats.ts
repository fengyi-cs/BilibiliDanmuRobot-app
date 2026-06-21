import { client } from './client';
import type { Envelope } from './types';

export type AIRoomStats = {
    roomId: number;
    total: number;
    success: number;
    errors: number;
    avgLatencyMs: number;
    tokens: number;
};

export type AIStatsResponse = {
    global: {
        total: number;
        success: number;
        errors: number;
        avgLatencyMs: number;
        tokens: number;
    };
    rooms: AIRoomStats[];
};

export const getAIStats = async (): Promise<Envelope<AIStatsResponse>> => {
    const response = await client.get<Envelope<AIStatsResponse>>('/ai/stats', { timeout: 5000 });
    return response.data;
};
