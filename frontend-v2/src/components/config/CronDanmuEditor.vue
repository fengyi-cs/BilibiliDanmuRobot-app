<script setup lang="ts">
import { ref, watch } from 'vue';
import { NDynamicInput, NInput, NSwitch } from 'naive-ui';
import StringListEditor from './StringListEditor.vue';

interface CronDanmuItem {
  cron: string;
  random: boolean;
  danmu: string[];
}

const props = defineProps<{
  modelValue: CronDanmuItem[];
  title?: string;
  cronPlaceholder?: string;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: CronDanmuItem[]): void;
}>();

const list = ref<CronDanmuItem[]>([]);

// Deep clone helper to avoid reference issues
const deepClone = (items: CronDanmuItem[]): CronDanmuItem[] => {
  return items.map(item => ({
    cron: item.cron,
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
    // Simple equality check to avoid infinite loops/cursor jumps
    // We check length and cron strings as a heuristic, or just deep compare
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

const onCreate = (): CronDanmuItem => {
  return {
    cron: '',
    random: false,
    danmu: []
  };
};
</script>

<template>
  <div class="cron-danmu-editor">
    <div v-if="title" class="title">{{ title }}</div>
    <n-dynamic-input
      v-model:value="list"
      @create="onCreate"
      class="cron-dynamic-input"
    >
      <template #default="{ value }">
        <div class="cron-item-container">
          <div class="cron-header-row">
            <div class="cron-input-group">
              <n-input
                v-model:value="value.cron"
                :placeholder="cronPlaceholder || '*/30 * * * * *'"
                :status="!value.cron ? 'warning' : undefined"
                class="cron-input"
              />
              <span class="cron-hint">e.g. */30 * * * * * (every 30s)</span>
            </div>
            <n-switch v-model:value="value.random">
              <template #checked>Random</template>
              <template #unchecked>Sequential</template>
            </n-switch>
          </div>
          
          <div class="cron-content-row">
            <string-list-editor
              v-model="value.danmu"
              placeholder="Enter danmu message..."
              :min-items="0"
            />
          </div>
        </div>
      </template>
    </n-dynamic-input>
  </div>
</template>

<style scoped>
.cron-danmu-editor {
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

/* Make dynamic input take full width */
:deep(.n-dynamic-input) {
  width: 100%;
}

:deep(.n-dynamic-input-item) {
  width: 100%;
}

.cron-item-container {
  display: flex;
  flex-direction: column;
  gap: 12px;
  width: 100%;
  padding: 12px;
  border: 1px solid var(--n-border-color);
  border-radius: 4px;
  background-color: rgba(255, 255, 255, 0.02);
}

.cron-header-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.cron-input-group {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 200px;
}

.cron-input {
  max-width: 200px;
}

.cron-hint {
  font-size: 12px;
  color: var(--n-text-color-3);
  white-space: nowrap;
}

.cron-content-row {
  width: 100%;
}
</style>
