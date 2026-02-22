<template>
    <div class="login-container">
        <div class="theme-toggle-wrapper">
            <n-space>
                <n-dropdown :options="langOptions" @select="handleLangSelect" trigger="click">
                    <n-button circle size="small" data-testid="login-lang-switch">
                        <template #icon>
                            <n-icon>
                                <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><path d="M478.33 433.6l-90-218a22 22 0 00-40.67 0l-90 218a22 22 0 1040.67 16.79L316.66 406h102.67l18.33 44.39A22 22 0 00458 464a22 22 0 0020.32-30.4zM334.83 362L368 281.65 401.17 362zM267.84 342.92a22 22 0 00-4.89-30.7c-.2-.15-15-11.13-36.49-34.73 39.65-53.68 62.11-114.75 71.27-143.49H330a22 22 0 000-44H214V70a22 22 0 00-44 0v20H54a22 22 0 000 44h197.25c-9.52 26.95-27.05 69.5-53.79 108.36-31.41-41.68-43.08-68.65-43.17-68.87a22 22 0 00-40.58 17c.58 1.38 14.55 34.23 52.86 83.93.92 1.19 1.83 2.35 2.74 3.51-39.24 44.35-77.74 71.86-93.85 80.74a22 22 0 1021.07 38.63c2.16-1.18 48.6-26.89 101.63-85.59 22.52 24.08 38 35.44 38.93 36.1a22 22 0 0030.75-4.9z" fill="currentColor"/></svg>
                            </n-icon>
                        </template>
                    </n-button>
                </n-dropdown>
                <n-button @click="toggleTheme" circle size="small" data-testid="login-theme-toggle">
                    <template #icon>
                        <n-icon>
                            <svg v-if="!isDark" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><path d="M256 118a22 22 0 01-22-22V48a22 22 0 0144 0v48a22 22 0 01-22 22zM256 486a22 22 0 01-22-22v-48a22 22 0 0144 0v48a22 22 0 01-22 22zM369.14 164.86a22 22 0 01-15.56-37.55l33.94-33.94a22 22 0 0131.11 31.11l-33.94 33.94a21.93 21.93 0 01-15.55 6.44zM108.92 425.08a22 22 0 01-15.55-37.56l33.94-33.94a22 22 0 1131.11 31.11l-33.94 33.94a21.94 21.94 0 01-15.56 6.45zM464 278h-48a22 22 0 010-44h48a22 22 0 010 44zM96 278H48a22 22 0 010-44h48a22 22 0 010 44zM403.08 425.08a21.94 21.94 0 01-15.56-6.45l-33.94-33.94a22 22 0 0131.11-31.11l33.94 33.94a22 22 0 01-15.55 37.56zM142.86 164.86a21.89 21.89 0 01-15.55-6.44l-33.94-33.94a22 22 0 0131.11-31.11l33.94 33.94a22 22 0 01-15.56 37.55zM256 358a102 102 0 11102-102a102.12 102.12 0 01-102 102z" fill="currentColor"/></svg>
                            <svg v-else xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><path d="M264 480A232 232 0 0132 248c0-94 54-178.28 137.61-214.67a16 16 0 0121.06 21.06C181.07 76.43 176 104.66 176 136c0 110.28 89.72 200 200 200 31.34 0 59.57-5.07 81.61-14.67a16 16 0 0121.06 21.06C442.28 426 358 480 264 480z" fill="currentColor"/></svg>
                        </n-icon>
                    </template>
                </n-button>
            </n-space>
        </div>
        <n-card :title="t('views.login.title')" class="login-card">
            <n-space vertical size="large">
                <div v-if="authStore.isLoggedIn" class="logged-in">
                    <n-space justify="space-between" align="center">
                        <n-text>
                            {{ t('views.login.loggedInAs') }}
                            <span class="username">{{ authStore.username || t('views.login.unknownUser') }}</span>
                        </n-text>
                        <n-button
                            type="warning"
                            secondary
                            :loading="authStore.isLoading"
                            :disabled="authStore.isLoading"
                            @click="handleLogout"
                            data-testid="logout-button"
                        >
                            {{ t('views.login.logout') }}
                        </n-button>
                    </n-space>
                </div>

                <n-tabs v-model:value="mode" type="segment" animated>
                    <n-tab-pane name="token" :tab="t('views.login.tabServerToken')">
                        <n-form :show-label="false">
                            <n-form-item>
                                <n-input
                                    v-model:value="serverToken"
                                    :placeholder="t('views.login.tokenPlaceholder')"
                                    clearable
                                    :disabled="authStore.isLoading"
                                    @keyup.enter="handleTokenLogin"
                                    data-testid="token-input"
                                />
                            </n-form-item>
                            <n-button
                                type="primary"
                                block
                                :loading="authStore.isLoading"
                                :disabled="authStore.isLoading || !serverToken.trim()"
                                @click="handleTokenLogin"
                                data-testid="token-login-button"
                            >
                                {{ t('views.login.login') }}
                            </n-button>
                        </n-form>
                    </n-tab-pane>

                    <n-tab-pane name="password" :tab="t('views.login.tabUsernamePassword')">
                        <n-form :show-label="false">
                            <n-form-item>
                                <n-input
                                    v-model:value="username"
                                    :placeholder="t('views.login.usernamePlaceholder')"
                                    clearable
                                    :disabled="authStore.isLoading"
                                    @keyup.enter="handlePasswordLogin"
                                    data-testid="username-input"
                                />
                            </n-form-item>
                            <n-form-item>
                                <n-input
                                    v-model:value="password"
                                    :placeholder="t('views.login.passwordPlaceholder')"
                                    type="password"
                                    show-password-on="click"
                                    :disabled="authStore.isLoading"
                                    @keyup.enter="handlePasswordLogin"
                                    data-testid="password-input"
                                />
                            </n-form-item>
                            <n-button
                                type="primary"
                                block
                                :loading="authStore.isLoading"
                                :disabled="authStore.isLoading || !username.trim() || !password"
                                @click="handlePasswordLogin"
                                data-testid="password-login-button"
                            >
                                {{ t('views.login.login') }}
                            </n-button>
                        </n-form>
                    </n-tab-pane>
                </n-tabs>

                <n-text depth="3" class="hint">{{ t('views.login.hint') }}</n-text>
            </n-space>
        </n-card>
    </div>
