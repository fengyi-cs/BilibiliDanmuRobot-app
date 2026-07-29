<script setup lang="ts">
import { ref, watch, computed } from 'vue';
import { NDynamicInput, NInput } from 'naive-ui';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();

const props = defineProps<{
  modelValue: Record<string, string>;
  title?: string;
  keyPlaceholder?: string;
  valuePlaceholder?: string;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: Record<string, string>): void;
  (e: 'validity-change', valid: boolean): void;
}>();

interface Row {
  key: string;
  value: string;
  id: number;
}

const rows = ref<Row[]>([]);
let nextId = 1;

// Helper: Convert rows to map (preserves order of iteration)
const rowsToMap = (r: Row[]): Record<string, string> => {
  const map: Record<string, string> = {};
  for (const row of r) {
    // If duplicates exist in rows, later ones overwrite earlier ones in the map object logic,
    // but our validation prevents emitting duplicates.
    map[row.key] = row.value;
  }
  return map;
};

// Helper: Check map equality (order sensitive for our purposes)
const areMapsEqual = (a: Record<string, string>, b: Record<string, string>): boolean => {
  const keysA = Object.keys(a);
  const keysB = Object.keys(b);
  
  if (keysA.length !== keysB.length) return false;
  
  for (let i = 0; i < keysA.length; i++) {
    const key = keysA[i];
    const keyB = keysB[i];
    if (key === undefined || keyB === undefined) return false;
    if (key !== keyB) return false;
    if (a[key] !== b[key]) return false;
  }
  return true;
};

// Validation: Check if specific row key is invalid (empty or duplicate)
const getKeyStatus = (index: number) => {
  const currentRow = rows.value[index];
  if (!currentRow) return undefined;
  
  const key = currentRow.key; // Don't trim for duplicate check, raw input matters
  
  // Empty key check
  // (Requirement: "Allows empty value but NOT empty key")
  if (!key) return 'error'; 
  
  // Duplicate check
  // Check if any *other* row has the same key
  const isDuplicate = rows.value.some((r, i) => i !== index && r.key === key);
  if (isDuplicate) return 'error';
  
  return undefined;
};

// Global validity check for emitting
const isFormValid = computed(() => {
  const keys = new Set<string>();
  for (const row of rows.value) {
    if (!row.key) return false; // Empty key
    if (keys.has(row.key)) return false; // Duplicate
    keys.add(row.key);
  }
  return true;
});

watch(isFormValid, (valid) => emit('validity-change', valid), { immediate: true });

// Watch Prop -> Local State
watch(
  () => props.modelValue,
  (newVal) => {
    const safeVal = newVal || {};
    
    // If semantic content matches, don't rebuild (preserves focus/selection if possible)
    // Note: If local state is invalid (e.g. duplicate keys), rowsToMap(rows.value) 
    // will produce a valid map (last write wins).
    // If the prop matches that map, we assume we are in sync or the parent accepted our "correction".
    // However, usually we don't emit when invalid. 
    // So this mainly catches:
    // 1. Initial load
    // 2. Parent forced update (reset)
    
    const currentMap = rowsToMap(rows.value);
    if (areMapsEqual(safeVal, currentMap)) {
      // Check if we also have the same number of rows (to catch duplicate key issues where map size < rows size)
      // If rows have duplicates, map size will be smaller.
      // If prop has size N and rows have size N+1 (duplicates), they won't match keys length anyway.
      return; 
    }

    // Rebuild rows
    rows.value = Object.entries(safeVal).map(([k, v]) => ({
      key: k,
      value: v,
      id: nextId++
    }));
  },
  { immediate: true, deep: true }
);

// Watch Local State -> Emit
watch(
  rows,
  (newRows) => {
    if (isFormValid.value) {
      const newMap = rowsToMap(newRows);
      // Only emit if changed
      if (!areMapsEqual(props.modelValue || {}, newMap)) {
        emit('update:modelValue', newMap);
      }
    }
  },
  { deep: true }
);

const onCreate = () => {
  return {
    key: '',
    value: '',
    id: nextId++
  };
};
</script>

<template>
  <div class="key-value-editor">
    <div v-if="title" class="title">{{ title }}</div>
    <n-dynamic-input
      v-model:value="rows"
      @create="onCreate"
    >
      <template #default="{ index }">
        <div class="row">
          <n-input
            v-model:value="rows[index]!.key"
            :placeholder="keyPlaceholder || t('components.config.keyValueEditor.keyPlaceholder')"
            :status="getKeyStatus(index)"
            class="key-input"
          />
          <div class="separator">:</div>
          <n-input
            v-model:value="rows[index]!.value"
            :placeholder="valuePlaceholder || t('components.config.keyValueEditor.valuePlaceholder')"
            class="value-input"
          />
        </div>
      </template>
    </n-dynamic-input>
  </div>
</template>

<style scoped>
.key-value-editor {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.title {
  font-weight: 500;
  font-size: 14px;
  color: var(--n-text-color);
}

.row {
  display: flex;
  align-items: center;
  width: 100%;
  gap: 8px;
}

.key-input {
  flex: 1;
  min-width: 120px;
}

.separator {
  color: var(--n-text-color-3);
  font-weight: bold;
}

.value-input {
  flex: 2;
}
</style>
