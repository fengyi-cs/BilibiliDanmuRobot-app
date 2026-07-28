<template>
  <div class="home-page page-stack">
    <section class="home-hero">
      <div>
        <n-text depth="3">{{ t('views.dashboard.welcomeBack') }}</n-text>
        <h1>{{ t('views.dashboard.heroTitle') }}</h1>
        <p>{{ heroSummary }}</p>
        <n-space class="hero-actions">
          <n-button type="primary" size="large" @click="router.push({ name: 'InstanceNew' })">
            {{ t('views.dashboard.createBot') }}
          </n-button>
          <n-button secondary size="large" @click="router.push({ name: 'Instances' })" data-testid="dashboard-manage-instances-btn">
            {{ t('views.dashboard.viewRooms') }}
          </n-button>
        </n-space>
      </div>
      <div class="hero-orbit" aria-hidden="true">
        <div class="orbit-center">B</div>
        <span class="orbit-dot orbit-dot--one">AI</span>
        <span class="orbit-dot orbit-dot--two">弹</span>
        <span class="orbit-dot orbit-dot--three">♥</span>
      </div>
    </section>

    <n-grid cols="2 m:4" responsive="screen" :x-gap="14" :y-gap="14">
      <n-grid-item v-for="metric in metrics" :key="metric.label">
        <n-card class="metric-card" :bordered="false">
          <div class="metric-card__top"><span :class="['metric-icon', `metric-icon--${metric.tone}`]">{{ metric.icon }}</span><n-text depth="3">{{ metric.label }}</n-text></div>
          <strong>{{ metric.value }}</strong>
          <span class="metric-card__hint">{{ metric.hint }}</span>
        </n-card>
      </n-grid-item>
    </n-grid>

    <n-grid cols="1 l:5" responsive="screen" :x-gap="20" :y-gap="20">
      <n-grid-item span="1 l:3">
        <n-card :bordered="false" class="rooms-card">
          <template #header>
            <div>
              <h2>{{ t('views.dashboard.yourRooms') }}</h2>
              <n-text depth="3">{{ t('views.dashboard.yourRoomsHint') }}</n-text>
            </div>
          </template>
          <template #header-extra>
            <n-button quaternary :loading="loading" @click="fetchData" data-testid="dashboard-refresh-btn">{{ t('views.dashboard.refresh') }}</n-button>
          </template>

          <n-spin :show="loading && isFirstLoad">
            <n-empty v-if="!loading && instances.length === 0" :description="t('views.dashboard.noRooms')" class="rooms-empty">
              <template #extra><n-button type="primary" @click="router.push({ name: 'InstanceNew' })">{{ t('views.dashboard.createFirstRoom') }}</n-button></template>
            </n-empty>
            <div v-else class="room-list">
              <button v-for="room in visibleInstances" :key="room.roomId" class="room-row" @click="goRoom(room.roomId)">
                <span :class="['room-state', `room-state--${room.state}`]"></span>
                <span class="room-main">
                  <strong>{{ room.alias || t('views.dashboard.roomFallback', { roomId: room.roomId }) }}</strong>
                  <small>Room {{ room.roomId }} · {{ botLabel(room.botAccountId) }}</small>
                </span>
                <n-tag size="small" round :bordered="false" :type="stateType(room.state)">{{ stateLabel(room.state) }}</n-tag>
                <span class="room-arrow">›</span>
              </button>
            </div>
          </n-spin>
          <template v-if="instances.length > 5" #footer>
            <n-button block text type="primary" @click="router.push({ name: 'Instances' })">{{ t('views.dashboard.viewAllRooms', { count: instances.length }) }}</n-button>
          </template>
        </n-card>
      </n-grid-item>

      <n-grid-item span="1 l:2">
        <n-card :bordered="false" class="setup-card">
          <template #header>
            <div>
              <h2>{{ setupComplete ? t('views.dashboard.setupComplete') : t('views.dashboard.getReady') }}</h2>
              <n-text depth="3">{{ setupComplete ? t('views.dashboard.setupCompleteHint') : t('views.dashboard.getReadyHint') }}</n-text>
            </div>
          </template>
          <n-progress type="line" :percentage="setupPercentage" :show-indicator="false" :height="7" border-radius="4px" />
          <div class="setup-list">
            <button v-for="step in setupSteps" :key="step.label" class="setup-step" @click="router.push(step.route)">
              <span :class="['setup-check', { 'setup-check--done': step.done }]">{{ step.done ? '✓' : step.index }}</span>
              <span><strong>{{ step.label }}</strong><small>{{ step.description }}</small></span>
              <span class="room-arrow">›</span>
            </button>
          </div>
        </n-card>
      </n-grid-item>
    </n-grid>

    <n-card v-if="aiStats && aiStats.global.total > 0" :bordered="false" class="ai-insight-card">
      <div class="ai-insight-head">
        <div><n-tag type="info" round :bordered="false">AI</n-tag><h2>{{ t('views.dashboard.aiStats.title') }}</h2><p>{{ t('views.dashboard.aiInsightHint') }}</p></div>
        <n-button secondary @click="router.push({ name: 'AITemplates' })">{{ t('views.dashboard.manageAi') }}</n-button>
      </div>
      <n-grid cols="2 m:4" responsive="screen" :x-gap="20" :y-gap="14">
        <n-grid-item><n-statistic :label="t('views.dashboard.aiStats.totalCalls')" :value="aiStats.global.total" /></n-grid-item>
        <n-grid-item><n-statistic :label="t('views.dashboard.aiStats.successCalls')" :value="aiStats.global.success" /></n-grid-item>
        <n-grid-item><n-statistic :label="t('views.dashboard.aiStats.avgLatency')" :value="`${aiStats.global.avgLatencyMs} ms`" /></n-grid-item>
        <n-grid-item><n-statistic :label="t('views.dashboard.aiStats.tokens')" :value="aiStats.global.tokens" /></n-grid-item>
      </n-grid>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { NButton, NCard, NEmpty, NGrid, NGridItem, NProgress, NSpace, NSpin, NStatistic, NTag, NText } from 'naive-ui'
