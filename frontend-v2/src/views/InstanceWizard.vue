<template>
  <n-card title="Create Instance Wizard" style="max-width: 800px; margin: 0 auto">
    <n-space vertical size="large">
      <n-steps :current="current" :status="currentStatus">
        <n-step title="Basic" description="Room & Identity" />
        <n-step title="Welcome & Interaction" description="Greetings" />
        <n-step title="Gifts & Schedules" description="Thanks & Timer" />
        <n-step title="AI & Advanced" description="LLM Config" />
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
          <n-form-item label="Room ID" path="roomId">
            <n-input-number
              v-model:value="formValue.roomId"
              placeholder="Enter Bilibili Room ID"
              :min="1"
              style="width: 100%"
            />
          </n-form-item>
          <n-form-item label="Alias" path="alias">
            <n-input v-model:value="formValue.alias" placeholder="Optional Friendly Name" />
          </n-form-item>
          <n-form-item label="Bot Account" path="botAccountId">
            <n-select
              v-model:value="formValue.botAccountId"
              placeholder="Select a Bot Account (Optional)"
              :options="botOptions"
              :loading="botStore.loading"
              clearable
            />
            <template #feedback>
                <span v-if="!botStore.loading && botOptions.length === 0" style="color: var(--n-warning-color)">
                  No bot accounts found. You can proceed without one, or create one first in Bot Accounts.
                </span>
            </template>
          </n-form-item>
          <n-form-item label="Enabled" path="enabled">
            <n-switch v-model:value="formValue.enabled" />
          </n-form-item>
        </n-form>

        <!-- Step 2: Welcome & Interaction -->
        <n-space vertical v-else-if="current === 2">
          <n-card title="Welcome Settings">
            <n-space vertical>
              <n-form-item label="Welcome Danmu (Random)">
                <string-list-editor v-model="formValue.welcomeDanmu" placeholder="Welcome message..." />
              </n-form-item>
              <n-form-item label="Use @ User">
                <n-switch v-model:value="formValue.welcomeUseAt" />
              </n-form-item>
              <n-collapse>
                <n-collapse-item title="Blacklists (Optional)" name="1">
                   <n-space vertical>
                     <n-form-item label="Exact Match Blacklist">
                       <string-list-editor v-model="formValue.welcomeBlacklist" placeholder="Username to ignore..." />
                     </n-form-item>
                     <n-form-item label="Contains Match Blacklist">
                       <string-list-editor v-model="formValue.welcomeBlacklistWide" placeholder="Keyword to ignore..." />
                     </n-form-item>
                   </n-space>
                </n-collapse-item>
              </n-collapse>
            </n-space>
          </n-card>
          
          <n-card title="Interaction Settings">
             <n-space vertical>
               <n-form-item label="Interact Word (Thanks for entering)">
                 <n-switch v-model:value="formValue.interactWord" />
               </n-form-item>
               <n-form-item label="Interact Word By Time (Use time-based logic)">
                 <n-switch v-model:value="formValue.interactWordByTime" />
               </n-form-item>
             </n-space>
          </n-card>

          <n-card title="Time-based Welcome & Interaction Rules">
            <welcome-by-time-editor 
               v-model="formValue.welcomeDanmuByTime" 
               title="Time Slots"
            />
          </n-card>
        </n-space>

        <!-- Step 3: Gifts & Schedules -->
        <n-space vertical v-else-if="current === 3">
          <n-card title="Keyword Reply">
            <n-space vertical>
              <n-form-item label="Enable Keyword Reply">
                <n-switch v-model:value="formValue.keywordReply" />
              </n-form-item>
              <key-value-editor 
                v-model="formValue.keywordReplyList" 
                title="Keyword List (Exact Match)"
                key-placeholder="Keyword"
                value-placeholder="Reply"
              />
            </n-space>
          </n-card>

          <n-card title="Scheduled Danmu (Cron)">
            <n-space vertical>
              <n-form-item label="Enable Scheduled Danmu">
                <n-switch v-model:value="formValue.cronDanmu" />
              </n-form-item>
              <cron-danmu-editor 
                v-model="formValue.cronDanmuList"
                title="Tasks"
              />
            </n-space>
          </n-card>
        </n-space>

        <!-- Step 4: AI & Advanced -->
        <n-space vertical v-else-if="current === 4">
           <n-card title="Robot / AI Settings">
             <n-space vertical>
               <n-form-item label="Robot Mode">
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
                 <ChatGPTConfigEditor v-model="formValue.chatGPTConfig" title="ChatGPT Configuration" />
                 <n-divider />
               </div>

               <n-form-item label="Robot Name">
                 <n-input v-model:value="formValue.robotName" placeholder="e.g. 花花" />
               </n-form-item>
               <n-form-item label="Trigger Command">
                 <n-input v-model:value="formValue.talkRobotCmd" placeholder="e.g. call" />
               </n-form-item>
               <n-form-item label="Fuzzy Match Command">
                 <n-switch v-model:value="formValue.fuzzyMatchCmd" />
               </n-form-item>
             </n-space>
           </n-card>

           <n-card title="Advanced Configuration">
             <n-collapse>
                <n-collapse-item title="Connection & Database" name="1">
                  <n-space vertical>
                    <n-form-item label="Danmu Length Limit">
                      <n-input-number v-model:value="formValue.danmuLen" />
                    </n-form-item>
                  </n-space>
                </n-collapse-item>
              </n-collapse>
            </n-card>
        </n-space>
      </div>

      <n-space justify="end">
        <n-button @click="prev" :disabled="current === 1">
          Back
        </n-button>
        <n-button v-if="current < 4" type="primary" @click="next">
          Next
        </n-button>
        <n-button
          v-else
          type="success"
          @click="finish"
          :loading="submitting"
        >
          Create Instance
        </n-button>
      </n-space>
    </n-space>
  </n-card>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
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
  type FormInst,
  type FormRules,
  type StepsProps
} from 'naive-ui'
import { useBotAccountsStore } from '../stores/botAccounts'
import { addInstance } from '../api/instances'
import { getDefaultConfig, updateInstanceConfig } from '../api/configs'
import StringListEditor from '../components/config/StringListEditor.vue'
import KeyValueEditor from '../components/config/KeyValueEditor.vue'
import CronDanmuEditor from '../components/config/CronDanmuEditor.vue'
import WelcomeByTimeEditor from '../components/config/WelcomeByTimeEditor.vue'
import ChatGPTConfigEditor from '../components/config/ChatGPTConfigEditor.vue'

