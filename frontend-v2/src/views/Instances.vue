<template>
  <div class="instances-page page-stack">
    <section class="page-hero instances-hero">
      <div><n-tag round :bordered="false" type="info">{{ t('views.instances.eyebrow') }}</n-tag><h1>{{ t('views.instances.title') }}</h1><p>{{ t('views.instances.subtitle', { running: runningCount, total: store.instances.length }) }}</p></div>
      <n-space>
        <n-button secondary @click="refreshList" :loading="store.loading" data-testid="instances-refresh-btn">{{ t('views.instances.refresh') }}</n-button>
        <n-button type="primary" size="large" @click="handleNewInstance" data-testid="instances-new-btn">{{ t('views.instances.newInstance') }}</n-button>
      </n-space>
    </section>

    <div class="bulk-actions">
      <n-text depth="3">{{ t('views.instances.bulkHint') }}</n-text>
      <n-space>
        <n-button secondary type="success" @click="handleStartAll" :loading="loadingStartAll" data-testid="instances-start-all-btn">{{ t('views.instances.startAll') }}</n-button>
        <n-button secondary @click="handleStopAll" :loading="loadingStopAll" data-testid="instances-stop-all-btn">{{ t('views.instances.stopAll') }}</n-button>
      </n-space>
    </div>

    <n-spin :show="store.loading">
      <n-empty v-if="!store.loading && store.instances.length === 0" class="instances-empty" :description="t('views.instances.empty')">
        <template #extra><n-button type="primary" @click="handleNewInstance">{{ t('views.instances.createFirst') }}</n-button></template>
      </n-empty>
      <n-grid v-else cols="1 m:2" responsive="screen" :x-gap="18" :y-gap="18">
        <n-grid-item v-for="room in store.instances" :key="room.roomId">
          <n-card class="room-card" :class="{ 'room-card--attention': room.state === 'failed' }" :bordered="false">
            <div class="room-card__head">
              <div class="room-identity"><span :class="['room-dot', `room-dot--${room.state}`]"></span><div><h3>{{ room.alias || t('views.instances.roomFallback', { roomId: room.roomId }) }}</h3><n-text depth="3">Room {{ room.roomId }}</n-text></div></div>
              <n-space size="small">
                <n-tag v-if="room.runtime" round :bordered="false" :type="runtimeMeta(room.runtime.phase).type">
                  {{ runtimeMeta(room.runtime.phase).label }}
                </n-tag>
                <n-tag round :bordered="false" :type="stateMeta(room.state).type">{{ stateMeta(room.state).label }}</n-tag>
              </n-space>
            </div>
            <n-alert v-if="room.lastError" type="error" :bordered="false" class="room-error">{{ room.lastError }}</n-alert>
            <n-alert v-else-if="room.configPendingRestart" type="warning" :bordered="false" class="room-error">{{ t('views.instances.configPendingRestart') }}</n-alert>
            <n-alert v-else-if="Object.keys(room.runtime?.overrides ?? {}).length" type="warning" :bordered="false" class="room-error">
              {{ t('views.instances.runtimeOverrides', { count: Object.keys(room.runtime?.overrides ?? {}).length }) }}
            </n-alert>
            <div class="room-bindings">
              <div><small>{{ t('views.instances.botAccount') }}</small><strong>{{ botAccountName(room.botAccountId) }}</strong></div>
              <div><small>{{ t('views.instances.aiPersona') }}</small><strong>{{ room.aiTemplateId ? `#${room.aiTemplateId}` : t('views.instances.notConfigured') }}</strong></div>
              <div><small>{{ t('views.instances.behaviorProfile') }}</small><strong>{{ behaviorProfileName(room.behaviorProfileId) }}</strong></div>
            </div>
            <template #footer>
              <n-space justify="space-between" align="center">
                <n-space>
                  <n-button v-if="room.state === 'running' || room.state === 'starting'" secondary type="warning" @click="handleStop(room)">{{ t('views.instances.stop') }}</n-button>
                  <n-button v-else type="primary" :disabled="!room.botAccountId" @click="handleStart(room)">{{ t('views.instances.start') }}</n-button>
                  <n-button secondary @click="goInstanceDetail(room.roomId)">{{ t('views.instances.configure') }}</n-button>
                </n-space>
                <n-dropdown :options="roomActionOptions" @select="(key) => handleRoomAction(key, room)"><n-button quaternary circle>•••</n-button></n-dropdown>
              </n-space>
            </template>
          </n-card>
        </n-grid-item>
      </n-grid>
    </n-spin>

      <!-- Set bot account modal (minimal edit workflow) -->
      <n-modal
        v-model:show="showSetBot"
        preset="card"
        :title="t('views.instances.setBotTitle')"
        style="width: 560px; max-width: 90vw"
      >
        <n-space vertical size="large">
          <n-text depth="3">
            {{ t('views.instances.setBotHint') }}
          </n-text>

          <n-form label-placement="left" label-width="96">
            <n-form-item :label="t('views.instances.roomId')">
              <n-text>{{ setBotTarget?.roomId ?? '-' }}</n-text>
            </n-form-item>
            <n-form-item :label="t('views.instances.alias')">
              <n-text>{{ setBotTarget?.alias || '-' }}</n-text>
            </n-form-item>
            <n-form-item :label="t('views.instances.setBot')">
              <n-select
                v-model:value="selectedBotAccountId"
                :options="botAccountOptions"
                :loading="botAccountsStore.loading"
                clearable
                :placeholder="t('views.instances.selectBot')"
                data-testid="instances-bot-select"
              />
            </n-form-item>
          </n-form>
        </n-space>

        <template #footer>
          <n-space justify="space-between" align="center">
            <n-button text type="primary" :disabled="submittingSetBot" @click="goBotAccounts">
              {{ t('views.instances.goBotAccounts') }}
            </n-button>
            <n-space justify="end">
              <n-button :disabled="submittingSetBot" @click="showSetBot = false">
                {{ t('views.instances.cancel') }}
              </n-button>
              <n-button
                type="primary"
                :loading="submittingSetBot"
                :disabled="submittingSetBot || !setBotTarget"
                @click="handleSubmitSetBot"
                data-testid="instances-save-bot-btn"
              >
                {{ t('views.instances.save') }}
              </n-button>
            </n-space>
          </n-space>
        </template>
      </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  useMessage,
  useDialog,
  NTag,
  NButton,
  NSpace,
  NCard,
  NDropdown,
  NEmpty,
  NGrid,
  NGridItem,
  NSpin,
  NAlert,
  NModal,
  NForm,
  NFormItem,
  NSelect,
  NText
} from 'naive-ui'
import { useInstancesStore } from '../stores/instances'
import { useBotAccountsStore } from '../stores/botAccounts'
import { useBehaviorProfilesStore } from '../stores/behaviorProfiles'
import {
  removeInstance,
  startInstance,
  stopInstance,
  restartInstance,
  startAllInstances,
  stopAllInstances,
  updateInstance,
  type InstanceStatus
} from '../api/instances'

