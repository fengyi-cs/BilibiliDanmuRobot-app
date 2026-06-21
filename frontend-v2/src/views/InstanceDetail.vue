<template>
  <div class="instance-detail-page">
    <div v-if="invalidRoomId" class="error-container">
      <n-result status="404" :title="t('views.instanceDetail.invalidRoomId')" :description="t('views.instanceDetail.invalidRoomIdDesc')">
        <template #footer>
          <n-button @click="router.back()" data-testid="instance-detail-go-back-btn">{{ t('views.instanceDetail.goBack') }}</n-button>
        </template>
      </n-result>
    </div>

    <n-card v-else :title="t('views.instanceDetail.title', { roomId })" size="small">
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
        <n-tabs type="segment" :value="activeView" @update:value="handleViewChange">
          <n-tab-pane name="form" :tab="t('views.instanceDetail.form')">
            <n-form
              ref="formRef"
              :model="formModel"
              label-placement="left"
              label-width="auto"
              require-mark-placement="right-hanging"
              class="config-form"
            >
              <n-collapse :default-expanded-names="['welcome', 'ai']">
                <!-- Welcome / Interaction -->
                <n-collapse-item :title="t('views.instanceDetail.welcomeInteraction')" name="welcome">
                  <n-grid :cols="2" :x-gap="24">
                    <n-grid-item>
                      <n-form-item :label="t('views.instanceDetail.welcomeDanmu')" path="InteractWord">
                        <n-switch v-model:value="formModel.InteractWord">
                          <template #checked>{{ t('views.instanceDetail.enabled') }}</template>
                          <template #unchecked>{{ t('views.instanceDetail.disabled') }}</template>
                        </n-switch>
                      </n-form-item>
                    </n-grid-item>
                    <n-grid-item>
                      <n-form-item :label="t('views.instanceDetail.useAt')" path="WelcomeUseAt">
                        <n-switch v-model:value="formModel.WelcomeUseAt" />
                      </n-form-item>
                    </n-grid-item>
                  </n-grid>

                   <n-form-item :label="t('views.instanceDetail.welcomeTemplatesLabel')" path="WelcomeDanmu">
                     <string-list-editor
                       v-model="formModel.WelcomeDanmu"
                       :placeholder="t('views.instanceDetail.welcomeTemplatePlaceholder')"
                     />
                   </n-form-item>

                   <n-divider dashed>{{ t('views.instanceDetail.blacklistsLabel') }}</n-divider>
                   <n-grid :cols="2" :x-gap="24">
                     <n-grid-item>
                       <n-form-item :label="t('views.instanceDetail.exactBlacklist')" path="WelcomeBlacklist">
                         <string-list-editor
                           v-model="formModel.WelcomeBlacklist"
                           :placeholder="t('views.instanceDetail.exactMatchUsername')"
                           :tooltip="t('components.config.tooltips.blacklist')"
                           tooltip-test-id="tooltip-trigger-blacklist"
                         />
                       </n-form-item>
                     </n-grid-item>
                     <n-grid-item>
                       <n-form-item :label="t('views.instanceDetail.fuzzyBlacklist')" path="WelcomeBlacklistWide">
                         <string-list-editor
                           v-model="formModel.WelcomeBlacklistWide"
                           :placeholder="t('views.instanceDetail.partialMatchUsername')"
                           :tooltip="t('components.config.tooltips.blacklist')"
                         />
                       </n-form-item>
                     </n-grid-item>
                   </n-grid>

                   <n-divider dashed>{{ t('views.instanceDetail.timedWelcomeLabel') }}</n-divider>
                   <n-form-item :label="t('views.instanceDetail.enableTimedWelcome')" path="InteractWordByTime">
                     <n-switch v-model:value="formModel.InteractWordByTime" />
                   </n-form-item>
                   <n-form-item :label="t('views.instanceDetail.timeSlots')" path="WelcomeDanmuByTime">
                    <welcome-by-time-editor v-model="formModel.WelcomeDanmuByTime" />
                  </n-form-item>
                </n-collapse-item>

                <!-- Keyword Reply -->
                <n-collapse-item :title="t('views.instanceDetail.keywordReply')" name="keyword">
                   <n-form-item :label="t('views.instanceDetail.enableKeywordReply')" path="KeywordReply">
                     <n-switch v-model:value="formModel.KeywordReply" />
                   </n-form-item>
                   <n-form-item :label="t('views.instanceDetail.keywordsLabel')" path="KeywordReplyList">
                     <key-value-editor
                       v-model="formModel.KeywordReplyList"
                       :key-placeholder="t('views.instanceDetail.keywordPlaceholder')"
                       :value-placeholder="t('views.instanceDetail.replyPlaceholder')"
                     />
                   </n-form-item>
                </n-collapse-item>

                <!-- Cron / Scheduled -->
                <n-collapse-item :title="t('views.instanceDetail.scheduledCron')" name="cron">
                   <n-form-item :label="t('views.instanceDetail.enableCronDanmu')" path="CronDanmu">
                     <n-switch v-model:value="formModel.CronDanmu" />
                   </n-form-item>
                   <n-form-item :label="t('views.instanceDetail.cronTasksLabel')" path="CronDanmuList">
                     <cron-danmu-editor v-model="formModel.CronDanmuList" />
                   </n-form-item>
                </n-collapse-item>

                <!-- AI / Robot -->
                <n-collapse-item :title="t('views.instanceDetail.aiRobot')" name="ai">
                  <n-form-item :label="t('views.instanceDetail.aiTemplate')">
                    <n-space vertical style="width: 100%">
                      <n-space align="center">
                        <n-select
                          v-model:value="aiTemplateId"
                          :options="aiTemplateOptions"
                          :loading="aiTemplatesLoading"
                          clearable
                          style="min-width: 280px"
                          data-testid="instance-detail-ai-template"
                        />
                        <n-button
                          size="small"
                          type="primary"
                          :loading="savingTemplate"
                          @click="handleSaveAiTemplate"
                          data-testid="instance-detail-save-ai-template-btn"
                        >
                          {{ t('views.instanceDetail.saveAiTemplate') }}
                        </n-button>
                      </n-space>
                      <n-text v-if="aiTemplateId" depth="3" style="font-size: 12px">
                        {{ t('views.instanceDetail.aiTemplateHint') }}
                      </n-text>
                    </n-space>
                  </n-form-item>
                  <n-divider />

                  <n-grid :cols="2" :x-gap="24">
                    <n-grid-item>
                      <n-form-item :label="t('views.instanceDetail.robotMode')" path="RobotMode">
                        <n-select
                          v-model:value="formModel.RobotMode"
                          :options="[
                            { label: t('views.instanceDetail.qingYunKe'), value: 'QingYunKe' },
                            { label: t('views.instanceDetail.chatGPT'), value: 'ChatGPT' }
                          ]"
                        />
                      </n-form-item>
                    </n-grid-item>
                    <n-grid-item>
                      <n-form-item :label="t('views.instanceDetail.robotName')" path="RobotName">
                        <n-input v-model:value="formModel.RobotName" />
                      </n-form-item>
                    </n-grid-item>
                     <n-grid-item>
                       <n-form-item :label="t('views.instanceDetail.triggerCommand')" path="TalkRobotCmd">
                         <n-input v-model:value="formModel.TalkRobotCmd" :placeholder="t('views.instanceDetail.triggerCommandPlaceholder')" />
                       </n-form-item>
                     </n-grid-item>
                     <n-grid-item>
                       <n-form-item :label="t('views.instanceDetail.fuzzyMatchCommandLabel')" path="FuzzyMatchCmd">
                         <n-switch v-model:value="formModel.FuzzyMatchCmd" />
                       </n-form-item>
                     </n-grid-item>
                  </n-grid>

                  <n-divider v-if="formModel.RobotMode === 'ChatGPT'">{{ t('views.instanceDetail.chatGPTConfig') }}</n-divider>
                  <n-form-item
                    v-if="formModel.RobotMode === 'ChatGPT'"
                    path="ChatGPT"
                  >
                    <chat-g-p-t-config-editor v-model="formModel.ChatGPT" />
                  </n-form-item>
                </n-collapse-item>

                <!-- Advanced -->
                <n-collapse-item :title="t('views.instanceDetail.advanced')" name="advanced">
                   <n-grid :cols="2" :x-gap="24">
                     <n-grid-item>
                       <n-form-item :label="t('views.instanceDetail.maxDanmuLengthLabel')" path="DanmuLen">
                         <n-input-number v-model:value="formModel.DanmuLen" />
                       </n-form-item>
                     </n-grid-item>
                   </n-grid>
                </n-collapse-item>
              </n-collapse>
            </n-form>
          </n-tab-pane>
          <n-tab-pane name="json" :tab="t('views.instanceDetail.json')">
            <config-editor v-model="configJson" />
          </n-tab-pane>
        </n-tabs>
      </n-spin>
    </n-card>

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
import { computed, h, onMounted, ref, watch, nextTick } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import {
  NButton,
  NCard,
  NDataTable,
  NModal,
  NResult,
  NSpace,
  NSpin,
  useDialog,
  useMessage,
  NTabs,
  NTabPane,
  NForm,
  NFormItem,
  NInput,
  NInputNumber,
  NSwitch,
  NSelect,
  NCollapse,
  NCollapseItem,
  NGrid,
  NGridItem,
  NDivider,
  NText,
} from 'naive-ui';

