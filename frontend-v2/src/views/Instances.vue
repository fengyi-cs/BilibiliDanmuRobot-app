<template>
  <n-card title="Instance Management" :bordered="false">
    <template #header-extra>
      <n-button type="primary" @click="handleNewInstance">
        New Instance
      </n-button>
    </template>

    <n-space vertical size="large">
      <n-space>
        <n-button @click="handleStartAll" :loading="loadingStartAll">Start All</n-button>
        <n-button @click="handleStopAll" :loading="loadingStopAll">Stop All</n-button>
        <n-button @click="refreshList" :loading="store.loading">Refresh</n-button>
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
        title="Set Bot Account"
        style="width: 560px; max-width: 90vw"
      >
        <n-space vertical size="large">
          <n-text depth="3">
            Bot accounts are managed under the Bot Accounts page.
          </n-text>

          <n-form label-placement="left" label-width="96">
            <n-form-item label="Room ID">
              <n-text>{{ setBotTarget?.roomId ?? '-' }}</n-text>
            </n-form-item>
            <n-form-item label="Alias">
              <n-text>{{ setBotTarget?.alias || '-' }}</n-text>
            </n-form-item>
            <n-form-item label="Bot">
              <n-select
                v-model:value="selectedBotAccountId"
                :options="botAccountOptions"
                :loading="botAccountsStore.loading"
                clearable
                placeholder="Select a bot account (or clear to unbind)"
              />
            </n-form-item>
          </n-form>
        </n-space>

        <template #footer>
          <n-space justify="space-between" align="center">
            <n-button text type="primary" :disabled="submittingSetBot" @click="goBotAccounts">
              Go to Bot Accounts
            </n-button>
            <n-space justify="end">
              <n-button :disabled="submittingSetBot" @click="showSetBot = false">Cancel</n-button>
              <n-button
                type="primary"
                :loading="submittingSetBot"
                :disabled="submittingSetBot || !setBotTarget"
                @click="handleSubmitSetBot"
              >
                Save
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
const router = useRouter()
const message = useMessage()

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
      message.success('Updated bot account')
      showSetBot.value = false
      refreshList()
    } else {
      message.error(res?.msg || 'Update failed')
    }
  } catch (e: any) {
    message.error(e.message || 'Error occurred')
  } finally {
    submittingSetBot.value = false
  }
}

const goInstanceDetail = (roomId: string | number) => {
  router.push({ name: 'InstanceDetail', params: { roomId: String(roomId) } })
}

const columns: DataTableColumns<InstanceStatus> = [
  {
    title: 'Room ID',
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
  { title: 'Alias', key: 'alias', width: 150 },
  {
    title: 'Status',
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
    title: 'Enabled',
    key: 'enabled',
    width: 100,
    render(row) {
      return h(NTag, { type: row.enabled ? 'success' : 'error', size: 'small' }, { default: () => row.enabled ? 'Yes' : 'No' })
    }
  },
  {
    title: 'Bot Account',
    key: 'botAccountId',
    width: 180,
    render(row) {
      return row.botAccountId || '-'
    }
  },
  {
    title: 'Updated At',
    key: 'updatedAt',
    width: 200,
    render(row) {
      return row.updatedAt ? new Date(row.updatedAt).toLocaleString() : '-'
    }
  },
  {
    title: 'Actions',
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
          }, { default: () => 'Start' }),
          h(NButton, {
            size: 'small',
            type: 'warning',
            disabled: row.state === 'stopped',
            onClick: () => handleStop(row)
          }, { default: () => 'Stop' }),
          h(NButton, {
            size: 'small',
            type: 'info',
            disabled: row.state === 'stopped',
            onClick: () => handleRestart(row)
          }, { default: () => 'Restart' }),
          h(NButton, {
            size: 'small',
            onClick: () => void openSetBotModal(row)
          }, { default: () => 'Set Bot' }),
          h(NPopconfirm, {
            onPositiveClick: () => handleDelete(row)
          }, {
            trigger: () => h(NButton, { size: 'small', type: 'error' }, { default: () => 'Delete' }),
            default: () => 'Are you sure to delete this instance?'
          })
        ]
      })
    }
  }
]

onMounted(() => {
  store.startPolling()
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
      message.success('Deleted successfully')
      refreshList()
    } else {
      message.error(res?.msg || 'Delete failed')
    }
  } catch (e: any) {
    message.error(e.message || 'Error occurred')
  }
}

const handleStart = async (row: InstanceStatus) => {
  try {
    const res = await startInstance(row.roomId)
    if (res && res.code) {
      message.success('Started successfully')
      refreshList()
    } else {
      message.error(res?.msg || 'Start failed')
    }
  } catch (e: any) {
    message.error(e.message || 'Error occurred')
  }
}

const handleStop = async (row: InstanceStatus) => {
  try {
    const res = await stopInstance(row.roomId)
    if (res && res.code) {
      message.success('Stopped successfully')
      refreshList()
    } else {
      message.error(res?.msg || 'Stop failed')
    }
  } catch (e: any) {
    message.error(e.message || 'Error occurred')
  }
}

const handleRestart = async (row: InstanceStatus) => {
  try {
    const res = await restartInstance(row.roomId)
    if (res && res.code) {
      message.success('Restarted successfully')
      refreshList()
    } else {
      message.error(res?.msg || 'Restart failed')
    }
  } catch (e: any) {
    message.error(e.message || 'Error occurred')
  }
}

const handleStartAll = async () => {
  loadingStartAll.value = true
  try {
    const res = await startAllInstances()
    if (res && res.code) {
      message.success('All instances started')
      refreshList()
    } else {
      message.error(res?.msg || 'Start all failed')
    }
  } catch (e: any) {
    message.error(e.message || 'Error occurred')
  } finally {
    loadingStartAll.value = false
  }
}

const handleStopAll = async () => {
  loadingStopAll.value = true
  try {
    const res = await stopAllInstances()
    if (res && res.code) {
      message.success('All instances stopped')
      refreshList()
    } else {
      message.error(res?.msg || 'Stop all failed')
    }
  } catch (e: any) {
    message.error(e.message || 'Error occurred')
  } finally {
    loadingStopAll.value = false
  }
}
</script>
