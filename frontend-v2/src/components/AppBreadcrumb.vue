<template>
  <n-breadcrumb v-if="shouldShow">
    <n-breadcrumb-item
      v-for="(item, index) in breadcrumbs"
      :key="index"
      :clickable="!item.isActive"
      @click="handleClick(item)"
    >
      {{ item.label }}
    </n-breadcrumb-item>
  </n-breadcrumb>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { NBreadcrumb, NBreadcrumbItem } from 'naive-ui'
import { useBreadcrumb } from '../composables/useBreadcrumb'

const router = useRouter()
const route = useRoute()
const { breadcrumbs } = useBreadcrumb()

const shouldShow = computed(() => {
  if (route.path === '/') return false
  if (breadcrumbs.value.length <= 1) return false
  return true
})

const handleClick = (item: { label: string; path: string; isActive: boolean }) => {
  if (!item.isActive) {
    router.push(item.path)
  }
}
</script>
