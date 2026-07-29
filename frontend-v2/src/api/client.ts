import axios, { type AxiosError, type InternalAxiosRequestConfig } from 'axios';

import { createMockAdapter, isMockEnabled } from './mock';

const AUTH_TOKEN_KEY = 'bdr_auth_token';

export const getAuthToken = (): string | null => {
    try {
        return localStorage.getItem(AUTH_TOKEN_KEY);
    } catch {
        return null;
    }
};

export const setAuthToken = (token: string): void => {
    try {
        localStorage.setItem(AUTH_TOKEN_KEY, token);
    } catch {
        // ignore write failures (e.g. blocked storage)
    }
};

export const clearAuthToken = (): void => {
    try {
        localStorage.removeItem(AUTH_TOKEN_KEY);
    } catch {
        // ignore
    }
};

export const getAPIErrorMessage = (error: AxiosError): string => {
    const data = error.response?.data;
    if (data && typeof data === 'object') {
        const msg = (data as { msg?: unknown }).msg;
        if (typeof msg === 'string' && msg.trim()) return msg.trim();

        const upstream = (data as { error?: unknown }).error;
        if (upstream && typeof upstream === 'object') {
            const message = (upstream as { message?: unknown }).message;
            if (typeof message === 'string' && message.trim()) return message.trim();
        }
    }

    const status = error.response?.status;
    const statusText = error.response?.statusText?.trim();
    if (status) return statusText ? `HTTP ${status}: ${statusText}` : `HTTP ${status}`;
    if (error.code === 'ECONNABORTED') return '请求超时，请检查服务地址或稍后重试';
    return error.message;
};

export const client = axios.create({
    baseURL: '/api',
    timeout: 10000,
});

if (isMockEnabled()) {
    client.defaults.adapter = createMockAdapter();
}

client.interceptors.request.use((config: InternalAxiosRequestConfig) => {
    const token = getAuthToken();
    if (!token) return config;

    config.headers = config.headers ?? {};

    // Axios may provide AxiosHeaders; prefer its API when available.
    const headers = config.headers as any;
    if (typeof headers.set === 'function') {
        headers.set('Authorization', `Bearer ${token}`);
    } else {
        headers.Authorization = `Bearer ${token}`;
    }

    return config;
});

client.interceptors.response.use(
    (response) => response,
    (error: AxiosError) => {
        if (error.response?.status === 401) {
            clearAuthToken();

            // Hard-redirect to avoid depending on router/pinia (and to reset app state).
            if (typeof window !== 'undefined') {
                window.location.assign('/login');
            }
        }

        // Preserve the Axios response for callers while replacing its generic
        // "Request failed with status code ..." text with the API envelope's
        // actionable upstream message.
        error.message = getAPIErrorMessage(error);

        return Promise.reject(error);
    },
);
