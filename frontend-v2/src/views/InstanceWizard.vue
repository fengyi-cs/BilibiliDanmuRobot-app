<template>
  <n-card :title="t('views.instanceWizard.title')" style="max-width: 800px; margin: 0 auto">
    <n-space vertical size="large">
      <n-steps :current="current" :status="currentStatus">
        <n-step :title="t('views.instanceWizard.stepBasic')" :description="t('views.instanceWizard.stepBasicDesc')" />
        <n-step :title="t('views.instanceWizard.stepBindings')" :description="t('views.instanceWizard.stepBindingsDesc')" />
      </n-steps>

      <div class="step-content">
        <!-- Step 1: Basic Information -->
        <n-form
          v-if="current === 1"
          ref="formRef"
          :model="formValue"
          :rules="rules"
          label-placement="left"
          label-width="140"
          require-mark-placement="right-hanging"
        >
          <n-form-item :label="t('views.instanceWizard.roomId')" path="roomId">
            <n-input-number
              v-model:value="formValue.roomId"
              :placeholder="t('views.instanceWizard.roomIdPlaceholder')"
              :min="1"
              style="width: 100%"
              data-testid="wizard-room-id"
            />
          </n-form-item>
          <n-form-item :label="t('views.instanceWizard.alias')" path="alias">
            <n-input v-model:value="formValue.alias" :placeholder="t('views.instanceWizard.aliasPlaceholder')" data-testid="wizard-alias" />
          </n-form-item>
          <n-form-item :label="t('views.instanceWizard.botAccount')" path="botAccountId">
            <n-select
              v-model:value="formValue.botAccountId"
              :placeholder="t('views.instanceWizard.botAccountPlaceholder')"
              :options="botOptions"
              :loading="botStore.loading"
              clearable
              data-testid="wizard-bot-account"
            />
            <template #feedback>
                <span v-if="!botStore.loading && botOptions.length === 0" style="color: var(--n-warning-color)">
                  {{ t('views.instanceWizard.noBotAccountsWarning') }}
                </span>
            </template>
          </n-form-item>
          <n-form-item :label="t('views.instanceWizard.enabled')" path="enabled">
            <n-switch v-model:value="formValue.enabled" data-testid="wizard-enabled" />
          </n-form-item>
        </n-form>

        <!-- Step 2: Bindings (behavior profile + AI persona) -->
        <n-space vertical v-else-if="current === 2">
          <n-alert type="info" :show-icon="true">
            {{ t('views.instanceWizard.bindingsHint') }}
          </n-alert>

          <n-card :title="t('views.instanceWizard.bindingsSettings')">
            <n-space vertical size="large">
              <n-form-item :label="t('views.instanceWizard.behaviorProfile')" :show-feedback="false">
                <n-select
                  v-model:value="formValue.behaviorProfileId"
                  :options="behaviorProfileOptions"
                  :loading="behaviorProfilesLoading"
                  clearable
                  data-testid="wizard-behavior-profile"
                />
              </n-form-item>
              <n-text depth="3" style="font-size: 12px">
                {{ t('views.instanceWizard.behaviorProfileHint') }}
              </n-text>

              <n-form-item :label="t('views.instanceWizard.aiTemplate')" :show-feedback="false">
                <n-select
                  v-model:value="formValue.aiTemplateId"
                  :options="aiTemplateOptions"
                  :loading="aiTemplatesLoading"
                  clearable
                  data-testid="wizard-ai-template"
                />
              </n-form-item>
              <n-text depth="3" style="font-size: 12px">
                {{ t('views.instanceWizard.aiTemplateHint') }}
              </n-text>
            </n-space>
          </n-card>
        </n-space>
      </div>

      <n-space justify="end">
        <n-button @click="prev" :disabled="current === 1" data-testid="wizard-back">
          {{ t('views.instanceWizard.back') }}
        </n-button>
        <n-button v-if="current < 2" type="primary" @click="next" data-testid="wizard-next">
          {{ t('views.instanceWizard.next') }}
        </n-button>
        <n-button
          v-else
          type="success"
          @click="finish"
          :loading="submitting"
          data-testid="wizard-create"
        >
          {{ t('views.instanceWizard.createInstance') }}
        </n-button>
      </n-space>
    </n-space>
  </n-card>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  useMessage,
  NCard,
  NSteps,
  NStep,
  NButton,
  NSpace,
  NForm,
  NFormItem,
  NInput,
  NInputNumber,
  NSelect,
  NSwitch,
  NAlert,
  NText,
  type FormInst,
  type FormRules,
  type StepsProps
} from 'naive-ui'
import { useBotAccountsStore } from '../stores/botAccounts'
import { useBehaviorProfilesStore } from '../stores/behaviorProfiles'
import { addInstance } from '../api/instances'
import { listAITemplates } from '../api/aiTemplates'