import ConfigEditor from '../components/ConfigEditor.vue';
import StringListEditor from '../components/config/StringListEditor.vue';
import KeyValueEditor from '../components/config/KeyValueEditor.vue';
import CronDanmuEditor from '../components/config/CronDanmuEditor.vue';
import WelcomeByTimeEditor from '../components/config/WelcomeByTimeEditor.vue';
import ChatGPTConfigEditor from '../components/config/ChatGPTConfigEditor.vue';
import { DEFAULT_DANMU_LEN } from '../utils/configDefaults';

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

// Interfaces for local mapping
interface WelcomeByTimeItem {
  enabled: boolean;
  key: string;
  random: boolean;
  danmu: string[];
}

interface CronDanmuItem {
  cron: string;
  random: boolean;
  danmu: string[];
}

interface ChatGPTConfig {
  APIUrl: string;
  APIToken?: string;
  Prompt: string;
  Limit: boolean;
  Model: string;
}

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

// AI template binding (sourced from instance index, NOT the config yaml)
const aiTemplateId = ref<number>(0);
const savingTemplate = ref(false);
const aiTemplates = ref<{ id: number; name: string; provider: string }[]>([]);
const aiTemplatesLoading = ref(false);
// Snapshot of the current instance entry, used to preserve other fields on save.
const currentInstance = ref<InstanceForm | null>(null);

