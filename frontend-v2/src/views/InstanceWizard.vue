<template>
  <div class="wizard-page page-stack">
    <section class="page-hero wizard-hero">
      <div>
        <n-button text @click="router.push({ name: 'Instances' })">← {{ t('common.back') }}</n-button>
        <h1>{{ t('views.instanceWizard.title') }}</h1>
        <p>{{ t('views.instanceWizard.subtitle') }}</p>
      </div>
      <n-tag round :bordered="false" type="info">{{ t('views.instanceWizard.draftSafe') }}</n-tag>
    </section>

    <n-card class="wizard-shell" :bordered="false">
      <n-steps :current="current" size="small" class="wizard-steps">
        <n-step :title="t('views.instanceWizard.stepBasic')" :description="t('views.instanceWizard.stepBasicDesc')" />
        <n-step :title="t('views.instanceWizard.stepBindings')" :description="t('views.instanceWizard.stepBindingsDesc')" />
        <n-step :title="t('views.instanceWizard.stepReview')" :description="t('views.instanceWizard.stepReviewDesc')" />
      </n-steps>

      <div class="step-content">
        <n-form
          v-if="current === 1"
          ref="formRef"
          :model="formValue"
          :rules="rules"
          label-placement="top"
          class="step-form"
        >
          <div class="section-heading">
            <span class="section-number">1</span>
            <div>
              <h2>{{ t('views.instanceWizard.basicTitle') }}</h2>
              <p>{{ t('views.instanceWizard.basicDescription') }}</p>
            </div>
          </div>
          <n-grid cols="1 m:2" responsive="screen" :x-gap="24">
            <n-grid-item>
              <n-form-item :label="t('views.instanceWizard.roomId')" path="roomId">
                <n-input-number v-model:value="formValue.roomId" :placeholder="t('views.instanceWizard.roomIdPlaceholder')" :min="1" style="width: 100%" size="large" data-testid="wizard-room-id" />
                <template #feedback>{{ t('views.instanceWizard.roomIdHint') }}</template>
              </n-form-item>
            </n-grid-item>
            <n-grid-item>
              <n-form-item :label="t('views.instanceWizard.alias')" path="alias">
                <n-input v-model:value="formValue.alias" :placeholder="t('views.instanceWizard.aliasPlaceholder')" size="large" data-testid="wizard-alias" />
                <template #feedback>{{ t('views.instanceWizard.aliasHint') }}</template>
              </n-form-item>
            </n-grid-item>
          </n-grid>
          <n-alert type="info" :bordered="false">{{ t('views.instanceWizard.basicTip') }}</n-alert>
        </n-form>

        <div v-else-if="current === 2" class="step-form">
          <div class="section-heading">
            <span class="section-number">2</span>
            <div>
              <h2>{{ t('views.instanceWizard.bindingsTitle') }}</h2>
              <p>{{ t('views.instanceWizard.bindingsDescription') }}</p>
            </div>
          </div>

          <div class="binding-list">
            <section class="binding-panel" :class="{ 'binding-panel--warning': !formValue.botAccountId }">
              <div class="binding-icon binding-icon--bot">Bot</div>
              <div class="binding-copy">
                <div class="binding-title">
                  <strong>{{ t('views.instanceWizard.botAccount') }}</strong>
                  <n-tag v-if="!formValue.botAccountId" size="small" round :bordered="false" type="warning">{{ t('views.instanceWizard.requiredToRun') }}</n-tag>
                </div>
                <p>{{ t('views.instanceWizard.botAccountDescription') }}</p>
                <n-select
                  v-model:value="formValue.botAccountId"
                  :placeholder="t('views.instanceWizard.botAccountPlaceholder')"
                  :options="botOptions"
                  :loading="botStore.loading"
                  clearable
                  filterable
                  data-testid="wizard-bot-account"
                />
              </div>
              <n-button secondary @click="goManage('BotAccounts', botOptions.length === 0)">{{ botOptions.length ? t('views.instanceWizard.manage') : t('views.instanceWizard.createNow') }}</n-button>
            </section>

            <section class="binding-panel">
              <div class="binding-icon binding-icon--ai">AI</div>
              <div class="binding-copy">
                <div class="binding-title">
                  <strong>{{ t('views.instanceWizard.aiTemplate') }}</strong>
                  <n-tag size="small" round :bordered="false" type="info">{{ t('views.instanceWizard.optional') }}</n-tag>
                </div>
                <p>{{ t('views.instanceWizard.aiTemplateDescription') }}</p>
                <n-select v-model:value="formValue.aiTemplateId" :options="aiTemplateOptions" :loading="aiTemplatesLoading" data-testid="wizard-ai-template" />
              </div>
              <n-button secondary @click="goManage('AITemplates', aiTemplates.length === 0)">{{ aiTemplates.length ? t('views.instanceWizard.manage') : t('views.instanceWizard.createNow') }}</n-button>
            </section>

            <section class="binding-panel">
              <div class="binding-icon binding-icon--voice">话</div>
              <div class="binding-copy">
                <div class="binding-title">
                  <strong>{{ t('views.instanceWizard.behaviorProfile') }}</strong>
                  <n-tag size="small" round :bordered="false">{{ t('views.instanceWizard.optional') }}</n-tag>
                </div>
                <p>{{ t('views.instanceWizard.behaviorProfileDescription') }}</p>
                <n-select v-model:value="formValue.behaviorProfileId" :options="behaviorProfileOptions" :loading="behaviorProfilesLoading" data-testid="wizard-behavior-profile" />
              </div>
              <n-button secondary @click="goManage('BehaviorProfiles', behaviorProfilesStore.items.length === 0)">{{ behaviorProfilesStore.items.length ? t('views.instanceWizard.manage') : t('views.instanceWizard.createNow') }}</n-button>
            </section>
          </div>
        </div>

        <div v-else class="step-form review-step">
          <div class="section-heading">
            <span class="section-number">3</span>
            <div>
              <h2>{{ t('views.instanceWizard.reviewTitle') }}</h2>
              <p>{{ t('views.instanceWizard.reviewDescription') }}</p>
            </div>
          </div>

          <n-grid cols="1 m:5" responsive="screen" :x-gap="24" :y-gap="20">
            <n-grid-item span="1 m:3">
              <n-card size="small" class="review-card" :bordered="false">
                <div class="review-room">
                  <div>
                    <n-text depth="3">{{ t('views.instanceWizard.liveRoom') }}</n-text>
                    <h3>{{ formValue.alias || t('views.instanceWizard.unnamedRoom') }}</h3>
                    <n-text>Room {{ formValue.roomId }}</n-text>
                  </div>
                  <div class="room-pulse"></div>
                </div>
                <n-divider />
                <review-row :label="t('views.instanceWizard.botAccount')" :value="selectedBotLabel" :ready="!!formValue.botAccountId" />
                <review-row :label="t('views.instanceWizard.aiTemplate')" :value="selectedAiLabel" :ready="!!formValue.aiTemplateId" optional />
                <review-row :label="t('views.instanceWizard.behaviorProfile')" :value="selectedBehaviorLabel" :ready="!!formValue.behaviorProfileId" optional />
              </n-card>
            </n-grid-item>
            <n-grid-item span="1 m:2">
              <n-card size="small" class="launch-card" :bordered="false">
                <h3>{{ t('views.instanceWizard.launchTitle') }}</h3>
                <p>{{ t('views.instanceWizard.launchDescription') }}</p>
                <div class="launch-toggle">
                  <div>
                    <strong>{{ t('views.instanceWizard.enabled') }}</strong>
                    <n-text depth="3">{{ formValue.botAccountId ? t('views.instanceWizard.enabledHint') : t('views.instanceWizard.enabledBlockedHint') }}</n-text>
                  </div>
                  <n-switch v-model:value="formValue.enabled" :disabled="!formValue.botAccountId" data-testid="wizard-enabled" />
                </div>
                <n-alert v-if="!formValue.botAccountId" type="warning" :bordered="false">
                  {{ t('views.instanceWizard.draftWarning') }}
                </n-alert>
                <n-alert v-else type="success" :bordered="false">
                  {{ t('views.instanceWizard.readyToCreate') }}
                </n-alert>
              </n-card>
            </n-grid-item>
          </n-grid>
        </div>
      </div>

      <div class="wizard-footer">
        <n-button @click="prev" :disabled="current === 1" data-testid="wizard-back">{{ t('views.instanceWizard.back') }}</n-button>
        <n-space>
          <n-text depth="3">{{ t('views.instanceWizard.stepCounter', { current, total: 3 }) }}</n-text>
          <n-button v-if="current < 3" type="primary" size="large" @click="next" data-testid="wizard-next">{{ t('views.instanceWizard.next') }}</n-button>
          <n-button v-else type="primary" size="large" @click="finish" :loading="submitting" data-testid="wizard-create">
            {{ formValue.enabled ? t('views.instanceWizard.createEnabled') : t('views.instanceWizard.createDraft') }}
          </n-button>
        </n-space>
      </div>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { computed, defineComponent, h, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  NAlert, NButton, NCard, NDivider, NForm, NFormItem, NGrid, NGridItem, NInput, NInputNumber,
  NSelect, NSpace, NStep, NSteps, NSwitch, NTag, NText, useMessage, type FormInst, type FormRules,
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
const submitting = ref(false)
const formRef = ref<FormInst | null>(null)
const wizardDraftKey = 'bdr-instance-wizard-draft-v1'
const formValue = ref({
  roomId: undefined as number | undefined,
  alias: '',
  enabled: false,
  botAccountId: null as string | null,
  aiTemplateId: 0,
  behaviorProfileId: 0,
})
const rules: FormRules = {
  roomId: {
    required: true, type: 'number', trigger: ['blur', 'change'],
    validator: (_rule: unknown, value: number) => value > 0 ? true : new Error(t('views.instanceWizard.roomIdMustBePositive')),
  },
}

const botOptions = computed(() => botStore.items.map(bot => ({ label: bot.alias + (bot.biliUsername ? ` (${bot.biliUsername})` : ''), value: bot.id })))
const aiTemplates = ref<{ id: number; name: string; provider: string }[]>([])
const aiTemplatesLoading = ref(false)
const aiTemplateOptions = computed(() => [
  { label: t('views.instanceWizard.noAiTemplate'), value: 0 },
  ...aiTemplates.value.map(template => ({ label: `${template.name} · ${template.provider}`, value: template.id })),
])
const behaviorProfilesLoading = computed(() => behaviorProfilesStore.loading)
const behaviorProfileOptions = computed(() => [
  { label: t('views.instanceWizard.noBehaviorProfile'), value: 0 },
  ...behaviorProfilesStore.items.map(profile => ({ label: profile.name, value: profile.id })),
])
const selectedBotLabel = computed(() => botOptions.value.find(option => option.value === formValue.value.botAccountId)?.label || t('views.instanceWizard.notBound'))
const selectedAiLabel = computed(() => aiTemplateOptions.value.find(option => option.value === formValue.value.aiTemplateId)?.label || t('views.instanceWizard.notEnabled'))
const selectedBehaviorLabel = computed(() => behaviorProfileOptions.value.find(option => option.value === formValue.value.behaviorProfileId)?.label || t('views.instanceWizard.useRoomDefaults'))

watch(() => formValue.value.botAccountId, value => {
  if (!value) formValue.value.enabled = false
})
watch(formValue, value => sessionStorage.setItem(wizardDraftKey, JSON.stringify(value)), { deep: true })

const ReviewRow = defineComponent({
  props: { label: { type: String, required: true }, value: { type: String, required: true }, ready: Boolean, optional: Boolean },
  setup(props) {
    return () => h('div', { class: 'review-row' }, [
      h('div', [h('span', { class: 'review-row__label' }, props.label), h('strong', props.value)]),
      h(NTag, { size: 'small', round: true, bordered: false, type: props.ready ? 'success' : props.optional ? 'default' : 'warning' },
        { default: () => props.ready ? t('views.instanceWizard.configured') : props.optional ? t('views.instanceWizard.optional') : t('views.instanceWizard.missing') }),
    ])
  },
})

const loadResources = async () => {
  aiTemplatesLoading.value = true
  const [bots, templates, profiles] = await Promise.allSettled([botStore.fetch(), listAITemplates(), behaviorProfilesStore.fetch()])
  if (bots.status === 'rejected') message.warning(t('views.instanceWizard.failedLoadBotAccounts'))
  if (templates.status === 'fulfilled' && templates.value.code && Array.isArray(templates.value.data)) aiTemplates.value = templates.value.data
  aiTemplatesLoading.value = false
  if (profiles.status === 'rejected') console.error('Failed to load behavior profiles', profiles.reason)
}
onMounted(() => {
  const saved = sessionStorage.getItem(wizardDraftKey)
  if (saved) {
    try { Object.assign(formValue.value, JSON.parse(saved)) } catch { sessionStorage.removeItem(wizardDraftKey) }
  }
  loadResources()
})

const goManage = (name: string, create = false) => router.push({ name, query: { returnTo: '/instances/new', ...(create ? { create: '1' } : {}) } })
const next = async () => {
  if (current.value === 1) {
    try { await formRef.value?.validate() } catch { message.error(t('views.instanceWizard.fixValidationErrors')); return }
  }
  if (current.value < 3) current.value++
}
const prev = () => { if (current.value > 1) current.value-- }
const finish = async () => {
  if (!formValue.value.roomId) { current.value = 1; message.error(t('views.instanceWizard.roomIdMissing')); return }
  submitting.value = true
  try {
    const res = await addInstance({
      roomId: formValue.value.roomId,
      alias: formValue.value.alias.trim(),
      enabled: formValue.value.enabled,
      botAccountId: formValue.value.botAccountId || undefined,
      aiTemplateId: formValue.value.aiTemplateId || 0,
      behaviorProfileId: formValue.value.behaviorProfileId || 0,
    })
    if (!res?.code) throw new Error(res?.msg || t('views.instanceWizard.createFailed'))
    sessionStorage.removeItem(wizardDraftKey)
    message.success(formValue.value.enabled ? t('views.instanceWizard.createSuccess') : t('views.instanceWizard.draftCreated'))
    router.push({ name: 'Instances' })
  } catch (error) {
    message.error(error instanceof Error ? error.message : t('views.instanceWizard.errorOccurred'))
  } finally { submitting.value = false }
}
</script>

<style scoped>
.wizard-page { max-width: 1080px; margin: 0 auto; }
.wizard-hero { padding-top: 24px; padding-bottom: 24px; }
.wizard-hero h1 { margin-top: 8px; }
.wizard-shell { border: 1px solid var(--border-color); }
.wizard-steps { max-width: 760px; margin: 8px auto 0; }
.step-content { min-height: 430px; padding: 46px 4% 30px; }
.step-form { max-width: 850px; margin: 0 auto; }
.section-heading { display: flex; align-items: flex-start; gap: 16px; margin-bottom: 32px; }
.section-number { width: 34px; height: 34px; border-radius: 12px; display: grid; place-items: center; flex: 0 0 34px; color: white; font-weight: 700; background: linear-gradient(135deg, #fb7299, #e95a86); box-shadow: 0 8px 20px rgba(251, 114, 153, .25); }
.section-heading h2 { margin: 0 0 6px; font-size: 24px; }
.section-heading p { margin: 0; color: var(--muted-color); }
.binding-list { display: grid; gap: 14px; }
.binding-panel { display: flex; align-items: center; gap: 18px; padding: 18px; border: 1px solid var(--border-color); border-radius: 16px; background: var(--surface-color); transition: border-color .2s ease; }
.binding-panel--warning { border-color: rgba(240, 160, 32, .5); }
.binding-icon { width: 48px; height: 48px; flex: 0 0 48px; display: grid; place-items: center; border-radius: 15px; font-weight: 800; background: #fff0f5; color: #e95a86; }
.binding-icon--ai { background: #edf2ff; color: #4e73df; }
.binding-icon--voice { background: #e8f8f0; color: #18a058; }
.binding-copy { min-width: 0; flex: 1; }
.binding-copy p { margin: 5px 0 12px; color: var(--muted-color); }
.binding-title { display: flex; gap: 8px; align-items: center; }
.review-card, .launch-card { height: 100%; background: var(--subtle-color); }
.review-room { display: flex; align-items: center; justify-content: space-between; }
.review-room h3 { margin: 5px 0; font-size: 22px; }
.room-pulse { width: 13px; height: 13px; border-radius: 50%; background: #18a058; box-shadow: 0 0 0 7px rgba(24, 160, 88, .13); margin-right: 8px; }
.launch-card h3 { margin: 0 0 8px; }
.launch-card > p { margin: 0 0 22px; color: var(--muted-color); line-height: 1.6; }
.launch-toggle { display: flex; justify-content: space-between; align-items: center; gap: 14px; padding: 16px 0 22px; }
.launch-toggle strong, .launch-toggle .n-text { display: block; }
.wizard-footer { display: flex; align-items: center; justify-content: space-between; border-top: 1px solid var(--border-color); padding: 22px 4%; }
:deep(.review-row) { display: flex; align-items: center; justify-content: space-between; gap: 14px; padding: 11px 0; }
:deep(.review-row__label) { display: block; color: var(--muted-color); font-size: 12px; margin-bottom: 3px; }
@media (max-width: 640px) {
  .step-content { padding: 30px 0 20px; }
  .binding-panel { align-items: flex-start; flex-wrap: wrap; }
  .binding-panel .n-button { margin-left: 66px; }
  .wizard-footer { padding-left: 0; padding-right: 0; }
  .wizard-footer .n-text { display: none; }
}
</style>
