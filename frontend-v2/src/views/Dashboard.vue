<template>
  <div>
    <n-space vertical size="large">
      <!-- Stats -->
      <div class="dashboard-stats">
        <n-grid :x-gap="12" :y-gap="12" cols="2 m:4" responsive="screen">
          <n-grid-item>
            <n-card>
              <n-statistic :label="t('views.dashboard.stats.onlineRooms')" :value="onlineRooms" />
            </n-card>
          </n-grid-item>
          <n-grid-item>
            <n-card>
              <n-statistic :label="t('views.dashboard.stats.todayDanmu')" :value="todayDanmu" />
            </n-card>
          </n-grid-item>
          <n-grid-item>
            <n-card>
              <n-statistic :label="t('views.dashboard.stats.activeBots')" :value="activeBots" />
            </n-card>
          </n-grid-item>
          <n-grid-item>
            <n-card>
              <n-statistic :label="t('views.dashboard.stats.systemUptime')" :value="systemUptime" />
            </n-card>
          </n-grid-item>
        </n-grid>
      </div>

      <!-- Overview -->
        <n-spin :show="loading && isFirstLoad">
          <n-grid :x-gap="12" :y-gap="12" cols="4">
          <n-grid-item>
            <n-card>
              <n-text depth="3" style="font-size: 14px;">{{ t('views.dashboard.totalInstances') }}</n-text>
              <div style="font-size: 24px; font-weight: 500;">{{ overview.total }}</div>
            </n-card>
          </n-grid-item>
          <n-grid-item>
            <n-card>
              <n-text depth="3" style="font-size: 14px;">{{ t('views.dashboard.running') }}</n-text>
              <n-text type="success" style="font-size: 24px; font-weight: 500; display: block;">{{ overview.running }}</n-text>
            </n-card>
          </n-grid-item>
          <n-grid-item>
            <n-card>
              <n-text depth="3" style="font-size: 14px;">{{ t('views.dashboard.stopped') }}</n-text>
              <n-text depth="3" style="font-size: 24px; font-weight: 500; display: block;">{{ overview.stopped }}</n-text>
            </n-card>
          </n-grid-item>
          <n-grid-item>
            <n-card>
              <n-text depth="3" style="font-size: 14px;">{{ t('views.dashboard.error') }}</n-text>
              <n-text type="error" style="font-size: 24px; font-weight: 500; display: block;">{{ overview.error }}</n-text>
            </n-card>
          </n-grid-item>
          <n-grid-item>
            <n-card>
              <n-text depth="3" style="font-size: 14px;">{{ t('views.dashboard.botAccounts') }}</n-text>
              <div style="font-size: 24px; font-weight: 500;">{{ botAccountsTotal }}</div>
              <n-text depth="3" style="margin-top: 6px; font-size: 12px; display: block;">
                {{ t('views.dashboard.bound') }}: {{ botAccountsBound }} / {{ t('views.dashboard.unbound') }}: {{ botAccountsUnbound }}
              </n-text>
            </n-card>
          </n-grid-item>
        </n-grid>
      </n-spin>

      <!-- AI Stats -->
      <n-card :title="t('views.dashboard.aiStats.title')" v-if="aiStats && aiStats.global.total > 0">
        <n-grid :x-gap="12" :y-gap="12" cols="2 m:5">
          <n-grid-item>
            <n-statistic :label="t('views.dashboard.aiStats.totalCalls')" :value="aiStats.global.total" />
          </n-grid-item>
          <n-grid-item>
            <n-statistic :label="t('views.dashboard.aiStats.successCalls')" :value="aiStats.global.success" />
          </n-grid-item>
          <n-grid-item>
            <n-statistic :label="t('views.dashboard.aiStats.fallbacks')" :value="aiStats.global.total - aiStats.global.success - aiStats.global.errors" />
          </n-grid-item>
          <n-grid-item>
            <n-statistic :label="t('views.dashboard.aiStats.avgLatency')" :value="aiStats.global.avgLatencyMs + 'ms'" />
          </n-grid-item>
          <n-grid-item>
            <n-statistic :label="t('views.dashboard.aiStats.tokens')" :value="aiStats.global.tokens" />
          </n-grid-item>
        </n-grid>
      </n-card>

      <!-- Instances -->
      <n-card :title="t('views.dashboard.instanceStatus')">
        <template #header-extra>
          <n-space>
            <n-select
              v-model:value="refreshInterval"
              :options="refreshOptions"
              size="small"
              style="width: 160px"
              :placeholder="t('views.dashboard.refreshInterval')"
              data-testid="dashboard-refresh-interval-select"
            />
            <n-button size="small" @click="handleManualRefresh" :loading="loading" data-testid="dashboard-refresh-btn">
              {{ t('views.dashboard.refresh') }}
            </n-button>
            <n-button size="small" type="primary" @click="goToInstances" data-testid="dashboard-manage-instances-btn">
              {{ t('views.dashboard.manageInstances') }}
            </n-button>
          </n-space>
        </template>
        
        <n-data-table
          :columns="columns"
          :data="instances"
          :loading="loading && isFirstLoad"
          :pagination="pagination"
          size="small"
          :row-key="row => row.roomId"
        />
      </n-card>
    </n-space>
    <OnboardingGuide />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch, h, computed } from 'vue';
import { useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { 
  NSpace, NGrid, NGridItem, NCard, NButton, 
  NSelect, NDataTable, NTag, NSpin, NText, NStatistic, type DataTableColumns 
} from 'naive-ui';
import { getMonitorOverview, getMonitorInstances, type MonitorOverview } from '../api/monitor';
import type { InstanceStatus } from '../api/instances';
import { listBotAccounts } from '../api/botAccounts';
import { getSystemInfo, type SystemInfo } from '../api/system';
import { getAIStats, type AIStatsResponse } from '../api/aiStats';
import type { BotAccount } from '../api/types';
import OnboardingGuide from '../components/OnboardingGuide.vue';

const router = useRouter();
const { t } = useI18n();

// State
const overview = ref<MonitorOverview>({ total: 0, running: 0, stopped: 0, error: 0 });
const instances = ref<InstanceStatus[]>([]);
const botAccounts = ref<BotAccount[]>([]);
const systemInfo = ref<SystemInfo | null>(null);
const aiStats = ref<AIStatsResponse | null>(null);
const loading = ref(false);
const isFirstLoad = ref(true);
const refreshInterval = ref(0); // 0 = Off
const timerId = ref<number | null>(null);

const formatDuration = (seconds: number) => {
  if (!Number.isFinite(seconds) || seconds <= 0) return '0s';
  const s = Math.floor(seconds);
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  const r = s % 60;
  if (d > 0) return `${d}d ${h}h ${m}m ${r}s`;
  if (h > 0) return `${h}h ${m}m ${r}s`;
  if (m > 0) return `${m}m ${r}s`;
  return `${r}s`;
};

const onlineRooms = computed(() => {
  if (loading.value && isFirstLoad.value) return '--';
  return instances.value.filter(i => i.state === 'running').length.toString();
});

const todayDanmu = computed(() => '--');

const activeBots = computed(() => {
  if (loading.value && isFirstLoad.value) return '--';
  const bots = new Set<string>();
  instances.value.forEach(i => {
    if (i.state === 'running' && i.botAccountId) {
      bots.add(i.botAccountId);
    }
  });
  return bots.size.toString();
});

const systemUptime = computed(() => {
  if (!systemInfo.value) return '--';
  return formatDuration(systemInfo.value.uptime);
});

const botAccountById = computed(() => {
  return new Map((botAccounts.value ?? []).map((b) => [b.id, b] as const));
});

const botAccountsTotal = computed(() => (botAccounts.value ?? []).length);
const botAccountsBound = computed(() => (botAccounts.value ?? []).filter((b) => b.cookieStatus === 'bound').length);
const botAccountsUnbound = computed(() => (botAccounts.value ?? []).filter((b) => b.cookieStatus === 'unbound').length);

const refreshOptions = computed(() => [
  { label: t('views.dashboard.autoRefreshOff'), value: 0 },
  { label: t('views.dashboard.autoRefresh2s'), value: 2000 },
  { label: t('views.dashboard.autoRefresh5s'), value: 5000 },
  { label: t('views.dashboard.autoRefresh10s'), value: 10000 },
]);

const pagination = { pageSize: 10 };

// Columns
const columns = computed<DataTableColumns<InstanceStatus>>(() => [
  { 
    title: t('views.dashboard.roomId'), 
    key: 'roomId',
    width: 120,
    sorter: (row1, row2) => row1.roomId - row2.roomId
  },
  { 
    title: t('views.dashboard.alias'), 
    key: 'alias',
    render(row) {
        return row.alias || '-'
    }
  },
  {
    title: t('views.dashboard.bot'),
    key: 'botAccountId',
    width: 160,
    render(row) {
      if (!row.botAccountId) return '-';
      const bot = botAccountById.value.get(row.botAccountId);
      return bot?.alias || row.botAccountId;
    }
  },
  { 
    title: t('views.dashboard.enabled'), 
    key: 'enabled',
    width: 100,
    render(row) {
      return h(
        NTag,
        { type: row.enabled ? 'success' : 'default', bordered: false, size: 'small' },
        { default: () => (row.enabled ? t('views.dashboard.yes') : t('views.dashboard.no')) }
      );
    }
  },
  { 
    title: t('views.dashboard.state'), 
    key: 'state',
    width: 120,
    render(row) {
      let type: 'default' | 'success' | 'warning' | 'error' | 'info' = 'default';
      if (row.state === 'running') type = 'success';
      else if (row.state === 'starting') type = 'info';
      else if (row.state === 'stopped') type = 'default';
      else if (row.state === 'failed') type = 'error';
      else if (row.state === 'backoff') type = 'warning';
      
      return h(
        NTag,
        { type, bordered: false, size: 'small' },
        { default: () => row.state.toUpperCase() }
      );
    }
  },
  {
      title: t('views.dashboard.lastError'),
      key: 'lastError',
      ellipsis: {
          tooltip: true
      },
      render(row) {
          return row.lastError || '-'
      }
  }
]);

// Logic
const fetchData = async () => {
  loading.value = true;
  try {
    const [overviewRes, instancesRes, botAccountsRes, systemRes, aiStatsRes] = await Promise.all([
      getMonitorOverview().catch((error) => {
        console.error('Failed to fetch monitor overview', error);
        return null;
      }),
      getMonitorInstances().catch((error) => {
        console.error('Failed to fetch monitor instances', error);
        return null;
      }),
      listBotAccounts().catch((error) => {
        console.error('Failed to fetch bot accounts', error);
        return null;
      }),
      getSystemInfo().catch((error) => {
        console.error('Failed to fetch system info', error);
        return null;
      }),
      getAIStats().catch((error) => {
        console.error('Failed to fetch AI stats', error);
        return null;
      }),
    ]);
    
    if (overviewRes && overviewRes.code && overviewRes.data) {
        overview.value = overviewRes.data;
    }
    
    if (instancesRes && instancesRes.code && instancesRes.data) {
        instances.value = instancesRes.data;
    }

    if (botAccountsRes && botAccountsRes.code && botAccountsRes.data) {
      botAccounts.value = botAccountsRes.data;
    }

    if (systemRes && systemRes.code && systemRes.data) {
      systemInfo.value = systemRes.data;
    }

    if (aiStatsRes && aiStatsRes.code && aiStatsRes.data) {
      aiStats.value = aiStatsRes.data;
    }

  } catch (error) {
    console.error('Failed to fetch monitor data', error);
  } finally {
    loading.value = false;
    isFirstLoad.value = false;
  }
};

const handleManualRefresh = () => {
    isFirstLoad.value = true; // force loading spinner for manual refresh
    fetchData();
}

const startTimer = () => {
  if (timerId.value) clearInterval(timerId.value);
  if (refreshInterval.value > 0) {
    timerId.value = window.setInterval(fetchData, refreshInterval.value);
  }
};

const stopTimer = () => {
  if (timerId.value) {
    clearInterval(timerId.value);
    timerId.value = null;
  }
};

const goToInstances = () => {
  router.push({ name: 'Instances' });
};

watch(refreshInterval, () => {
  stopTimer();
  startTimer();
});

onMounted(() => {
  fetchData();
});

onUnmounted(() => {
  stopTimer();
});
</script>
