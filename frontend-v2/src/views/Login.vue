<template>
    <div class="login-container">
        <n-card title="系统登录" class="login-card">
            <n-space vertical size="large">
                <div v-if="authStore.isLoggedIn" class="logged-in">
                    <n-space justify="space-between" align="center">
                        <n-text>
                            已登录为
                            <span class="username">{{ authStore.username || 'unknown' }}</span>
                        </n-text>
                        <n-button
                            type="warning"
                            secondary
                            :loading="authStore.isLoading"
                            :disabled="authStore.isLoading"
                            @click="handleLogout"
                        >
                            退出登录
                        </n-button>
                    </n-space>
                </div>

                <n-tabs v-model:value="mode" type="segment" animated>
                    <n-tab-pane name="token" tab="Server Token">
                        <n-form :show-label="false">
                            <n-form-item>
                                <n-input
                                    v-model:value="serverToken"
                                    placeholder="输入服务器 token（将换取 sessionToken）"
                                    clearable
                                    :disabled="authStore.isLoading"
                                    @keyup.enter="handleTokenLogin"
                                />
                            </n-form-item>
                            <n-button
                                type="primary"
                                block
                                :loading="authStore.isLoading"
                                :disabled="authStore.isLoading || !serverToken.trim()"
                                @click="handleTokenLogin"
                            >
                                登录
                            </n-button>
                        </n-form>
                    </n-tab-pane>

                    <n-tab-pane name="password" tab="Username / Password">
                        <n-form :show-label="false">
                            <n-form-item>
                                <n-input
                                    v-model:value="username"
                                    placeholder="Username"
                                    clearable
                                    :disabled="authStore.isLoading"
                                    @keyup.enter="handlePasswordLogin"
                                />
                            </n-form-item>
                            <n-form-item>
                                <n-input
                                    v-model:value="password"
                                    placeholder="Password"
                                    type="password"
                                    show-password-on="click"
                                    :disabled="authStore.isLoading"
                                    @keyup.enter="handlePasswordLogin"
                                />
                            </n-form-item>
                            <n-button
                                type="primary"
                                block
                                :loading="authStore.isLoading"
                                :disabled="authStore.isLoading || !username.trim() || !password"
                                @click="handlePasswordLogin"
                            >
                                登录
                            </n-button>
                        </n-form>
                    </n-tab-pane>
                </n-tabs>

                <n-text depth="3" class="hint">登录成功后将自动跳转到首页。</n-text>
            </n-space>
        </n-card>
    </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import { useAuthStore } from '../stores/auth';
import {
    NButton,
    NCard,
    NForm,
    NFormItem,
    NInput,
    NSpace,
    NTabPane,
    NTabs,
    NText,
    useMessage,
} from 'naive-ui';

const router = useRouter();
const authStore = useAuthStore();
const message = useMessage();

const mode = ref<'token' | 'password'>('token');
const serverToken = ref('');
const username = ref('');
const password = ref('');

const normalizeErrorMessage = (e: unknown) => {
    if (e instanceof Error && e.message) return e.message;
    return '登录失败';
};

const handleTokenLogin = async () => {
    const token = serverToken.value.trim();
    if (!token) return;

    try {
        await authStore.loginWithToken(token);
        message.success('登录成功');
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
        message.success('登录成功');
        await router.push('/');
    } catch (e) {
        message.error(normalizeErrorMessage(e));
    }
};

const handleLogout = async () => {
    try {
        await authStore.logout();
        message.success('已退出登录');
    } catch {
        // logout() is best-effort; still show error to user when it throws unexpectedly.
        message.error('退出失败');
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
  background-color: #f0f2f5;
  padding: 20px;
}

.login-card {
  width: 100%;
  max-width: 400px;
}

.logged-in {
  padding: 10px 12px;
  border: 1px solid #eaeaea;
  border-radius: 8px;
  background: #ffffff;
}

.username {
  margin-left: 6px;
  font-weight: 600;
}

.hint {
  text-align: center;
}
</style>
