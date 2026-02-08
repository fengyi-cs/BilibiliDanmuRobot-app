import axios from 'axios';

export interface Envelope<T> {
    code: boolean;
    msg?: string;
    data?: T;
}

export interface QrCodeData {
    url: string;
    key: string;
}

export interface PollData {
    state: 'pending' | 'scanning' | 'success' | 'expired' | 'error';
    code?: number;
    message?: string;
}

export interface StatusData {
    loggedIn: boolean;
}

const api = axios.create({
    baseURL: '/api/auth',
    timeout: 10000,
});

export const getQrCode = async (): Promise<Envelope<QrCodeData>> => {
    const response = await api.get<Envelope<QrCodeData>>('/qrcode');
    return response.data;
};

export const pollQrCode = async (key: string): Promise<Envelope<PollData>> => {
    const response = await api.get<Envelope<PollData>>('/qrcode/poll', {
        params: { key }
    });
    return response.data;
};

export const checkStatus = async (): Promise<Envelope<StatusData>> => {
    const response = await api.get<Envelope<StatusData>>('/status');
    return response.data;
};

export const logout = async (): Promise<Envelope<void>> => {
    const response = await api.post<Envelope<void>>('/logout');
    return response.data;
};
