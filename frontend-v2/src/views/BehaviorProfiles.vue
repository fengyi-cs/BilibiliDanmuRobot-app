<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import {
  NButton,
  NAlert,
  NCard,
  NCollapse,
  NCollapseItem,
  NEmpty,
  NForm,
  NFormItem,
  NInput,
  NInputNumber,
  NGrid,
  NGridItem,
  NModal,
  NPopconfirm,
  NSpace,
  NSpin,
  NSwitch,
  NTag,
  NText,
  useMessage,
} from 'naive-ui';
import axios from 'axios';
import { useBehaviorProfilesStore } from '../stores/behaviorProfiles';
import StringListEditor from '../components/config/StringListEditor.vue';
import KeyValueEditor from '../components/config/KeyValueEditor.vue';
import CronDanmuEditor from '../components/config/CronDanmuEditor.vue';
import WelcomeByTimeEditor from '../components/config/WelcomeByTimeEditor.vue';
import type { BehaviorProfile, BehaviorProfileForm, CronDanmuItem } from '../api/types';

const { t } = useI18n();
const message = useMessage();
const store = useBehaviorProfilesStore();
const route = useRoute();
const router = useRouter();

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
    danmuLen: 40,
    entryMsg: 'off',
    pkNotice: true,
    showBlockMsg: false,
    goodbyeInfo: '',
    // Keyword reply
    keywordReply: false,
    keywordReplyList: {},
    // Robot / talk
    talkRobotCmd: 'test',
    fuzzyMatchCmd: false,
    robotName: '花花',
    // Welcome / interaction
    interactWord: false,
    welcomeUseAt: false,
    welcomeDanmu: ['欢迎 {user}，你来啦～'],
    interactWordByTime: false,
    welcomeDanmuByTime: [],
    entryEffect: false,
    welcomeHighWealthy: false,
    welcomeHighWealthyLevel: 20,
    thanksFocus: false,
    thanksShare: false,
    interactSelf: true,
    interactAnchor: true,
    focusDanmu: ['谢谢关注，常来玩呀～'],
    welcomeSwitch: false,
    welcomeString: {},
    welcomeBlacklistWide: [],
    welcomeBlacklist: [],
    // Gift thanks
    thanksGift: false,
    thanksGiftTimeout: 3,
    thanksBlindBoxTimeout: 6,
    thanksMinCost: 0,
    blindBoxProfitLossStat: true,
    thanksGiftUseAt: false,
    thanksGiftTemplate: '感谢{{.Username}}的{{.GiftSummary}}',
    thanksGiftAtTemplate: '感谢{{.GiftSummary}}',
    thanksGiftBossTemplate: '感谢{{.Username}}老板的大力支持！',
    // Cron danmu
    cronDanmu: false,
    cronDanmuList: [],
    // Draw / sign-in
    drawByLot: false,
    drawLotsList: ['恭喜抽到上上签，今天好运常伴！'],
    signInEnable: true,
    danmuCntEnable: false,
    blindBoxStat: true,
  };
}

type LegacyCronDanmuItem = Partial<CronDanmuItem> & {
  Cron?: string | null;
  Random?: boolean | null;
  Danmu?: string[] | null;
};

function normalizeCronDanmuItem(item: CronDanmuItem): CronDanmuItem {
  const legacy = item as LegacyCronDanmuItem;
  return {
    cron: item.cron ?? legacy.Cron ?? '',
    random: item.random ?? legacy.Random ?? false,
    danmu: item.danmu ?? legacy.Danmu ?? [],
  };
}

function normalizeProfileForm(input: Partial<BehaviorProfileForm>): BehaviorProfileForm {
  const merged = { ...makeEmptyForm(), ...input };
  return {
    ...merged,
    keywordReplyList: input.keywordReplyList ?? {},
    welcomeDanmu: input.welcomeDanmu ?? [],
    welcomeDanmuByTime: (input.welcomeDanmuByTime ?? []).map((item) => ({
      ...item,
      danmu: item.danmu ?? [],
    })),
    focusDanmu: input.focusDanmu ?? [],
    welcomeString: input.welcomeString ?? {},
    welcomeBlacklistWide: input.welcomeBlacklistWide ?? [],
    welcomeBlacklist: input.welcomeBlacklist ?? [],
    cronDanmuList: (input.cronDanmuList ?? []).map(normalizeCronDanmuItem),
    drawLotsList: input.drawLotsList ?? [],
  };
}