const router = useRouter()
const message = useMessage()
const botStore = useBotAccountsStore()
const behaviorProfilesStore = useBehaviorProfilesStore()
const { t } = useI18n()

const current = ref(1)
const currentStatus = ref<StepsProps['status']>('process')
const submitting = ref(false)
const formRef = ref<FormInst | null>(null)

const formValue = ref({
  // Step 1: Basic
  roomId: undefined as number | undefined,
  alias: '',
  enabled: true,
  botAccountId: null as string | null,

  // Step 2: Bindings
  aiTemplateId: 0 as number,
  behaviorProfileId: 0 as number,
})

const rules: FormRules = {
  roomId: {
    required: true,
    type: 'number',
    message: () => t('views.instanceWizard.roomIdRequired'),
    trigger: ['blur', 'change'],
    validator: (_: unknown, value: number) => {
        if (!value || value <= 0) return new Error(t('views.instanceWizard.roomIdMustBePositive'))
        return true
    }
  }
}

const botOptions = computed(() => {
  return botStore.items.map(bot => ({
    label: bot.alias + (bot.biliUsername ? ` (${bot.biliUsername})` : ''),
    value: bot.id
  }))
})

const aiTemplates = ref<{ id: number; name: string; provider: string }[]>([])
const aiTemplatesLoading = ref(false)

const aiTemplateOptions = computed(() => [
  { label: t('views.instanceWizard.noAiTemplate'), value: 0 },
  ...aiTemplates.value.map(tpl => ({
    label: `${tpl.name} (${tpl.provider})`,
    value: tpl.id
  }))
])

const behaviorProfilesLoading = computed(() => behaviorProfilesStore.loading)

const behaviorProfileOptions = computed(() => [
  { label: t('views.instanceWizard.noBehaviorProfile'), value: 0 },
  ...behaviorProfilesStore.items.map(p => ({
    label: p.name,
    value: p.id
  }))
])

const loadAITemplates = async () => {
  aiTemplatesLoading.value = true
  try {
    const res = await listAITemplates()
    if (res && res.code === true && Array.isArray(res.data)) {
      aiTemplates.value = res.data
    }
  } catch (e) {
    console.error('Failed to load AI templates', e)
  } finally {
    aiTemplatesLoading.value = false
  }
}

const loadBehaviorProfiles = async () => {
  try {
    await behaviorProfilesStore.fetch()
  } catch (e) {
    console.error('Failed to load behavior profiles', e)
  }
}

onMounted(async () => {
  try {
    await botStore.fetch()
  } catch {
    message.warning(t('views.instanceWizard.failedLoadBotAccounts'))
  }

  await loadAITemplates()
  await loadBehaviorProfiles()
})

const next = async () => {
  if (current.value === 1) {
    // Validate Step 1
    try {
      await formRef.value?.validate()
      current.value++
    } catch {
      message.error(t('views.instanceWizard.fixValidationErrors'))
    }
  } else {
    current.value++
  }
}

const prev = () => {
  if (current.value > 1) {
    current.value--
  }
}

const finish = async () => {
  submitting.value = true
  try {
    if (!formValue.value.roomId) {
        message.error(t('views.instanceWizard.roomIdMissing'))
        return
    }

    const payload = {
        roomId: formValue.value.roomId,
        alias: formValue.value.alias,
        enabled: formValue.value.enabled,
        botAccountId: formValue.value.botAccountId || undefined,
        aiTemplateId: formValue.value.aiTemplateId || 0,
        behaviorProfileId: formValue.value.behaviorProfileId || 0
    }

    const res = await addInstance(payload)
    if (!res || !res.code) {
      throw new Error(res?.msg || t('views.instanceWizard.createFailed'))
    }

    message.success(t('views.instanceWizard.createSuccess'))
    router.push({ name: 'Instances' })
  } catch (e) {
    message.error(e instanceof Error ? e.message : t('views.instanceWizard.errorOccurred'))
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.step-content {
  margin: 24px 0;
  min-height: 200px;
}
</style>
