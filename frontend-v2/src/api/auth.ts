import { client } from './client';
import type {
    AuthStatus,
    Envelope,
    LoginRequest,
    LoginResponse,
    QrCodeData,
    QrPollData,
} from './types';
export type { Envelope } from './types';

export const getQrCode = async (): Promise<Envelope<QrCodeData>> => {
    const response = await client.get<Envelope<QrCodeData>>('/auth/qrcode');
    return response.data;
};

export const pollQrCode = async (key: string): Promise<Envelope<QrPollData>> => {
    const response = await client.get<Envelope<QrPollData>>('/auth/qrcode/poll', {
        params: { key },
    });
    return response.data;
};

export const checkStatus = async (): Promise<Envelope<AuthStatus>> => {
    const response = await client.get<Envelope<AuthStatus>>('/auth/status');
    return response.data;
};

export const logout = async (): Promise<Envelope<void>> => {
    const response = await client.post<Envelope<void>>('/auth/logout');
    return response.data;
};

export const login = async (req: LoginRequest): Promise<Envelope<LoginResponse>> => {
    const response = await client.post<Envelope<LoginResponse>>('/auth/login', req);
    return response.data;
};
