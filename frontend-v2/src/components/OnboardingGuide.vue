<template>
  <div v-if="showOnboarding" class="onboarding-guide">
    <div class="onboarding-overlay"></div>
    <n-card class="onboarding-card" :title="t('onboarding.title')" closable @close="skipOnboarding">
      <n-steps :current="currentStep" vertical>
        <n-step :title="t('onboarding.step1.title')" :description="t('onboarding.step1.desc')">
          <template #default>
            <div class="step-content">
              <n-button type="primary" @click="nextStep">{{ t('onboarding.next') }}</n-button>
            </div>
          </template>
        </n-step>
        <n-step :title="t('onboarding.step2.title')" :description="t('onboarding.step2.desc')">
          <template #default>
            <div class="step-content">
              <n-space>
                <n-button @click="goTo('/bot-accounts')">{{ t('onboarding.step2.action') }}</n-button>
                <n-button type="primary" @click="nextStep">{{ t('onboarding.next') }}</n-button>
              </n-space>
            </div>
          </template>
        </n-step>
        <n-step :title="t('onboarding.step3.title')" :description="t('onboarding.step3.desc')">
          <template #default>
            <div class="step-content">
              <n-space>
                <n-button @click="goTo('/instances/new')">{{ t('onboarding.step3.action') }}</n-button>
                <n-button type="primary" @click="nextStep">{{ t('onboarding.next') }}</n-button>
              </n-space>
            </div>
          </template>
        </n-step>
        <n-step :title="t('onboarding.step4.title')" :description="t('onboarding.step4.desc')">
          <template #default>
            <div class="step-content">
              <n-space>
                <n-button @click="goTo('/instances')">{{ t('onboarding.step4.action') }}</n-button>
                <n-button type="primary" @click="finishOnboarding">{{ t('onboarding.finish') }}</n-button>
              </n-space>
            </div>
          </template>
        </n-step>
      </n-steps>
      <template #footer>
        <div class="onboarding-footer">
          <n-button text @click="skipOnboarding">{{ t('onboarding.skip') }}</n-button>
        </div>
      </template>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { NCard, NSteps, NStep, NButton, NSpace } from 'naive-ui'
import { useOnboarding } from '../composables/useOnboarding'

const router = useRouter()
const { t } = useI18n()
const { showOnboarding, skipOnboarding } = useOnboarding()

const currentStep = ref(1)

function nextStep() {
  if (currentStep.value < 4) {
    currentStep.value++
  }
}

function finishOnboarding() {
  skipOnboarding()
}

function goTo(path: string) {
  router.push(path)
}
</script>

<style scoped>
.onboarding-guide {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 9999;
  display: flex;
  align-items: center;
  justify-content: center;
}

.onboarding-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  backdrop-filter: blur(4px);
}

.onboarding-card {
  position: relative;
  width: 500px;
  max-width: 90vw;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
}

.step-content {
  margin-top: 12px;
  margin-bottom: 24px;
}

.onboarding-footer {
  display: flex;
  justify-content: flex-end;
}
</style>
