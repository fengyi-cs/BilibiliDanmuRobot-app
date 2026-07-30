<template>
  <div class="manual-page">
    <section class="page-hero manual-hero">
      <div>
        <n-text depth="3" class="eyebrow">{{ t('views.userManual.eyebrow') }}</n-text>
        <h1>{{ t('views.userManual.title') }}</h1>
        <p>{{ t('views.userManual.subtitle') }}</p>
      </div>
      <n-button type="primary" @click="router.push({ name: 'Instances' })">
        {{ t('views.userManual.configureRoom') }}
      </n-button>
    </section>

    <n-grid cols="1 m:3" responsive="screen" :x-gap="16" :y-gap="16">
      <n-grid-item v-for="fact in facts" :key="fact.title">
        <n-card :bordered="false" class="fact-card">
          <strong>{{ fact.title }}</strong>
          <p>{{ fact.description }}</p>
        </n-card>
      </n-grid-item>
    </n-grid>

    <n-card id="viewer-commands" :bordered="false" class="manual-card">
      <template #header>
        <div><h2>{{ t('views.userManual.viewerCommandsTitle') }}</h2><n-text depth="3">{{ t('views.userManual.viewerCommandsHint') }}</n-text></div>
      </template>
      <n-data-table :columns="columns" :data="viewerCommands" :pagination="false" :scroll-x="820" />
    </n-card>

    <n-card id="live-commands" :bordered="false" class="manual-card">
      <template #header>
        <div><h2>{{ t('views.userManual.adminCommandsTitle') }}</h2><n-text depth="3">{{ t('views.userManual.adminCommandsHint') }}</n-text></div>
      </template>
      <n-alert type="warning" :bordered="false" class="runtime-warning">
        {{ t('views.userManual.runtimeOnlyWarning') }}
      </n-alert>
      <n-data-table :columns="columns" :data="adminCommands" :pagination="false" :scroll-x="820" />
    </n-card>

    <n-card :bordered="false" class="manual-card">
      <template #header>
        <div><h2>{{ t('views.userManual.permissionTitle') }}</h2><n-text depth="3">{{ t('views.userManual.permissionHint') }}</n-text></div>
      </template>
      <ol class="steps">
        <li>{{ t('views.userManual.permissionStep1') }}</li>
        <li>{{ t('views.userManual.permissionStep2') }}</li>
        <li>{{ t('views.userManual.permissionStep3') }}</li>
        <li>{{ t('views.userManual.permissionStep4') }}</li>
      </ol>
      <n-alert type="info" :bordered="false">{{ t('views.userManual.permissionScope') }}</n-alert>
    </n-card>

    <n-card :bordered="false" class="manual-card">
      <template #header><h2>{{ t('views.userManual.configFlowTitle') }}</h2></template>
      <div class="flow-grid">
        <div><strong>1. {{ t('views.userManual.configFlowSaved') }}</strong><p>{{ t('views.userManual.configFlowSavedHint') }}</p></div>
        <div><strong>2. {{ t('views.userManual.configFlowMerged') }}</strong><p>{{ t('views.userManual.configFlowMergedHint') }}</p></div>
        <div><strong>3. {{ t('views.userManual.configFlowRuntime') }}</strong><p>{{ t('views.userManual.configFlowRuntimeHint') }}</p></div>
      </div>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { computed, h } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { NAlert, NButton, NCard, NCode, NDataTable, NGrid, NGridItem, NTag, NText, type DataTableColumns } from 'naive-ui';

type CommandRow = { command: string; audience: string; prerequisite: string; effect: string; admin?: boolean };

const { t } = useI18n();
const router = useRouter();

const facts = computed(() => [
  { title: t('views.userManual.factExactTitle'), description: t('views.userManual.factExactDescription') },
  { title: t('views.userManual.factPermissionTitle'), description: t('views.userManual.factPermissionDescription') },
  { title: t('views.userManual.factRestartTitle'), description: t('views.userManual.factRestartDescription') },
]);

