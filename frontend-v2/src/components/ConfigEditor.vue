<template>
  <div class="config-editor">
    <n-input
      type="textarea"
      :value="modelValue"
      @update:value="handleInput"
      :autosize="{ minRows: 10, maxRows: 30 }"
      placeholder="Enter JSON configuration..."
      class="editor-input"
    />
    <n-alert v-if="error" type="error" class="editor-error" :show-icon="true">
      {{ error }}
    </n-alert>
    <div v-else class="editor-status">
      <n-tag type="success" size="small" :bordered="false">Valid JSON</n-tag>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import { NInput, NAlert, NTag } from 'naive-ui';

const props = defineProps<{
  modelValue: string;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void;
}>();

const error = ref<string | null>(null);

const validateJSON = (json: string) => {
  try {
    JSON.parse(json);
    error.value = null;
  } catch (e: any) {
    error.value = e.message;
  }
};

const handleInput = (value: string) => {
  emit('update:modelValue', value);
  validateJSON(value);
};

// Initial validation
watch(() => props.modelValue, (newValue) => {
  validateJSON(newValue);
}, { immediate: true });

</script>

<style scoped>
.config-editor {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.editor-input {
  font-family: v-mono, SFMono-Regular, Menlo, Consolas, Courier, monospace;
}

.editor-error {
  margin-top: 8px;
}

.editor-status {
  margin-top: 8px;
  text-align: right;
}
</style>
