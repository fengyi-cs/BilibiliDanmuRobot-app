<template>
  <n-card title="Instance Management" :bordered="false">
    <template #header-extra>
      <n-button type="primary" @click="openCreateModal">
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
    </n-space>

    <n-modal v-model:show="showModal" preset="card" :title="modalTitle" style="width: 500px">
      <n-form
        ref="formRef"
        :model="formValue"
        :rules="rules"
        label-placement="left"
        label-width="100"
        require-mark-placement="right-hanging"
      >
        <n-form-item label="Room ID" path="roomId">
          <n-input-number
            v-model:value="formValue.roomId"
            :disabled="isEditMode"
            placeholder="Enter Room ID"
            style="width: 100%"
          />
        </n-form-item>
        <n-form-item label="Alias" path="alias">
          <n-input v-model:value="formValue.alias" placeholder="Optional Alias" />
        </n-form-item>
        <n-form-item label="Enabled" path="enabled">
          <n-switch v-model:value="formValue.enabled" />
        </n-form-item>
      </n-form>
      <template #footer>
        <n-space justify="end">
          <n-button @click="showModal = false">Cancel</n-button>
          <n-button type="primary" @click="handleSubmit" :loading="submitting">
            Confirm
          </n-button>
        </n-space>
      </template>
    </n-modal>
  </n-card>
</template>

<script setup lang="ts">
import { ref, computed, h, onMounted, onUnmounted } from 'vue'
import { useMessage, NTag, NButton, NSpace, NPopconfirm, NCard, NDataTable, NModal, NForm, NFormItem, NInputNumber, NInput, NSwitch } from 'naive-ui'
import type { DataTableColumns, FormInst, FormRules } from 'naive-ui'
import { useInstancesStore } from '../stores/instances'
import {
  addInstance,
  updateInstance,
  removeInstance,
  startInstance,
  stopInstance,
  restartInstance,
  startAllInstances,
  stopAllInstances,
  type InstanceStatus
} from '../api/instances'

const store = useInstancesStore()
const message = useMessage()

const loadingStartAll = ref(false)
const loadingStopAll = ref(false)

const showModal = ref(false)
const submitting = ref(false)
const isEditMode = ref(false)
const formRef = ref<FormInst | null>(null)
const formValue = ref({
  roomId: 0,
  alias: '',
  enabled: true
})

const modalTitle = computed(() => isEditMode.value ? 'Edit Instance' : 'New Instance')

const rules: FormRules = {
  roomId: {
    required: true,
    type: 'number',
    message: 'Room ID is required',
    trigger: ['blur', 'change'],
    validator: (_: any, value: number) => {
      if (!value || value <= 0) return new Error('Room ID must be positive')
      return true
    }
  }
}

const columns: DataTableColumns<InstanceStatus> = [
  { title: 'Room ID', key: 'roomId', width: 100 },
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
            onClick: () => openEditModal(row)
          }, { default: () => 'Edit' }),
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

const openCreateModal = () => {
  isEditMode.value = false
  formValue.value = { roomId: 0, alias: '', enabled: true }
  showModal.value = true
}

const openEditModal = (row: InstanceStatus) => {
  isEditMode.value = true
  formValue.value = {
    roomId: row.roomId,
    alias: row.alias || '',
    enabled: row.enabled
  }
  showModal.value = true
}

const handleSubmit = async () => {
  formRef.value?.validate(async (errors) => {
    if (!errors) {
      submitting.value = true
      try {
        const payload = { ...formValue.value }
        let res
        if (isEditMode.value) {
          res = await updateInstance(payload)
        } else {
          res = await addInstance(payload)
        }
        
        if (res && res.code) {
          message.success(isEditMode.value ? 'Updated successfully' : 'Created successfully')
          showModal.value = false
          refreshList()
        } else {
          message.error(res?.msg || 'Operation failed')
        }
      } catch (e: any) {
        message.error(e.message || 'Error occurred')
      } finally {
        submitting.value = false
      }
    }
  })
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
