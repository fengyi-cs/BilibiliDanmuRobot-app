<template>
  <div class="instance-detail-page">
    <div v-if="invalidRoomId" class="error-container">
      <n-result status="404" :title="t('views.instanceDetail.invalidRoomId')" :description="t('views.instanceDetail.invalidRoomIdDesc')">
        <template #footer>
          <n-button @click="router.back()" data-testid="instance-detail-go-back-btn">{{ t('views.instanceDetail.goBack') }}</n-button>
        </template>
      </n-result>
    </div>

    <template v-else>
      <!-- Bindings: reference-assembly (AI persona + behavior profile) -->
      <n-card :title="t('views.instanceDetail.bindingsTitle')" size="small" class="bindings-card">
        <template #header-extra>
          <n-button
            size="small"
            type="primary"
            :loading="savingBindings"
            @click="handleSaveBindings"
            data-testid="instance-detail-save-bindings-btn"
          >
            {{ t('views.instanceDetail.saveBindings') }}
          </n-button>
        </template>

        <n-form label-placement="left" label-width="auto" class="bindings-form">
          <n-grid :cols="2" :x-gap="24">
            <n-grid-item>
              <n-form-item :label="t('views.instanceDetail.aiTemplate')">
                <n-select
                  v-model:value="aiTemplateId"
                  :options="aiTemplateOptions"
                  :loading="aiTemplatesLoading"
                  clearable
                  style="min-width: 280px"
                  data-testid="instance-detail-ai-template"
                />
              </n-form-item>
            </n-grid-item>
            <n-grid-item>
              <n-form-item :label="t('views.instanceDetail.behaviorProfile')">
                <n-select
                  v-model:value="behaviorProfileId"
                  :options="behaviorProfileOptions"
                  :loading="behaviorProfilesLoading"
                  clearable
                  style="min-width: 280px"
                  data-testid="instance-detail-behavior-profile"
                />
              </n-form-item>
            </n-grid-item>
          </n-grid>
          <n-text depth="3" style="font-size: 12px">
            {{ t('views.instanceDetail.bindingsHint') }}
          </n-text>
        </n-form>
      </n-card>

      <!-- Room-specific config (raw JSON for advanced room overrides) -->
      <n-card :title="t('views.instanceDetail.title', { roomId })" size="small" class="config-card">
        <template #header-extra>
          <n-space>
            <n-button size="small" @click="handleRefresh" :disabled="loading || saving" data-testid="instance-detail-refresh-btn">
              {{ t('views.instanceDetail.refresh') }}
            </n-button>
            <n-button size="small" @click="handleImport" :disabled="loading || saving" data-testid="instance-detail-import-btn">
              {{ t('views.instanceDetail.import') }}
            </n-button>
            <n-button size="small" @click="handleExport" :disabled="loading || saving" data-testid="instance-detail-export-btn">
              {{ t('views.instanceDetail.export') }}
            </n-button>
            <n-button size="small" @click="showHistory = true" :disabled="loading || saving" data-testid="instance-detail-history-btn">
              {{ t('views.instanceDetail.history') }}
            </n-button>
            <n-button
              size="small"
              type="warning"
              @click="handleValidate"
              :disabled="!!jsonError || loading || saving"
              data-testid="instance-detail-validate-btn"
            >
              {{ t('views.instanceDetail.validate') }}
            </n-button>
            <n-button
              size="small"
              type="primary"
              @click="handleSave"
              :loading="saving"
              :disabled="!!jsonError || loading"
              data-testid="instance-detail-save-btn"
            >
              {{ t('views.instanceDetail.save') }}
            </n-button>
          </n-space>
        </template>

        <n-spin :show="loading">
          <n-alert type="info" :show-icon="true" style="margin-bottom: 12px">
            {{ t('views.instanceDetail.roomConfigHint') }}
          </n-alert>
          <config-editor v-model="configJson" />
        </n-spin>
      </n-card>
    </template>

    <n-modal
      v-model:show="showHistory"
      preset="card"
      :title="t('views.instanceDetail.historyTitle')"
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
import { useRoute, useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import {
  NAlert,
  NButton,
  NCard,
  NDataTable,
  NModal,
  NResult,
  NSpace,
  NSpin,
  useDialog,
  useMessage,
  NForm,
  NFormItem,
  NSelect,
  NGrid,
  NGridItem,
  NText,
} from 'naive-ui';

import ConfigEditor from '../components/ConfigEditor.vue';

import {
  getInstanceConfig,
  getInstanceHistory,
  rollbackInstanceConfig,
  updateInstanceConfig,
  validateInstanceConfig,
  type ConfigData,
  type HistoryItem,
} from '../api/configs';
import { getInstances, updateInstance, type InstanceForm } from '../api/instances';
import { listAITemplates } from '../api/aiTemplates';
import { useBehaviorProfilesStore } from '../stores/behaviorProfiles';

const route = useRoute();
const router = useRouter();
const message = useMessage();
const dialog = useDialog();
const { t } = useI18n();

const roomId = Number(route.params.roomId);
const invalidRoomId = isNaN(roomId) || roomId <= 0;

const configJson = ref('');
const lastLoadedJson = ref('');
const loading = ref(false);
const saving = ref(false);
const fileInput = ref<HTMLInputElement | null>(null);

// Bindings (sourced from instance index, NOT the config yaml)
const aiTemplateId = ref<number>(0);
const behaviorProfileId = ref<number>(0);
const savingBindings = ref(false);
const aiTemplates = ref<{ id: number; name: string; provider: string }[]>([]);
const aiTemplatesLoading = ref(false);
// Snapshot of the current instance entry, used to preserve other fields on save.
const currentInstance = ref<InstanceForm | null>(null);

const behaviorProfilesStore = useBehaviorProfilesStore();
const behaviorProfilesLoading = computed(() => behaviorProfilesStore.loading);

const aiTemplateOptions = computed(() => [
  { label: t('views.instanceDetail.noAiTemplate'), value: 0 },
  ...aiTemplates.value.map((tpl) => ({
    label: `${tpl.name} (${tpl.provider})`,
    value: tpl.id,
  })),
]);

const behaviorProfileOptions = computed(() => [
  { label: t('views.instanceDetail.noBehaviorProfile'), value: 0 },
  ...behaviorProfilesStore.items.map((p) => ({
    label: p.name,
    value: p.id,
  })),
]);

// History state
const showHistory = ref(false);
const historyData = ref<HistoryItem[]>([]);
const historyLoading = ref(false);

const jsonError = computed<string | null>(() => {
  try {
    JSON.parse(configJson.value);
    return null;
  } catch (e) {
    return e instanceof Error ? e.message : t('views.instanceDetail.invalidJson', { error: 'unknown' });
  }
});

const isDirty = computed(() => configJson.value !== lastLoadedJson.value);

const loadConfig = async () => {
  if (invalidRoomId) return;

  loading.value = true;
  try {
    const res = await getInstanceConfig(roomId);
    if (res.code && res.data) {
      const next = JSON.stringify(res.data, null, 2);
      configJson.value = next;
      lastLoadedJson.value = next;
    } else {
      message.error(res.msg || t('views.instanceDetail.failedLoadConfig'));
    }
  } catch {
    message.error(t('views.instanceDetail.errorLoadingConfig'));
  } finally {
    loading.value = false;
  }
};

const handleRefresh = () => {
  if (!isDirty.value) {
    loadConfig();
    return;
  }

  dialog.warning({
    title: t('views.instanceDetail.discardChanges'),
    content: t('views.instanceDetail.discardChangesDesc'),
    positiveText: t('views.instanceDetail.refresh'),
    negativeText: t('views.instances.cancel'),
    onPositiveClick: () => loadConfig(),
  });
};

const parseEditorJson = (): ConfigData | null => {
  if (jsonError.value) {
    message.error(t('views.instanceDetail.invalidJson', { error: jsonError.value }));
    return null;
  }
  return JSON.parse(configJson.value) as ConfigData;
};

const handleValidate = async () => {
  const config = parseEditorJson();
  if (!config) return;

  try {
    const res = await validateInstanceConfig(roomId, config);
    if (res.code) {
      message.success(t('views.instanceDetail.validationPassed'));
    } else {
      message.error(res.msg || t('views.instanceDetail.validationFailed'));
    }
  } catch {
    message.error(t('views.instanceDetail.errorValidating'));
  }
};

const handleSave = async () => {
  const config = parseEditorJson();
  if (!config) return;

  saving.value = true;
  try {
    const res = await updateInstanceConfig(roomId, config);
    if (res.code) {
      const normalized = JSON.stringify(config, null, 2);
      configJson.value = normalized;
      lastLoadedJson.value = normalized;
      message.success(t('views.instanceDetail.configSaved'));
    } else {
      message.error(res.msg || t('views.instanceDetail.saveFailed'));
    }
  } catch {
    message.error(t('views.instanceDetail.errorSaving'));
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
      message.success(t('views.instanceDetail.configImported'));
    } catch {
      message.error(t('views.instanceDetail.invalidJsonFile'));
    }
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
  a.download = `config_room_${roomId}.json`;
  a.click();
  URL.revokeObjectURL(url);
};

// History Logic
const loadHistory = async () => {
  historyLoading.value = true;
  try {
    const res = await getInstanceHistory(roomId);
    if (res.code && res.data) {
      historyData.value = res.data;
    } else {
      message.error(res.msg || t('views.instanceDetail.failedLoadHistory'));
    }
  } catch {
    message.error(t('views.instanceDetail.failedLoadHistory'));
  } finally {
    historyLoading.value = false;
  }
};

const handleRollback = (item: HistoryItem) => {
  dialog.warning({
    title: t('views.instanceDetail.confirmRollback'),
    content: t('views.instanceDetail.confirmRollbackDesc', { name: item.name }),
    positiveText: t('views.instanceDetail.rollback'),
    negativeText: t('views.instances.cancel'),
    onPositiveClick: async () => {
      try {
        const res = await rollbackInstanceConfig(roomId, item.name);
        if (res.code) {
          message.success(t('views.instanceDetail.rollbackSuccess'));
          showHistory.value = false;
          await loadConfig();
        } else {
          message.error(res.msg || t('views.instanceDetail.rollbackFailed'));
        }
      } catch {
        message.error(t('views.instanceDetail.errorRollback'));
      }
    },
  });
};

const historyColumns = computed(() => [
  { title: t('views.instanceDetail.historyName'), key: 'name' },
  {
    title: t('views.instanceDetail.historyTime'),
    key: 'time',
    render(row: HistoryItem) {
      return new Date(row.time).toLocaleString();
    },
  },
  {
    title: t('views.instanceDetail.historyAction'),
    key: 'action',
    render(row: HistoryItem) {
      return h(
        NButton,
        {
          size: 'small',
          onClick: () => handleRollback(row),
        },
        { default: () => t('views.instanceDetail.rollback') },
      );
    },
  },
]);

watch(showHistory, (val) => {
  if (val) loadHistory();
});

const loadAITemplates = async () => {
  aiTemplatesLoading.value = true;
  try {
    const res = await listAITemplates();
    if (res && res.code && Array.isArray(res.data)) {
      aiTemplates.value = res.data;
    }
  } catch (e) {
    console.error('Failed to load AI templates', e);
  } finally {
    aiTemplatesLoading.value = false;
  }
};

const loadBehaviorProfiles = async () => {
  try {
    await behaviorProfilesStore.fetch();
  } catch (e) {
    console.error('Failed to load behavior profiles', e);
  }
};

const loadInstanceBindings = async () => {
  if (invalidRoomId) return;
  try {
    const res = await getInstances();
    if (res && res.code && Array.isArray(res.data)) {
      const inst = res.data.find((i) => i.roomId === roomId);
      if (inst) {
        aiTemplateId.value = inst.aiTemplateId ?? 0;
        behaviorProfileId.value = inst.behaviorProfileId ?? 0;
        currentInstance.value = {
          roomId: inst.roomId,
          alias: inst.alias ?? '',
          enabled: inst.enabled,
          botAccountId: inst.botAccountId,
          aiTemplateId: inst.aiTemplateId ?? 0,
          behaviorProfileId: inst.behaviorProfileId ?? 0,
        };
      }
    }
  } catch (e) {
    console.error('Failed to load instance bindings', e);
  }
};

const handleSaveBindings = async () => {
  if (!currentInstance.value) {
    message.error(t('views.instanceDetail.bindingsSaveFailed'));
    return;
  }
  savingBindings.value = true;
  try {
    const payload: InstanceForm = {
      ...currentInstance.value,
      aiTemplateId: aiTemplateId.value || 0,
      behaviorProfileId: behaviorProfileId.value || 0,
    };
    const res = await updateInstance(payload);
    if (res && res.code) {
      currentInstance.value = payload;
      message.success(t('views.instanceDetail.bindingsSaved'));
    } else {
      message.error(res?.msg || t('views.instanceDetail.bindingsSaveFailed'));
    }
  } catch {
    message.error(t('views.instanceDetail.bindingsSaveFailed'));
  } finally {
    savingBindings.value = false;
  }
};

onMounted(() => {
  loadConfig();
  loadAITemplates();
  loadBehaviorProfiles();
  loadInstanceBindings();
});
</script>

<style scoped>
.instance-detail-page {
  padding: 12px;
}
.error-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 400px;
}
.bindings-card {
  margin-bottom: 12px;
}
.bindings-form {
  max-width: 900px;
}
</style>
