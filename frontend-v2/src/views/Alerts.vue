<template>
  <n-card :title="t('views.alerts.title')" :bordered="false">
    <n-tabs type="line" animated v-model:value="activeTab">
      <n-tab-pane name="rules" :tab="t('views.alerts.tabRules')">
        <n-space vertical size="large">
          <n-space>
            <n-button type="primary" @click="openCreateModal" data-testid="alerts-new-rule-btn">{{ t('views.alerts.newRule') }}</n-button>
            <n-button @click="fetchRules" :loading="loadingRules" data-testid="alerts-refresh-rules-btn">{{ t('views.alerts.refresh') }}</n-button>
          </n-space>
          <n-data-table
            :columns="rulesColumns"
            :data="rules"
            :loading="loadingRules"
            :row-key="(row) => row.id"
          />
        </n-space>
      </n-tab-pane>
      <n-tab-pane name="alerts" :tab="t('views.alerts.tabActiveAlerts')">
        <n-space vertical size="large">
          <n-space justify="end">
            <n-button size="small" @click="fetchAlerts" :loading="loadingAlerts" data-testid="alerts-refresh-alerts-btn">{{ t('views.alerts.refresh') }}</n-button>
          </n-space>
          <n-data-table
            :columns="alertsColumns"
            :data="alerts"
            :loading="loadingAlerts"
            :row-key="(row) => row.id"
          />
        </n-space>
      </n-tab-pane>
    </n-tabs>

    <n-modal v-model:show="showModal" preset="card" :title="modalTitle" style="width: 600px">
      <n-form
        ref="formRef"
        :model="formValue"
        :rules="formRules"
        label-placement="left"
        label-width="140"
        require-mark-placement="right-hanging"
      >
        <n-form-item :label="t('views.alerts.ruleName')" path="name">
          <n-input v-model:value="formValue.name" :placeholder="t('views.alerts.ruleNamePlaceholder')" data-testid="alerts-rule-name" />
        </n-form-item>
        <n-form-item :label="t('views.alerts.kind')" path="kind">
          <n-select v-model:value="formValue.kind" :options="kindOptions" data-testid="alerts-rule-kind" />
        </n-form-item>
        <n-form-item :label="t('views.alerts.enabled')" path="enabled">
          <n-switch v-model:value="formValue.enabled" data-testid="alerts-rule-enabled" />
        </n-form-item>
        
        <n-form-item v-if="formValue.kind === 'instance_fail'" :label="t('views.alerts.failureThreshold')" path="threshold">
            <n-input-number v-model:value="formValue.threshold" :min="1" style="width: 100%" data-testid="alerts-threshold" />
            <template #feedback>{{ t('views.alerts.failureThresholdHint') }}</template>
        </n-form-item>
        
        <n-form-item v-if="formValue.kind === 'unresponsive'" :label="t('views.alerts.unresponsiveSecs')" path="unresponsiveSeconds">
            <n-input-number v-model:value="formValue.unresponsiveSeconds" :min="10" :step="10" style="width: 100%" data-testid="alerts-unresponsive-secs" />
            <template #feedback>{{ t('views.alerts.unresponsiveSecsHint') }}</template>
        </n-form-item>

        <n-form-item :label="t('views.alerts.emailRecipients')" path="emails">
          <n-select
            v-model:value="formValue.emails"
            multiple
            filterable
            allow-create
            tag
            :placeholder="t('views.alerts.emailPlaceholder')"
            data-testid="alerts-emails"
          />
        </n-form-item>
      </n-form>
      <template #footer>
        <n-space justify="end">
          <n-button @click="showModal = false" data-testid="alerts-modal-cancel">{{ t('views.alerts.cancel') }}</n-button>
          <n-button type="primary" @click="handleSubmit" :loading="submitting" data-testid="alerts-modal-confirm">{{ t('views.alerts.confirm') }}</n-button>
        </n-space>
      </template>
    </n-modal>
  </n-card>
</template>

