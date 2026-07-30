<template>
  <div class="ai-page page-stack">
    <section class="page-hero ai-hero">
      <div>
        <n-tag round :bordered="false" type="info">{{ t('views.aiTemplates.eyebrow') }}</n-tag>
        <h1>{{ t('views.aiTemplates.title') }}</h1>
        <p>{{ t('views.aiTemplates.subtitle') }}</p>
      </div>
      <n-space>
        <n-button secondary :loading="store.loading" @click="handleRefresh">
          {{ t('views.aiTemplates.refresh') }}
        </n-button>
        <n-button type="primary" size="large" @click="openCreateModal" data-testid="ai-create">
          {{ t('views.aiTemplates.newTemplate') }}
        </n-button>
      </n-space>
    </section>

    <n-alert type="info" :bordered="false" class="journey-tip">
      <template #header>{{ t('views.aiTemplates.howItWorksTitle') }}</template>
      {{ t('views.aiTemplates.howItWorks') }}
    </n-alert>

    <n-spin :show="store.loading">
      <n-empty
        v-if="!store.loading && store.items.length === 0"
        class="empty-state"
        :description="t('views.aiTemplates.emptyDescription')"
      >
        <template #extra>
          <n-button type="primary" @click="openCreateModal">{{ t('views.aiTemplates.emptyAction') }}</n-button>
        </template>
      </n-empty>

      <n-grid v-else cols="1 s:2 l:3" responsive="screen" :x-gap="18" :y-gap="18">
        <n-grid-item v-for="item in store.items" :key="item.id">
          <n-card class="persona-card" :bordered="false" hoverable>
            <div class="persona-card__head">
              <div class="provider-mark" :class="`provider-mark--${item.provider}`">
                {{ item.provider === 'openai' ? 'AI' : '青' }}
              </div>
              <div class="persona-card__identity">
                <h3>{{ item.name }}</h3>
                <n-text depth="3">{{ providerLabel(item.provider) }} · {{ protocolLabel(item.apiProtocol) }} · {{ item.model || t('views.aiTemplates.defaultModel') }}</n-text>
              </div>
              <n-dropdown :options="cardMenuOptions" @select="(key) => handleCardAction(key, item)">
                <n-button quaternary circle aria-label="More">•••</n-button>
              </n-dropdown>
            </div>

            <p class="persona-card__prompt">
              {{ item.prompt || t('views.aiTemplates.noPrompt') }}
            </p>

            <div class="persona-card__meta">
              <n-tag size="small" round :bordered="false" :type="item.memoryEnabled ? 'success' : 'default'">
                {{ item.memoryEnabled ? t('views.aiTemplates.memoryOn') : t('views.aiTemplates.memoryOff') }}
              </n-tag>
              <n-tag v-if="item.fallbackProvider" size="small" round :bordered="false" type="warning">
                {{ t('views.aiTemplates.fallbackReady') }}
              </n-tag>
              <n-text depth="3">{{ t('views.aiTemplates.cooldownSummary', { seconds: item.userCooldownSec }) }}</n-text>
            </div>

            <template #footer>
              <n-button block secondary type="primary" @click="openEditModal(item)" :data-testid="`ai-edit-${item.id}`">
                {{ t('views.aiTemplates.configure') }}
              </n-button>
            </template>
          </n-card>
        </n-grid-item>
      </n-grid>
    </n-spin>

    <n-modal
      v-model:show="showModal"
      preset="card"
      :title="modalTitle"
      class="ai-editor-modal"
      :mask-closable="false"
      style="width: 860px; max-width: calc(100vw - 32px)"
    >
      <div class="editor-intro">
        <div>
          <strong>{{ t('views.aiTemplates.editorTitle') }}</strong>
          <n-text depth="3">{{ t('views.aiTemplates.editorHint') }}</n-text>
        </div>
        <n-tag round :bordered="false" :type="formCompletion === 100 ? 'success' : 'info'">
          {{ t('views.aiTemplates.completion', { percent: formCompletion }) }}
        </n-tag>
      </div>

      <n-tabs v-model:value="activeSection" type="segment" animated class="editor-tabs">
        <n-tab-pane name="persona" :tab="t('views.aiTemplates.tabPersona')">
          <n-form :model="form" label-placement="top" class="editor-section">
            <div class="section-heading">
              <h3>{{ t('views.aiTemplates.personaTitle') }}</h3>
              <p>{{ t('views.aiTemplates.personaDescription') }}</p>
            </div>
            <n-grid cols="1 m:2" responsive="screen" :x-gap="20">
              <n-grid-item>
                <n-form-item :label="t('views.aiTemplates.fieldName')" required>
                  <n-input v-model:value="form.name" :placeholder="t('views.aiTemplates.namePlaceholder')" data-testid="ai-field-name" />
                </n-form-item>
              </n-grid-item>
              <n-grid-item>
                <n-form-item :label="t('views.aiTemplates.fieldProvider')" required>
                  <n-select v-model:value="form.provider" :options="providerOptions" @update:value="handleProviderChange" data-testid="ai-field-provider" />
                </n-form-item>
              </n-grid-item>
            </n-grid>
            <n-form-item :label="t('views.aiTemplates.fieldPrompt')">
              <n-input
                v-model:value="form.prompt"
                type="textarea"
                :autosize="{ minRows: 7, maxRows: 12 }"
                :placeholder="t('views.aiTemplates.fieldPromptPlaceholder')"
                data-testid="ai-field-prompt"
              />
              <template #feedback>{{ t('views.aiTemplates.promptHint') }}</template>
            </n-form-item>
          </n-form>
        </n-tab-pane>

        <n-tab-pane name="connection" :tab="t('views.aiTemplates.tabConnection')">
          <n-form :model="form" label-placement="top" class="editor-section">
            <div class="section-heading">
              <h3>{{ t('views.aiTemplates.connectionTitle') }}</h3>
              <p>{{ t('views.aiTemplates.connectionDescription') }}</p>
            </div>

            <n-alert v-if="form.provider === 'qingyunke'" type="success" :bordered="false" class="section-alert">
              {{ t('views.aiTemplates.freeProviderHint') }}
            </n-alert>

            <template v-else>
              <n-form-item :label="t('views.aiTemplates.fieldApiProtocol')" required>
                <n-select
                  v-model:value="form.apiProtocol"
                  :options="protocolOptions"
                  data-testid="ai-field-api-protocol"
                  @update:value="handleProtocolChange"
                />
                <template #feedback>{{ protocolHint }}</template>
              </n-form-item>
              <n-form-item :label="t('views.aiTemplates.fieldApiUrl')" required>
                <n-input v-model:value="form.apiUrl" placeholder="https://api.openai.com/v1" data-testid="ai-field-apiurl" @update:value="resetTest" @blur="discoverModels(true)" />
                <template #feedback>{{ t('views.aiTemplates.apiUrlHint') }}</template>
              </n-form-item>
              <n-grid cols="1 m:2" responsive="screen" :x-gap="20">
                <n-grid-item>
                  <n-form-item :label="t('views.aiTemplates.fieldApiToken')">
                    <n-input v-model:value="form.apiToken" type="password" show-password-on="click" placeholder="sk-..." data-testid="ai-field-apitoken" @update:value="resetTest" @blur="discoverModels(false)" />
                    <template #feedback>{{ maskedToken ? t('views.aiTemplates.maskedTokenHint') : t('views.aiTemplates.tokenHint') }}</template>
                  </n-form-item>
                </n-grid-item>
                <n-grid-item>
                  <n-form-item :label="t('views.aiTemplates.fieldModel')" required>
                    <n-select
                      v-model:value="form.model"
                      :options="modelOptions"
                      :loading="loadingModels"
                      filterable
                      tag
                      clearable
                      :placeholder="t('views.aiTemplates.modelPlaceholder')"
                      data-testid="ai-field-model"
                      @update:value="resetTest"
                    />
                    <template #feedback>{{ modelFeedback }}</template>
                  </n-form-item>
                </n-grid-item>
              </n-grid>
            </template>

            <div class="connection-test">
              <div>
                <strong>{{ t('views.aiTemplates.testTitle') }}</strong>
                <n-text depth="3">{{ t('views.aiTemplates.testDescription') }}</n-text>
              </div>
              <n-button :loading="testing" :disabled="!canTestConnection" @click="handleTestConnection" data-testid="ai-test-connection">
                {{ testing ? t('views.aiTemplates.testing') : t('views.aiTemplates.testConnection') }}
              </n-button>
            </div>
            <n-alert v-if="testState !== 'idle'" :type="testAlertType" closable @close="resetTest" data-testid="ai-test-result">
              {{ testMessage }}
            </n-alert>
          </n-form>
        </n-tab-pane>

        <n-tab-pane name="chat" :tab="t('views.aiTemplates.tabChat')">
          <section class="editor-section chat-lab">
            <div class="section-heading chat-lab__heading">
              <div>
                <h3>{{ t('views.aiTemplates.chatTitle') }}</h3>
                <p>{{ t('views.aiTemplates.chatDescription') }}</p>
              </div>
              <n-button size="small" quaternary :disabled="chatMessages.length === 0 || chatSending" @click="clearChat">
                {{ t('views.aiTemplates.chatClear') }}
              </n-button>
            </div>

            <n-alert v-if="!requiredConnectionReady" type="warning" :bordered="false" class="section-alert">
              {{ t('views.aiTemplates.chatNeedsConnection') }}
            </n-alert>

            <div class="chat-lab__surface">
              <div class="chat-lab__messages" data-testid="ai-chat-messages" aria-live="polite">
                <div v-if="chatMessages.length === 0" class="chat-lab__empty">
                  <strong>{{ t('views.aiTemplates.chatEmptyTitle') }}</strong>
                  <n-text depth="3">{{ t('views.aiTemplates.chatEmptyHint') }}</n-text>
                </div>
                <div
                  v-for="(chatMessage, index) in chatMessages"
                  :key="`${index}-${chatMessage.role}`"
                  class="chat-message"
                  :class="`chat-message--${chatMessage.role}`"
                >
                  <span>{{ chatMessage.role === 'user' ? t('views.aiTemplates.chatYou') : form.name || t('views.aiTemplates.chatAssistant') }}</span>
                  <p>{{ chatMessage.content }}</p>
                </div>
              </div>

              <n-alert v-if="chatError" type="error" closable class="chat-lab__error" @close="chatError = ''" data-testid="ai-chat-error">
                {{ chatError }}
              </n-alert>

              <div class="chat-lab__composer">
                <n-input
                  v-model:value="chatInput"
                  type="textarea"
                  :autosize="{ minRows: 2, maxRows: 5 }"
                  :disabled="!requiredConnectionReady || chatSending"
                  :placeholder="t('views.aiTemplates.chatPlaceholder')"
                  data-testid="ai-chat-input"
                  @keydown.enter.exact.prevent="sendChatMessage"
                />
                <n-button
                  type="primary"
                  :loading="chatSending"
                  :disabled="!canSendChat"
                  @click="sendChatMessage"
                  data-testid="ai-chat-send"
                >
                  {{ chatSending ? t('views.aiTemplates.chatSending') : t('views.aiTemplates.chatSend') }}
                </n-button>
              </div>
              <div class="chat-lab__meta">
                <n-text depth="3">{{ t('views.aiTemplates.chatInputHint') }}</n-text>
                <n-text v-if="chatLastLatency !== null" depth="3" data-testid="ai-chat-latency">
                  {{ t('views.aiTemplates.chatLatency', { ms: chatLastLatency, tokens: chatLastTokens }) }}
                </n-text>
              </div>
            </div>
          </section>
        </n-tab-pane>

        <n-tab-pane name="experience" :tab="t('views.aiTemplates.tabExperience')">
          <n-form :model="form" label-placement="top" class="editor-section">
            <div class="section-heading">
              <h3>{{ t('views.aiTemplates.experienceTitle') }}</h3>
              <p>{{ t('views.aiTemplates.experienceDescription') }}</p>
            </div>

            <div class="setting-row">
              <div>
                <strong>{{ t('views.aiTemplates.fieldMemoryEnabled') }}</strong>
                <n-text depth="3">{{ t('views.aiTemplates.memoryHint') }}</n-text>
              </div>
              <n-switch v-model:value="form.memoryEnabled" data-testid="ai-field-memory" />
            </div>

            <n-grid cols="1 m:2" responsive="screen" :x-gap="20">
              <n-grid-item>
                <n-form-item :label="t('views.aiTemplates.fieldTemperature')">
                  <n-input-number v-model:value="form.temperature" :min="0" :max="2" :step="0.1" style="width: 100%" data-testid="ai-field-temperature" />
                  <template #feedback>{{ t('views.aiTemplates.temperatureHint') }}</template>
                </n-form-item>
              </n-grid-item>
              <n-grid-item>
                <n-form-item :label="t('views.aiTemplates.fieldMaxTokens')">
                  <n-input-number v-model:value="form.maxTokens" :min="0" style="width: 100%" data-testid="ai-field-maxtokens" />
                  <template #feedback>{{ t('views.aiTemplates.maxTokensHint') }}</template>
                </n-form-item>
              </n-grid-item>
              <n-grid-item>
                <n-form-item :label="t('views.aiTemplates.fieldUserCooldownSec')">
                  <n-input-number v-model:value="form.userCooldownSec" :min="0" style="width: 100%" data-testid="ai-field-cooldown" />
                </n-form-item>
              </n-grid-item>
              <n-grid-item>
                <n-form-item :label="t('views.aiTemplates.fieldQpsLimit')">
                  <n-input-number v-model:value="form.qpsLimit" :min="0" :step="0.1" style="width: 100%" data-testid="ai-field-qpslimit" />
                </n-form-item>
              </n-grid-item>
            </n-grid>

            <n-collapse>
              <n-collapse-item name="fallback" :title="t('views.aiTemplates.fallbackSection')">
                <n-text depth="3" class="collapse-hint">{{ t('views.aiTemplates.fallbackHint') }}</n-text>
                <n-grid cols="1 m:2" responsive="screen" :x-gap="20">
                  <n-grid-item>
                    <n-form-item :label="t('views.aiTemplates.fieldFallbackProvider')">
                      <n-select v-model:value="form.fallbackProvider" :options="fallbackProviderOptions" clearable data-testid="ai-field-fallback-provider" />
                    </n-form-item>
                  </n-grid-item>
                  <n-grid-item>
                    <n-form-item :label="t('views.aiTemplates.fieldRetryCount')">
                      <n-input-number v-model:value="form.retryCount" :min="0" :max="5" style="width: 100%" data-testid="ai-field-retry" />
                    </n-form-item>
                  </n-grid-item>
                </n-grid>
                <template v-if="form.fallbackProvider">
                  <n-form-item :label="t('views.aiTemplates.fieldFallbackApiUrl')">
                    <n-input v-model:value="form.fallbackApiUrl" data-testid="ai-field-fallback-apiurl" />
                  </n-form-item>
                  <n-form-item v-if="form.fallbackProvider === 'openai'" :label="t('views.aiTemplates.fieldFallbackToken')">
                    <n-input v-model:value="form.fallbackToken" type="password" show-password-on="click" data-testid="ai-field-fallback-token" />
                  </n-form-item>
                </template>
                <n-form-item :label="t('views.aiTemplates.fieldFallbackText')">
                  <n-input v-model:value="form.fallbackText" type="textarea" :rows="2" :placeholder="t('views.aiTemplates.fieldFallbackTextPlaceholder')" data-testid="ai-field-fallback-text" />
                </n-form-item>
              </n-collapse-item>
            </n-collapse>
          </n-form>
        </n-tab-pane>
      </n-tabs>

      <template #footer>
        <n-space justify="space-between" align="center">
          <n-text depth="3">{{ saveHint }}</n-text>
          <n-space>
            <n-button :disabled="store.loading || testing" @click="showModal = false">{{ t('views.aiTemplates.cancel') }}</n-button>
            <n-button type="primary" :loading="store.loading" :disabled="!canSave" @click="handleSave" data-testid="ai-save">
              {{ t('views.aiTemplates.save') }}
            </n-button>
          </n-space>
        </n-space>
      </template>
    </n-modal>

    <n-modal v-model:show="showDeleteConfirm" preset="dialog" type="warning" :title="t('views.aiTemplates.confirmDelete')">
      <template #action>
        <n-space>
          <n-button @click="showDeleteConfirm = false">{{ t('views.aiTemplates.cancel') }}</n-button>
          <n-button type="error" @click="confirmDelete">{{ t('views.aiTemplates.delete') }}</n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import axios from 'axios'