const showModal = ref(false);
const editingId = ref<number | null>(null);
const saving = ref(false);
const keywordEditorValid = ref(true);
const specificWelcomeEditorValid = ref(true);
const form = reactive<BehaviorProfileForm>(makeEmptyForm());

const modalTitle = computed(() =>
  editingId.value === null
    ? t('views.behaviorProfiles.create')
    : t('views.behaviorProfiles.edit'),
);

const welcomeEnabled = computed(() =>
  form.interactWord || form.entryEffect || form.welcomeHighWealthy,
);

const formError = computed((): string => {
  if (!form.name.trim()) return t('views.behaviorProfiles.validation.name');
  if (form.danmuLen <= 0) return t('views.behaviorProfiles.validation.danmuLen');
  if (!form.entryMsg.trim()) return t('views.behaviorProfiles.validation.entryMsg');
  if (welcomeEnabled.value && !form.welcomeDanmu.some((item) => item.trim())) {
    return t('views.behaviorProfiles.validation.welcomeRequired');
  }
  if (form.interactWordByTime && !form.welcomeDanmuByTime.some((item) => item.enabled && item.key && item.danmu.some((message) => message.trim()))) {
    return t('views.behaviorProfiles.validation.timedWelcomeRequired');
  }
  const timeKeys = form.welcomeDanmuByTime.map((item) => item.key).filter(Boolean);
  if (new Set(timeKeys).size !== timeKeys.length) return t('views.behaviorProfiles.validation.timedWelcomeDuplicate');
  if ((form.thanksFocus || form.thanksShare) && form.welcomeUseAt && !form.focusDanmu.some((item) => item.trim())) {
    return t('views.behaviorProfiles.validation.focusRequired');
  }
  if (form.welcomeSwitch && Object.keys(form.welcomeString).length === 0) {
    return t('views.behaviorProfiles.validation.specificWelcomeRequired');
  }
  if (form.welcomeSwitch && !specificWelcomeEditorValid.value) {
    return t('views.behaviorProfiles.validation.specificWelcomeInvalid');
  }
  if (form.welcomeSwitch && Object.entries(form.welcomeString).some(([uid, text]) => !/^\d+$/.test(uid.trim()) || !text.trim())) {
    return t('views.behaviorProfiles.validation.specificWelcomeInvalid');
  }
  if (form.keywordReply && Object.keys(form.keywordReplyList).length === 0) {
    return t('views.behaviorProfiles.validation.keywordRequired');
  }
  if (form.keywordReply && !keywordEditorValid.value) {
    return t('views.behaviorProfiles.validation.keywordInvalid');
  }
  if (form.keywordReply && Object.entries(form.keywordReplyList).some(([keyword, reply]) => !keyword.trim() || !reply.trim())) {
    return t('views.behaviorProfiles.validation.keywordInvalid');
  }
  if (form.thanksGift && (form.thanksGiftTimeout <= 0 || form.thanksBlindBoxTimeout <= 0 || form.thanksMinCost < 0)) {
    return t('views.behaviorProfiles.validation.giftNumbers');
  }
  if (form.cronDanmu && !form.cronDanmuList.some((item) => item.cron.trim() && item.danmu.some((message) => message.trim()))) {
    return t('views.behaviorProfiles.validation.cronRequired');
  }
  if (form.drawByLot && !form.drawLotsList.some((item) => item.trim())) {
    return t('views.behaviorProfiles.validation.drawRequired');
  }
  return '';
});

function cleanList(values: string[]): string[] {
  return values.map((value) => value.trim()).filter(Boolean);
}

