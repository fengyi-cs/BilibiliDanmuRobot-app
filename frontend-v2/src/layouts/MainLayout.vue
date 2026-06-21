<template>
  <n-layout has-sider position="absolute">
    <n-layout-sider
      v-if="!isMobile"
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
        {{ collapsed ? t('layout.header.appTitleShort') : t('layout.header.appTitle') }}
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

    <n-drawer v-if="isMobile" v-model:show="drawerActive" placement="left" :width="240">
      <n-drawer-content :title="t('layout.header.appTitle')" body-content-style="padding: 0;">
        <n-menu
          :options="menuOptions"
          :value="activeKey"
          @update:value="handleMenuUpdate"
        />
      </n-drawer-content>
    </n-drawer>

    <n-layout>
      <n-layout-header bordered style="padding: 12px;">
        <n-space justify="space-between" align="center">
          <div style="display: flex; align-items: center; gap: 12px;">
            <n-button v-if="isMobile" @click="drawerActive = true" circle size="small" data-testid="hamburger-menu">
              <template #icon>
                <n-icon>
                  <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><path fill="none" stroke="currentColor" stroke-linecap="round" stroke-miterlimit="10" stroke-width="48" d="M88 152h336M88 256h336M88 360h336"/></svg>
                </n-icon>
              </template>
            </n-button>
            <span v-if="isMobile" style="font-weight: bold;">{{ t('layout.header.appTitle') }}</span>
          </div>
          <n-space justify="end" align="center">
            <n-dropdown :options="userMenuOptions" @select="handleUserMenuSelect" trigger="click">
              <n-button circle size="small" data-testid="user-menu-trigger">
                <template #icon>
                  <n-icon>
                    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><path d="M256 288c79.53 0 144-64.47 144-144S335.53 0 256 0 112 64.47 112 144s64.47 144 144 144zm0 48c-95.8 0-288 48.2-288 144v32h576v-32c0-95.8-192.2-144-288-144z" fill="currentColor"/></svg>
                  </n-icon>
                </template>
              </n-button>
            </n-dropdown>
          </n-space>
        </n-space>
      </n-layout-header>
      <n-layout-content content-style="padding: 24px;">
        <app-breadcrumb style="margin-bottom: 16px;" />
        <router-view />
      </n-layout-content>
    </n-layout>
  </n-layout>
</template>

<script setup lang="ts">
import { ref, computed, watchEffect, h } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useI18n } from 'vue-i18n'
import { 
  NLayout, NLayoutSider, NLayoutHeader, NLayoutContent, NMenu, NSpace, NButton, NIcon, NDrawer, NDrawerContent, NDropdown
} from 'naive-ui'
import { useTheme } from '../composables/useTheme'
import { useResponsive } from '../composables/useResponsive'
import { useLocale } from '../composables/useLocale'
import AppBreadcrumb from '../components/AppBreadcrumb.vue'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const { t } = useI18n()
const { toggleTheme } = useTheme()
const { isMobile, isTablet, isDesktop } = useResponsive()
const { setLocale } = useLocale()

const collapsed = ref(false)
const drawerActive = ref(false)

watchEffect(() => {
  if (isTablet.value) {
    collapsed.value = true
  } else if (isDesktop.value) {
    collapsed.value = false
  }
})

const activeKey = computed(() => {
  return route.name as string
})

const menuOptions = computed(() => [
  { label: t('layout.sidebar.dashboard'), key: 'Dashboard' },
  { label: t('layout.sidebar.instances'), key: 'Instances' },
  { label: t('layout.sidebar.settings'), key: 'Settings' },
  { label: t('layout.sidebar.botAccounts'), key: 'BotAccounts' },
  { label: t('layout.sidebar.aiTemplates'), key: 'AITemplates' },
  { label: t('layout.sidebar.behaviorProfiles'), key: 'BehaviorProfiles' },
  { label: t('layout.sidebar.alerts'), key: 'Alerts' },
  { label: t('layout.sidebar.logs'), key: 'Logs' },
  { label: t('layout.sidebar.system'), key: 'System' }
])

const handleMenuUpdate = (key: string) => {
  router.push({ name: key })
  if (isMobile.value) {
    drawerActive.value = false
  }
}

const handleLogout = async () => {
  await authStore.logout()
  router.push('/login')
}

const userMenuOptions = computed(() => [
  {
    key: 'header',
    type: 'render',
    render: () => h('div', { style: 'padding: 8px 12px; font-weight: bold; text-align: center;' }, authStore.username || 'User')
  },
  {
    type: 'divider',
    key: 'd1'
  },
  {
    label: t('layout.header.theme'),
    key: 'theme'
  },
  {
    label: t('layout.header.language'),
    key: 'language',
    children: [
      { label: t('common.language.zh'), key: 'lang-zh-CN' },
      { label: t('common.language.en'), key: 'lang-en-US' }
    ]
  },
  {
    type: 'divider',
    key: 'd2'
  },
  {
    label: t('layout.header.logout'),
    key: 'logout'
  }
])

const handleUserMenuSelect = (key: string) => {
  if (key === 'logout') {
    handleLogout()
  } else if (key === 'theme') {
    toggleTheme()
  } else if (key.startsWith('lang-')) {
    const lang = key.replace('lang-', '')
    setLocale(lang)
  }
}
</script>
