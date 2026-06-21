<template>
  <n-card :title="t('views.instanceWizard.title')" style="max-width: 800px; margin: 0 auto">
    <n-space vertical size="large">
      <n-steps :current="current" :status="currentStatus">
        <n-step :title="t('views.instanceWizard.stepBasic')" :description="t('views.instanceWizard.stepBasicDesc')" />
        <n-step :title="t('views.instanceWizard.stepWelcome')" :description="t('views.instanceWizard.stepWelcomeDesc')" />
        <n-step :title="t('views.instanceWizard.stepGifts')" :description="t('views.instanceWizard.stepGiftsDesc')" />
        <n-step :title="t('views.instanceWizard.stepAI')" :description="t('views.instanceWizard.stepAIDesc')" />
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

        <!-- Step 2: Welcome & Interaction -->
        <n-space vertical v-else-if="current === 2">
          <n-card :title="t('views.instanceWizard.welcomeSettings')">
            <n-space vertical>
              <n-form-item :label="t('views.instanceWizard.welcomeDanmuRandom')">
                <string-list-editor v-model="formValue.welcomeDanmu" :placeholder="t('views.instanceWizard.welcomeDanmuPlaceholder')" />
              </n-form-item>
              <n-form-item :label="t('views.instanceWizard.useAtUser')">
                <n-switch v-model:value="formValue.welcomeUseAt" />
              </n-form-item>
              <n-collapse>
                <n-collapse-item :title="t('views.instanceWizard.blacklistsOptional')" name="1">
                   <n-space vertical>
                     <n-form-item :label="t('views.instanceWizard.exactMatchBlacklist')">
                       <string-list-editor 
                         v-model="formValue.welcomeBlacklist" 
                         :placeholder="t('views.instanceWizard.exactMatchPlaceholder')" 
                         :tooltip="t('components.config.tooltips.blacklist')"
                         tooltip-test-id="tooltip-trigger-blacklist"
                       />
                     </n-form-item>
                     <n-form-item :label="t('views.instanceWizard.containsMatchBlacklist')">
                       <string-list-editor 
                         v-model="formValue.welcomeBlacklistWide" 
                         :placeholder="t('views.instanceWizard.containsMatchPlaceholder')" 
                         :tooltip="t('components.config.tooltips.blacklist')"
                       />
                     </n-form-item>
                   </n-space>
                </n-collapse-item>
              </n-collapse>
            </n-space>
          </n-card>
          
          <n-card :title="t('views.instanceWizard.interactionSettings')">
             <n-space vertical>
               <n-form-item :label="t('views.instanceWizard.interactWord')">
                 <n-switch v-model:value="formValue.interactWord" />
               </n-form-item>
               <n-form-item :label="t('views.instanceWizard.interactWordByTime')">
                 <n-switch v-model:value="formValue.interactWordByTime" />
               </n-form-item>
             </n-space>
          </n-card>

          <n-card :title="t('views.instanceWizard.timeBasedWelcome')">
            <welcome-by-time-editor 
               v-model="formValue.welcomeDanmuByTime" 
               :title="t('views.instanceWizard.timeSlots')"
            />
          </n-card>
        </n-space>

        <!-- Step 3: Gifts & Schedules -->
        <n-space vertical v-else-if="current === 3">
          <n-card :title="t('views.instanceWizard.keywordReply')">
            <n-space vertical>
              <n-form-item :label="t('views.instanceWizard.enableKeywordReply')">
                <n-switch v-model:value="formValue.keywordReply" />
              </n-form-item>
              <key-value-editor 
                v-model="formValue.keywordReplyList" 
                :title="t('views.instanceWizard.keywordList')"
                :key-placeholder="t('views.instanceWizard.keywordPlaceholder')"
                :value-placeholder="t('views.instanceWizard.replyPlaceholder')"
              />
            </n-space>
          </n-card>

          <n-card :title="t('views.instanceWizard.scheduledDanmuCron')">
            <n-space vertical>
              <n-form-item :label="t('views.instanceWizard.enableScheduledDanmu')">
                <n-switch v-model:value="formValue.cronDanmu" />
              </n-form-item>
              <cron-danmu-editor 
                v-model="formValue.cronDanmuList"
                :title="t('views.instanceWizard.tasks')"
              />
            </n-space>
          </n-card>
        </n-space>

        <!-- Step 4: AI & Advanced -->
        <n-space vertical v-else-if="current === 4">
           <n-card :title="t('views.instanceWizard.robotAISettings')">
             <n-space vertical>
               <n-form-item :label="t('views.instanceWizard.aiTemplate')">
                 <n-select
                   v-model:value="formValue.aiTemplateId"
                   :options="aiTemplateOptions"
                   :loading="aiTemplatesLoading"
                   clearable
                   data-testid="wizard-ai-template"
                 />
               </n-form-item>
               <n-text v-if="formValue.aiTemplateId" depth="3" style="font-size: 12px">
                 {{ t('views.instanceWizard.aiTemplateHint') }}
               </n-text>
               <n-divider />

               <n-form-item :label="t('views.instanceWizard.robotMode')">
                 <n-radio-group v-model:value="formValue.robotMode" name="robotModeGroup">
                   <n-radio-button
                     v-for="option in robotModeOptions"
                     :key="option.value"
                     :value="option.value"
                     :label="option.label"
                   />
                 </n-radio-group>
               </n-form-item>

               <div v-if="formValue.robotMode === 'ChatGPT'">
                 <ChatGPTConfigEditor v-model="formValue.chatGPTConfig" :title="t('views.instanceWizard.chatGPTConfiguration')" />
                 <n-divider />
               </div>

               <n-form-item :label="t('views.instanceWizard.robotName')">
                 <n-input v-model:value="formValue.robotName" :placeholder="t('views.instanceWizard.robotNamePlaceholder')" />
               </n-form-item>
               <n-form-item :label="t('views.instanceWizard.triggerCommand')">
                 <n-input v-model:value="formValue.talkRobotCmd" :placeholder="t('views.instanceWizard.triggerCommandPlaceholder')" />
               </n-form-item>
               <n-form-item :label="t('views.instanceWizard.fuzzyMatchCommand')">
                 <n-switch v-model:value="formValue.fuzzyMatchCmd" />
               </n-form-item>
             </n-space>
           </n-card>

           <n-card :title="t('views.instanceWizard.advancedConfiguration')">
             <n-collapse>
                <n-collapse-item :title="t('views.instanceWizard.connectionDatabase')" name="1">
                  <n-space vertical>
                    <n-form-item :label="t('views.instanceWizard.danmuLengthLimit')">
                      <n-input-number v-model:value="formValue.danmuLen" />
                    </n-form-item>
                  </n-space>
                </n-collapse-item>
              </n-collapse>
            </n-card>
        </n-space>
      </div>

      <n-space justify="end">
        <n-button @click="prev" :disabled="current === 1" data-testid="wizard-back">
          {{ t('views.instanceWizard.back') }}
        </n-button>
        <n-button v-if="current < 4" type="primary" @click="next" data-testid="wizard-next">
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
  NCollapse,
  NCollapseItem,
  NRadioGroup,
  NRadioButton,
  NDivider,
  NText,
  type FormInst,
  type FormRules,
  type StepsProps
} from 'naive-ui'
import { useBotAccountsStore } from '../stores/botAccounts'
import { addInstance } from '../api/instances'
import { listAITemplates } from '../api/aiTemplates'
import { getDefaultConfig, updateInstanceConfig } from '../api/configs'
import { DEFAULT_DANMU_LEN } from '../utils/configDefaults'
import StringListEditor from '../components/config/StringListEditor.vue'
import KeyValueEditor from '../components/config/KeyValueEditor.vue'
import CronDanmuEditor from '../components/config/CronDanmuEditor.vue'
import WelcomeByTimeEditor from '../components/config/WelcomeByTimeEditor.vue'
import ChatGPTConfigEditor from '../components/config/ChatGPTConfigEditor.vue'

