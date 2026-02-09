<script setup lang="ts">
import { ref, watch } from 'vue';
import { NInput, NSwitch } from 'naive-ui';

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
    <div v-if="title" class="title">{{ title }}</div>
    
    <div class="config-item">
      <div class="label">API URL</div>
      <div class="input-wrapper">
        <n-input
          v-model:value="localConfig.APIUrl"
          placeholder="https://api.openai.com/v1"
          :status="!localConfig.APIUrl ? 'warning' : undefined"
        />
        <div v-if="!localConfig.APIUrl" class="hint-text">
          API URL is required for the client to work.
        </div>
      </div>
    </div>

    <div class="config-item">
      <div class="label">API Token</div>
      <n-input
        v-model:value="localConfig.APIToken"
        type="password"
        show-password-on="click"
        placeholder="sk-..."
      />
    </div>

    <div class="config-item">
      <div class="label">Model</div>
      <n-input
        v-model:value="localConfig.Model"
        placeholder="gpt-4o-mini"
      />
    </div>

    <div class="config-item">
      <div class="label">Context Limit</div>
      <n-switch v-model:value="localConfig.Limit">
        <template #checked>On</template>
        <template #unchecked>Off</template>
      </n-switch>
    </div>

    <div class="config-item">
      <div class="label">Prompt</div>
      <n-input
        v-model:value="localConfig.Prompt"
        type="textarea"
        placeholder="System prompt..."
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
  background-color: rgba(255, 255, 255, 0.02);
}

.title {
  font-weight: 600;
  font-size: 16px;
  color: var(--n-text-color);
  margin-bottom: 8px;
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
