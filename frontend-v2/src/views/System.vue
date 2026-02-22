<template>
  <n-card :title="t('views.system.title')">
    <template #header-extra>
      <n-space align="center" :wrap="false">
        <n-button size="small" :loading="loading" @click="refresh" data-testid="system-refresh-btn">{{ t('views.system.refresh') }}</n-button>
      </n-space>
    </template>

    <n-spin :show="loading">
      <n-alert v-if="error" type="error" :title="error" style="margin-bottom: 12px" />

      <n-descriptions v-if="info" bordered label-placement="left" :column="1">
        <n-descriptions-item :label="t('views.system.version')">{{ info.version }}</n-descriptions-item>
        <n-descriptions-item :label="t('views.system.go')">{{ info.go_version }}</n-descriptions-item>
        <n-descriptions-item :label="t('views.system.osArch')">{{ info.os }} / {{ info.arch }}</n-descriptions-item>
        <n-descriptions-item :label="t('views.system.cpu')">{{ info.num_cpu }}</n-descriptions-item>
        <n-descriptions-item :label="t('views.system.goroutines')">{{ info.num_goroutine }}</n-descriptions-item>
        <n-descriptions-item :label="t('views.system.memory')">
          {{ formatBytes(info.mem_alloc) }} / {{ formatBytes(info.mem_sys) }}
        </n-descriptions-item>
        <n-descriptions-item :label="t('views.system.uptime')">{{ formatDuration(info.uptime) }}</n-descriptions-item>
        <n-descriptions-item :label="t('views.system.startTime')">{{ formatStartTime(info.start_time) }}</n-descriptions-item>
        <n-descriptions-item :label="t('views.system.dataDir')">{{ info.data_dir }}</n-descriptions-item>
        <n-descriptions-item :label="t('views.system.smtpConfigured')">
          <n-tag :type="info.smtp_configured ? 'success' : 'warning'">
            {{ info.smtp_configured ? t('views.system.yes') : t('views.system.no') }}
          </n-tag>
        </n-descriptions-item>
      </n-descriptions>

      <n-empty v-else-if="!loading" :description="t('views.system.noSystemInfo')" />
    </n-spin>
  </n-card>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { NAlert, NButton, NCard, NDescriptions, NDescriptionsItem, NEmpty, NSpace, NSpin, NTag, useMessage } from 'naive-ui'

import { getSystemInfo, type SystemInfo } from '../api/system'

const message = useMessage()
const { t } = useI18n()

const info = ref<SystemInfo | null>(null)
const loading = ref(false)
const error = ref<string | null>(null)

let pollTimer: number | null = null

const refresh = async () => {
  loading.value = true
  error.value = null
  try {
    const res = await getSystemInfo()
    if (!res.code || !res.data) {
      error.value = res.msg || t('views.system.failedLoadSystemInfo')
      info.value = null
      return
    }
    info.value = res.data
  } catch (e) {
    console.error(e)
    error.value = t('views.system.failedLoadSystemInfo')
    info.value = null
    message.error(error.value)
  } finally {
    loading.value = false
  }
}

const formatBytes = (n: number) => {
  if (!Number.isFinite(n) || n <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let v = n
  let i = 0
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v.toFixed(i === 0 ? 0 : 1)} ${units[i]}`
}

const formatDuration = (seconds: number) => {
  if (!Number.isFinite(seconds) || seconds <= 0) return '0s'
  const s = Math.floor(seconds)
  const d = Math.floor(s / 86400)
  const h = Math.floor((s % 86400) / 3600)
  const m = Math.floor((s % 3600) / 60)
  const r = s % 60
  if (d > 0) return `${d}d ${h}h ${m}m ${r}s`
  if (h > 0) return `${h}h ${m}m ${r}s`
  if (m > 0) return `${m}m ${r}s`
  return `${r}s`
}

const formatStartTime = (unixSeconds: number) => {
  if (!Number.isFinite(unixSeconds) || unixSeconds <= 0) return '-'
  return new Date(unixSeconds * 1000).toLocaleString()
}

onMounted(async () => {
  await refresh()
  pollTimer = window.setInterval(refresh, 30000)
})

onUnmounted(() => {
  if (pollTimer != null) window.clearInterval(pollTimer)
  pollTimer = null
})
</script>
