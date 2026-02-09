<script setup lang="ts">
import { ref, watch } from 'vue';
import { NDynamicInput, NInput } from 'naive-ui';

const props = defineProps<{
  modelValue: string[];
  title?: string;
  placeholder?: string;
  minItems?: number;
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
    <div v-if="title" class="title">{{ title }}</div>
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

.title {
  font-weight: 500;
  font-size: 14px;
  color: var(--n-text-color);
}
</style>
