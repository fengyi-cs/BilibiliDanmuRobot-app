<script setup lang="ts">
import { ref, watch } from 'vue';
import { NInput, NSwitch, NTooltip, NIcon } from 'naive-ui';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();

interface ChatGPTConfig {
  APIUrl: string;
  APIToken?: string;
  Prompt: string;
  Limit: boolean;
  Model: string;
}

const props = defineProps<{
  modelValue: ChatGPTConfig;
  title?: string;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: ChatGPTConfig): void;
}>();

const localConfig = ref<ChatGPTConfig>({
  APIUrl: '',
  APIToken: '',
  Prompt: '',
  Limit: false,
  Model: ''
});

// Deep clone to avoid reference issues
const deepClone = (data: ChatGPTConfig): ChatGPTConfig => {
  return {
    APIUrl: data.APIUrl,
    APIToken: data.APIToken,
    Prompt: data.Prompt,
    Limit: data.Limit,
    Model: data.Model
  };
};

// Sync from prop to local state
watch(
  () => props.modelValue,
  (newVal) => {
    if (!newVal) return;
    const currentJson = JSON.stringify(localConfig.value);
    const newJson = JSON.stringify(newVal);
    
    if (currentJson !== newJson) {
      localConfig.value = deepClone(newVal);
    }
  },
  { immediate: true, deep: true }
);

// Sync local state to prop
watch(
  localConfig,
  (newVal) => {
    emit('update:modelValue', deepClone(newVal));
  },
  { deep: true }
);
</script>

<template>
  <div class="chatgpt-config-editor">
    <div v-if="title" class="title-wrapper">
      <div class="title">{{ title }}</div>
      <n-tooltip trigger="hover">
        <template #trigger>
          <n-icon
            size="16"
            class="help-icon"
            data-testid="tooltip-trigger-chatgpt"
          >
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><path d="M256 80a176 176 0 1 0 176 176A176 176 0 0 0 256 80Z" fill="none" stroke="currentColor" stroke-miterlimit="10" stroke-width="32"/><path d="M200 202.29s.84-17.5 19.5-32.52C230.23 160.77 244 158.18 256 158c10.93-.14 20.69 1.67 26.53 4.45c10 4.76 29.47 16.38 29.47 41.09c0 26-17 37.81-36.37 50.8S251 281.43 251 296" fill="none" stroke="currentColor" stroke-linecap="round" stroke-miterlimit="10" stroke-width="28"/><circle cx="250" cy="348" r="20" fill="currentColor"/></svg>
          </n-icon>
        </template>
        {{ t('components.config.tooltips.chatGPT') }}
      </n-tooltip>
    </div>
    
    <div class="config-item">
      <div class="label">{{ t('components.config.chatGPTConfigEditor.apiUrl') }}</div>
      <div class="input-wrapper">
        <n-input
          v-model:value="localConfig.APIUrl"
          :placeholder="t('components.config.chatGPTConfigEditor.apiUrlPlaceholder')"
          :status="!localConfig.APIUrl ? 'warning' : undefined"
        />
        <div v-if="!localConfig.APIUrl" class="hint-text">
          {{ t('components.config.chatGPTConfigEditor.apiUrlRequired') }}
        </div>
      </div>
    </div>

    <div class="config-item">
      <div class="label">{{ t('components.config.chatGPTConfigEditor.apiToken') }}</div>
      <n-input
        v-model:value="localConfig.APIToken"
        type="password"
        show-password-on="click"
        :placeholder="t('components.config.chatGPTConfigEditor.apiTokenPlaceholder')"
      />
    </div>

    <div class="config-item">
      <div class="label">{{ t('components.config.chatGPTConfigEditor.model') }}</div>
      <n-input
        v-model:value="localConfig.Model"
        :placeholder="t('components.config.chatGPTConfigEditor.modelPlaceholder')"
      />
    </div>

    <div class="config-item">
      <div class="label">{{ t('components.config.chatGPTConfigEditor.contextLimit') }}</div>
      <n-switch v-model:value="localConfig.Limit">
        <template #checked>{{ t('components.config.chatGPTConfigEditor.on') }}</template>
        <template #unchecked>{{ t('components.config.chatGPTConfigEditor.off') }}</template>
      </n-switch>
    </div>

    <div class="config-item">
      <div class="label">{{ t('components.config.chatGPTConfigEditor.prompt') }}</div>
      <n-input
        v-model:value="localConfig.Prompt"
        type="textarea"
        :placeholder="t('components.config.chatGPTConfigEditor.promptPlaceholder')"
        :autosize="{ minRows: 3, maxRows: 6 }"
      />
    </div>
  </div>
</template>

<style scoped>
.chatgpt-config-editor {
  display: flex;
  flex-direction: column;
  gap: 16px;
  width: 100%;
  padding: 16px;
  border: 1px solid var(--n-border-color);
  border-radius: 4px;
  background-color: var(--n-action-color);
}

.title-wrapper {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 8px;
}

.title {
  font-weight: 600;
  font-size: 16px;
  color: var(--n-text-color);
}

.help-icon {
  color: var(--n-text-color-3);
  cursor: help;
  display: flex;
  align-items: center;
}

.config-item {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.label {
  font-size: 14px;
  font-weight: 500;
  color: var(--n-text-color-2);
}

.input-wrapper {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.hint-text {
  font-size: 12px;
  color: var(--n-warning-color);
}
</style>
