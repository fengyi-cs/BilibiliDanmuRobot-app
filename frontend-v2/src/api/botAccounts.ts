import { client } from './client';
import type {
    BotAccount,
    CreateBotAccountRequest,
    Envelope,
    QrCodeData,
    QrPollData,
} from './types';

export const listBotAccounts = async (): Promise<Envelope<BotAccount[]>> => {
    const response = await client.get<Envelope<BotAccount[]>>('/bot-accounts');
    return response.data;
};

export const createBotAccount = async (data: CreateBotAccountRequest): Promise<Envelope<BotAccount>> => {
    const response = await client.post<Envelope<BotAccount>>('/bot-accounts', data);
    return response.data;
};

export const deleteBotAccount = async (id: string): Promise<Envelope<void>> => {
    const response = await client.delete<Envelope<void>>(`/bot-accounts/${encodeURIComponent(id)}`);
    return response.data;
};

export const startBotAccountBind = async (id: string): Promise<Envelope<QrCodeData>> => {
    const response = await client.post<Envelope<QrCodeData>>(`/bot-accounts/${encodeURIComponent(id)}/bind`);
    return response.data;
};

export const pollBotAccountBind = async (id: string, key: string): Promise<Envelope<QrPollData>> => {
    const response = await client.get<Envelope<QrPollData>>(`/bot-accounts/${encodeURIComponent(id)}/bind/poll`, {
        params: { key },
    });
    return response.data;
};
