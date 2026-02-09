<template>
  <div>
    <n-space vertical size="large">
      <!-- Overview -->
        <n-spin :show="loading && isFirstLoad">
          <n-grid :x-gap="12" :y-gap="12" cols="4">
          <n-grid-item>
            <n-card>
              <div style="font-size: 14px; color: gray;">Total Instances</div>
              <div style="font-size: 24px; font-weight: 500;">{{ overview.total }}</div>
            </n-card>
          </n-grid-item>
          <n-grid-item>
            <n-card>
              <div style="font-size: 14px; color: gray;">Running</div>
              <div style="font-size: 24px; font-weight: 500; color: #18a058;">{{ overview.running }}</div>
            </n-card>
          </n-grid-item>
          <n-grid-item>
            <n-card>
              <div style="font-size: 14px; color: gray;">Stopped</div>
              <div style="font-size: 24px; font-weight: 500; color: #7a7a7a;">{{ overview.stopped }}</div>
            </n-card>
          </n-grid-item>
          <n-grid-item>
            <n-card>
              <div style="font-size: 14px; color: gray;">Error</div>
              <div style="font-size: 24px; font-weight: 500; color: #d03050;">{{ overview.error }}</div>
            </n-card>
          </n-grid-item>
          <n-grid-item>
            <n-card>
              <div style="font-size: 14px; color: gray;">Bot Accounts</div>
              <div style="font-size: 24px; font-weight: 500;">{{ botAccountsTotal }}</div>
              <div style="margin-top: 6px; font-size: 12px; color: gray;">
                Bound: {{ botAccountsBound }} / Unbound: {{ botAccountsUnbound }}
              </div>
            </n-card>
          </n-grid-item>
        </n-grid>
      </n-spin>

      <!-- Instances -->
      <n-card title="Instance Status">
        <template #header-extra>
          <n-space>
            <n-select
              v-model:value="refreshInterval"
              :options="refreshOptions"
              size="small"
              style="width: 160px"
              placeholder="Refresh Interval"
            />
            <n-button size="small" @click="handleManualRefresh" :loading="loading">Refresh</n-button>
            <n-button size="small" type="primary" @click="goToInstances">
              Manage Instances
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
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch, h, computed } from 'vue';
import { useRouter } from 'vue-router';
import { 
  NSpace, NGrid, NGridItem, NCard, NButton, 
  NSelect, NDataTable, NTag, NSpin, type DataTableColumns 
} from 'naive-ui';
import { getMonitorOverview, getMonitorInstances, type MonitorOverview } from '../api/monitor';
import type { InstanceStatus } from '../api/instances';
import { listBotAccounts } from '../api/botAccounts';
import type { BotAccount } from '../api/types';

const router = useRouter();

// State
const overview = ref<MonitorOverview>({ total: 0, running: 0, stopped: 0, error: 0 });
const instances = ref<InstanceStatus[]>([]);
const botAccounts = ref<BotAccount[]>([]);
const loading = ref(false);
const isFirstLoad = ref(true);
const refreshInterval = ref(0); // 0 = Off
const timerId = ref<number | null>(null);

const botAccountById = computed(() => {
  return new Map((botAccounts.value ?? []).map((b) => [b.id, b] as const));
});

const botAccountsTotal = computed(() => (botAccounts.value ?? []).length);
const botAccountsBound = computed(() => (botAccounts.value ?? []).filter((b) => b.cookieStatus === 'bound').length);
const botAccountsUnbound = computed(() => (botAccounts.value ?? []).filter((b) => b.cookieStatus === 'unbound').length);

const refreshOptions = [
  { label: 'Auto Refresh: Off', value: 0 },
  { label: 'Auto Refresh: 2s', value: 2000 },
  { label: 'Auto Refresh: 5s', value: 5000 },
  { label: 'Auto Refresh: 10s', value: 10000 },
];

const pagination = { pageSize: 10 };

// Columns
const columns: DataTableColumns<InstanceStatus> = [
  { 
    title: 'Room ID', 
    key: 'roomId',
    width: 120,
    sorter: (row1, row2) => row1.roomId - row2.roomId
  },
  { 
    title: 'Alias', 
    key: 'alias',
    render(row) {
        return row.alias || '-'
    }
  },
  {
    title: 'Bot',
    key: 'botAccountId',
    width: 160,
    render(row) {
      if (!row.botAccountId) return '-';
      const bot = botAccountById.value.get(row.botAccountId);
      return bot?.alias || row.botAccountId;
    }
  },
  { 
    title: 'Enabled', 
    key: 'enabled',
    width: 100,
    render(row) {
      return h(
        NTag,
        { type: row.enabled ? 'success' : 'default', bordered: false, size: 'small' },
        { default: () => (row.enabled ? 'Yes' : 'No') }
      );
    }
  },
  { 
    title: 'State', 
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
      title: 'Last Error',
      key: 'lastError',
      ellipsis: {
          tooltip: true
      },
      render(row) {
          return row.lastError || '-'
      }
  }
];

// Logic
const fetchData = async () => {
  loading.value = true;
  try {
    const [overviewRes, instancesRes, botAccountsRes] = await Promise.all([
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