const viewerCommands = computed<CommandRow[]>(() => [
  { command: '@帮助', audience: t('views.userManual.audienceEveryone'), prerequisite: t('views.userManual.prerequisiteAlways'), effect: t('views.userManual.effectHelp') },
  { command: '@我是谁', audience: t('views.userManual.audienceEveryone'), prerequisite: t('views.userManual.prerequisiteAlways'), effect: t('views.userManual.effectIdentity') },
  { command: t('views.userManual.commandAi'), audience: t('views.userManual.audienceEveryone'), prerequisite: t('views.userManual.prerequisiteAi'), effect: t('views.userManual.effectAi') },
  { command: t('views.userManual.commandKeyword'), audience: t('views.userManual.audienceEveryone'), prerequisite: t('views.userManual.prerequisiteKeyword'), effect: t('views.userManual.effectKeyword') },
  { command: '签到 / 打卡', audience: t('views.userManual.audienceEveryone'), prerequisite: t('views.userManual.prerequisiteSignin'), effect: t('views.userManual.effectSignin') },
  { command: '查询弹幕', audience: t('views.userManual.audienceEveryone'), prerequisite: t('views.userManual.prerequisiteDanmuCount'), effect: t('views.userManual.effectDanmuCount') },
  { command: '抽签', audience: t('views.userManual.audienceEveryone'), prerequisite: t('views.userManual.prerequisiteDraw'), effect: t('views.userManual.effectDraw') },
  { command: 'X月盲盒', audience: t('views.userManual.audienceEveryone'), prerequisite: t('views.userManual.prerequisiteBlindBox'), effect: t('views.userManual.effectBlindBox') },
]);

const adminCommands = computed<CommandRow[]>(() => {
  const specs: Array<[string, string]> = [
    ['关闭欢迎弹幕', 'effectWelcomeOff'], ['开启欢迎弹幕', 'effectWelcomeOn'],
    ['关闭礼物感谢', 'effectGiftOff'], ['开启礼物感谢', 'effectGiftOn'],
    ['关闭关键词回复', 'effectKeywordOff'], ['开启关键词回复', 'effectKeywordOn'],
    ['关闭定时弹幕', 'effectCronOff'], ['开启定时弹幕', 'effectCronOn'],
  ];
  const switches = specs.map(([command, effect]) => ({
    command,
    audience: t('views.userManual.audienceControllers'),
    prerequisite: t('views.userManual.prerequisiteWorkerRunning'),
    effect: t(`views.userManual.${effect}`),
    admin: true,
  }));
  switches.push({
    command: t('views.userManual.commandConfigCheck'),
    audience: t('views.userManual.audienceControllers'),
    prerequisite: t('views.userManual.prerequisiteWorkerRunning'),
    effect: t('views.userManual.effectConfigCheck'),
    admin: true,
  });
  return switches;
});

const columns = computed<DataTableColumns<CommandRow>>(() => [
  { title: t('views.userManual.columnCommand'), key: 'command', width: 190, render: (row) => h(NCode, { code: row.command, language: 'text' }) },
  { title: t('views.userManual.columnAudience'), key: 'audience', width: 170, render: (row) => h(NTag, { size: 'small', type: row.admin ? 'warning' : 'info', bordered: false }, { default: () => row.audience }) },
  { title: t('views.userManual.columnPrerequisite'), key: 'prerequisite', width: 220 },
  { title: t('views.userManual.columnEffect'), key: 'effect', minWidth: 280 },
]);
</script>

<style scoped>
.manual-page { max-width: 1180px; margin: 0 auto; display: flex; flex-direction: column; gap: 20px; }
.manual-hero { background: linear-gradient(135deg, rgba(124,110,230,.13), rgba(78,115,223,.1)); }
.manual-hero h1 { margin: 5px 0 8px; }.manual-hero p { max-width: 760px; margin: 0; }
.eyebrow { font-size: 12px; font-weight: 700; letter-spacing: .08em; text-transform: uppercase; }
.fact-card, .manual-card { border: 1px solid var(--border-color); }
.fact-card { height: 100%; }.fact-card strong { font-size: 16px; }.fact-card p { margin: 8px 0 0; color: var(--muted-color); line-height: 1.65; }
.manual-card h2 { margin: 0 0 4px; }.runtime-warning { margin-bottom: 16px; }
.steps { margin: 0 0 18px; padding-left: 24px; }.steps li { margin: 10px 0; line-height: 1.65; }
.flow-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 14px; }
.flow-grid > div { padding: 16px; border-radius: 14px; background: var(--subtle-color); }
.flow-grid p { margin: 7px 0 0; color: var(--muted-color); line-height: 1.6; }
@media(max-width:800px){.flow-grid{grid-template-columns:1fr}}
</style>
