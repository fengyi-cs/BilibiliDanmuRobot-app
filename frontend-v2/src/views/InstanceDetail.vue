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
      <section class="page-hero detail-hero">
        <div>
          <n-button text @click="router.push({ name: 'Instances' })">← {{ t('common.back') }}</n-button>
          <h1>{{ currentInstance?.alias || t('views.instanceDetail.roomFallback', { roomId }) }}</h1>
          <p>{{ t('views.instanceDetail.heroDescription', { roomId }) }}</p>
        </div>
        <n-tag round :bordered="false" :type="instanceEnabled ? 'success' : 'default'">
          {{ instanceEnabled ? t('views.instanceDetail.enabledState') : t('views.instanceDetail.draftState') }}
        </n-tag>
      </section>

      <n-alert
        v-if="runtimeStatus?.runtime"
        :type="runtimeStatus.runtime.phase === 'debug' ? 'warning' : runtimeStatus.runtime.phase === 'live' ? 'success' : 'info'"
        :bordered="false"
        class="runtime-alert"
      >
        <div class="runtime-alert__head">
          <strong>{{ runtimePhaseLabel }}</strong>
          <n-tag v-if="runtimeOverrideEntries.length" size="small" round type="warning" :bordered="false">
            {{ t('views.instanceDetail.runtimeOverrideCount', { count: runtimeOverrideEntries.length }) }}
          </n-tag>
        </div>
        <p>{{ runtimePhaseDescription }}</p>
        <div v-if="runtimeOverrideEntries.length" class="runtime-overrides">
          <span v-for="[key, value] in runtimeOverrideEntries" :key="key">
            {{ runtimeConfigLabel(key) }}:
            {{ value.configured ? t('views.instanceDetail.runtimeOn') : t('views.instanceDetail.runtimeOff') }}
            →
            <strong>{{ value.effective ? t('views.instanceDetail.runtimeOn') : t('views.instanceDetail.runtimeOff') }}</strong>
          </span>
        </div>
      </n-alert>

      <n-alert v-if="runtimeStatus?.configPendingRestart" type="warning" :bordered="false">
        {{ t('views.instanceDetail.configPendingRestart') }}
      </n-alert>

      <n-card :bordered="false" class="assembly-card">
        <template #header>
          <div><h2>{{ t('views.instanceDetail.assemblyTitle') }}</h2><n-text depth="3">{{ t('views.instanceDetail.assemblyDescription') }}</n-text></div>
        </template>
        <template #header-extra>
          <n-space align="center">
            <n-text depth="3">{{ t('views.instanceDetail.includeInLaunch') }}</n-text>
            <n-switch v-model:value="instanceEnabled" :disabled="!botAccountId" />
            <n-button type="primary" :loading="savingBindings" @click="handleSaveBindings" data-testid="instance-detail-save-bindings-btn">
              {{ t('views.instanceDetail.saveBindings') }}
            </n-button>
          </n-space>
        </template>

        <n-alert v-if="!botAccountId" type="warning" :bordered="false" class="binding-warning">
          {{ t('views.instanceDetail.botRequiredWarning') }}
        </n-alert>
        <div class="debug-mode-option">
          <div>
            <strong>{{ t('views.instanceDetail.debugMode') }}</strong>
            <p>{{ t('views.instanceDetail.debugModeHint') }}</p>
          </div>
          <n-switch v-model:value="debugMode" data-testid="instance-detail-debug-mode" />
        </div>
        <n-alert v-if="debugMode" type="warning" :bordered="false" class="binding-warning">
          {{ t('views.instanceDetail.debugModeWarning') }}
        </n-alert>
        <div class="binding-grid">
          <section class="binding-panel">
            <div class="binding-mark binding-mark--bot">Bot</div>
            <div class="binding-panel__copy"><strong>{{ t('views.instanceDetail.botAccount') }}</strong><p>{{ t('views.instanceDetail.botAccountHint') }}</p></div>
            <n-select v-model:value="botAccountId" :options="botAccountOptions" :loading="botAccountsStore.loading" clearable :placeholder="t('views.instanceDetail.noBotAccount')" data-testid="instance-detail-bot-account" />
            <n-button text type="primary" @click="router.push({ name: 'BotAccounts', query: { returnTo: route.fullPath } })">{{ t('views.instanceDetail.manageResource') }} →</n-button>
          </section>
          <section class="binding-panel">
            <div class="binding-mark binding-mark--ai">AI</div>
            <div class="binding-panel__copy"><strong>{{ t('views.instanceDetail.aiTemplate') }}</strong><p>{{ t('views.instanceDetail.aiBindingHint') }}</p></div>
            <n-select v-model:value="aiTemplateId" :options="aiTemplateOptions" :loading="aiTemplatesLoading" data-testid="instance-detail-ai-template" />
            <n-button text type="primary" @click="router.push({ name: 'AITemplates', query: { returnTo: route.fullPath } })">{{ t('views.instanceDetail.manageResource') }} →</n-button>
          </section>
          <section class="binding-panel">
            <div class="binding-mark binding-mark--voice">话</div>
            <div class="binding-panel__copy"><strong>{{ t('views.instanceDetail.behaviorProfile') }}</strong><p>{{ t('views.instanceDetail.behaviorBindingHint') }}</p></div>
            <n-select v-model:value="behaviorProfileId" :options="behaviorProfileOptions" :loading="behaviorProfilesLoading" data-testid="instance-detail-behavior-profile" />
            <n-button text type="primary" @click="router.push({ name: 'BehaviorProfiles', query: { returnTo: route.fullPath } })">{{ t('views.instanceDetail.manageResource') }} →</n-button>
          </section>
        </div>
      </n-card>

      <n-card :bordered="false" class="command-access-card">
        <template #header>
          <div>
            <h2>{{ t('views.instanceDetail.commandAccessTitle') }}</h2>
            <n-text depth="3">{{ t('views.instanceDetail.commandAccessDescription') }}</n-text>
          </div>
        </template>
        <template #header-extra>
          <n-button text type="primary" @click="router.push({ name: 'UserManual', hash: '#live-commands' })">
            {{ t('views.instanceDetail.openCommandManual') }} →
          </n-button>
        </template>
        <n-alert type="info" :bordered="false" class="command-access-hint">
          {{ t('views.instanceDetail.commandAccessHint') }}
        </n-alert>
        <n-form-item
          :label="t('views.instanceDetail.commandAllowedUIDs')"
          :validation-status="commandAllowedUIDError ? 'error' : undefined"
          :feedback="commandAllowedUIDError || t('views.instanceDetail.commandAllowedUIDsHint')"
        >
          <n-dynamic-input
            v-model:value="commandAllowedUIDInputs"
            :on-create="() => ''"
            :placeholder="t('views.instanceDetail.commandAllowedUIDPlaceholder')"
            data-testid="instance-detail-command-allowed-uids"
          />
        </n-form-item>
        <n-space justify="end">
          <n-button
            type="primary"
            :loading="saving"
            :disabled="!!jsonError || !!commandAllowedUIDError || loading"
            @click="handleSave"
            data-testid="instance-detail-save-command-access"
          >
            {{ t('views.instanceDetail.saveCommandAccess') }}
          </n-button>
        </n-space>
      </n-card>

      <n-card :bordered="false" class="advanced-card">
        <n-collapse>
          <n-collapse-item name="advanced-config">
            <template #header><div><h3>{{ t('views.instanceDetail.advancedConfigTitle') }}</h3><n-text depth="3">{{ t('views.instanceDetail.advancedConfigDescription') }}</n-text></div></template>
            <div class="advanced-actions">
              <n-space>
                <n-button size="small" @click="handleRefresh" :disabled="loading || saving" data-testid="instance-detail-refresh-btn">{{ t('views.instanceDetail.refresh') }}</n-button>
                <n-button size="small" @click="handleImport" :disabled="loading || saving" data-testid="instance-detail-import-btn">{{ t('views.instanceDetail.import') }}</n-button>
                <n-button size="small" @click="handleExport" :disabled="loading || saving" data-testid="instance-detail-export-btn">{{ t('views.instanceDetail.export') }}</n-button>
                <n-button size="small" @click="showHistory = true" :disabled="loading || saving" data-testid="instance-detail-history-btn">{{ t('views.instanceDetail.history') }}</n-button>
              </n-space>
              <n-space>
                <n-button size="small" @click="handleValidate" :disabled="!!jsonError || loading || saving" data-testid="instance-detail-validate-btn">{{ t('views.instanceDetail.validate') }}</n-button>
                <n-button size="small" type="primary" @click="handleSave" :loading="saving" :disabled="!!jsonError || loading" data-testid="instance-detail-save-btn">{{ t('views.instanceDetail.save') }}</n-button>
              </n-space>
            </div>
            <n-form label-placement="top" class="important-config-form">
              <n-grid cols="1 s:2 m:4" responsive="screen" :x-gap="16">
                <n-grid-item>
                  <n-form-item :label="t('views.instanceDetail.lotteryEnabled')">
                    <n-switch v-model:value="lotteryEnabled" :disabled="!!jsonError" />
                  </n-form-item>
                </n-grid-item>
                <n-grid-item>
                  <n-form-item :label="t('views.instanceDetail.lotteryUrl')">
                    <n-input v-model:value="lotteryUrl" :disabled="!!jsonError || !lotteryEnabled" />
                  </n-form-item>
                </n-grid-item>
                <n-grid-item>
                  <n-form-item :label="t('views.instanceDetail.logLevel')">
                    <n-select v-model:value="logLevel" :options="logLevelOptions" :disabled="!!jsonError" />
                  </n-form-item>
                </n-grid-item>
                <n-grid-item>
                  <n-form-item :label="t('views.instanceDetail.logKeepDays')">
                    <n-input-number v-model:value="logKeepDays" :min="0" :disabled="!!jsonError" style="width: 100%" />
                    <template #feedback>{{ t('views.instanceDetail.logKeepDaysHint') }}</template>
                  </n-form-item>
                </n-grid-item>
              </n-grid>
            </n-form>
            <n-alert type="info" :bordered="false" class="advanced-hint">{{ t('views.instanceDetail.roomConfigHint') }}</n-alert>
            <n-spin :show="loading"><config-editor v-model="configJson" /></n-spin>
          </n-collapse-item>
        </n-collapse>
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
import { computed, h, onMounted, onUnmounted, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import {
  NAlert,
  NButton,
  NCard,
  NCollapse,
  NCollapseItem,
  NDataTable,
  NDynamicInput,
  NModal,
  NForm,
  NFormItem,
  NGrid,
  NGridItem,
  NInput,
  NInputNumber,
  NResult,
  NSpace,
  NSpin,
  NSwitch,
  useDialog,
  useMessage,
  NSelect,
  NTag,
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
import { getInstances, updateInstance, type InstanceForm, type InstanceStatus } from '../api/instances';
import { listAITemplates } from '../api/aiTemplates';
import { useBehaviorProfilesStore } from '../stores/behaviorProfiles';
import { useBotAccountsStore } from '../stores/botAccounts';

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
const botAccountId = ref<string | null>(null);
const instanceEnabled = ref(false);
const debugMode = ref(false);
const savingBindings = ref(false);
const aiTemplates = ref<{ id: number; name: string; provider: string }[]>([]);
const aiTemplatesLoading = ref(false);
// Snapshot of the current instance entry, used to preserve other fields on save.
const currentInstance = ref<InstanceForm | null>(null);
const runtimeStatus = ref<InstanceStatus | null>(null);
let runtimeTimer: number | null = null;

const runtimeOverrideEntries = computed(() => Object.entries(runtimeStatus.value?.runtime?.overrides ?? {}));
const runtimePhaseLabel = computed(() => {
  const phase = runtimeStatus.value?.runtime?.phase;
  return phase ? t(`views.instanceDetail.runtimePhase.${phase}`) : '';
});
const runtimePhaseDescription = computed(() => {
  const phase = runtimeStatus.value?.runtime?.phase;
  return phase ? t(`views.instanceDetail.runtimePhaseHint.${phase}`) : '';
});
const runtimeConfigLabel = (key: string) => t(`views.instanceDetail.runtimeConfig.${key}`);

const behaviorProfilesStore = useBehaviorProfilesStore();
const botAccountsStore = useBotAccountsStore();
const behaviorProfilesLoading = computed(() => behaviorProfilesStore.loading);
const botAccountOptions = computed(() => botAccountsStore.items.map((account) => ({
  label: account.alias + (account.biliUsername ? ` (${account.biliUsername})` : ''),
  value: account.id,
})));
watch(botAccountId, (value) => {
  if (!value) instanceEnabled.value = false;
});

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

type EditableRoomConfig = ConfigData & {
  CommandAllowedUIDs?: Array<number | string>;
  LotteryEnable?: boolean;
  LotteryUrl?: string;
  Log?: Record<string, unknown>;
};

const updateConfigJson = (update: (config: EditableRoomConfig) => void) => {
  if (jsonError.value) return;
  const config = JSON.parse(configJson.value) as EditableRoomConfig;
  update(config);
  configJson.value = JSON.stringify(config, null, 2);
};

const lotteryEnabled = computed({
  get: () => {
    if (jsonError.value) return false;
    return (JSON.parse(configJson.value) as EditableRoomConfig).LotteryEnable !== false;
  },
  set: (value: boolean) => updateConfigJson((config) => { config.LotteryEnable = value; }),
});

const lotteryUrl = computed({
  get: () => {
    if (jsonError.value) return '';
    return String((JSON.parse(configJson.value) as EditableRoomConfig).LotteryUrl ?? '');
  },
  set: (value: string) => updateConfigJson((config) => { config.LotteryUrl = value; }),
});

const logLevelOptions = ['debug', 'info', 'error', 'severe'].map((value) => ({ label: value, value }));
const logLevel = computed({
  get: () => {
    if (jsonError.value) return 'info';
    const config = JSON.parse(configJson.value) as EditableRoomConfig;
    return String(config.Log?.Level ?? 'info');
  },
  set: (value: string) => updateConfigJson((config) => {
    config.Log = { ...(config.Log ?? {}), Level: value };
  }),
});

const logKeepDays = computed({
  get: () => {
    if (jsonError.value) return 0;
    const config = JSON.parse(configJson.value) as EditableRoomConfig;
    return Number(config.Log?.KeepDays ?? 0);
  },
  set: (value: number | null) => updateConfigJson((config) => {
    config.Log = { ...(config.Log ?? {}), KeepDays: value ?? 0 };
  }),
});

const commandAllowedUIDInputs = ref<string[]>([]);
const lastLoadedCommandAllowedUIDs = ref<string[]>([]);
const commandAllowedUIDError = computed(() => {
  const seen = new Set<string>();
  for (const rawUID of commandAllowedUIDInputs.value) {
    const uid = rawUID.trim();
    if (!/^\d+$/.test(uid) || uid === '0') return t('views.instanceDetail.commandAllowedUIDInvalid');
    const numericUID = Number(uid);
    if (!Number.isSafeInteger(numericUID)) return t('views.instanceDetail.commandAllowedUIDInvalid');
    const canonicalUID = String(numericUID);
    if (seen.has(canonicalUID)) return t('views.instanceDetail.commandAllowedUIDDuplicate', { uid });
    seen.add(canonicalUID);
  }
  return '';
});

const syncCommandAllowedUIDInputs = (config: ConfigData) => {
  const raw = (config as EditableRoomConfig).CommandAllowedUIDs;
  const next = Array.isArray(raw) ? raw.map((uid) => String(uid)) : [];
  commandAllowedUIDInputs.value = next;
  lastLoadedCommandAllowedUIDs.value = [...next];
};

const configWithoutCommandAllowedUIDs = (config: ConfigData): ConfigData => {
  const roomConfig = { ...config } as EditableRoomConfig;
  delete roomConfig.CommandAllowedUIDs;
  return roomConfig;
};

const commandAllowedUIDsDirty = computed(() =>
  JSON.stringify(commandAllowedUIDInputs.value) !== JSON.stringify(lastLoadedCommandAllowedUIDs.value),
);
const isDirty = computed(() => configJson.value !== lastLoadedJson.value || commandAllowedUIDsDirty.value);

const loadConfig = async () => {
  if (invalidRoomId) return;

  loading.value = true;
  try {
    const res = await getInstanceConfig(roomId);
    if (res.code && res.data) {
      syncCommandAllowedUIDInputs(res.data);
      const next = JSON.stringify(configWithoutCommandAllowedUIDs(res.data), null, 2);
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
  if (commandAllowedUIDError.value) {
    message.error(commandAllowedUIDError.value);
    return null;
  }
  const config = JSON.parse(configJson.value) as EditableRoomConfig;
  const uids = commandAllowedUIDInputs.value.map((uid) => Number(uid.trim()));
  if (uids.length > 0) config.CommandAllowedUIDs = uids;
  else delete config.CommandAllowedUIDs;
  return config;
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
      const savedConfig = res.data ?? config;
      syncCommandAllowedUIDInputs(savedConfig);
      const normalized = JSON.stringify(configWithoutCommandAllowedUIDs(savedConfig), null, 2);
      configJson.value = normalized;
      lastLoadedJson.value = normalized;
      if (runtimeStatus.value?.state === 'running' || runtimeStatus.value?.state === 'starting') {
        message.warning(t('views.instanceDetail.configSavedPendingRestart'));
        await loadRuntimeStatus();
      } else {
        message.success(t('views.instanceDetail.configSaved'));
      }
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
      const parsed = JSON.parse(content) as ConfigData;
      syncCommandAllowedUIDInputs(parsed);
      configJson.value = JSON.stringify(configWithoutCommandAllowedUIDs(parsed), null, 2);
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
        runtimeStatus.value = inst;
        aiTemplateId.value = inst.aiTemplateId ?? 0;
        behaviorProfileId.value = inst.behaviorProfileId ?? 0;
        botAccountId.value = inst.botAccountId ?? null;
        instanceEnabled.value = inst.enabled;
        debugMode.value = inst.debugMode ?? false;
        currentInstance.value = {
          roomId: inst.roomId,
          alias: inst.alias ?? '',
          enabled: inst.enabled,
          botAccountId: inst.botAccountId,
          aiTemplateId: inst.aiTemplateId ?? 0,
          behaviorProfileId: inst.behaviorProfileId ?? 0,
          debugMode: inst.debugMode ?? false,
        };
      }
    }
  } catch (e) {
    console.error('Failed to load instance bindings', e);
  }
};

const loadRuntimeStatus = async () => {
  if (invalidRoomId) return;
  try {
    const res = await getInstances();
    if (res.code && Array.isArray(res.data)) {
      runtimeStatus.value = res.data.find((item) => item.roomId === roomId) ?? null;
    }
  } catch {
    // Status polling is best-effort; configuration editing remains available.
  }
};

const handleSaveBindings = async () => {
  if (!currentInstance.value) {
    message.error(t('views.instanceDetail.bindingsSaveFailed'));
    return;
  }
  savingBindings.value = true;
  try {
    const wasAutoDisabled = !botAccountId.value && currentInstance.value.enabled;
    const payload: InstanceForm = {
      ...currentInstance.value,
      botAccountId: botAccountId.value ?? '',
      // A worker cannot start without a speaking account. Clearing the account
      // therefore turns the room into a safe draft instead of leaving an
      // enabled entry that will fail during Start All.
      enabled: botAccountId.value ? instanceEnabled.value : false,
      aiTemplateId: aiTemplateId.value || 0,
      behaviorProfileId: behaviorProfileId.value || 0,
      debugMode: debugMode.value,
    };
    const res = await updateInstance(payload);
    if (res && res.code) {
      currentInstance.value = payload;
      message.success(wasAutoDisabled ? t('views.instanceDetail.savedAsDraft') : t('views.instanceDetail.bindingsSaved'));
      await loadConfig();
      await loadRuntimeStatus();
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
  botAccountsStore.fetch().catch((e) => console.error('Failed to load bot accounts', e));
  loadInstanceBindings();
  runtimeTimer = window.setInterval(loadRuntimeStatus, 3000);
});

onUnmounted(() => {
  if (runtimeTimer !== null) window.clearInterval(runtimeTimer);
});
</script>

<style scoped>
.instance-detail-page {
  max-width: 1180px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 20px;
}
.command-access-card { margin-top: 18px; }
.command-access-card h2 { margin: 0 0 4px; }
.command-access-hint { margin-bottom: 18px; }
.error-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 400px;
}
.detail-hero { background: linear-gradient(135deg, rgba(78,115,223,.12), rgba(251,114,153,.1)); }
.assembly-card, .advanced-card { border: 1px solid var(--border-color); }
.assembly-card h2 { margin: 0 0 3px; font-size: 20px; }
.binding-warning { margin-bottom: 16px; }
.runtime-alert__head { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.runtime-alert p { margin: 5px 0 0; }
.runtime-overrides { display: flex; flex-wrap: wrap; gap: 8px 16px; margin-top: 10px; }
.debug-mode-option { display: flex; align-items: center; justify-content: space-between; gap: 18px; margin-bottom: 16px; padding: 14px 16px; border: 1px solid var(--border-color); border-radius: 14px; background: var(--subtle-color); }
.debug-mode-option p { margin: 4px 0 0; color: var(--muted-color); }
.binding-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 15px; }
.binding-panel { min-width: 0; padding: 18px; display: flex; flex-direction: column; align-items: flex-start; gap: 13px; border: 1px solid var(--border-color); border-radius: 16px; background: var(--subtle-color); }
.binding-panel .n-select { width: 100%; }
.binding-mark { width: 42px; height: 42px; display: grid; place-items: center; border-radius: 13px; color: #e95a86; background: #fff0f5; font-weight: 800; }
.binding-mark--ai { color: #7c6ee6; background: #f1efff; }.binding-mark--voice { color: #18a058; background: #e8f8f0; }
.binding-panel__copy strong { font-size: 16px; }.binding-panel__copy p { min-height: 42px; margin: 5px 0 0; color: var(--muted-color); line-height: 1.5; }
.advanced-card h3 { margin: 0 0 3px; }
.advanced-actions { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin: 20px 0 14px; }
.important-config-form { margin-bottom: 8px; padding: 16px; border: 1px solid var(--border-color); border-radius: 14px; background: var(--subtle-color); }
.advanced-hint { margin-bottom: 14px; }
@media(max-width:800px){.binding-grid{grid-template-columns:1fr}.binding-panel__copy p{min-height:0}.advanced-actions{align-items:flex-start;flex-direction:column}}
</style>