import {
  NAlert, NButton, NCard, NCollapse, NCollapseItem, NDropdown, NEmpty, NForm, NFormItem,
  NGrid, NGridItem, NInput, NInputNumber, NModal, NSelect, NSpace, NSpin, NSwitch,
  NTabPane, NTabs, NTag, NText, useMessage, type SelectOption,
} from 'naive-ui'
import { listAIModels, testAIChat, testAIHealth } from '../api/aiTemplates'
import type { AIChatMessage, AITemplate, AITemplateForm } from '../api/types'
import { useAITemplatesStore } from '../stores/aiTemplates'

const store = useAITemplatesStore()
const message = useMessage()
const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const emptyForm = (): AITemplateForm => ({
  name: '', provider: 'openai', apiProtocol: 'auto', apiUrl: 'https://api.openai.com/v1', apiToken: '', model: '',
  temperature: 0.7, maxTokens: 0, prompt: '', memoryEnabled: true, qpsLimit: 1, userCooldownSec: 5,
  retryCount: 1, fallbackProvider: '', fallbackApiUrl: '', fallbackToken: '',
  fallbackText: '服务暂时开小差了，请稍后再试～',
})

const providerOptions = computed<SelectOption[]>(() => [
  { label: t('views.aiTemplates.providerOpenAI'), value: 'openai' },
  { label: t('views.aiTemplates.providerQingyunke'), value: 'qingyunke' },
])
const protocolOptions = computed<SelectOption[]>(() => [
  { label: t('views.aiTemplates.protocolAuto'), value: 'auto' },
  { label: t('views.aiTemplates.protocolOpenAI'), value: 'openai' },
  { label: t('views.aiTemplates.protocolCodex'), value: 'codex' },
  { label: t('views.aiTemplates.protocolClaude'), value: 'claude' },
  { label: t('views.aiTemplates.protocolGemini'), value: 'gemini' },
])
const protocolLabel = (protocol?: string) => {
  const key = protocol || 'auto'
  return protocolOptions.value.find(option => option.value === key)?.label?.toString() || key
}
const protocolHint = computed(() => form.apiProtocol === 'auto'
  ? t('views.aiTemplates.protocolAutoHint')
  : t('views.aiTemplates.protocolStrictHint', { protocol: protocolLabel(form.apiProtocol) }))
