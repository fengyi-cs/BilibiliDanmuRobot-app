<template>
  <n-card title="Logs">
    <template #header-extra>
      <n-space align="center" :wrap="false">
        <n-input-number
          v-model:value="tail"
          :min="1"
          :max="1000"
          :step="50"
          size="small"
          style="width: 140px"
        >
          <template #prefix>tail</template>
        </n-input-number>
        <n-button size="small" :loading="loadingFiles" @click="refreshFiles">Refresh</n-button>
        <n-button
          size="small"
          :disabled="!selectedName"
          :loading="loadingContent"
          @click="refreshContent"
        >
          Reload
        </n-button>
      </n-space>
    </template>

    <div class="logs-grid">
      <div class="logs-left">
        <n-spin :show="loadingFiles">
          <n-list bordered>
            <n-list-item v-for="f in files" :key="f.name">
              <n-button
                quaternary
                block
                :type="f.name === selectedName ? 'primary' : 'default'"
                style="justify-content: flex-start"
                @click="selectFile(f.name)"
              >
                <n-text>{{ f.name }}</n-text>
              </n-button>
            </n-list-item>
            <n-list-item v-if="!files.length && !loadingFiles">
              <n-text depth="3">No .log files found under dataDir/logs</n-text>
            </n-list-item>
          </n-list>
        </n-spin>
      </div>

      <div class="logs-right">
        <div class="logs-meta" v-if="selectedName">
          <n-space align="center" size="small">
            <n-text strong>{{ selectedName }}</n-text>
            <n-text depth="3">({{ lines }} lines)</n-text>
          </n-space>
        </div>

        <n-spin :show="loadingContent">
          <pre class="log-viewer">{{ content }}</pre>
        </n-spin>
      </div>
    </div>
  </n-card>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { NButton, NCard, NInputNumber, NList, NListItem, NSpace, NSpin, NText, useMessage } from 'naive-ui'

import { getLogContent, listLogFiles, type LogFileInfo } from '../api/log'

const message = useMessage()

const files = ref<LogFileInfo[]>([])
const selectedName = ref<string | null>(null)

const tail = ref<number>(200)
const content = ref<string>('')
const lines = ref<number>(0)

const loadingFiles = ref(false)
const loadingContent = ref(false)

const refreshFiles = async () => {
  loadingFiles.value = true
  try {
    const res = await listLogFiles()
    if (!res.code) {
      message.error(res.msg || 'Failed to load log files')
      files.value = []
      return
    }
    files.value = res.data || []
  } catch (e) {
    console.error(e)
    message.error('Failed to load log files')
    files.value = []
  } finally {
    loadingFiles.value = false
  }
}

const loadContent = async (name: string) => {
  loadingContent.value = true
  try {
    const res = await getLogContent(name, tail.value)
    if (!res.code || !res.data) {
      message.error(res.msg || 'Failed to load log content')
      content.value = ''
      lines.value = 0
      return
    }
    content.value = res.data.content || ''
    lines.value = res.data.lines || 0
  } catch (e) {
    console.error(e)
    message.error('Failed to load log content')
    content.value = ''
    lines.value = 0
  } finally {
    loadingContent.value = false
  }
}

const selectFile = async (name: string) => {
  selectedName.value = name
}

const refreshContent = async () => {
  if (!selectedName.value) return
  await loadContent(selectedName.value)
}

watch(
  () => selectedName.value,
  async (name) => {
    if (!name) {
      content.value = ''
      lines.value = 0
      return
    }
    await loadContent(name)
  }
)

onMounted(async () => {
  await refreshFiles()
  const first = files.value[0]
  if (first && !selectedName.value) selectedName.value = first.name
})
</script>

<style scoped>
.logs-grid {
  display: grid;
  grid-template-columns: 280px 1fr;
  gap: 12px;
  min-height: 420px;
}

.logs-left {
  min-width: 0;
}

.logs-right {
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.logs-meta {
  margin-bottom: 8px;
}

.log-viewer {
  margin: 0;
  padding: 10px 12px;
  border: 1px solid rgba(0, 0, 0, 0.08);
  border-radius: 6px;
  background: rgba(0, 0, 0, 0.02);
  white-space: pre;
  overflow: auto;
  max-height: 65vh;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;
  font-size: 12px;
  line-height: 1.45;
}

@media (max-width: 900px) {
  .logs-grid {
    grid-template-columns: 1fr;
  }
}
</style>
