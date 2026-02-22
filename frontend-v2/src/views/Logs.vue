<template>
  <n-card :title="t('views.logs.title')">
    <template #header-extra>
      <n-space align="center" :wrap="false">
        <n-input-number
          v-model:value="tail"
          :min="1"
          :max="1000"
          :step="50"
          size="small"
          style="width: 140px"
          data-testid="logs-tail-input"
        >
          <template #prefix>{{ t('views.logs.tail') }}</template>
        </n-input-number>
        <n-button size="small" :loading="loadingFiles" @click="refreshFiles" data-testid="logs-refresh-files-btn">{{ t('views.logs.refresh') }}</n-button>
        <n-button
          size="small"
          :disabled="!selectedName"
          :loading="loadingContent"
          @click="refreshContent"
          data-testid="logs-reload-content-btn"
        >
          {{ t('views.logs.reload') }}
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
                data-testid="logs-file-item"
              >
                <n-text>{{ f.name }}</n-text>
              </n-button>
            </n-list-item>
            <n-list-item v-if="!files.length && !loadingFiles">
              <n-text depth="3">{{ t('views.logs.noLogFiles') }}</n-text>
            </n-list-item>
          </n-list>
        </n-spin>
      </div>

      <div class="logs-right">
        <div class="logs-meta" v-if="selectedName">
          <n-space align="center" size="small">
            <n-text strong>{{ selectedName }}</n-text>
            <n-text depth="3">({{ t('views.logs.linesCount', { count: lines }) }})</n-text>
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
import { useI18n } from 'vue-i18n'
import { NButton, NCard, NInputNumber, NList, NListItem, NSpace, NSpin, NText, useMessage } from 'naive-ui'

import { getLogContent, listLogFiles, type LogFileInfo } from '../api/log'

const message = useMessage()
const { t } = useI18n()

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
      message.error(res.msg || t('views.logs.failedLoadLogFiles'))
      files.value = []
      return
    }
    files.value = res.data || []
  } catch (e) {
    console.error(e)
    message.error(t('views.logs.failedLoadLogFiles'))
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
      message.error(res.msg || t('views.logs.failedLoadLogContent'))
      content.value = ''
      lines.value = 0
      return
    }
    content.value = res.data.content || ''
    lines.value = res.data.lines || 0
  } catch (e) {
    console.error(e)
    message.error(t('views.logs.failedLoadLogContent'))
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


</style>