const fallbackProviderOptions = computed<SelectOption[]>(() => [
  { label: t('views.aiTemplates.noFallback'), value: '' },
  ...providerOptions.value,
])
const providerLabel = (provider: string) => provider === 'openai'
  ? t('views.aiTemplates.providerOpenAI')
  : provider === 'qingyunke' ? t('views.aiTemplates.providerQingyunke') : provider

const showModal = ref(false)
const editingId = ref<number | null>(null)
const activeSection = ref('persona')
const form = reactive<AITemplateForm>(emptyForm())
const modalTitle = computed(() => editingId.value === null ? t('views.aiTemplates.newTemplateTitle') : t('views.aiTemplates.editTemplateTitle'))
const assignForm = (next: AITemplateForm) => Object.assign(form, next)

const maskedToken = computed(() => form.apiToken.includes('****'))
const discoveredModels = ref<string[]>([])
const loadingModels = ref(false)
const modelOptions = computed<SelectOption[]>(() => discoveredModels.value.map(model => ({ label: model, value: model })))
const modelFeedback = computed(() => {
  if (loadingModels.value) return t('views.aiTemplates.modelsLoading')
  if (discoveredModels.value.length) return t('views.aiTemplates.modelsFound', { count: discoveredModels.value.length })
  return t('views.aiTemplates.modelFallbackHint')
})
const requiredConnectionReady = computed(() => form.provider === 'qingyunke' || (!!form.apiUrl.trim() && !!form.model.trim()))
const canSave = computed(() => !!form.name.trim() && !!form.provider && requiredConnectionReady.value && !store.loading && !testing.value)
const formCompletion = computed(() => {
  const checks = [!!form.name.trim(), !!form.prompt.trim(), !!form.provider, requiredConnectionReady.value]
  return Math.round((checks.filter(Boolean).length / checks.length) * 100)
})
const saveHint = computed(() => {
  if (!form.name.trim()) return t('views.aiTemplates.saveHintName')
  if (!requiredConnectionReady.value) return t('views.aiTemplates.saveHintConnection')
  return t('views.aiTemplates.saveHintReady')
})

