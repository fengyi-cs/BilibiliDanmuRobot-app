import { defineStore } from 'pinia';
import { ref } from 'vue';
import { checkStatus, login as apiLogin, logout as apiLogout } from '../api/auth';
import { clearAuthToken, getAuthToken, setAuthToken } from '../api/client';

export const useAuthStore = defineStore('auth', () => {
    const isLoggedIn = ref(false);
    const username = ref<string | undefined>(undefined);
    const isLoading = ref(false);

    const applyAuthStatus = (loggedIn: boolean, name?: string) => {
        isLoggedIn.value = loggedIn;
        username.value = loggedIn ? name : undefined;

        // During the v1.7 transition we treat server "logged out" as the source of truth.
        // Clear any locally cached session token so the client doesn't keep sending it.
        if (!loggedIn && getAuthToken()) {
            clearAuthToken();
        }
    };

    const doCheckLoginStatus = async (manageLoading: boolean) => {
        if (manageLoading) isLoading.value = true;
        try {
            const res = await checkStatus();
            if (res.code && res.data) applyAuthStatus(res.data.loggedIn, res.data.username);
        } catch (e) {
            console.error('Failed to check login status', e);
            // Network / server errors shouldn't wipe local token; just treat as logged out for UI.
            isLoggedIn.value = false;
            username.value = undefined;
        } finally {
            if (manageLoading) isLoading.value = false;
        }
    };

    const checkLoginStatus = async () => doCheckLoginStatus(true);

    const loginWithToken = async (token: string) => {
        isLoading.value = true;
        try {
            const res = await apiLogin({ mode: 'token', token });
            if (!res.code || !res.data?.sessionToken) {
                throw new Error(res.msg || 'Login failed');
            }

            setAuthToken(res.data.sessionToken);
            await doCheckLoginStatus(false);
        } finally {
            isLoading.value = false;
        }
    };

    const loginWithPassword = async (user: string, password: string) => {
        isLoading.value = true;
        try {
            const res = await apiLogin({ mode: 'password', username: user, password });
            if (!res.code || !res.data?.sessionToken) {
                throw new Error(res.msg || 'Login failed');
            }

            setAuthToken(res.data.sessionToken);
            await doCheckLoginStatus(false);
        } finally {
            isLoading.value = false;
        }
    };

    const logout = async () => {
        isLoading.value = true;
        try {
            await apiLogout();
        } catch (e) {
            console.error('Failed to logout', e);
        } finally {
            applyAuthStatus(false);
            isLoading.value = false;
        }
    };

    // Backward-compat for the current QR-based Login page.
    const setLoggedIn = (status: boolean) => {
        applyAuthStatus(status, username.value);
    };

    return {
        isLoggedIn,
        username,
        isLoading,
        checkLoginStatus,
        loginWithToken,
        loginWithPassword,
        logout,
        setLoggedIn
    };
});
