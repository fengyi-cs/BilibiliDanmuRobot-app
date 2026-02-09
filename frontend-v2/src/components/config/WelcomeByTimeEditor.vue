<script setup lang="ts">
import { ref, watch } from 'vue';
import { NDynamicInput, NInput, NSwitch } from 'naive-ui';
import StringListEditor from './StringListEditor.vue';

interface WelcomeByTimeItem {
  enabled: boolean;
  key: string;
  random: boolean;
  danmu: string[];
}

const props = defineProps<{
  modelValue: WelcomeByTimeItem[];
  title?: string;
  keyPlaceholder?: string;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: WelcomeByTimeItem[]): void;
}>();

const list = ref<WelcomeByTimeItem[]>([]);

// Deep clone helper
const deepClone = (items: WelcomeByTimeItem[]): WelcomeByTimeItem[] => {
  return items.map(item => ({
    enabled: item.enabled,
    key: item.key,
    random: item.random,
    danmu: [...item.danmu]
  }));
};

// Sync from prop to local state
watch(
  () => props.modelValue,
  (newVal) => {
    if (!newVal) {
      list.value = [];
      return;
    }
    const currentJson = JSON.stringify(list.value);
    const newJson = JSON.stringify(newVal);
    
    if (currentJson !== newJson) {
      list.value = deepClone(newVal);
    }
  },
  { immediate: true, deep: true }
);

// Sync local state to prop
watch(
  list,
  (newVal) => {
    emit('update:modelValue', deepClone(newVal));
  },
  { deep: true }
);

const onCreate = (): WelcomeByTimeItem => {
  return {
    enabled: true,
    key: '',
    random: false,
    danmu: []
  };
};
</script>

<template>
  <div class="welcome-by-time-editor">
    <div v-if="title" class="title">{{ title }}</div>
    <n-dynamic-input
      v-model:value="list"
      @create="onCreate"
      class="wbt-dynamic-input"
    >
      <template #default="{ value }">
        <div class="wbt-item-container">
          <div class="wbt-header-row">
            <n-switch v-model:value="value.enabled">
              <template #checked>Enabled</template>
              <template #unchecked>Disabled</template>
            </n-switch>
            
            <div class="wbt-input-group">
              <n-input
                v-model:value="value.key"
                :placeholder="keyPlaceholder || 'e.g. 08:00-12:00'"
                :status="!value.key ? 'warning' : undefined"
                class="wbt-key-input"
              />
              <span class="wbt-hint">Time range key</span>
            </div>
            
            <n-switch v-model:value="value.random">
              <template #checked>Random</template>
              <template #unchecked>Sequential</template>
            </n-switch>
          </div>
          
          <div class="wbt-content-row">
            <string-list-editor
              v-model="value.danmu"
              placeholder="Enter welcome message..."
              :min-items="0"
            />
          </div>
        </div>
      </template>
    </n-dynamic-input>
  </div>
</template>

<style scoped>
.welcome-by-time-editor {
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 100%;
}

.title {
  font-weight: 500;
  font-size: 14px;
  color: var(--n-text-color);
  margin-bottom: 4px;
}

:deep(.n-dynamic-input) {
  width: 100%;
}

:deep(.n-dynamic-input-item) {
  width: 100%;
}

.wbt-item-container {
  display: flex;
  flex-direction: column;
  gap: 12px;
  width: 100%;
  padding: 12px;
  border: 1px solid var(--n-border-color);
  border-radius: 4px;
  background-color: rgba(255, 255, 255, 0.02);
}

.wbt-header-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.wbt-input-group {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 200px;
}

.wbt-key-input {
  max-width: 200px;
}

.wbt-hint {
  font-size: 12px;
  color: var(--n-text-color-3);
  white-space: nowrap;
}

.wbt-content-row {
  width: 100%;
}
</style>