const openCreateModal = () => {
  editingId.value = null
  assignForm(emptyForm())
  activeSection.value = 'persona'
  resetTest()
  clearChat()
  discoveredModels.value = []
  showModal.value = true
}
const openEditModal = (row: AITemplate) => {
  editingId.value = row.id
  assignForm({
    name: row.name, provider: row.provider, apiProtocol: row.apiProtocol || 'auto', apiUrl: row.apiUrl, apiToken: row.apiToken, model: row.model,
    temperature: row.temperature, maxTokens: row.maxTokens, prompt: row.prompt, memoryEnabled: row.memoryEnabled,
    qpsLimit: row.qpsLimit, userCooldownSec: row.userCooldownSec, retryCount: row.retryCount,
    fallbackProvider: row.fallbackProvider, fallbackApiUrl: row.fallbackApiUrl,
    fallbackToken: row.fallbackToken, fallbackText: row.fallbackText,
  })
  activeSection.value = 'persona'
  resetTest()
  clearChat()
  discoveredModels.value = row.model ? [row.model] : []
  showModal.value = true
}
const handleProviderChange = (provider: string) => {
  resetTest()
  clearChat()
  discoveredModels.value = []
  if (provider === 'openai') {
    if (!form.apiUrl) form.apiUrl = 'https://api.openai.com/v1'
  } else {
    form.apiUrl = form.apiUrl === 'https://api.openai.com/v1' ? 'http://api.qingyunke.com' : form.apiUrl
  }
}
const handleProtocolChange = () => {
  resetTest()
  clearChat()
  discoveredModels.value = []
}

