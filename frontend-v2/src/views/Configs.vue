<template>
  <div class="configs-page">
    <n-grid :x-gap="12" :y-gap="12" :cols="1" responsive="screen" item-responsive>
      <n-grid-item span="0 m:8 l:6">
        <n-card title="Target" size="small">
          <n-list hoverable clickable>
            <n-list-item
              :class="{ 'selected': selectedTarget === 'default' }"
              @click="selectTarget('default')"
            >
              Default Config
            </n-list-item>
            <n-list-item
              v-for="inst in instances"
              :key="inst.roomId"
              :class="{ 'selected': selectedTarget === inst.roomId }"
              @click="selectTarget(inst.roomId)"
            >
              {{ inst.alias || `Room ${inst.roomId}` }} ({{ inst.roomId }})
            </n-list-item>
          </n-list>
        </n-card>
      </n-grid-item>

      <n-grid-item span="24 m:16 l:18">
        <n-card :title="targetTitle" size="small">
          <template #header-extra>
            <n-space>
              <n-button size="small" @click="handleImport">
                Import
              </n-button>
              <n-button size="small" @click="handleExport">
                Export
              </n-button>
              <n-button size="small" @click="showHistory = true">
                History
              </n-button>
              <n-button size="small" type="warning" @click="handleValidate">
                Validate
              </n-button>
              <n-button size="small" type="primary" @click="handleSave" :loading="saving">
                Save
              </n-button>
            </n-space>
          </template>
          
          <n-spin :show="loading">
            <config-editor v-model="configJson" />
          </n-spin>
        </n-card>
      </n-grid-item>
    </n-grid>

    <n-modal v-model:show="showHistory" preset="card" title="History" style="width: 600px; max-width: 90vw">
      <n-data-table
        :columns="historyColumns"
        :data="historyData"
        :loading="historyLoading"
        :row-key="(row: HistoryItem) => row.name"
      />
    </n-modal>

    <!-- Hidden file input for import -->
    <input
      type="file"
      ref="fileInput"
      style="display: none"
      accept=".json"
      @change="onFileSelected"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, h, watch } from 'vue';
import { 
  NGrid, NGridItem, NCard, NList, NListItem, NButton, NSpace, NSpin, 
  NModal, NDataTable, useMessage, useDialog
} from 'naive-ui';
import ConfigEditor from '../components/ConfigEditor.vue';
import { getInstances, type InstanceStatus } from '../api/instances';
import * as configApi from '../api/configs';
import type { HistoryItem } from '../api/configs';

const message = useMessage();
const dialog = useDialog();

const instances = ref<InstanceStatus[]>([]);
const selectedTarget = ref<'default' | number>('default');
const configJson = ref('');
const loading = ref(false);
const saving = ref(false);
const fileInput = ref<HTMLInputElement | null>(null);

// History state
const showHistory = ref(false);
const historyData = ref<HistoryItem[]>([]);
const historyLoading = ref(false);

const targetTitle = computed(() => {
  if (selectedTarget.value === 'default') return 'Default Configuration';
  const inst = instances.value.find(i => i.roomId === selectedTarget.value);
  return inst ? `Config: ${inst.alias || inst.roomId}` : 'Configuration';
});

const loadInstances = async () => {
  try {
    const res = await getInstances();
    if (res.code && res.data) {
      instances.value = res.data;
    }
  } catch (e) {
    message.error('Failed to load instances');
  }
};

const loadConfig = async () => {
  loading.value = true;
  try {
    let res;
    if (selectedTarget.value === 'default') {
      res = await configApi.getDefaultConfig();
    } else {
      res = await configApi.getInstanceConfig(selectedTarget.value as number);
    }
    
    if (res.code && res.data) {
      configJson.value = JSON.stringify(res.data, null, 2);
    } else {
      message.error(res.msg || 'Failed to load config');
    }
  } catch (e) {
    message.error('Error loading config');
  } finally {
    loading.value = false;
  }
};

const selectTarget = (target: 'default' | number) => {
  if (selectedTarget.value === target) return;
  selectedTarget.value = target;
  loadConfig();
};