function buildPayload(): BehaviorProfileForm {
  return {
    ...form,
    name: form.name.trim(),
    welcomeDanmu: cleanList(form.welcomeDanmu),
    focusDanmu: cleanList(form.focusDanmu),
    welcomeBlacklist: cleanList(form.welcomeBlacklist),
    welcomeBlacklistWide: cleanList(form.welcomeBlacklistWide),
    drawLotsList: cleanList(form.drawLotsList),
    welcomeDanmuByTime: form.welcomeDanmuByTime
      .filter((item) => item.key)
      .map((item) => ({ ...item, random: true, danmu: cleanList(item.danmu) })),
    cronDanmuList: form.cronDanmuList
      .filter((item) => item.cron.trim())
      .map((item) => ({ ...item, cron: item.cron.trim(), danmu: cleanList(item.danmu) })),
  };
}

function restoreWelcomeExample(): void {
  form.welcomeDanmu = ['欢迎 {user}，你来啦～', '{user} 来得正好，一起看直播吧！'];
}

function restoreGiftExamples(): void {
  form.thanksGiftTemplate = '感谢{{.Username}}的{{.GiftSummary}}';
  form.thanksGiftAtTemplate = '感谢{{.GiftSummary}}';
  form.thanksGiftBossTemplate = '感谢{{.Username}}老板的大力支持！';
}

function assignForm(next: BehaviorProfileForm): void {
  Object.assign(form, next);
}

function openCreateModal(): void {
  editingId.value = null;
  keywordEditorValid.value = true;
  specificWelcomeEditorValid.value = true;
  assignForm(makeEmptyForm());
  showModal.value = true;
}

function openEditModal(row: BehaviorProfile): void {
  editingId.value = row.id;
  keywordEditorValid.value = true;
  specificWelcomeEditorValid.value = true;
  const { id, createdAt, updatedAt, ...fields } = row;
  void id;
  void createdAt;
  void updatedAt;
  assignForm(normalizeProfileForm(fields));
  showModal.value = true;
}