const router = useRouter()
const message = useMessage()
const botStore = useBotAccountsStore()
const { t } = useI18n()

const current = ref(1)
const currentStatus = ref<StepsProps['status']>('process')
const submitting = ref(false)
const formRef = ref<FormInst | null>(null)

// Stores the full default configuration from backend to use as a base
const baseConfig = ref<Record<string, any>>({})

const formValue = ref({
  // Step 1: Basic
  roomId: undefined as number | undefined,
  alias: '',
  enabled: true,
  botAccountId: null as string | null,
  aiTemplateId: 0 as number,

  // Step 2: Welcome & Interaction
  interactWord: true,
  welcomeUseAt: true,
  interactWordByTime: false,
  welcomeDanmu: [] as string[],
  welcomeBlacklist: [] as string[],
  welcomeBlacklistWide: [] as string[],
  welcomeDanmuByTime: [] as any[],

  // Step 3: Gifts & Schedules
  keywordReply: false,
  cronDanmu: false,
  keywordReplyList: {} as Record<string, string>,
  cronDanmuList: [] as any[],

  // Step 4: AI & Advanced
  talkRobotCmd: '',
  fuzzyMatchCmd: false,
  robotName: '',
  robotMode: 'QingYunKe',
  chatGPTConfig: {
     APIUrl: '',
     APIToken: '',
     Prompt: '',
     Limit: false,
     Model: ''
  },
  
  // Advanced
  danmuLen: DEFAULT_DANMU_LEN
})