const store = useInstancesStore()
const botAccountsStore = useBotAccountsStore()
const behaviorProfilesStore = useBehaviorProfilesStore()
const router = useRouter()
const message = useMessage()
const dialog = useDialog()
const { t } = useI18n()

const loadingStartAll = ref(false)
const loadingStopAll = ref(false)
const runningCount = computed(() => store.instances.filter(instance => instance.state === 'running').length)

// Set bot account modal state
const showSetBot = ref(false)
const submittingSetBot = ref(false)
const setBotTarget = ref<InstanceStatus | null>(null)
const selectedBotAccountId = ref<string | null>(null)

const botAccountOptions = computed(() => {
  return (botAccountsStore.items ?? []).map((item) => ({
    label: item.alias,
    value: item.id
  }))
})

watch(showSetBot, (show) => {
  if (!show) {
    setBotTarget.value = null
    selectedBotAccountId.value = null
  }
})

const openSetBotModal = async (row: InstanceStatus) => {
  setBotTarget.value = row
  selectedBotAccountId.value = row.botAccountId ?? null
  showSetBot.value = true

  // Best-effort: make sure bot accounts are available when opening.
  try {
    await botAccountsStore.fetch()
  } catch {
    // ignore
  }
}

const goBotAccounts = () => {
  showSetBot.value = false
  router.push('/bot-accounts')
}

