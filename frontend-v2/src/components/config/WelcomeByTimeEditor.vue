<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { NDynamicInput, NSelect, NSwitch, NTooltip, NIcon } from 'naive-ui';
import StringListEditor from './StringListEditor.vue';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();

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

const timeOptions = computed(() => [
  { label: t('components.config.welcomeByTimeEditor.period.midnight'), value: 'midnight' },
  { label: t('components.config.welcomeByTimeEditor.period.earlymorning'), value: 'earlymorning' },
  { label: t('components.config.welcomeByTimeEditor.period.morning'), value: 'morning' },
  { label: t('components.config.welcomeByTimeEditor.period.latemorning'), value: 'latemorning' },
  { label: t('components.config.welcomeByTimeEditor.period.noon'), value: 'noon' },
  { label: t('components.config.welcomeByTimeEditor.period.afternoon'), value: 'afternoon' },
  { label: t('components.config.welcomeByTimeEditor.period.night'), value: 'night' },
]);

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
    random: true,
    danmu: [t('components.config.welcomeByTimeEditor.defaultMessage')]
  };
};
</script>

<template>
  <div class="welcome-by-time-editor">
    <div v-if="title" class="title-wrapper">
      <div class="title">{{ title }}</div>
      <n-tooltip trigger="hover">
        <template #trigger>
          <n-icon
            size="16"
            class="help-icon"
            data-testid="tooltip-trigger-welcome-by-time"
          >
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><path d="M256 80a176 176 0 1 0 176 176A176 176 0 0 0 256 80Z" fill="none" stroke="currentColor" stroke-miterlimit="10" stroke-width="32"/><path d="M200 202.29s.84-17.5 19.5-32.52C230.23 160.77 244 158.18 256 158c10.93-.14 20.69 1.67 26.53 4.45c10 4.76 29.47 16.38 29.47 41.09c0 26-17 37.81-36.37 50.8S251 281.43 251 296" fill="none" stroke="currentColor" stroke-linecap="round" stroke-miterlimit="10" stroke-width="28"/><circle cx="250" cy="348" r="20" fill="currentColor"/></svg>
          </n-icon>
        </template>
        {{ t('components.config.tooltips.welcomeByTime') }}
      </n-tooltip>
    </div>
    <n-dynamic-input
      v-model:value="list"
      @create="onCreate"
      class="wbt-dynamic-input"
    >
      <template #default="{ value }">
        <div class="wbt-item-container">
          <div class="wbt-header-row">
            <n-switch v-model:value="value.enabled">
              <template #checked>{{ t('components.config.welcomeByTimeEditor.enabled') }}</template>
              <template #unchecked>{{ t('components.config.welcomeByTimeEditor.disabled') }}</template>
            </n-switch>
            
            <div class="wbt-input-group">
              <n-select
                v-model:value="value.key"
                :options="timeOptions"
                :placeholder="keyPlaceholder || t('components.config.welcomeByTimeEditor.keyPlaceholder')"
                class="wbt-key-input"
              />
              <span class="wbt-hint">{{ t('components.config.welcomeByTimeEditor.timeRangeKey') }}</span>
            </div>
          </div>
          
          <div class="wbt-content-row">
            <string-list-editor
              v-model="value.danmu"
              :placeholder="t('components.config.welcomeByTimeEditor.messagePlaceholder')"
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
  background-color: var(--n-action-color);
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