type TestState = 'idle' | 'success' | 'warning' | 'error'
const testState = ref<TestState>('idle')
const testing = ref(false)
const testMessage = ref('')
const detectedProtocol = ref('')
const resetTest = () => { testState.value = 'idle'; testMessage.value = ''; detectedProtocol.value = '' }
const testAlertType = computed(() => testState.value === 'success' ? 'success' : testState.value === 'warning' ? 'warning' : 'error')
const canTestConnection = computed(() => !testing.value && requiredConnectionReady.value)
const probePayload = () => ({
  templateId: editingId.value ?? undefined,
  provider: form.provider,
  apiProtocol: form.apiProtocol,
  apiUrl: form.apiUrl,
  apiToken: form.apiToken,
  model: form.model,
})
const errorMessage = (error: unknown, fallback: string) => {
  if (axios.isAxiosError(error)) {
    const msg = (error.response?.data as { msg?: string } | undefined)?.msg
    if (msg) return msg
  }
  return error instanceof Error ? error.message : fallback
}
const discoverModels = async (quiet: boolean) => {
  if (form.provider !== 'openai' || !form.apiUrl.trim() || loadingModels.value) return false
  loadingModels.value = true
  try {
    const res = await listAIModels(probePayload())
    if (!res.code || !res.data) throw new Error(res.msg || t('views.aiTemplates.modelsFailed'))
    form.apiUrl = res.data.apiUrl
    discoveredModels.value = res.data.models
    if (!form.model.trim() && res.data.models.length === 1) form.model = res.data.models[0]!
    return true
  } catch (error) {
    discoveredModels.value = []
    if (!quiet) message.warning(errorMessage(error, t('views.aiTemplates.modelsFailed')))
    return false
  } finally {
    loadingModels.value = false
  }
}
const handleTestConnection = async () => {
  testing.value = true
  resetTest()
  try {
    const res = await testAIHealth(probePayload())
    if (!res.code || !res.data) throw new Error(res.msg || t('views.aiTemplates.testFailed'))
    if (res.data.apiUrl) form.apiUrl = res.data.apiUrl
    if (res.data.models) discoveredModels.value = res.data.models
    if (res.data.model) form.model = res.data.model
    detectedProtocol.value = res.data.apiProtocol || form.apiProtocol
    testState.value = res.data.modelsError ? 'warning' : 'success'
    testMessage.value = res.data.modelsError
      ? t('views.aiTemplates.testChatOnlySuccess', { ms: res.data.latencyMs, reason: res.data.modelsError, protocol: protocolLabel(detectedProtocol.value) })
      : t('views.aiTemplates.testSuccess', { ms: res.data.latencyMs, protocol: protocolLabel(detectedProtocol.value) })
  } catch (error) {
    testState.value = 'error'
    testMessage.value = errorMessage(error, t('views.aiTemplates.testFailed'))
  } finally {
    testing.value = false
  }
}