const handleSubmitSetBot = async () => {
  if (!setBotTarget.value) return

  submittingSetBot.value = true
  try {
    const res = await updateInstance({
      roomId: setBotTarget.value.roomId,
      alias: setBotTarget.value.alias || '',
      enabled: setBotTarget.value.enabled,
      // Backend semantics: omit preserves; explicit empty string clears binding.
      botAccountId: selectedBotAccountId.value ?? ''
    })

    if (res && res.code) {
      message.success(t('views.instances.updatedBot'))
      showSetBot.value = false
      refreshList()
    } else {
      message.error(res?.msg || t('views.instances.updateFailed'))
    }
  } catch (e: any) {
    message.error(e.message || t('views.instances.errorOccurred'))
  } finally {
    submittingSetBot.value = false
  }
}

const goInstanceDetail = (roomId: string | number) => {
  router.push({ name: 'InstanceDetail', params: { roomId: String(roomId) } })
}

const behaviorProfileName = (id?: number): string => {
  if (!id) return '-'
  const found = behaviorProfilesStore.items.find((p) => p.id === id)
  return found ? found.name : `#${id}`
}
const botAccountName = (id?: string): string => {
  if (!id) return t('views.instances.notBound')
  return botAccountsStore.items.find(account => account.id === id)?.alias || id
}
const stateMeta = (state: InstanceStatus['state']) => ({
  running: { type: 'success' as const, label: t('views.instances.state.running') },
  starting: { type: 'info' as const, label: t('views.instances.state.starting') },
  stopping: { type: 'warning' as const, label: t('views.instances.state.stopping') },
  stopped: { type: 'default' as const, label: t('views.instances.state.stopped') },
  failed: { type: 'error' as const, label: t('views.instances.state.failed') },
  backoff: { type: 'warning' as const, label: t('views.instances.state.backoff') },
}[state])
const runtimeMeta = (phase: NonNullable<InstanceStatus['runtime']>['phase']) => ({
  waiting_live: { type: 'info' as const, label: t('views.instances.runtime.waitingLive') },
  live: { type: 'success' as const, label: t('views.instances.runtime.live') },
  debug: { type: 'warning' as const, label: t('views.instances.runtime.debug') },
  stopped: { type: 'default' as const, label: t('views.instances.runtime.stopped') },
}[phase])
const roomActionOptions = computed(() => [
  { label: t('views.instances.setBot'), key: 'bot' },
  { label: t('views.instances.restart'), key: 'restart' },
  { type: 'divider', key: 'divider' },
  { label: t('views.instances.delete'), key: 'delete' },
])
const handleRoomAction = (key: string, room: InstanceStatus) => {
  if (key === 'bot') void openSetBotModal(room)
  else if (key === 'restart') void handleRestart(room)
  else if (key === 'delete') dialog.warning({
    title: t('views.instances.delete'),
    content: t('views.instances.confirmDelete'),
    positiveText: t('views.instances.delete'),
    negativeText: t('views.instances.cancel'),
    onPositiveClick: () => handleDelete(room),
  })
}

onMounted(() => {
  store.startPolling()
  void behaviorProfilesStore.fetch()
  void botAccountsStore.fetch()
})

onUnmounted(() => {
  store.stopPolling()
})

const refreshList = () => {
  store.fetchInstances()
}

const handleNewInstance = () => {
  router.push({ name: 'InstanceNew' })
}

