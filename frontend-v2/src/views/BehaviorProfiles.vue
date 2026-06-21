<script setup lang="ts">
import { computed, h, onMounted, reactive, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import {
  NButton,
  NCard,
  NCollapse,
  NCollapseItem,
  NDataTable,
  NForm,
  NFormItem,
  NInput,
  NInputNumber,
  NModal,
  NPopconfirm,
  NSpace,
  NSwitch,
  useMessage,
  type DataTableColumns,
} from 'naive-ui';
import axios from 'axios';
import { useBehaviorProfilesStore } from '../stores/behaviorProfiles';
import StringListEditor from '../components/config/StringListEditor.vue';
import KeyValueEditor from '../components/config/KeyValueEditor.vue';
import CronDanmuEditor from '../components/config/CronDanmuEditor.vue';
import WelcomeByTimeEditor from '../components/config/WelcomeByTimeEditor.vue';
import type { BehaviorProfile, BehaviorProfileForm } from '../api/types';

const { t } = useI18n();
const message = useMessage();
const store = useBehaviorProfilesStore();

function normalizeErrorMessage(e: unknown, fallback: string): string {
  if (axios.isAxiosError(e)) {
    const data = e.response?.data as { msg?: string } | undefined;
    if (data?.msg) return data.msg;
    return e.message || fallback;
  }
  if (e instanceof Error) return e.message;
  return fallback;
}

function formatUnixLike(value: number): string {
  if (!value) return '-';
  const ms = value < 1e12 ? value * 1000 : value;
  return new Date(ms).toLocaleString();
}

function makeEmptyForm(): BehaviorProfileForm {
  return {
    name: '',
    // General
    danmuLen: 0,
    entryMsg: '',
    pkNotice: false,
    showBlockMsg: false,
    goodbyeInfo: '',
    // Keyword reply
    keywordReply: false,
    keywordReplyList: {},
    // Robot / talk
    talkRobotCmd: '',
    fuzzyMatchCmd: false,
    robotName: '',
    // Welcome / interaction
    interactWord: false,
    welcomeUseAt: false,
    welcomeDanmu: [],
    interactWordByTime: false,
    welcomeDanmuByTime: [],
    entryEffect: false,
    welcomeHighWealthy: false,
    welcomeHighWealthyLevel: 0,
    thanksFocus: false,
    thanksShare: false,
    interactSelf: false,
    interactAnchor: false,
    focusDanmu: [],
    welcomeSwitch: false,
    welcomeString: {},
    welcomeBlacklistWide: [],
    welcomeBlacklist: [],
    // Gift thanks
    thanksGift: false,
    thanksGiftTimeout: 0,
    thanksBlindBoxTimeout: 0,
    thanksMinCost: 0,
    blindBoxProfitLossStat: false,
    thanksGiftUseAt: false,
    thanksGiftTemplate: '',
    thanksGiftAtTemplate: '',
    thanksGiftBossTemplate: '',
    // Cron danmu
    cronDanmu: false,
    cronDanmuList: [],
    // Draw / sign-in
    drawByLot: false,
    drawLotsList: [],
    signInEnable: false,
    danmuCntEnable: false,
    blindBoxStat: false,
  };
}

const showModal = ref(false);
const editingId = ref<number | null>(null);
const saving = ref(false);
const form = reactive<BehaviorProfileForm>(makeEmptyForm());

const modalTitle = computed(() =>
  editingId.value === null
    ? t('views.behaviorProfiles.create')
    : t('views.behaviorProfiles.edit'),
);

function assignForm(next: BehaviorProfileForm): void {
  Object.assign(form, next);
}

function openCreateModal(): void {
  editingId.value = null;
  assignForm(makeEmptyForm());
  showModal.value = true;
}

function openEditModal(row: BehaviorProfile): void {
  editingId.value = row.id;
  const { id, createdAt, updatedAt, ...fields } = row;
  void id;
  void createdAt;
  void updatedAt;
  assignForm({ ...makeEmptyForm(), ...fields });
  showModal.value = true;
}

async function handleSave(): Promise<void> {
  if (!form.name.trim()) {
    message.warning(t('views.behaviorProfiles.nameRequired'));
    return;
  }
  saving.value = true;
  try {
    const payload: BehaviorProfileForm = { ...form };
    if (editingId.value === null) {
      await store.create(payload);
      message.success(t('views.behaviorProfiles.created'));
    } else {
      await store.update(editingId.value, payload);
      message.success(t('views.behaviorProfiles.updated'));
    }
    showModal.value = false;
  } catch (e) {
    message.error(normalizeErrorMessage(e, t('views.behaviorProfiles.saveFailed')));
  } finally {
    saving.value = false;
  }
}

async function handleDelete(row: BehaviorProfile): Promise<void> {
  try {
    await store.remove(row.id);
    message.success(t('views.behaviorProfiles.deleted'));
  } catch (e) {
    if (axios.isAxiosError(e) && e.response?.status === 409) {
      message.error(t('views.behaviorProfiles.inUse'));
      return;
    }
    message.error(normalizeErrorMessage(e, t('views.behaviorProfiles.deleteFailed')));
  }
}

async function handleRefresh(): Promise<void> {
  try {
    await store.fetch();
  } catch (e) {
    message.error(normalizeErrorMessage(e, t('views.behaviorProfiles.loadFailed')));
  }
}

const columns = computed<DataTableColumns<BehaviorProfile>>(() => [
  { title: () => t('views.behaviorProfiles.colId'), key: 'id', width: 80 },
  { title: () => t('views.behaviorProfiles.colName'), key: 'name' },
  {
    title: () => t('views.behaviorProfiles.colUpdatedAt'),
    key: 'updatedAt',
    render: (row) => formatUnixLike(row.updatedAt),
  },
  {
    title: () => t('views.behaviorProfiles.colActions'),
    key: 'actions',
    width: 200,
    render: (row) =>
      h(NSpace, { size: 8 }, {
        default: () => [
          h(
            NButton,
            {
              size: 'small',
              'data-testid': `edit-profile-${row.id}`,
              onClick: () => openEditModal(row),
            },
            { default: () => t('views.behaviorProfiles.edit') },
          ),
          h(
            NPopconfirm,
            { onPositiveClick: () => handleDelete(row) },
            {
              trigger: () =>
                h(
                  NButton,
                  {
                    size: 'small',
                    type: 'error',
                    'data-testid': `delete-profile-${row.id}`,
                  },
                  { default: () => t('views.behaviorProfiles.delete') },
                ),
              default: () => t('views.behaviorProfiles.deleteConfirm'),
            },
          ),
        ],
      }),
  },
]);

onMounted(() => {
  void handleRefresh();
});
</script>

<template>
  <n-card :title="t('views.behaviorProfiles.title')">
    <template #header-extra>
      <n-space>
        <n-button data-testid="refresh-profiles" @click="handleRefresh">
          {{ t('views.behaviorProfiles.refresh') }}
        </n-button>
        <n-button type="primary" data-testid="create-profile" @click="openCreateModal">
          {{ t('views.behaviorProfiles.create') }}
        </n-button>
      </n-space>
    </template>

    <n-data-table
      :columns="columns"
      :data="store.items"
      :loading="store.loading"
      :row-key="(row: BehaviorProfile) => row.id"
    />

    <n-modal
      v-model:show="showModal"
      preset="card"
      :title="modalTitle"
      style="width: 720px; max-width: 92vw"
    >
      <n-form label-placement="top">
        <n-form-item :label="t('views.behaviorProfiles.name')" required>
          <n-input
            v-model:value="form.name"
            data-testid="profile-name"
            :placeholder="t('views.behaviorProfiles.namePlaceholder')"
          />
        </n-form-item>

        <n-collapse :default-expanded-names="['general']">
          <!-- General -->
          <n-collapse-item :title="t('views.behaviorProfiles.sections.general')" name="general">
            <n-form-item :label="t('views.behaviorProfiles.fields.danmuLen')">
              <n-input-number v-model:value="form.danmuLen" :min="0" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.entryMsg')">
              <n-input v-model:value="form.entryMsg" type="textarea" :autosize="{ minRows: 1 }" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.goodbyeInfo')">
              <n-input v-model:value="form.goodbyeInfo" type="textarea" :autosize="{ minRows: 1 }" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.pkNotice')">
              <n-switch v-model:value="form.pkNotice" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.showBlockMsg')">
              <n-switch v-model:value="form.showBlockMsg" />
            </n-form-item>
          </n-collapse-item>

          <!-- Keyword reply -->
          <n-collapse-item :title="t('views.behaviorProfiles.sections.keyword')" name="keyword">
            <n-form-item :label="t('views.behaviorProfiles.fields.keywordReply')">
              <n-switch v-model:value="form.keywordReply" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.keywordReplyList')">
              <key-value-editor v-model="form.keywordReplyList" />
            </n-form-item>
          </n-collapse-item>

          <!-- Robot / talk -->
          <n-collapse-item :title="t('views.behaviorProfiles.sections.robot')" name="robot">
            <n-form-item :label="t('views.behaviorProfiles.fields.robotName')">
              <n-input v-model:value="form.robotName" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.talkRobotCmd')">
              <n-input v-model:value="form.talkRobotCmd" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.fuzzyMatchCmd')">
              <n-switch v-model:value="form.fuzzyMatchCmd" />
            </n-form-item>
          </n-collapse-item>

          <!-- Welcome / interaction -->
          <n-collapse-item :title="t('views.behaviorProfiles.sections.welcome')" name="welcome">
            <n-form-item :label="t('views.behaviorProfiles.fields.interactWord')">
              <n-switch v-model:value="form.interactWord" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.welcomeUseAt')">
              <n-switch v-model:value="form.welcomeUseAt" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.welcomeDanmu')">
              <string-list-editor v-model="form.welcomeDanmu" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.interactWordByTime')">
              <n-switch v-model:value="form.interactWordByTime" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.welcomeDanmuByTime')">
              <welcome-by-time-editor v-model="form.welcomeDanmuByTime" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.entryEffect')">
              <n-switch v-model:value="form.entryEffect" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.welcomeHighWealthy')">
              <n-switch v-model:value="form.welcomeHighWealthy" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.welcomeHighWealthyLevel')">
              <n-input-number v-model:value="form.welcomeHighWealthyLevel" :min="0" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksFocus')">
              <n-switch v-model:value="form.thanksFocus" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksShare')">
              <n-switch v-model:value="form.thanksShare" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.interactSelf')">
              <n-switch v-model:value="form.interactSelf" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.interactAnchor')">
              <n-switch v-model:value="form.interactAnchor" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.focusDanmu')">
              <string-list-editor v-model="form.focusDanmu" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.welcomeSwitch')">
              <n-switch v-model:value="form.welcomeSwitch" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.welcomeString')">
              <key-value-editor v-model="form.welcomeString" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.welcomeBlacklist')">
              <string-list-editor v-model="form.welcomeBlacklist" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.welcomeBlacklistWide')">
              <string-list-editor v-model="form.welcomeBlacklistWide" />
            </n-form-item>
          </n-collapse-item>

          <!-- Gift thanks -->
          <n-collapse-item :title="t('views.behaviorProfiles.sections.giftThanks')" name="giftThanks">
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksGift')">
              <n-switch v-model:value="form.thanksGift" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksGiftUseAt')">
              <n-switch v-model:value="form.thanksGiftUseAt" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksGiftTimeout')">
              <n-input-number v-model:value="form.thanksGiftTimeout" :min="0" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksBlindBoxTimeout')">
              <n-input-number v-model:value="form.thanksBlindBoxTimeout" :min="0" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksMinCost')">
              <n-input-number v-model:value="form.thanksMinCost" :min="0" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.blindBoxProfitLossStat')">
              <n-switch v-model:value="form.blindBoxProfitLossStat" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksGiftTemplate')">
              <n-input v-model:value="form.thanksGiftTemplate" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksGiftAtTemplate')">
              <n-input v-model:value="form.thanksGiftAtTemplate" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksGiftBossTemplate')">
              <n-input v-model:value="form.thanksGiftBossTemplate" />
            </n-form-item>
          </n-collapse-item>

          <!-- Cron danmu -->
          <n-collapse-item :title="t('views.behaviorProfiles.sections.cron')" name="cron">
            <n-form-item :label="t('views.behaviorProfiles.fields.cronDanmu')">
              <n-switch v-model:value="form.cronDanmu" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.cronDanmuList')">
              <cron-danmu-editor v-model="form.cronDanmuList" />
            </n-form-item>
          </n-collapse-item>

          <!-- Draw / sign-in -->
          <n-collapse-item :title="t('views.behaviorProfiles.sections.drawSignin')" name="drawSignin">
            <n-form-item :label="t('views.behaviorProfiles.fields.drawByLot')">
              <n-switch v-model:value="form.drawByLot" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.drawLotsList')">
              <string-list-editor v-model="form.drawLotsList" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.signInEnable')">
              <n-switch v-model:value="form.signInEnable" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.danmuCntEnable')">
              <n-switch v-model:value="form.danmuCntEnable" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.blindBoxStat')">
              <n-switch v-model:value="form.blindBoxStat" />
            </n-form-item>
          </n-collapse-item>
        </n-collapse>
      </n-form>

      <template #footer>
        <n-space justify="end">
          <n-button data-testid="cancel-profile" @click="showModal = false">
            {{ t('views.behaviorProfiles.cancel') }}
          </n-button>
          <n-button
            type="primary"
            data-testid="save-profile"
            :loading="saving"
            :disabled="!form.name.trim()"
            @click="handleSave"
          >
            {{ t('views.behaviorProfiles.save') }}
          </n-button>
        </n-space>
      </template>
    </n-modal>
  </n-card>
</template>