const aiTemplateOptions = computed(() => [
  { label: t('views.instanceDetail.noAiTemplate'), value: 0 },
  ...aiTemplates.value.map((tpl) => ({
    label: `${tpl.name} (${tpl.provider})`,
    value: tpl.id,
  })),
]);

// History state
const showHistory = ref(false);
const historyData = ref<HistoryItem[]>([]);
const historyLoading = ref(false);

// Dual View State
const activeView = ref<'form' | 'json'>('form');
const isSyncing = ref(false);

// Form Model
const formModel = ref({
  // Welcome
  InteractWord: false,
  WelcomeUseAt: false,
  WelcomeDanmu: [] as string[],
  WelcomeBlacklist: [] as string[],
  WelcomeBlacklistWide: [] as string[],
  InteractWordByTime: false,
  WelcomeDanmuByTime: [] as WelcomeByTimeItem[],

  // Keyword
  KeywordReply: false,
  KeywordReplyList: {} as Record<string, string>,

  // Cron
  CronDanmu: false,
  CronDanmuList: [] as CronDanmuItem[],

  // AI
  RobotMode: 'QingYunKe',
  RobotName: t('views.instanceDetail.defaultRobotName'),
  TalkRobotCmd: 'test',
  FuzzyMatchCmd: false,
  ChatGPT: {
    APIUrl: 'https://api.openai.com/v1',
    APIToken: '',
    Prompt: t('views.instanceDetail.defaultChatGPTPrompt'),
    Limit: true,
    Model: 'gpt-4o-mini'
  } as ChatGPTConfig,

  // Advanced
  DanmuLen: DEFAULT_DANMU_LEN
});

