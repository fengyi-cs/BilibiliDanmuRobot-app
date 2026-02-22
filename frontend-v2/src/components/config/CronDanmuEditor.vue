<script setup lang="ts">
import { ref, watch } from 'vue';
import { NDynamicInput, NInput, NSwitch, NTooltip, NIcon } from 'naive-ui';
import StringListEditor from './StringListEditor.vue';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();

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
    <div v-if="title" class="title-wrapper">
      <div class="title">{{ title }}</div>
      <n-tooltip trigger="hover">
        <template #trigger>
          <n-icon
            size="16"
            class="help-icon"
            data-testid="tooltip-trigger-cron"
          >
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><path d="M256 80a176 176 0 1 0 176 176A176 176 0 0 0 256 80Z" fill="none" stroke="currentColor" stroke-miterlimit="10" stroke-width="32"/><path d="M200 202.29s.84-17.5 19.5-32.52C230.23 160.77 244 158.18 256 158c10.93-.14 20.69 1.67 26.53 4.45c10 4.76 29.47 16.38 29.47 41.09c0 26-17 37.81-36.37 50.8S251 281.43 251 296" fill="none" stroke="currentColor" stroke-linecap="round" stroke-miterlimit="10" stroke-width="28"/><circle cx="250" cy="348" r="20" fill="currentColor"/></svg>
          </n-icon>
        </template>
        {{ t('components.config.tooltips.cron') }}
      </n-tooltip>
    </div>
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
                :placeholder="cronPlaceholder || t('components.config.cronDanmuEditor.cronPlaceholder')"
                :status="!value.cron ? 'warning' : undefined"
                class="cron-input"
              />
              <span class="cron-hint">{{ t('components.config.cronDanmuEditor.cronPlaceholder') }}</span>
            </div>
            <n-switch v-model:value="value.random">
              <template #checked>{{ t('components.config.cronDanmuEditor.random') }}</template>
              <template #unchecked>{{ t('components.config.cronDanmuEditor.sequential') }}</template>
            </n-switch>
          </div>
          
          <div class="cron-content-row">
            <string-list-editor
              v-model="value.danmu"
              :placeholder="t('components.config.cronDanmuEditor.danmuPlaceholder')"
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

.title-wrapper {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 4px;
}

.title {
  font-weight: 500;
  font-size: 14px;
  color: var(--n-text-color);
}

.help-icon {
  color: var(--n-text-color-3);
  cursor: help;
  display: flex;
  align-items: center;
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
  background-color: var(--n-action-color);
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