</template>

<script setup lang="ts">
import { onMounted, ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import { useAuthStore } from '../stores/auth';
import { useI18n } from 'vue-i18n';
import { useTheme } from '../composables/useTheme';
import { useLocale } from '../composables/useLocale';
import {
    NButton,
    NCard,
    NForm,
    NFormItem,
    NIcon,
    NInput,
    NSpace,
    NTabPane,
    NTabs,
    NText,
    NDropdown,
    useMessage,
} from 'naive-ui';

const router = useRouter();
const authStore = useAuthStore();
const message = useMessage();
const { t } = useI18n();
const { isDark, toggleTheme } = useTheme();
const { setLocale } = useLocale();

const langOptions = computed(() => [
    { label: t('common.language.zh'), key: 'zh-CN' },
    { label: t('common.language.en'), key: 'en-US' }
]);

const handleLangSelect = (key: string) => {
    setLocale(key);
};

const mode = ref<'token' | 'password'>('token');
const serverToken = ref('');
const username = ref('');
const password = ref('');

const normalizeErrorMessage = (e: unknown) => {
    if (e instanceof Error && e.message) return e.message;
    return t('views.login.failed');
};

const handleTokenLogin = async () => {
    const token = serverToken.value.trim();
    if (!token) return;

    try {
        await authStore.loginWithToken(token);
        message.success(t('views.login.success'));
        await router.push('/');
    } catch (e) {
        message.error(normalizeErrorMessage(e));
    }
};

const handlePasswordLogin = async () => {
    const user = username.value.trim();
    if (!user || !password.value) return;

    try {
        await authStore.loginWithPassword(user, password.value);
        message.success(t('views.login.success'));
        await router.push('/');
    } catch (e) {
        message.error(normalizeErrorMessage(e));
    }
};

const handleLogout = async () => {
    try {
        await authStore.logout();
        message.success(t('views.login.logoutSuccess'));
    } catch {
        // logout() is best-effort; still show error to user when it throws unexpectedly.
        message.error(t('views.login.logoutFailed'));
    }
};

onMounted(async () => {
    await authStore.checkLoginStatus();
});
</script>

<style scoped>
.login-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 100vh;
  padding: 20px;
  position: relative;
}

.theme-toggle-wrapper {
  position: absolute;
  top: 20px;
  right: 20px;
}

.login-card {
  width: 100%;
  max-width: 400px;
}

.logged-in {
  padding: 10px 12px;
  border: 1px solid var(--n-border-color, #eaeaea);
  border-radius: 8px;
  background: var(--n-color-modal, #ffffff);
}

.username {
  margin-left: 6px;
  font-weight: 600;
}

.hint {
  text-align: center;
}
</style>
