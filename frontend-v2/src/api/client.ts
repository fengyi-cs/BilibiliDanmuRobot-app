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

        return Promise.reject(error);
    },
);