const chatMessages = ref<AIChatMessage[]>([])
const chatInput = ref('')
const chatSending = ref(false)
const chatError = ref('')
const chatLastLatency = ref<number | null>(null)
const chatLastTokens = ref(0)
const canSendChat = computed(() => requiredConnectionReady.value && !!chatInput.value.trim() && !chatSending.value)
const clearChat = () => {
  chatMessages.value = []
  chatInput.value = ''
  chatError.value = ''
  chatLastLatency.value = null
  chatLastTokens.value = 0
}
const sendChatMessage = async () => {
  const content = chatInput.value.trim()
  if (!content || !requiredConnectionReady.value || chatSending.value) return

  const userMessage: AIChatMessage = { role: 'user', content }
  const conversation = [...chatMessages.value.slice(-38), userMessage]
  chatSending.value = true
  chatError.value = ''
  try {
    const res = await testAIChat({
      ...probePayload(),
      systemPrompt: form.prompt,
      messages: conversation,
      temperature: form.temperature,
      maxTokens: form.maxTokens,
    })
    if (!res.code || !res.data) throw new Error(res.msg || t('views.aiTemplates.chatFailed'))
    chatMessages.value = [...conversation, { role: 'assistant', content: res.data.reply }]
    chatInput.value = ''
    chatLastLatency.value = res.data.latencyMs
    chatLastTokens.value = res.data.usage?.totalTokens ?? 0
    detectedProtocol.value = res.data.apiProtocol || form.apiProtocol
  } catch (error) {
    chatError.value = errorMessage(error, t('views.aiTemplates.chatFailed'))
  } finally {
    chatSending.value = false
  }
}