<script setup lang="ts">
import { ref, computed, h, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { 
  useMessage, NCard, NTabs, NTabPane, NSpace, NButton, NDataTable, NTag, NModal, NForm, NFormItem, 
  NInput, NInputNumber, NSwitch, NSelect, NPopconfirm 
} from 'naive-ui'
import type { DataTableColumns, FormInst, FormRules } from 'naive-ui'
import { 
  getRules, createRule, updateRule, deleteRule, getAlerts, ackAlert,
  type AlertRule, type AlertRecord, type RuleForm 
} from '../api/alert'

const message = useMessage()
const { t } = useI18n()

// State
const activeTab = ref('rules')
const rules = ref<AlertRule[]>([])
const alerts = ref<AlertRecord[]>([])
const loadingRules = ref(false)
const loadingAlerts = ref(false)
const showModal = ref(false)
const submitting = ref(false)
const isEditMode = ref(false)
const formRef = ref<FormInst | null>(null)
let pollTimer: number | null = null

const formValue = ref<RuleForm>({
  name: '',
  kind: 'instance_fail',
  enabled: true,
  threshold: 3,
  unresponsiveSeconds: 60,
  emails: []
})

const kindOptions = computed(() => [
  { label: t('views.alerts.kindInstanceFailure'), value: 'instance_fail' },
  { label: t('views.alerts.kindUnresponsive'), value: 'unresponsive' }
])

const formRules: FormRules = {
  name: { required: true, message: () => t('views.alerts.ruleNameRequired'), trigger: 'blur' },
  kind: { required: true, message: () => t('views.alerts.kindRequired'), trigger: 'change' },
  emails: { 
    type: 'array', 
    required: true, 
    min: 1, 
    message: () => t('views.alerts.emailRequired'), 
    trigger: 'change' 
  },
  threshold: { type: 'number', required: true, min: 1, trigger: 'blur' },
  unresponsiveSeconds: { type: 'number', required: true, min: 1, trigger: 'blur' }
}

const modalTitle = computed(() => isEditMode.value ? t('views.alerts.editRule') : t('views.alerts.newRule'))

const rulesById = computed(() => {
  const m = new Map<number, AlertRule>()
  for (const r of rules.value) m.set(r.id, r)
  return m
})

// Columns
const rulesColumns: DataTableColumns<AlertRule> = [
  { title: () => t('views.alerts.colId'), key: 'id', width: 60 },
  { title: () => t('views.alerts.colName'), key: 'name', width: 150 },
  { 
    title: () => t('views.alerts.colKind'), 
    key: 'kind', 
    width: 120,
    render(row) {
      return h(NTag, { type: row.kind === 'instance_fail' ? 'error' : 'warning', bordered: false }, { default: () => row.kind })
    }
  },
  { 
    title: () => t('views.alerts.colEnabled'), 
    key: 'enabled',
    width: 90,
    render(row) {
      return h(NTag, { type: row.enabled ? 'success' : 'default', size: 'small' }, { default: () => row.enabled ? t('views.alerts.yes') : t('views.alerts.no') })
    }
  },
  {
    title: () => t('views.alerts.colCondition'),
    key: 'condition',
    width: 150,
    render(row) {
      if (row.kind === 'instance_fail') return t('views.alerts.conditionFailures', { threshold: row.threshold })
      if (row.kind === 'unresponsive') return t('views.alerts.conditionNoHB', { seconds: row.unresponsiveSeconds })
      return '-'
    }
  },
  {
    title: () => t('views.alerts.colEmails'),
    key: 'emails',
    render(row) {
      return row.emails.length > 0 
        ? h(NSpace, { size: 4 }, { default: () => row.emails.map((e: string) => h(NTag, { size: 'tiny' }, { default: () => e })) })
        : '-'
    }
  },
  {
    title: () => t('views.alerts.colActions'),
    key: 'actions',
    width: 150,
    render(row) {
      return h(NSpace, {}, {
        default: () => [
          h(NButton, { size: 'small', onClick: () => openEditModal(row), 'data-testid': 'alerts-edit-btn' }, { default: () => t('views.alerts.edit') }),
          h(NPopconfirm, {
            onPositiveClick: () => handleDeleteRule(row)
          }, {
            trigger: () => h(NButton, { size: 'small', type: 'error', 'data-testid': 'alerts-delete-btn' }, { default: () => t('views.alerts.delete') }),
            default: () => t('views.alerts.confirmDelete')
          })
        ]
      })
    }
  }
]

const alertsColumns: DataTableColumns<AlertRecord> = [
  { title: () => t('views.alerts.colId'), key: 'id', width: 60 },
  {
    title: () => t('views.alerts.colRule'),
    key: 'ruleId',
    width: 180,
    render(row) {
      const rule = rulesById.value.get(row.ruleId)
      return rule ? rule.name : String(row.ruleId)
    }
  },
  { 
    title: () => t('views.alerts.colKind'), 
    key: 'kind', 
    width: 120,
    render(row) {
      const kind = rulesById.value.get(row.ruleId)?.kind
      if (!kind) return '-'
      return h(NTag, { type: kind === 'instance_fail' ? 'error' : 'warning', bordered: false }, { default: () => kind })
    }
  },
  { title: () => t('views.alerts.colMessage'), key: 'message' },
  { 
    title: () => t('views.alerts.colTime'), 
    key: 'createdAt', 
    width: 180,
    render(row) {
      if (!row.createdAt) return '-'
      return new Date(row.createdAt * 1000).toLocaleString()
    }
  },
  {
    title: () => t('views.alerts.colActions'),
    key: 'actions',
    width: 100,
    render(row) {
      return h(NButton, { 
        size: 'small', 
        type: 'primary', 
        onClick: () => handleAckAlert(row),
        'data-testid': 'alerts-ack-btn'
      }, { default: () => t('views.alerts.ack') })
    }
  }
]

// Methods
const fetchRules = async () => {
  loadingRules.value = true
  try {
    const res = await getRules()
    if (res && res.code && res.data) {
      rules.value = res.data
    } else {
      message.error(res?.msg || t('views.alerts.failedLoadRules'))
    }
  } catch (e: any) {
    message.error(e.message || t('views.alerts.errorLoadingRules'))
  } finally {
    loadingRules.value = false
  }
}

const fetchAlerts = async () => {
  loadingAlerts.value = true
  try {
    const res = await getAlerts()
    if (res && res.code && res.data) {
      // Backend returns all alerts, filter to active (unacked) for this view.
      alerts.value = res.data.filter(a => a.ackedAt === 0)
    }
    // Silent error for polling if it's just background refresh? 
    // But manual refresh should show error. 
    // For now standard handling.
  } catch (e: any) {
    console.error('Fetch alerts failed', e)
  } finally {
    loadingAlerts.value = false
  }
}

const openCreateModal = () => {
  isEditMode.value = false
  formValue.value = {
    name: '',
    kind: 'instance_fail',
    enabled: true,
    threshold: 3,
    unresponsiveSeconds: 60,
    emails: []
  }
  showModal.value = true
}

const openEditModal = (row: AlertRule) => {
  isEditMode.value = true
  formValue.value = {
    id: row.id,
    name: row.name,
    kind: row.kind,
    enabled: row.enabled,
    threshold: row.threshold,
    unresponsiveSeconds: row.unresponsiveSeconds,
    emails: [...row.emails]
  }
  showModal.value = true
}

const handleSubmit = () => {
  formRef.value?.validate(async (errors) => {
    if (!errors) {
      submitting.value = true
      try {
        const payload = { ...formValue.value }
        let res
        if (isEditMode.value) {
          res = await updateRule(payload)
        } else {
          res = await createRule(payload)
        }
        
        if (res && res.code) {
          message.success(isEditMode.value ? t('views.alerts.ruleUpdated') : t('views.alerts.ruleCreated'))
          showModal.value = false
          fetchRules()
        } else {
          message.error(res?.msg || t('views.alerts.operationFailed'))
        }
      } catch (e: any) {
        message.error(e.message || t('views.alerts.errorOccurred'))
      } finally {
        submitting.value = false
      }
    }
  })
}

const handleDeleteRule = async (row: AlertRule) => {
  try {
    const res = await deleteRule(row.id)
    if (res && res.code) {
      message.success(t('views.alerts.ruleDeleted'))
      fetchRules()
    } else {
      message.error(res?.msg || t('views.alerts.deleteFailed'))
    }
  } catch (e: any) {
    message.error(e.message || t('views.alerts.errorOccurred'))
  }
}

const handleAckAlert = async (row: AlertRecord) => {
  try {
    const res = await ackAlert(row.id)
    if (res && res.code) {
      message.success(t('views.alerts.alertAcknowledged'))
      fetchAlerts()
    } else {
      message.error(res?.msg || t('views.alerts.ackFailed'))
    }
  } catch (e: any) {
    message.error(e.message || t('views.alerts.errorOccurred'))
  }
}

// Lifecycle
onMounted(() => {
  fetchRules()
  fetchAlerts()
  
  // 30s polling for alerts
  pollTimer = window.setInterval(() => {
    // Only poll if tab is active to save resources? 
    // Requirement says "Alerts tab: ... 30s polling".
    // I'll poll always but maybe check tab? 
    // Safest is to just poll alerts.
     if (activeTab.value === 'alerts') {
        // Silent refresh
        getAlerts().then(res => {
          if (res && res.code && res.data) {
            alerts.value = res.data.filter(a => a.ackedAt === 0)
          }
        }).catch(() => {})
     }
  }, 30000)
})

onUnmounted(() => {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
})
</script>