const jsonError = computed<string | null>(() => {
  try {
    JSON.parse(configJson.value);
    return null;
  } catch (e: any) {
    return e?.message || t('views.instanceDetail.invalidJson', { error: 'unknown' });
  }
});

const isDirty = computed(() => configJson.value !== lastLoadedJson.value);

// Sync Logic
const syncJsonToForm = () => {
  if (isSyncing.value) return;
  isSyncing.value = true;
  try {
    const json = JSON.parse(configJson.value);
    
    // Map simple fields with defaults
    formModel.value.InteractWord = json.InteractWord ?? false;
    formModel.value.WelcomeUseAt = json.WelcomeUseAt ?? false;
    formModel.value.WelcomeDanmu = Array.isArray(json.WelcomeDanmu) ? [...json.WelcomeDanmu] : [];
    formModel.value.WelcomeBlacklist = Array.isArray(json.WelcomeBlacklist) ? [...json.WelcomeBlacklist] : [];
    formModel.value.WelcomeBlacklistWide = Array.isArray(json.WelcomeBlacklistWide) ? [...json.WelcomeBlacklistWide] : [];
    
    formModel.value.InteractWordByTime = json.InteractWordByTime ?? false;
    if (Array.isArray(json.WelcomeDanmuByTime)) {
      formModel.value.WelcomeDanmuByTime = json.WelcomeDanmuByTime.map((i: any) => ({
        enabled: i.Enabled ?? true,
        key: i.Key ?? '',
        random: i.Random ?? false,
        danmu: Array.isArray(i.Danmu) ? [...i.Danmu] : []
      }));
    } else {
      formModel.value.WelcomeDanmuByTime = [];
    }

    formModel.value.KeywordReply = json.KeywordReply ?? false;
    formModel.value.KeywordReplyList = json.KeywordReplyList ? { ...json.KeywordReplyList } : {};

    formModel.value.CronDanmu = json.CronDanmu ?? false;
    if (Array.isArray(json.CronDanmuList)) {
      formModel.value.CronDanmuList = json.CronDanmuList.map((i: any) => ({
        cron: i.Cron ?? '',
        random: i.Random ?? false,
        danmu: Array.isArray(i.Danmu) ? [...i.Danmu] : []
      }));
    } else {
      formModel.value.CronDanmuList = [];
    }

    formModel.value.RobotMode = json.RobotMode ?? 'QingYunKe';
    formModel.value.RobotName = json.RobotName ?? t('views.instanceDetail.defaultRobotName');
    formModel.value.TalkRobotCmd = json.TalkRobotCmd ?? 'test';
    formModel.value.FuzzyMatchCmd = json.FuzzyMatchCmd ?? false;
    if (json.ChatGPT) {
      formModel.value.ChatGPT = {
        APIUrl: json.ChatGPT.APIUrl ?? 'https://api.openai.com/v1',
        APIToken: json.ChatGPT.APIToken ?? '',
        Prompt: json.ChatGPT.Prompt ?? '',
        Limit: json.ChatGPT.Limit ?? true,
        Model: json.ChatGPT.Model ?? 'gpt-4o-mini'
      };
    }

    formModel.value.DanmuLen = json.DanmuLen ?? DEFAULT_DANMU_LEN;

  } catch (e) {
    console.error('Failed to sync JSON to Form', e);
  } finally {
    // Keep parity with syncFormToJson(): watchers should only resume after this tick.
    nextTick(() => {
      isSyncing.value = false;
    });
  }
};

