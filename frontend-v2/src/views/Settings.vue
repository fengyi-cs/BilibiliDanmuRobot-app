<template>
  <div class="settings-page">
    <n-card :title="t('views.settings.title')" size="small">
      <template #header-extra>
        <n-space>
          <n-button size="small" @click="handleResetOnboarding" data-testid="reset-onboarding">
            {{ t('views.settings.resetOnboarding') }}
          </n-button>
          <n-button size="small" @click="handleRefresh" :disabled="loading || saving" data-testid="settings-refresh-btn">
            {{ t('views.settings.refresh') }}
          </n-button>
          <n-button size="small" @click="handleImport" :disabled="loading || saving" data-testid="settings-import-btn">
            {{ t('views.settings.import') }}
          </n-button>
          <n-button size="small" @click="handleExport" :disabled="loading || saving" data-testid="settings-export-btn">
            {{ t('views.settings.export') }}
          </n-button>
          <n-button size="small" @click="showHistory = true" :disabled="loading || saving" data-testid="settings-history-btn">
            {{ t('views.settings.history') }}
          </n-button>
          <n-button
            size="small"
            type="warning"
            @click="handleValidate"
            :disabled="!!jsonError || loading || saving"
            data-testid="settings-validate-btn"
          >
            {{ t('views.settings.validate') }}
          </n-button>
          <n-button
            size="small"
            type="primary"
            @click="handleSave"
            :loading="saving"
            :disabled="!!jsonError || loading"
            data-testid="settings-save-btn"
          >
            {{ t('views.settings.save') }}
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
      :title="t('views.settings.history')"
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
import { useI18n } from 'vue-i18n';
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

import { useRouter } from 'vue-router';
import { useOnboarding } from '../composables/useOnboarding';

const message = useMessage();
const dialog = useDialog();
const { t } = useI18n();
const router = useRouter();
const { resetOnboarding } = useOnboarding();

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
    return e?.message || t('views.settings.invalidJSON');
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
      message.error(res.msg || t('views.settings.failedLoadDefaultConfig'));
    }
  } catch {
    message.error(t('views.settings.errorLoadingConfig'));
  } finally {
    loading.value = false;
  }
};

const handleResetOnboarding = () => {
  resetOnboarding();
  router.push({ name: 'Dashboard' });
};

const handleRefresh = () => {
  if (!isDirty.value) {
    loadDefaultConfig();
    return;
  }

  dialog.warning({
    title: t('views.settings.discardChanges'),
    content: t('views.settings.discardChangesDesc'),
    positiveText: t('views.settings.refresh'),
    negativeText: t('views.settings.cancel'),
    onPositiveClick: () => loadDefaultConfig(),
  });
};

const parseEditorJson = (): ConfigData | null => {
  if (jsonError.value) {
    message.error(t('views.settings.invalidJSONError', { error: jsonError.value }));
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
      message.success(t('views.settings.validationPassed'));
    } else {
      message.error(res.msg || t('views.settings.validationFailed'));
    }
  } catch {
    message.error(t('views.settings.errorValidating'));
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
      message.success(t('views.settings.configSaved'));
    } else {
      message.error(res.msg || t('views.settings.saveFailed'));
    }
  } catch {
    message.error(t('views.settings.errorSaving'));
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
      message.success(t('views.settings.configImported'));
    } catch {
      message.error(t('views.settings.invalidJSONFile'));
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
      message.error(res.msg || t('views.settings.failedLoadHistory'));
    }
  } catch {
    message.error(t('views.settings.failedLoadHistory'));
  } finally {
    historyLoading.value = false;
  }
};

const handleRollback = (item: HistoryItem) => {
  dialog.warning({
    title: t('views.settings.confirmRollback'),
    content: t('views.settings.confirmRollbackDesc', { name: item.name }),
    positiveText: t('views.settings.rollback'),
    negativeText: t('views.settings.cancel'),
    onPositiveClick: async () => {
      try {
        const res = await rollbackDefaultConfig(item.name);
        if (res.code) {
          message.success(t('views.settings.rollbackSuccess'));
          showHistory.value = false;
          await loadDefaultConfig();
        } else {
          message.error(res.msg || t('views.settings.rollbackFailed'));
        }
      } catch {
        message.error(t('views.settings.errorRollback'));
      }
    },
  });
};

const historyColumns = [
  { title: () => t('views.settings.colName'), key: 'name' },
  {
    title: () => t('views.settings.colTime'),
    key: 'time',
    render(row: HistoryItem) {
      return new Date(row.time).toLocaleString();
    },
  },
  {
    title: () => t('views.settings.colAction'),
    key: 'action',
    render(row: HistoryItem) {
      return h(
        NButton,
        {
          size: 'small',
          onClick: () => handleRollback(row),
          'data-testid': 'settings-rollback-btn'
        },
        { default: () => t('views.settings.rollback') },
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
