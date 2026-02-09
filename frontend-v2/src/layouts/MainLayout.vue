<template>
  <n-layout has-sider position="absolute">
    <n-layout-sider
      bordered
      collapse-mode="width"
      :collapsed-width="64"
      :width="240"
      :collapsed="collapsed"
      show-trigger
      @collapse="collapsed = true"
      @expand="collapsed = false"
    >
      <div style="padding: 12px; font-weight: bold; text-align: center; white-space: nowrap; overflow: hidden;">
        {{ collapsed ? 'BDR' : 'BilibiliDanmuRobot' }}
      </div>
      <n-menu
        :collapsed="collapsed"
        :collapsed-width="64"
        :collapsed-icon-size="22"
        :options="menuOptions"
        :value="activeKey"
        @update:value="handleMenuUpdate"
      />
    </n-layout-sider>
    <n-layout>
      <n-layout-header bordered style="padding: 12px;">
        <n-space justify="end" align="center">
          <n-button @click="handleLogout" type="error" size="small" ghost>
            Logout
          </n-button>
        </n-space>
      </n-layout-header>
      <n-layout-content content-style="padding: 24px;">
        <router-view />
      </n-layout-content>
    </n-layout>
  </n-layout>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { 
  NLayout, NLayoutSider, NLayoutHeader, NLayoutContent, NMenu, NSpace, NButton
} from 'naive-ui'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const collapsed = ref(false)

const activeKey = computed(() => {
  return route.name as string
})

const menuOptions = [
  { label: 'Dashboard', key: 'Dashboard' },
  { label: 'Instances', key: 'Instances' },
  { label: 'Settings', key: 'Settings' },
  { label: 'Bot Accounts', key: 'BotAccounts' },
  { label: 'Alerts', key: 'Alerts' },
  { label: 'Logs', key: 'Logs' },
  { label: 'System', key: 'System' }
]

const handleMenuUpdate = (key: string) => {
  router.push({ name: key })
}

const handleLogout = async () => {
  await authStore.logout()
  router.push('/login')
}
</script>