const handleDelete = async (row: InstanceStatus) => {
  try {
    const res = await removeInstance(row.roomId)
    if (res && res.code) {
      message.success(t('views.instances.deletedSuccess'))
      refreshList()
    } else {
      message.error(res?.msg || t('views.instances.deleteFailed'))
    }
  } catch (e: any) {
    message.error(e.message || t('views.instances.errorOccurred'))
  }
}

const handleStart = async (row: InstanceStatus) => {
  try {
    const res = await startInstance(row.roomId)
    if (res && res.code) {
      message.success(t('views.instances.startedSuccess'))
      refreshList()
    } else {
      message.error(res?.msg || t('views.instances.startFailed'))
    }
  } catch (e: any) {
    message.error(e.message || t('views.instances.errorOccurred'))
  }
}

const handleStop = async (row: InstanceStatus) => {
  try {
    const res = await stopInstance(row.roomId)
    if (res && res.code) {
      message.success(t('views.instances.stoppedSuccess'))
      refreshList()
    } else {
      message.error(res?.msg || t('views.instances.stopFailed'))
    }
  } catch (e: any) {
    message.error(e.message || t('views.instances.errorOccurred'))
  }
}

const handleRestart = async (row: InstanceStatus) => {
  try {
    const res = await restartInstance(row.roomId)
    if (res && res.code) {
      message.success(t('views.instances.restartedSuccess'))
      refreshList()
    } else {
      message.error(res?.msg || t('views.instances.restartFailed'))
    }
  } catch (e: any) {
    message.error(e.message || t('views.instances.errorOccurred'))
  }
}

const handleStartAll = async () => {
  loadingStartAll.value = true
  try {
    const res = await startAllInstances()
    if (res && res.code) {
      message.success(t('views.instances.allStarted'))
      refreshList()
    } else {
      message.error(res?.msg || t('views.instances.startAllFailed'))
    }
  } catch (e: any) {
    message.error(e.message || t('views.instances.errorOccurred'))
  } finally {
    loadingStartAll.value = false
  }
}

const handleStopAll = async () => {
  loadingStopAll.value = true
  try {
    const res = await stopAllInstances()
    if (res && res.code) {
      message.success(t('views.instances.allStopped'))
      refreshList()
    } else {
      message.error(res?.msg || t('views.instances.stopAllFailed'))
    }
  } catch (e: any) {
    message.error(e.message || t('views.instances.errorOccurred'))
  } finally {
    loadingStopAll.value = false
  }
}
</script>

<style scoped>
.instances-page { max-width: 1180px; margin: 0 auto; }
.instances-hero { background: linear-gradient(135deg, rgba(78,115,223,.12), rgba(124,110,230,.08)); }
.bulk-actions { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 0 4px; }
.instances-empty { padding: 80px 24px; border: 1px dashed var(--border-color); border-radius: 18px; background: var(--surface-color); }
.room-card { height: 100%; border: 1px solid var(--border-color); }.room-card--attention { border-color: rgba(208,48,80,.35); }
.room-card__head,.room-identity { display: flex; align-items: center; gap: 12px; }.room-card__head { justify-content: space-between; }.room-identity h3 { margin: 0 0 3px; font-size: 18px; }
.room-dot { width: 11px; height: 11px; border-radius: 50%; background: #aab0bd; }.room-dot--running{background:#18a058;box-shadow:0 0 0 6px rgba(24,160,88,.12)}.room-dot--failed{background:#d03050}.room-dot--backoff{background:#f0a020}.room-dot--starting{background:#2080f0}
.room-error { margin-top: 16px; }
.room-bindings { display: grid; grid-template-columns: 1.2fr .8fr 1fr; gap: 12px; margin: 22px 0 4px; padding: 15px; border-radius: 13px; background: var(--subtle-color); }.room-bindings small,.room-bindings strong { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }.room-bindings small { margin-bottom: 4px; color: var(--muted-color); }.room-bindings strong { font-size: 12px; }
@media(max-width:640px){.bulk-actions{align-items:flex-start;flex-direction:column}.room-bindings{grid-template-columns:1fr}.room-bindings strong{white-space:normal}}
</style>