const handleSave = async () => {
  if (!canSave.value) {
    activeSection.value = !form.name.trim() ? 'persona' : 'connection'
    message.warning(saveHint.value)
    return
  }
  try {
    const payload = { ...form }
    if (editingId.value === null) {
      await store.create(payload)
      message.success(t('views.aiTemplates.createSuccess'))
    } else {
      await store.update(editingId.value, payload)
      message.success(t('views.aiTemplates.updateSuccess'))
    }
    showModal.value = false
    if (typeof route.query.returnTo === 'string') router.push(route.query.returnTo)
  } catch (error) {
    message.error(error instanceof Error ? error.message : t('views.aiTemplates.updateFailed'))
  }
}

const showDeleteConfirm = ref(false)
const deleteTarget = ref<AITemplate | null>(null)
const cardMenuOptions = computed(() => [
  { label: t('views.aiTemplates.edit'), key: 'edit' },
  { label: t('views.aiTemplates.delete'), key: 'delete' },
])
const handleCardAction = (key: string, item: AITemplate) => {
  if (key === 'edit') return openEditModal(item)
  deleteTarget.value = item
  showDeleteConfirm.value = true
}
const confirmDelete = async () => {
  if (!deleteTarget.value) return
  try {
    await store.remove(deleteTarget.value.id)
    message.success(t('views.aiTemplates.deleted'))
    showDeleteConfirm.value = false
  } catch (error) {
    if (axios.isAxiosError(error) && error.response?.status === 409) message.error(t('views.aiTemplates.inUse'))
    else message.error(error instanceof Error ? error.message : t('views.aiTemplates.deleteFailed'))
  }
}
const handleRefresh = async () => {
  try { await store.fetch() } catch (error) { message.error(error instanceof Error ? error.message : t('views.aiTemplates.fetchFailed')) }
}

