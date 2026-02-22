<script setup lang="ts">
import { ref, watch } from 'vue';
import { NDynamicInput, NInput, NTooltip, NIcon } from 'naive-ui';

const props = defineProps<{
  modelValue: string[];
  title?: string;
  placeholder?: string;
  minItems?: number;
  tooltip?: string;
  tooltipTestId?: string;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: string[]): void;
}>();

const list = ref<string[]>([]);

// Sync from prop to local state
watch(
  () => props.modelValue,
  (newVal) => {
    if (!newVal) {
      list.value = [];
      return;
    }
    // Check if changed to avoid loop/cursor jump
    if (
      newVal.length !== list.value.length ||
      newVal.some((v, i) => v !== list.value[i])
    ) {
      list.value = [...newVal];
    }
  },
  { immediate: true, deep: true }
);

// Sync local state to prop
watch(
  list,
  (newVal) => {
    emit('update:modelValue', [...newVal]);
  },
  { deep: true }
);

const onCreate = () => {
  return '';
};
</script>

<template>
  <div class="string-list-editor">
    <div v-if="title" class="title-wrapper">
      <div class="title">{{ title }}</div>
      <n-tooltip v-if="tooltip" trigger="hover">
        <template #trigger>
          <n-icon
            size="16"
            class="help-icon"
            :data-testid="tooltipTestId"
          >
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><path d="M256 80a176 176 0 1 0 176 176A176 176 0 0 0 256 80Z" fill="none" stroke="currentColor" stroke-miterlimit="10" stroke-width="32"/><path d="M200 202.29s.84-17.5 19.5-32.52C230.23 160.77 244 158.18 256 158c10.93-.14 20.69 1.67 26.53 4.45c10 4.76 29.47 16.38 29.47 41.09c0 26-17 37.81-36.37 50.8S251 281.43 251 296" fill="none" stroke="currentColor" stroke-linecap="round" stroke-miterlimit="10" stroke-width="28"/><circle cx="250" cy="348" r="20" fill="currentColor"/></svg>
          </n-icon>
        </template>
        {{ tooltip }}
      </n-tooltip>
    </div>
    <n-dynamic-input
      v-model:value="list"
      :min="props.minItems || 0"
      @create="onCreate"
    >
      <template #default="{ index }">
        <n-input
          v-model:value="list[index]"
          :placeholder="placeholder"
          type="text"
        />
      </template>
    </n-dynamic-input>
  </div>
</template>

<style scoped>
.string-list-editor {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.title-wrapper {
  display: flex;
  align-items: center;
  gap: 6px;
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
</style>