const rules: FormRules = {
  roomId: {
    required: true,
    type: 'number',
    message: () => t('views.instanceWizard.roomIdRequired'),
    trigger: ['blur', 'change'],
    validator: (_: any, value: number) => {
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

const robotModeOptions = computed(() => [
  { label: t('views.instanceWizard.qingYunKeFree'), value: 'QingYunKe' },
  { label: t('views.instanceWizard.chatGPT'), value: 'ChatGPT' }
])

const aiTemplates = ref<{ id: number; name: string; provider: string }[]>([])
const aiTemplatesLoading = ref(false)

const aiTemplateOptions = computed(() => [
  { label: t('views.instanceWizard.noAiTemplate'), value: 0 },
  ...aiTemplates.value.map(tpl => ({
    label: `${tpl.name} (${tpl.provider})`,
    value: tpl.id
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

onMounted(async () => {
  try {
    await botStore.fetch()
  } catch (e) {
    message.warning(t('views.instanceWizard.failedLoadBotAccounts'))
  }

  await loadAITemplates()

  try {
    const res = await getDefaultConfig()
    if (res && res.code === true && res.data) {
      const def = res.data as any
      baseConfig.value = def
      
      // Populate form with default values
      if (typeof def.InteractWord === 'boolean') formValue.value.interactWord = def.InteractWord
      if (typeof def.WelcomeUseAt === 'boolean') formValue.value.welcomeUseAt = def.WelcomeUseAt
      if (typeof def.InteractWordByTime === 'boolean') formValue.value.interactWordByTime = def.InteractWordByTime
      if (Array.isArray(def.WelcomeDanmu)) formValue.value.welcomeDanmu = def.WelcomeDanmu
      if (Array.isArray(def.WelcomeBlacklist)) formValue.value.welcomeBlacklist = def.WelcomeBlacklist
      if (Array.isArray(def.WelcomeBlacklistWide)) formValue.value.welcomeBlacklistWide = def.WelcomeBlacklistWide
      
      if (Array.isArray(def.WelcomeDanmuByTime)) {
        formValue.value.welcomeDanmuByTime = def.WelcomeDanmuByTime.map((x: any) => ({
          enabled: x.Enabled,
          key: x.Key,
          random: x.Random,
          danmu: x.Danmu || []
        }))
      }

      if (typeof def.KeywordReply === 'boolean') formValue.value.keywordReply = def.KeywordReply
      if (typeof def.CronDanmu === 'boolean') formValue.value.cronDanmu = def.CronDanmu
      if (def.KeywordReplyList && typeof def.KeywordReplyList === 'object') formValue.value.keywordReplyList = def.KeywordReplyList
      
      if (Array.isArray(def.CronDanmuList)) {
        formValue.value.cronDanmuList = def.CronDanmuList.map((x: any) => ({
          cron: x.Cron,
          random: x.Random,
          danmu: x.Danmu || []
        }))
      }

      if (def.TalkRobotCmd) formValue.value.talkRobotCmd = String(def.TalkRobotCmd)
      if (typeof def.FuzzyMatchCmd === 'boolean') formValue.value.fuzzyMatchCmd = def.FuzzyMatchCmd
      if (def.RobotName) formValue.value.robotName = String(def.RobotName)
      if (def.RobotMode) formValue.value.robotMode = String(def.RobotMode)
      
      // Backend template uses PascalCase key `ChatGPT`, while the form model is `chatGPTConfig`.
      if (def.ChatGPT) {
        formValue.value.chatGPTConfig = {
          APIUrl: String(def.ChatGPT.APIUrl || ''),
          APIToken: String(def.ChatGPT.APIToken || ''),
          Prompt: String(def.ChatGPT.Prompt || ''),
          Limit: Boolean(def.ChatGPT.Limit),
          Model: String(def.ChatGPT.Model || '')
        }
      }

      if (typeof def.DanmuLen === 'number') formValue.value.danmuLen = def.DanmuLen
    }
  } catch (e) {
    console.error('Failed to load default config', e)
    message.warning(t('views.instanceWizard.failedLoadDefaultConfig'))
  }
})

const next = async () => {
  if (current.value === 1) {
    // Validate Step 1
    try {
      await formRef.value?.validate()
      current.value++
    } catch (e) {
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
        aiTemplateId: formValue.value.aiTemplateId || 0
    }

    // 1. Create Instance
    const res = await addInstance(payload)
    if (!res || !res.code) {
      throw new Error(res?.msg || t('views.instanceWizard.createFailed'))
    }

    // 2. Prepare Config Update
    // Deep clone base config or start fresh if missing
    const newConfig = JSON.parse(JSON.stringify(baseConfig.value || {}))
    
    // Override with form values
    newConfig.RoomId = formValue.value.roomId
    newConfig.InteractWord = formValue.value.interactWord
    newConfig.WelcomeUseAt = formValue.value.welcomeUseAt
    newConfig.InteractWordByTime = formValue.value.interactWordByTime
    newConfig.WelcomeDanmu = formValue.value.welcomeDanmu
    newConfig.WelcomeBlacklist = formValue.value.welcomeBlacklist
    newConfig.WelcomeBlacklistWide = formValue.value.welcomeBlacklistWide
    
    newConfig.WelcomeDanmuByTime = formValue.value.welcomeDanmuByTime.map((x: any) => ({
      Enabled: x.enabled,
      Key: x.key,
      Random: x.random,
      Danmu: x.danmu
    }))

    newConfig.KeywordReply = formValue.value.keywordReply
    newConfig.CronDanmu = formValue.value.cronDanmu
    newConfig.KeywordReplyList = formValue.value.keywordReplyList
    
    newConfig.CronDanmuList = formValue.value.cronDanmuList.map((x: any) => ({
      Cron: x.cron,
      Random: x.random,
      Danmu: x.danmu
    }))

    newConfig.TalkRobotCmd = formValue.value.talkRobotCmd
    newConfig.FuzzyMatchCmd = formValue.value.fuzzyMatchCmd
    newConfig.RobotName = formValue.value.robotName
    newConfig.RobotMode = formValue.value.robotMode
    
    // IMPORTANT: backend expects `ChatGPT` (NOT `ChatGPTConfig`).
    newConfig.ChatGPT = {
      APIUrl: formValue.value.chatGPTConfig.APIUrl,
      APIToken: formValue.value.chatGPTConfig.APIToken,
      Prompt: formValue.value.chatGPTConfig.Prompt,
      Limit: formValue.value.chatGPTConfig.Limit,
      Model: formValue.value.chatGPTConfig.Model
    }

    newConfig.DanmuLen = formValue.value.danmuLen

    // 3. Update Config
    const configRes = await updateInstanceConfig(formValue.value.roomId, newConfig)
    
    if (configRes && configRes.code) {
      message.success(t('views.instanceWizard.createSuccess'))
    } else {
      message.warning(t('views.instanceWizard.createSuccessConfigFailed') + ': ' + (configRes?.msg || t('views.instanceWizard.errorOccurred')))
    }

    router.push({ name: 'Instances' })
  } catch (e: any) {
    message.error(e.message || t('views.instanceWizard.errorOccurred'))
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
