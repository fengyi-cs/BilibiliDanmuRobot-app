import { defineStore } from 'pinia';
import { ref } from 'vue';
import { checkStatus, logout as apiLogout } from '../api/auth';

export const useAuthStore = defineStore('auth', () => {
    const isLoggedIn = ref(false);
    const isLoading = ref(false);

    const checkLoginStatus = async () => {
        isLoading.value = true;
        try {
            const res = await checkStatus();
            if (res.code && res.data) {
                isLoggedIn.value = res.data.loggedIn;
            }
        } catch (e) {
            console.error('Failed to check login status', e);
            isLoggedIn.value = false;
        } finally {
            isLoading.value = false;
        }
    };

    const logout = async () => {
        try {
            await apiLogout();
            isLoggedIn.value = false;
        } catch (e) {
            console.error('Failed to logout', e);
        }
    };

    const setLoggedIn = (status: boolean) => {
        isLoggedIn.value = status;
    };

    return {
        isLoggedIn,
        isLoading,
        checkLoginStatus,
        logout,
        setLoggedIn
    };
});