async function handleSave(): Promise<void> {
  if (formError.value) {
    message.warning(formError.value);
    return;
  }
  saving.value = true;
  try {
    const payload = buildPayload();
    if (editingId.value === null) {
      await store.create(payload);
      message.success(t('views.behaviorProfiles.created'));
    } else {
      await store.update(editingId.value, payload);
      message.success(t('views.behaviorProfiles.updated'));
    }
    showModal.value = false;
    if (typeof route.query.returnTo === 'string') await router.push(route.query.returnTo);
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

const enabledFeatureCount = (profile: BehaviorProfile): number => [
  profile.keywordReply, profile.interactWord, profile.interactWordByTime, profile.thanksGift,
  profile.cronDanmu, profile.drawByLot, profile.signInEnable, profile.danmuCntEnable,
].filter(Boolean).length;

onMounted(async () => {
  await handleRefresh();
  if (route.query.create === '1') openCreateModal();
});
</script>

<template>
  <div class="profiles-page page-stack">
    <section class="page-hero profiles-hero">
      <div><n-tag round :bordered="false" type="success">{{ t('views.behaviorProfiles.eyebrow') }}</n-tag><h1>{{ t('views.behaviorProfiles.title') }}</h1><p>{{ t('views.behaviorProfiles.subtitle') }}</p></div>
      <n-space>
        <n-button secondary data-testid="refresh-profiles" @click="handleRefresh">
          {{ t('views.behaviorProfiles.refresh') }}
        </n-button>
        <n-button type="primary" size="large" data-testid="create-profile" @click="openCreateModal">
          {{ t('views.behaviorProfiles.create') }}
        </n-button>
      </n-space>
    </section>

    <n-spin :show="store.loading">
      <n-empty v-if="!store.loading && store.items.length === 0" class="profiles-empty" :description="t('views.behaviorProfiles.empty')">
        <template #extra><n-button type="primary" @click="openCreateModal">{{ t('views.behaviorProfiles.createFirst') }}</n-button></template>
      </n-empty>
      <n-grid v-else cols="1 s:2 l:3" responsive="screen" :x-gap="18" :y-gap="18">
        <n-grid-item v-for="profile in store.items" :key="profile.id">
          <n-card class="profile-card" :bordered="false" hoverable>
            <div class="profile-card__head"><span class="profile-mark">话</span><div><h3>{{ profile.name }}</h3><n-text depth="3">{{ t('views.behaviorProfiles.updatedAt', { time: formatUnixLike(profile.updatedAt) }) }}</n-text></div></div>
            <p>{{ t('views.behaviorProfiles.featureSummary', { count: enabledFeatureCount(profile) }) }}</p>
            <n-space>
              <n-tag v-if="profile.interactWord" size="small" round :bordered="false" type="success">{{ t('views.behaviorProfiles.tagWelcome') }}</n-tag>
              <n-tag v-if="profile.keywordReply" size="small" round :bordered="false" type="info">{{ t('views.behaviorProfiles.tagKeyword') }}</n-tag>
              <n-tag v-if="profile.thanksGift" size="small" round :bordered="false" type="warning">{{ t('views.behaviorProfiles.tagGift') }}</n-tag>
              <n-tag v-if="profile.cronDanmu" size="small" round :bordered="false">{{ t('views.behaviorProfiles.tagSchedule') }}</n-tag>
            </n-space>
            <template #footer>
              <n-space justify="space-between">
                <n-button secondary type="primary" @click="openEditModal(profile)" :data-testid="`edit-profile-${profile.id}`">{{ t('views.behaviorProfiles.edit') }}</n-button>
                <n-popconfirm @positive-click="handleDelete(profile)">
                  <template #trigger><n-button quaternary type="error" :data-testid="`delete-profile-${profile.id}`">{{ t('views.behaviorProfiles.delete') }}</n-button></template>
                  {{ t('views.behaviorProfiles.deleteConfirm') }}
                </n-popconfirm>
              </n-space>
            </template>
          </n-card>
        </n-grid-item>
      </n-grid>
    </n-spin>

    <n-modal
      v-model:show="showModal"
    >
      <n-card
        :title="modalTitle"
        class="profile-editor-modal"
        content-class="profile-editor-modal__content"
        footer-class="profile-editor-modal__footer"
        style="width: 880px; max-width: 94vw"
        role="dialog"
        aria-modal="true"
      >
        <n-form label-placement="top">
        <n-form-item :label="t('views.behaviorProfiles.name')" required>
          <n-input
            v-model:value="form.name"
            data-testid="profile-name"
            :placeholder="t('views.behaviorProfiles.namePlaceholder')"
          />
        </n-form-item>

        <n-alert type="info" :bordered="false" class="profile-guide">
          {{ t('views.behaviorProfiles.guide') }}
        </n-alert>

        <n-collapse :default-expanded-names="['welcome', 'giftThanks']">
          <!-- General -->
          <n-collapse-item :title="t('views.behaviorProfiles.sections.general')" name="general">
            <n-form-item :label="t('views.behaviorProfiles.fields.danmuLen')">
              <n-input-number v-model:value="form.danmuLen" :min="1" :max="100" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.entryMsg')">
              <n-input v-model:value="form.entryMsg" type="textarea" :autosize="{ minRows: 1 }" :placeholder="t('views.behaviorProfiles.placeholders.entryMsg')" />
              <template #feedback>{{ t('views.behaviorProfiles.hints.entryMsg') }}</template>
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
            <p class="section-hint">{{ t('views.behaviorProfiles.hints.keyword') }}</p>
            <n-form-item :label="t('views.behaviorProfiles.fields.keywordReply')">
              <n-switch v-model:value="form.keywordReply" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.keywordReplyList')">
              <key-value-editor
                v-model="form.keywordReplyList"
                :key-placeholder="t('views.behaviorProfiles.placeholders.keyword')"
                :value-placeholder="t('views.behaviorProfiles.placeholders.keywordReply')"
                @validity-change="keywordEditorValid = $event"
              />
            </n-form-item>
          </n-collapse-item>

          <!-- Robot / talk -->
          <n-collapse-item :title="t('views.behaviorProfiles.sections.robot')" name="robot">
            <p class="section-hint">{{ t('views.behaviorProfiles.hints.robot') }}</p>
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
            <n-alert type="success" :bordered="false" class="section-alert">
              {{ t('views.behaviorProfiles.hints.welcome') }}
            </n-alert>
            <n-form-item :label="t('views.behaviorProfiles.fields.interactWord')">
              <n-switch v-model:value="form.interactWord" />
              <template #feedback>{{ t('views.behaviorProfiles.hints.interactWord') }}</template>
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.welcomeUseAt')">
              <n-switch v-model:value="form.welcomeUseAt" />
              <template #feedback>{{ t('views.behaviorProfiles.hints.welcomeUseAt') }}</template>
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.welcomeDanmu')">
              <div class="editor-stack">
                <string-list-editor v-model="form.welcomeDanmu" :placeholder="t('views.behaviorProfiles.placeholders.welcome')" />
                <n-button size="tiny" quaternary type="primary" @click="restoreWelcomeExample">
                  {{ t('views.behaviorProfiles.restoreExample') }}
                </n-button>
              </div>
              <template #feedback>{{ t('views.behaviorProfiles.hints.welcomeTemplate') }}</template>
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.interactWordByTime')">
              <n-switch v-model:value="form.interactWordByTime" :disabled="!welcomeEnabled" />
            </n-form-item>
            <n-form-item v-if="form.interactWordByTime" :label="t('views.behaviorProfiles.fields.welcomeDanmuByTime')">
              <welcome-by-time-editor v-model="form.welcomeDanmuByTime" />
              <template #feedback>{{ t('views.behaviorProfiles.hints.timedWelcome') }}</template>
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.entryEffect')">
              <n-switch v-model:value="form.entryEffect" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.welcomeHighWealthy')">
              <n-switch v-model:value="form.welcomeHighWealthy" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.welcomeHighWealthyLevel')">
              <n-input-number v-model:value="form.welcomeHighWealthyLevel" :min="0" :disabled="!form.welcomeHighWealthy" />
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
              <string-list-editor v-model="form.focusDanmu" :placeholder="t('views.behaviorProfiles.placeholders.focus')" />
              <template #feedback>{{ t('views.behaviorProfiles.hints.focusDanmu') }}</template>
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.welcomeSwitch')">
              <n-switch v-model:value="form.welcomeSwitch" />
            </n-form-item>
            <n-form-item v-if="form.welcomeSwitch" :label="t('views.behaviorProfiles.fields.welcomeString')">
              <key-value-editor
                v-model="form.welcomeString"
                :key-placeholder="t('views.behaviorProfiles.placeholders.uid')"
                :value-placeholder="t('views.behaviorProfiles.placeholders.specificWelcome')"
                @validity-change="specificWelcomeEditorValid = $event"
              />
              <template #feedback>{{ t('views.behaviorProfiles.hints.welcomeString') }}</template>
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
            <n-alert type="warning" :bordered="false" class="section-alert">
              {{ t('views.behaviorProfiles.hints.gift') }}
            </n-alert>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksGift')">
              <n-switch v-model:value="form.thanksGift" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksGiftUseAt')">
              <n-switch v-model:value="form.thanksGiftUseAt" :disabled="!form.thanksGift" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksGiftTimeout')">
              <n-input-number v-model:value="form.thanksGiftTimeout" :min="1" :disabled="!form.thanksGift" />
              <template #feedback>{{ t('views.behaviorProfiles.hints.giftTimeout') }}</template>
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksBlindBoxTimeout')">
              <n-input-number v-model:value="form.thanksBlindBoxTimeout" :min="1" :disabled="!form.thanksGift" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksMinCost')">
              <n-input-number v-model:value="form.thanksMinCost" :min="0" :disabled="!form.thanksGift" />
              <template #feedback>{{ t('views.behaviorProfiles.hints.giftCost') }}</template>
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.blindBoxProfitLossStat')">
              <n-switch v-model:value="form.blindBoxProfitLossStat" :disabled="!form.thanksGift" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksGiftTemplate')">
              <n-input v-model:value="form.thanksGiftTemplate" type="textarea" :autosize="{ minRows: 1, maxRows: 3 }" :disabled="!form.thanksGift" :placeholder="t('views.behaviorProfiles.placeholders.giftTemplate')" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksGiftAtTemplate')">
              <n-input v-model:value="form.thanksGiftAtTemplate" type="textarea" :autosize="{ minRows: 1, maxRows: 3 }" :disabled="!form.thanksGift || !form.thanksGiftUseAt" :placeholder="t('views.behaviorProfiles.placeholders.giftAtTemplate')" />
            </n-form-item>
            <n-form-item :label="t('views.behaviorProfiles.fields.thanksGiftBossTemplate')">
              <div class="editor-stack">
                <n-input v-model:value="form.thanksGiftBossTemplate" type="textarea" :autosize="{ minRows: 1, maxRows: 3 }" :disabled="!form.thanksGift" :placeholder="t('views.behaviorProfiles.placeholders.giftBossTemplate')" />
                <n-button size="tiny" quaternary type="primary" :disabled="!form.thanksGift" @click="restoreGiftExamples">
                  {{ t('views.behaviorProfiles.restoreExample') }}
                </n-button>
              </div>
              <template #feedback>{{ t('views.behaviorProfiles.hints.giftTemplate') }}</template>
            </n-form-item>
          </n-collapse-item>

          <!-- Cron danmu -->
          <n-collapse-item :title="t('views.behaviorProfiles.sections.cron')" name="cron">
            <p class="section-hint">{{ t('views.behaviorProfiles.hints.cron') }}</p>
            <n-form-item :label="t('views.behaviorProfiles.fields.cronDanmu')">
              <n-switch v-model:value="form.cronDanmu" />
            </n-form-item>
            <n-form-item v-if="form.cronDanmu" :label="t('views.behaviorProfiles.fields.cronDanmuList')">
              <cron-danmu-editor v-model="form.cronDanmuList" />
            </n-form-item>
          </n-collapse-item>

          <!-- Draw / sign-in -->
          <n-collapse-item :title="t('views.behaviorProfiles.sections.drawSignin')" name="drawSignin">
            <p class="section-hint">{{ t('views.behaviorProfiles.hints.drawSignin') }}</p>
            <n-form-item :label="t('views.behaviorProfiles.fields.drawByLot')">
              <n-switch v-model:value="form.drawByLot" />
            </n-form-item>
            <n-form-item v-if="form.drawByLot" :label="t('views.behaviorProfiles.fields.drawLotsList')">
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
              :disabled="!!formError"
              @click="handleSave"
            >
              {{ t('views.behaviorProfiles.save') }}
            </n-button>
          </n-space>
        </template>
      </n-card>
    </n-modal>
  </div>
</template>

<style scoped>
.profiles-page { max-width: 1180px; margin: 0 auto; }
.profiles-hero { background: linear-gradient(135deg, rgba(24,160,88,.11), rgba(251,114,153,.08)); }
.profiles-empty { padding: 80px 24px; border: 1px dashed var(--border-color); border-radius: 18px; background: var(--surface-color); }
.profile-card { height: 100%; border: 1px solid var(--border-color); }
.profile-card__head { display: flex; align-items: center; gap: 12px; }.profile-card__head h3 { margin: 0 0 3px; font-size: 18px; }
.profile-mark { width: 44px; height: 44px; display: grid; place-items: center; border-radius: 14px; color: #18a058; background: #e8f8f0; font-weight: 800; }
.profile-card > p { margin: 20px 0 14px; color: var(--muted-color); }
.profile-guide { margin-bottom: 18px; }
.section-alert { margin-bottom: 16px; }
.section-hint { margin: 0 0 16px; color: var(--muted-color); line-height: 1.6; }
.editor-stack { display: flex; flex-direction: column; align-items: flex-start; gap: 6px; width: 100%; }
:global(.profile-editor-modal.n-card) { max-height: calc(100vh - 32px); }
:global(.profile-editor-modal__content) {
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
}
:global(.profile-editor-modal__footer) { flex: 0 0 auto; border-top: 1px solid var(--border-color); }
.editor-stack > :first-child { width: 100%; }
</style>
