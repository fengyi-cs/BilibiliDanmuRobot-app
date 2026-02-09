<template>
  <div class="settings-page">
    <n-card title="Default Configuration" size="small">
      <template #header-extra>
        <n-space>
          <n-button size="small" @click="handleRefresh" :disabled="loading || saving">
            Refresh
          </n-button>
          <n-button size="small" @click="handleImport" :disabled="loading || saving">
            Import
          </n-button>
          <n-button size="small" @click="handleExport" :disabled="loading || saving">
            Export
          </n-button>
          <n-button size="small" @click="showHistory = true" :disabled="loading || saving">
            History
          </n-button>
          <n-button
            size="small"
            type="warning"
            @click="handleValidate"
            :disabled="!!jsonError || loading || saving"
          >
            Validate
          </n-button>
          <n-button
            size="small"
            type="primary"
            @click="handleSave"
            :loading="saving"
            :disabled="!!jsonError || loading"
          >
            Save
          </n-button>
        </n-space>
      </template>

      <n-spin :show="loading">
        <config-editor v-model="configJson" />
      </n-spin>
    </n-card>

    <n-modal
      v-model:show="showHistory"
      preset="card"
      title="History"
      style="width: 600px; max-width: 90vw"
    >
      <n-data-table
        :columns="historyColumns"
        :data="historyData"
        :loading="historyLoading"
        :row-key="(row: HistoryItem) => row.name"
      />
    </n-modal>

    <!-- Hidden file input for import -->
    <input
      type="file"
      ref="fileInput"
      style="display: none"
      accept=".json"
      @change="onFileSelected"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, h, onMounted, ref, watch } from 'vue';
import {
  NButton,
  NCard,
  NDataTable,
  NModal,
  NSpace,
  NSpin,
  useDialog,
  useMessage,
} from 'naive-ui';

import ConfigEditor from '../components/ConfigEditor.vue';
import {
  getDefaultConfig,
  getDefaultHistory,
  rollbackDefaultConfig,
  updateDefaultConfig,
  validateDefaultConfig,
  type ConfigData,
  type HistoryItem,
} from '../api/configs';

const message = useMessage();
const dialog = useDialog();

const configJson = ref('');
const lastLoadedJson = ref('');
const loading = ref(false);
const saving = ref(false);
const fileInput = ref<HTMLInputElement | null>(null);

// History state
const showHistory = ref(false);
const historyData = ref<HistoryItem[]>([]);
const historyLoading = ref(false);

const jsonError = computed<string | null>(() => {
  try {
    JSON.parse(configJson.value);
    return null;
  } catch (e: any) {
    return e?.message || 'Invalid JSON';
  }
});

const isDirty = computed(() => configJson.value !== lastLoadedJson.value);

const loadDefaultConfig = async () => {
  loading.value = true;
  try {
    const res = await getDefaultConfig();
    if (res.code && res.data) {
      const next = JSON.stringify(res.data, null, 2);
      configJson.value = next;
      lastLoadedJson.value = next;
    } else {
      message.error(res.msg || 'Failed to load default config');
    }
  } catch {
    message.error('Error loading default config');
  } finally {
    loading.value = false;
  }
};

const handleRefresh = () => {
  if (!isDirty.value) {
    loadDefaultConfig();
    return;
  }

  dialog.warning({
    title: 'Discard changes?',
    content: 'You have unsaved changes. Refresh will discard them.',
    positiveText: 'Refresh',
    negativeText: 'Cancel',
    onPositiveClick: () => loadDefaultConfig(),
  });
};

const parseEditorJson = (): ConfigData | null => {
  if (jsonError.value) {
    message.error(`Invalid JSON: ${jsonError.value}`);
    return null;
  }

  // jsonError already checked, so parse should succeed.
  return JSON.parse(configJson.value) as ConfigData;
};

const handleValidate = async () => {
  const config = parseEditorJson();
  if (!config) return;

  try {
    const res = await validateDefaultConfig(config);
    if (res.code) {
      message.success('Validation passed');
    } else {
      message.error(res.msg || 'Validation failed');
    }
  } catch {
    message.error('Error validating config');
  }
};

const handleSave = async () => {
  const config = parseEditorJson();
  if (!config) return;

  saving.value = true;
  try {
    const res = await updateDefaultConfig(config);
    if (res.code) {
      const normalized = JSON.stringify(config, null, 2);
      configJson.value = normalized;
      lastLoadedJson.value = normalized;
      message.success('Configuration saved');
    } else {
      message.error(res.msg || 'Save failed');
    }
  } catch {
    message.error('Error saving config');
  } finally {
    saving.value = false;
  }
};

const handleImport = () => {
  fileInput.value?.click();
};

const onFileSelected = (event: Event) => {
  const target = event.target as HTMLInputElement;
  const file = target.files?.[0];
  if (!file) return;

  const reader = new FileReader();
  reader.onload = (e) => {
    try {
      const raw = (e.target?.result as string) ?? '';
      const content = raw.replace(/^\uFEFF/, '');
      const parsed = JSON.parse(content);
      configJson.value = JSON.stringify(parsed, null, 2);
      message.success('Config imported');
    } catch {
      message.error('Invalid JSON file');
    }

    // Reset input so selecting the same file again triggers change.
    target.value = '';
  };
  reader.readAsText(file);
};

const handleExport = () => {
  const config = parseEditorJson();
  if (!config) return;

  const normalized = JSON.stringify(config, null, 2);
  const blob = new Blob([normalized], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = 'config_default.json';
  a.click();
  URL.revokeObjectURL(url);
};

// History Logic
const loadHistory = async () => {
  historyLoading.value = true;
  try {
    const res = await getDefaultHistory();
    if (res.code && res.data) {
      historyData.value = res.data;
    } else {
      message.error(res.msg || 'Failed to load history');
    }
  } catch {
    message.error('Failed to load history');
  } finally {
    historyLoading.value = false;
  }
};

const handleRollback = (item: HistoryItem) => {
  dialog.warning({
    title: 'Confirm Rollback',
    content: `Are you sure you want to rollback to ${item.name}? Current unsaved changes will be lost.`,
    positiveText: 'Rollback',
    negativeText: 'Cancel',
    onPositiveClick: async () => {
      try {
        const res = await rollbackDefaultConfig(item.name);
        if (res.code) {
          message.success('Rollback successful');
          showHistory.value = false;
          await loadDefaultConfig();
        } else {
          message.error(res.msg || 'Rollback failed');
        }
      } catch {
        message.error('Error during rollback');
      }
    },
  });
};

const historyColumns = [
  { title: 'Name', key: 'name' },
  {
    title: 'Time',
    key: 'time',
    render(row: HistoryItem) {
      return new Date(row.time).toLocaleString();
    },
  },
  {
    title: 'Action',
    key: 'action',
    render(row: HistoryItem) {
      return h(
        NButton,
        {
          size: 'small',
          onClick: () => handleRollback(row),
        },
        { default: () => 'Rollback' },
      );
    },
  },
];

watch(showHistory, (val) => {
  if (val) loadHistory();
});

onMounted(() => {
  loadDefaultConfig();
});
</script>

<style scoped>
.settings-page {
  padding: 12px;
}
</style>