const handleSave = async () => {
  try {
    const config = JSON.parse(configJson.value);
    saving.value = true;
    let res;
    if (selectedTarget.value === 'default') {
      res = await configApi.updateDefaultConfig(config);
    } else {
      res = await configApi.updateInstanceConfig(selectedTarget.value as number, config);
    }
    
    if (res.code) {
      message.success('Configuration saved');
    } else {
      message.error(res.msg || 'Save failed');
    }
  } catch (e) {
    message.error('Invalid JSON');
  } finally {
    saving.value = false;
  }
};

const handleValidate = async () => {
  try {
    const config = JSON.parse(configJson.value);
    let res;
    if (selectedTarget.value === 'default') {
      res = await configApi.validateDefaultConfig(config);
    } else {
      res = await configApi.validateInstanceConfig(selectedTarget.value as number, config);
    }
    
    if (res.code) {
      message.success('Validation passed');
    } else {
      message.error(res.msg || 'Validation failed');
    }
  } catch (e) {
    message.error('Invalid JSON');
  }
};

const handleImport = () => {
  fileInput.value?.click();
};

const onFileSelected = (event: Event) => {
  const target = event.target as HTMLInputElement;
  const file = target.files?.[0];
  if (!file) return;

  const reader = new FileReader();
  reader.onload = (e) => {
    try {
      const content = e.target?.result as string;
      // Validate it's JSON
      JSON.parse(content);
      configJson.value = content;
      message.success('Config imported');
    } catch (e) {
      message.error('Invalid JSON file');
    }
    // Reset input
    target.value = '';
  };
  reader.readAsText(file);
};

const handleExport = () => {
  const blob = new Blob([configJson.value], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  const name = selectedTarget.value === 'default' ? 'default' : `room_${selectedTarget.value}`;
  a.download = `config_${name}.json`;
  a.click();
  URL.revokeObjectURL(url);
};

// History Logic
const loadHistory = async () => {
  historyLoading.value = true;
  try {
    let res;
    if (selectedTarget.value === 'default') {
      res = await configApi.getDefaultHistory();
    } else {
      res = await configApi.getInstanceHistory(selectedTarget.value as number);
    }
    
    if (res.code && res.data) {
      historyData.value = res.data;
    }
  } catch (e) {
    message.error('Failed to load history');
  } finally {
    historyLoading.value = false;
  }
};

const handleRollback = (item: HistoryItem) => {
  dialog.warning({
    title: 'Confirm Rollback',
    content: `Are you sure you want to rollback to ${item.name}? Current unsaved changes will be lost.`,
    positiveText: 'Rollback',
    negativeText: 'Cancel',
    onPositiveClick: async () => {
      try {
        let res;
        if (selectedTarget.value === 'default') {
          res = await configApi.rollbackDefaultConfig(item.name);
        } else {
          res = await configApi.rollbackInstanceConfig(selectedTarget.value as number, item.name);
        }
        
        if (res.code) {
          message.success('Rollback successful');
          showHistory.value = false;
          loadConfig();
        } else {
          message.error(res.msg || 'Rollback failed');
        }
      } catch (e) {
        message.error('Error during rollback');
      }
    }
  });
};

const historyColumns = [
  { title: 'Name', key: 'name' },
  { 
    title: 'Time', 
    key: 'time',
    render(row: HistoryItem) {
      return new Date(row.time).toLocaleString();
    }
  },
  {
    title: 'Action',
    key: 'action',
    render(row: HistoryItem) {
      return h(NButton, {
        size: 'small',
        onClick: () => handleRollback(row)
      }, { default: () => 'Rollback' });
    }
  }
];

watch(showHistory, (val) => {
  if (val) loadHistory();
});

onMounted(() => {
  loadInstances();
  loadConfig();
});
</script>

<style scoped>
.configs-page {
  padding: 12px;
}

.selected {
  background-color: rgba(0, 128, 0, 0.1); /* Naive UI primary color fade approx */
  font-weight: bold;
}
</style>