const syncFormToJson = () => {
  if (isSyncing.value) return;
  isSyncing.value = true;
  
  try {
    const base = JSON.parse(configJson.value || '{}');
    
    // Overlay simple fields
    base.InteractWord = formModel.value.InteractWord;
    base.WelcomeUseAt = formModel.value.WelcomeUseAt;
    base.WelcomeDanmu = [...formModel.value.WelcomeDanmu];
    base.WelcomeBlacklist = [...formModel.value.WelcomeBlacklist];
    base.WelcomeBlacklistWide = [...formModel.value.WelcomeBlacklistWide];
    
    base.InteractWordByTime = formModel.value.InteractWordByTime;
    base.WelcomeDanmuByTime = formModel.value.WelcomeDanmuByTime.map(i => ({
      Enabled: i.enabled,
      Key: i.key,
      Random: i.random,
      Danmu: [...i.danmu]
    }));

    base.KeywordReply = formModel.value.KeywordReply;
    base.KeywordReplyList = { ...formModel.value.KeywordReplyList };

    base.CronDanmu = formModel.value.CronDanmu;
    base.CronDanmuList = formModel.value.CronDanmuList.map(i => ({
      Cron: i.cron,
      Random: i.random,
      Danmu: [...i.danmu]
    }));

    base.RobotMode = formModel.value.RobotMode;
    base.RobotName = formModel.value.RobotName;
    base.TalkRobotCmd = formModel.value.TalkRobotCmd;
    base.FuzzyMatchCmd = formModel.value.FuzzyMatchCmd;
    base.ChatGPT = { ...formModel.value.ChatGPT };

    base.DanmuLen = formModel.value.DanmuLen;

    const next = JSON.stringify(base, null, 2);
    // Avoid redundant writes that can trigger watchers and dirty state.
    if (next !== configJson.value) {
      configJson.value = next;
    }
  } catch (e) {
    console.error('Failed to sync Form to JSON', e);
  } finally {
    nextTick(() => {
      isSyncing.value = false;
    });
  }
};

// Watchers
watch(formModel, () => {
  if (activeView.value === 'form') {
    syncFormToJson();
  }
}, { deep: true });

// When configJson changes externally (load/import), update form if in form view
// Or if we are in JSON view, form will update on switch.
// We must handle the case where we are in Form view and Import happens.
watch(configJson, () => {
  if (activeView.value === 'form' && !isSyncing.value) {
    syncJsonToForm();
  }
});

const handleViewChange = (val: string) => {
  if (val === 'form') {
    // Check if JSON is valid
    if (jsonError.value) {
      message.error(t('views.instanceDetail.cannotSwitchToForm', { error: jsonError.value }));
      return; // Do not switch
    }
    // Sync before switching
    syncJsonToForm();
  }
  // If switching to JSON, form model has already updated JSON via watcher
  activeView.value = val as 'form' | 'json';
};

const loadConfig = async () => {
  if (invalidRoomId) return;
  
  loading.value = true;
  try {
    const res = await getInstanceConfig(roomId);
    if (res.code && res.data) {
      const next = JSON.stringify(res.data, null, 2);
      configJson.value = next;
      lastLoadedJson.value = next;
      // Initial sync
      syncJsonToForm();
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
      // Sync will trigger via watcher if in form view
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

const loadInstanceTemplate = async () => {
  if (invalidRoomId) return;
  try {
    const res = await getInstances();
    if (res && res.code && Array.isArray(res.data)) {
      const inst = res.data.find((i) => i.roomId === roomId);
      if (inst) {
        aiTemplateId.value = inst.aiTemplateId ?? 0;
        currentInstance.value = {
          roomId: inst.roomId,
          alias: inst.alias ?? '',
          enabled: inst.enabled,
          botAccountId: inst.botAccountId,
          aiTemplateId: inst.aiTemplateId ?? 0,
        };
      }
    }
  } catch (e) {
    console.error('Failed to load instance template binding', e);
  }
};

const handleSaveAiTemplate = async () => {
  if (!currentInstance.value) {
    message.error(t('views.instanceDetail.aiTemplateSaveFailed'));
    return;
  }
  savingTemplate.value = true;
  try {
    const payload: InstanceForm = {
      ...currentInstance.value,
      aiTemplateId: aiTemplateId.value || 0,
    };
    const res = await updateInstance(payload);
    if (res && res.code) {
      currentInstance.value = payload;
      message.success(t('views.instanceDetail.aiTemplateSaved'));
    } else {
      message.error(res?.msg || t('views.instanceDetail.aiTemplateSaveFailed'));
    }
  } catch {
    message.error(t('views.instanceDetail.aiTemplateSaveFailed'));
  } finally {
    savingTemplate.value = false;
  }
};

onMounted(() => {
  loadConfig();
  loadAITemplates();
  loadInstanceTemplate();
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
.config-form {
  padding: 16px 0;
  max-width: 900px;
  margin: 0 auto;
}
</style>