onMounted(async () => {
  await handleRefresh()
  if (route.query.create === '1') openCreateModal()
})
</script>

<style scoped>
.ai-page { max-width: 1180px; margin: 0 auto; }
.ai-hero { background: linear-gradient(135deg, rgba(251, 114, 153, .14), rgba(78, 115, 223, .1)); }
.journey-tip { border-radius: 14px; }
.empty-state { padding: 80px 24px; border: 1px dashed var(--border-color); border-radius: 18px; background: var(--surface-color); }
.persona-card { height: 100%; border: 1px solid var(--border-color); transition: transform .2s ease, box-shadow .2s ease; }
.persona-card:hover { transform: translateY(-3px); }
.persona-card__head { display: flex; align-items: center; gap: 12px; }
.provider-mark { width: 44px; height: 44px; flex: 0 0 44px; border-radius: 14px; display: grid; place-items: center; font-weight: 800; background: #edf2ff; color: #4e73df; }
.provider-mark--qingyunke { background: #e8f8f0; color: #18a058; }
.persona-card__identity { min-width: 0; flex: 1; }
.persona-card__identity h3 { margin: 0 0 3px; font-size: 17px; }
.persona-card__prompt { min-height: 48px; margin: 22px 0; color: var(--muted-color); line-height: 1.65; display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; overflow: hidden; }
.persona-card__meta { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
.editor-intro, .connection-test, .setting-row { display: flex; align-items: center; justify-content: space-between; gap: 20px; }
.editor-intro { padding: 2px 0 18px; }
.editor-intro strong, .editor-intro .n-text, .connection-test strong, .connection-test .n-text, .setting-row strong, .setting-row .n-text { display: block; }
.editor-tabs { min-height: 470px; }
.editor-section { padding: 22px 4px 4px; }
.section-heading { margin-bottom: 20px; }
.section-heading h3 { margin: 0 0 6px; font-size: 20px; }
.section-heading p { margin: 0; color: var(--muted-color); }
.section-alert { margin-bottom: 20px; }
.connection-test, .setting-row { padding: 18px; margin: 8px 0 18px; border: 1px solid var(--border-color); border-radius: 14px; background: var(--subtle-color); }
.collapse-hint { display: block; margin-bottom: 16px; }
.chat-lab { padding-top: 18px; }
.chat-lab__heading { display: flex; align-items: flex-start; justify-content: space-between; gap: 20px; }
.chat-lab__surface { overflow: hidden; border: 1px solid var(--border-color); border-radius: 16px; background: var(--surface-color); }
.chat-lab__messages { min-height: 270px; max-height: 360px; overflow-y: auto; padding: 20px; background: var(--subtle-color); }
.chat-lab__empty { min-height: 230px; display: grid; align-content: center; justify-items: center; gap: 8px; text-align: center; }
.chat-message { width: fit-content; max-width: min(78%, 620px); margin-bottom: 14px; }
.chat-message span { display: block; margin: 0 8px 5px; color: var(--muted-color); font-size: 12px; }
.chat-message p { margin: 0; padding: 11px 14px; border: 1px solid var(--border-color); border-radius: 4px 14px 14px; background: var(--surface-color); line-height: 1.6; white-space: pre-wrap; overflow-wrap: anywhere; }
.chat-message--user { margin-left: auto; }
.chat-message--user span { text-align: right; }
.chat-message--user p { border-color: transparent; border-radius: 14px 4px 14px 14px; background: #4e73df; color: #fff; }
.chat-lab__error { margin: 14px 16px 0; }
.chat-lab__composer { display: grid; grid-template-columns: 1fr auto; align-items: end; gap: 12px; padding: 16px 16px 8px; }
.chat-lab__meta { display: flex; justify-content: space-between; gap: 16px; padding: 0 16px 14px; }
@media (max-width: 640px) {
  .editor-intro, .connection-test, .setting-row { align-items: flex-start; flex-direction: column; }
  .chat-lab__heading, .chat-lab__meta { align-items: flex-start; flex-direction: column; }
  .chat-lab__composer { grid-template-columns: 1fr; }
  .chat-message { max-width: 92%; }
}
</style>