import { getMonitorOverview, getMonitorInstances, type MonitorOverview } from '../api/monitor'
import type { InstanceState, InstanceStatus } from '../api/types'
import { listBotAccounts } from '../api/botAccounts'
import { listAITemplates } from '../api/aiTemplates'
import { getSystemInfo, type SystemInfo } from '../api/system'
import { getAIStats, type AIStatsResponse } from '../api/aiStats'
import type { AITemplate, BotAccount } from '../api/types'

const router = useRouter()
const { t } = useI18n()
const overview = ref<MonitorOverview>({ total: 0, running: 0, stopped: 0, error: 0 })
const instances = ref<InstanceStatus[]>([])
const botAccounts = ref<BotAccount[]>([])
const aiTemplates = ref<AITemplate[]>([])
const systemInfo = ref<SystemInfo | null>(null)
const aiStats = ref<AIStatsResponse | null>(null)
const loading = ref(false)
const isFirstLoad = ref(true)

const formatDuration = (seconds: number) => {
  if (!Number.isFinite(seconds) || seconds <= 0) return '—'
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  if (days) return `${days}d ${hours}h`
  if (hours) return `${hours}h ${minutes}m`
  return `${minutes}m`
}
const boundAccounts = computed(() => botAccounts.value.filter(account => account.cookieStatus === 'bound'))
const visibleInstances = computed(() => instances.value.slice(0, 5))
const heroSummary = computed(() => overview.value.running > 0
  ? t('views.dashboard.heroRunning', { count: overview.value.running })
  : instances.value.length ? t('views.dashboard.heroIdle') : t('views.dashboard.heroEmpty'))
