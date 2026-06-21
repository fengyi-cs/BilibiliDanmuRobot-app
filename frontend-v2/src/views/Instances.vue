<template>
  <n-card :title="t('views.instances.title')" :bordered="false">
    <template #header-extra>
      <n-button type="primary" @click="handleNewInstance" data-testid="instances-new-btn">
        {{ t('views.instances.newInstance') }}
      </n-button>
    </template>

    <n-space vertical size="large">
      <n-space>
        <n-button @click="handleStartAll" :loading="loadingStartAll" data-testid="instances-start-all-btn">
          {{ t('views.instances.startAll') }}
        </n-button>
        <n-button @click="handleStopAll" :loading="loadingStopAll" data-testid="instances-stop-all-btn">
          {{ t('views.instances.stopAll') }}
        </n-button>
        <n-button @click="refreshList" :loading="store.loading" data-testid="instances-refresh-btn">
          {{ t('views.instances.refresh') }}
        </n-button>
      </n-space>

      <n-data-table
        :columns="columns"
        :data="store.instances"
        :loading="store.loading"
        :row-key="(row) => row.roomId"
      />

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
    </n-space>
  </n-card>
</template>

<script setup lang="ts">
import { ref, h, onMounted, onUnmounted, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  useMessage,
  NTag,
  NButton,
  NSpace,
  NPopconfirm,
  NCard,
  NDataTable,
  NModal,
  NForm,
  NFormItem,
  NSelect,
  NText
} from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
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
const { t } = useI18n()

const loadingStartAll = ref(false)
const loadingStopAll = ref(false)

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

const columns = computed<DataTableColumns<InstanceStatus>>(() => [
  {
    title: t('views.instances.roomId'),
    key: 'roomId',
    width: 100,
    render(row) {
      return h(
        NButton,
        {
          text: true,
          type: 'primary',
          size: 'small',
          onClick: () => goInstanceDetail(row.roomId)
        },
        { default: () => String(row.roomId) }
      )
    }
  },
  { title: t('views.instances.alias'), key: 'alias', width: 150 },
  {
    title: t('views.instances.status'),
    key: 'state',
    width: 120,
    render(row) {
      let type: 'default' | 'success' | 'warning' | 'error' | 'info' = 'default'
      switch (row.state) {
        case 'running': type = 'success'; break
        case 'stopped': type = 'default'; break
        case 'starting': type = 'info'; break
        case 'stopping': type = 'warning'; break
        case 'failed': type = 'error'; break
        case 'backoff': type = 'warning'; break
      }
      return h(NTag, { type, bordered: false }, { default: () => row.state })
    }
  },
  {
    title: t('views.instances.enabled'),
    key: 'enabled',
    width: 100,
    render(row) {
      return h(NTag, { type: row.enabled ? 'success' : 'error', size: 'small' }, { default: () => row.enabled ? t('views.dashboard.yes') : t('views.dashboard.no') })
    }
  },
  {
    title: t('views.instances.botAccount'),
    key: 'botAccountId',
    width: 180,
    render(row) {
      return row.botAccountId || '-'
    }
  },
  {
    title: t('views.instances.behaviorProfile'),
    key: 'behaviorProfileId',
    width: 160,
    render(row) {
      return behaviorProfileName(row.behaviorProfileId)
    }
  },
  {
    title: t('views.instances.updatedAt'),
    key: 'updatedAt',
    width: 200,
    render(row) {
      return row.updatedAt ? new Date(row.updatedAt).toLocaleString() : '-'
    }
  },
  {
    title: t('views.instances.actions'),
    key: 'actions',
    width: 280,
    render(row) {
      return h(NSpace, {}, {
        default: () => [
          h(NButton, {
            size: 'small',
            type: 'primary',
            disabled: row.state === 'running' || row.state === 'starting',
            onClick: () => handleStart(row)
          }, { default: () => t('views.instances.start') }),
          h(NButton, {
            size: 'small',
            type: 'warning',
            disabled: row.state === 'stopped',
            onClick: () => handleStop(row)
          }, { default: () => t('views.instances.stop') }),
          h(NButton, {
            size: 'small',
            type: 'info',
            disabled: row.state === 'stopped',
            onClick: () => handleRestart(row)
          }, { default: () => t('views.instances.restart') }),
          h(NButton, {
            size: 'small',
            onClick: () => void openSetBotModal(row)
          }, { default: () => t('views.instances.setBot') }),
          h(NPopconfirm, {
            onPositiveClick: () => handleDelete(row)
          }, {
            trigger: () => h(NButton, { size: 'small', type: 'error' }, { default: () => t('views.instances.delete') }),
            default: () => t('views.instances.confirmDelete')
          })
        ]
      })
    }
  }
]);

onMounted(() => {
  store.startPolling()
  void behaviorProfilesStore.fetch()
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
