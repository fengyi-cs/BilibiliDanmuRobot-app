<template>
  <div class="login-container">
    <n-card title="Bilibili 扫码登录" class="login-card">
      <div class="qr-container">
        <n-spin :show="loading">
          <div v-if="qrUrl" class="qr-wrapper">
            <n-qr-code :value="qrUrl" :size="200" v-if="!isExpired && !isSuccess" />
            <div v-else-if="isExpired" class="expired-overlay">
              <n-text depth="3">二维码已过期</n-text>
              <n-button type="primary" size="small" @click="refreshQrCode" class="refresh-btn">
                刷新二维码
              </n-button>
            </div>
            <div v-else-if="isSuccess" class="success-overlay">
              <n-text type="success" class="success-text">登录成功</n-text>
            </div>
          </div>
          <div v-else class="qr-placeholder">
            <n-text depth="3">获取二维码中...</n-text>
          </div>
        </n-spin>
      </div>
      
      <n-space vertical align="center" class="status-container">
        <n-text :type="statusType">{{ statusText }}</n-text>
        <n-button v-if="authStore.isLoggedIn" @click="handleLogout" type="warning" size="small">
          退出当前账号
        </n-button>
      </n-space>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue';
import { useRouter } from 'vue-router';
import { useAuthStore } from '../stores/auth';
import { getQrCode, pollQrCode, logout } from '../api/auth';
import { NCard, NQrCode, NSpin, NSpace, NText, NButton, useMessage } from 'naive-ui';

const router = useRouter();
const authStore = useAuthStore();
const message = useMessage();

const loading = ref(false);
const qrUrl = ref('');
const qrKey = ref('');
const pollState = ref<'pending' | 'scanning' | 'success' | 'expired' | 'error'>('pending');
const pollTimer = ref<number | null>(null);

const isExpired = computed(() => pollState.value === 'expired');
const isSuccess = computed(() => pollState.value === 'success');

const statusText = computed(() => {
  switch (pollState.value) {
    case 'pending': return '请使用 Bilibili 手机客户端扫码';
    case 'scanning': return '扫描成功，请在手机上确认';
    case 'success': return '登录成功，正在跳转...';
    case 'expired': return '二维码已过期，请刷新';
    case 'error': return '发生错误，请重试';
    default: return '准备中...';
  }
});

const statusType = computed(() => {
  switch (pollState.value) {
    case 'scanning': return 'info';
    case 'success': return 'success';
    case 'expired':
    case 'error': return 'error';
    default: return 'default';
  }
});

const startPolling = () => {
  if (pollTimer.value) clearInterval(pollTimer.value);
  
  pollTimer.value = window.setInterval(async () => {
    if (!qrKey.value || isExpired.value || isSuccess.value) return;

    try {
      const res = await pollQrCode(qrKey.value);
      if (res.code && res.data) {
        pollState.value = res.data.state;
        
        if (res.data.state === 'success') {
          stopPolling();
          authStore.setLoggedIn(true);
          message.success('登录成功');
          setTimeout(() => {
            router.push('/');
          }, 1000);
        } else if (res.data.state === 'expired') {
          stopPolling();
        }
      } else {
        pollState.value = 'error';
        stopPolling();
      }
    } catch (e) {
      console.error('Poll failed', e);
      // Don't stop polling on transient network errors, but maybe count them?
      // For now, simple error handling
    }
  }, 3000);
};

const stopPolling = () => {
  if (pollTimer.value) {
    clearInterval(pollTimer.value);
    pollTimer.value = null;
  }
};

const refreshQrCode = async () => {
  stopPolling();
  loading.value = true;
  pollState.value = 'pending';
  try {
    const res = await getQrCode();
    if (res.code && res.data) {
      qrUrl.value = res.data.url;
      qrKey.value = res.data.key;
      loading.value = false;
      startPolling();
    } else {
      message.error(res.msg || '获取二维码失败');
      loading.value = false;
    }
  } catch (e) {
    console.error('Get QR failed', e);
    message.error('获取二维码失败');
    loading.value = false;
  }
};

const handleLogout = async () => {
  try {
    await logout();
    authStore.setLoggedIn(false);
    message.success('已退出登录');
    refreshQrCode();
  } catch (e) {
    message.error('退出失败');
  }
};

onMounted(async () => {
  // Check if already logged in? 
  // Maybe not strictly necessary if we just want to login again, 
  // but good UX to know.
  await authStore.checkLoginStatus();
  refreshQrCode();
});

onUnmounted(() => {
  stopPolling();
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

.qr-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 220px;
  margin-bottom: 20px;
}

.qr-wrapper {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.qr-placeholder {
  width: 200px;
  height: 200px;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: #f5f5f5;
  border-radius: 4px;
}

.expired-overlay, .success-overlay {
  width: 200px;
  height: 200px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background-color: rgba(255, 255, 255, 0.9);
  border: 1px solid #eee;
  border-radius: 4px;
}

.refresh-btn {
  margin-top: 12px;
}

.success-text {
  font-size: 18px;
  font-weight: bold;
}

.status-container {
  text-align: center;
}
</style>