const metrics = computed(() => [
  { label: t('views.dashboard.totalInstances'), value: overview.value.total, hint: t('views.dashboard.metricRoomsHint'), icon: '播', tone: 'pink' },
  { label: t('views.dashboard.running'), value: overview.value.running, hint: t('views.dashboard.metricRunningHint'), icon: '●', tone: 'green' },
  { label: t('views.dashboard.botAccounts'), value: boundAccounts.value.length, hint: t('views.dashboard.metricAccountsHint'), icon: '人', tone: 'blue' },
  { label: t('views.dashboard.stats.systemUptime'), value: formatDuration(systemInfo.value?.uptime || 0), hint: t('views.dashboard.metricUptimeHint'), icon: '时', tone: 'purple' },
])
const setupSteps = computed(() => [
  { index: 1, done: boundAccounts.value.length > 0, label: t('views.dashboard.setupAccount'), description: t('views.dashboard.setupAccountHint'), route: '/bot-accounts' },
  { index: 2, done: aiTemplates.value.length > 0, label: t('views.dashboard.setupAi'), description: t('views.dashboard.setupAiHint'), route: '/ai-templates?create=1' },
  { index: 3, done: instances.value.length > 0, label: t('views.dashboard.setupRoom'), description: t('views.dashboard.setupRoomHint'), route: '/instances/new' },
  { index: 4, done: overview.value.running > 0, label: t('views.dashboard.setupLaunch'), description: t('views.dashboard.setupLaunchHint'), route: '/instances' },
])
const setupPercentage = computed(() => Math.round(setupSteps.value.filter(step => step.done).length / setupSteps.value.length * 100))
const setupComplete = computed(() => setupPercentage.value === 100)
const botById = computed(() => new Map(botAccounts.value.map(account => [account.id, account])))
const botLabel = (id?: string) => id ? botById.value.get(id)?.alias || t('views.dashboard.botBound') : t('views.dashboard.botMissing')
const stateType = (state: InstanceState) => state === 'running' ? 'success' : state === 'failed' ? 'error' : state === 'backoff' ? 'warning' : state === 'starting' ? 'info' : 'default'
const stateLabel = (state: InstanceState) => t(`views.dashboard.state.${state}`)
const goRoom = (roomId: number) => router.push({ name: 'InstanceDetail', params: { roomId: String(roomId) } })

const fetchData = async () => {
  loading.value = true
  const [overviewRes, instancesRes, accountsRes, templatesRes, systemRes, statsRes] = await Promise.allSettled([
    getMonitorOverview(), getMonitorInstances(), listBotAccounts(), listAITemplates(), getSystemInfo(), getAIStats(),
  ])
  if (overviewRes.status === 'fulfilled' && overviewRes.value.code && overviewRes.value.data) overview.value = overviewRes.value.data
  if (instancesRes.status === 'fulfilled' && instancesRes.value.code && instancesRes.value.data) instances.value = instancesRes.value.data
  if (accountsRes.status === 'fulfilled' && accountsRes.value.code && accountsRes.value.data) botAccounts.value = accountsRes.value.data
  if (templatesRes.status === 'fulfilled' && templatesRes.value.code && templatesRes.value.data) aiTemplates.value = templatesRes.value.data
  if (systemRes.status === 'fulfilled' && systemRes.value.code && systemRes.value.data) systemInfo.value = systemRes.value.data
  if (statsRes.status === 'fulfilled' && statsRes.value.code && statsRes.value.data) aiStats.value = statsRes.value.data
  loading.value = false
  isFirstLoad.value = false
}
onMounted(fetchData)
</script>