const router = useRouter()
const message = useMessage()
const botStore = useBotAccountsStore()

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
  danmuLen: 20
})

const rules: FormRules = {
  roomId: {
    required: true,
    type: 'number',
    message: 'Room ID is required and must be a number',
    trigger: ['blur', 'change'],
    validator: (_: any, value: number) => {
        if (!value || value <= 0) return new Error('Room ID must be a positive integer')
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

const robotModeOptions = [
  { label: 'QingYunKe (Free)', value: 'QingYunKe' },
  { label: 'ChatGPT', value: 'ChatGPT' }
]

onMounted(async () => {
  try {
    await botStore.fetch()
  } catch (e) {
    message.warning('Failed to load bot accounts list')
  }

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
    message.warning('Could not load default configuration. Using empty defaults.')
  }
})

const next = async () => {
  if (current.value === 1) {
    // Validate Step 1
    try {
      await formRef.value?.validate()
      current.value++
    } catch (e) {
      message.error('Please fix validation errors')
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
        message.error('Room ID is missing')
        return
    }

    const payload = {
        roomId: formValue.value.roomId,
        alias: formValue.value.alias,
        enabled: formValue.value.enabled,
        botAccountId: formValue.value.botAccountId || undefined
    }

    // 1. Create Instance
    const res = await addInstance(payload)
    if (!res || !res.code) {
      throw new Error(res?.msg || 'Failed to create instance')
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
      message.success('Instance created and configured successfully')
    } else {
      message.warning('Instance created, but configuration update failed: ' + (configRes?.msg || 'Unknown error'))
    }

    router.push({ name: 'Instances' })
  } catch (e: any) {
    message.error(e.message || 'Error occurred')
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