<style scoped>
.home-page { max-width: 1240px; margin: 0 auto; }
.home-hero { min-height: 265px; padding: 38px 48px; display: flex; align-items: center; justify-content: space-between; overflow: hidden; border: 1px solid var(--border-color); border-radius: 24px; background: radial-gradient(circle at 82% 30%, rgba(124, 110, 230, .16), transparent 30%), linear-gradient(135deg, rgba(251, 114, 153, .14), var(--surface-color) 60%); }
.home-hero h1 { margin: 8px 0 10px; font-size: clamp(30px, 4vw, 46px); letter-spacing: -.045em; }
.home-hero p { max-width: 580px; margin: 0; color: var(--muted-color); font-size: 16px; line-height: 1.7; }
.hero-actions { margin-top: 24px; }
.hero-orbit { position: relative; width: 210px; height: 190px; flex: 0 0 210px; }
.hero-orbit::before, .hero-orbit::after { content: ''; position: absolute; inset: 22px; border: 1px solid rgba(124, 110, 230, .22); border-radius: 50%; transform: rotate(-18deg); }
.hero-orbit::after { inset: 45px 5px; transform: rotate(35deg); }
.orbit-center { position: absolute; inset: 60px 70px; display: grid; place-items: center; border-radius: 28px; color: white; font-size: 40px; font-weight: 900; background: linear-gradient(135deg, #fb7299, #7c6ee6); box-shadow: 0 20px 45px rgba(124, 110, 230, .25); }
.orbit-dot { position: absolute; width: 40px; height: 40px; display: grid; place-items: center; border-radius: 14px; background: var(--surface-color); box-shadow: 0 9px 25px rgba(50, 55, 80, .12); font-size: 12px; font-weight: 800; }
.orbit-dot--one { top: 12px; right: 25px; color: #7c6ee6; }.orbit-dot--two { left: 2px; bottom: 27px; color: #4e73df; }.orbit-dot--three { right: 0; bottom: 18px; color: #e95a86; }
.metric-card { height: 100%; border: 1px solid var(--border-color); }
.metric-card__top { display: flex; align-items: center; gap: 9px; }
.metric-card strong { display: block; margin: 15px 0 3px; font-size: 29px; line-height: 1; }
.metric-card__hint { color: var(--muted-color); font-size: 11px; }
.metric-icon { width: 28px; height: 28px; display: grid; place-items: center; border-radius: 9px; font-size: 11px; font-weight: 800; }.metric-icon--pink{color:#e95a86;background:#fff0f5}.metric-icon--green{color:#18a058;background:#e8f8f0}.metric-icon--blue{color:#4e73df;background:#edf2ff}.metric-icon--purple{color:#7c6ee6;background:#f1efff}
.rooms-card, .setup-card, .ai-insight-card { height: 100%; border: 1px solid var(--border-color); }
.rooms-card h2, .setup-card h2, .ai-insight-card h2 { margin: 0 0 3px; font-size: 19px; }
.room-list { display: grid; }
.room-row { width: 100%; display: flex; align-items: center; gap: 13px; padding: 15px 4px; border: 0; border-bottom: 1px solid var(--border-color); color: inherit; background: transparent; text-align: left; cursor: pointer; }
.room-row:last-child { border-bottom: 0; }.room-row:hover .room-main strong { color: #e95a86; }
.room-state { width: 9px; height: 9px; border-radius: 50%; background: #aab0bd; }.room-state--running{background:#18a058;box-shadow:0 0 0 5px rgba(24,160,88,.12)}.room-state--failed{background:#d03050}.room-state--backoff{background:#f0a020}
.room-main { min-width: 0; flex: 1; }.room-main strong,.room-main small { display: block; }.room-main small { margin-top: 3px; color: var(--muted-color); }.room-arrow { color: var(--muted-color); font-size: 22px; }
.rooms-empty { padding: 54px 0; }
.setup-list { margin-top: 14px; display: grid; }
.setup-step { display: flex; align-items: center; gap: 12px; padding: 14px 0; border: 0; border-bottom: 1px solid var(--border-color); color: inherit; background: transparent; text-align: left; cursor: pointer; }.setup-step:last-child{border-bottom:0}.setup-step>span:nth-child(2){min-width:0;flex:1}.setup-step strong,.setup-step small{display:block}.setup-step small{margin-top:3px;color:var(--muted-color)}
.setup-check { width: 30px; height: 30px; display: grid; place-items: center; border: 1px solid var(--border-color); border-radius: 10px; color: var(--muted-color); font-weight: 700; }.setup-check--done{color:white;background:#18a058;border-color:#18a058}
.ai-insight-head { display: flex; align-items: center; justify-content: space-between; gap: 20px; margin-bottom: 24px; }.ai-insight-head>div{display:flex;align-items:center;gap:10px;flex-wrap:wrap}.ai-insight-head p{width:100%;margin:0;color:var(--muted-color)}
@media(max-width:760px){.home-hero{padding:30px 24px}.hero-orbit{display:none}.ai-insight-head{align-items:flex-start;flex-direction:column}.room-row .n-tag{display:none}}
</style>
