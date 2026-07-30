<template>
  <n-layout has-sider position="absolute" class="app-shell">
    <n-layout-sider
      v-if="!isMobile"
      class="app-sidebar"
      collapse-mode="width"
      :collapsed-width="76"
      :width="264"
      :collapsed="collapsed"
      @collapse="collapsed = true"
      @expand="collapsed = false"
    >
      <div class="brand" :class="{ 'brand--collapsed': collapsed }">
        <div class="brand-mark">B</div>
        <div v-if="!collapsed" class="brand-copy">
          <strong>{{ t('layout.header.appTitle') }}</strong>
          <span>{{ t('layout.header.tagline') }}</span>
        </div>
      </div>

      <n-menu
        class="main-menu"
        :collapsed="collapsed"
        :collapsed-width="76"
        :collapsed-icon-size="20"
        :options="menuOptions"
        :value="activeKey"
        @update:value="handleMenuUpdate"
      />

      <div class="sidebar-footer" :class="{ 'sidebar-footer--collapsed': collapsed }">
        <div class="status-dot"></div>
        <div v-if="!collapsed">
          <strong>{{ t('layout.sidebar.serviceOnline') }}</strong>
          <span>{{ t('layout.sidebar.serviceOnlineHint') }}</span>
        </div>
      </div>
    </n-layout-sider>

    <n-drawer v-if="isMobile" v-model:show="drawerActive" placement="left" :width="280">
      <n-drawer-content body-content-style="padding: 0;">
        <template #header>
          <div class="brand brand--drawer">
            <div class="brand-mark">B</div>
            <div class="brand-copy"><strong>{{ t('layout.header.appTitle') }}</strong><span>{{ t('layout.header.tagline') }}</span></div>
          </div>
        </template>
        <n-menu class="main-menu" :options="menuOptions" :value="activeKey" @update:value="handleMenuUpdate" />
      </n-drawer-content>
    </n-drawer>

    <n-layout class="workspace">
      <n-layout-header class="app-header">
        <div class="header-left">
          <n-button v-if="isMobile" quaternary circle @click="drawerActive = true" data-testid="hamburger-menu">
            <span class="hamburger">☰</span>
          </n-button>
          <div>
            <n-text depth="3" class="header-kicker">{{ t('layout.header.workspace') }}</n-text>
            <strong class="current-page">{{ currentPageTitle }}</strong>
          </div>
        </div>
        <n-space align="center">
          <n-button v-if="!isMobile" secondary type="primary" @click="router.push({ name: 'InstanceNew' })">
            ＋ {{ t('layout.header.createRobot') }}
          </n-button>
          <n-dropdown :options="userMenuOptions" @select="handleUserMenuSelect" trigger="click">
            <n-button quaternary class="user-trigger" data-testid="user-menu-trigger">
              <span class="user-avatar">{{ userInitial }}</span>
              <span v-if="!isMobile" class="user-name">{{ authStore.username || t('layout.header.user') }}</span>
            </n-button>
          </n-dropdown>
        </n-space>
      </n-layout-header>

      <n-layout-content class="app-content" content-style="padding: 0;">
        <main class="content-inner">
          <app-breadcrumb class="app-breadcrumb" />
          <router-view />
        </main>
      </n-layout-content>
    </n-layout>
  </n-layout>
</template>

<script setup lang="ts">
import { computed, h, ref, watchEffect } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { NButton, NDrawer, NDrawerContent, NDropdown, NLayout, NLayoutContent, NLayoutHeader, NLayoutSider, NMenu, NSpace, NText, type MenuOption } from 'naive-ui'
import { useAuthStore } from '../stores/auth'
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
  if (isTablet.value) collapsed.value = true
  else if (isDesktop.value) collapsed.value = false
})

const activeKey = computed(() => {
  if (route.name === 'InstanceNew' || route.name === 'InstanceDetail') return 'Instances'
  return route.name as string
})
const currentPageTitle = computed(() => {
  const key = route.meta.breadcrumb
  return typeof key === 'string' ? t(key) : t('layout.home')
})
const userInitial = computed(() => (authStore.username || 'U').trim().slice(0, 1).toUpperCase())
const navIcon = (label: string, tone: string) => () => h('span', { class: ['nav-glyph', `nav-glyph--${tone}`] }, label)

const menuOptions = computed<MenuOption[]>(() => [
  {
    type: 'group', key: 'workspace-group', label: t('layout.sidebar.groupWorkspace'),
    children: [
      { label: t('layout.sidebar.dashboard'), key: 'Dashboard', icon: navIcon('⌂', 'pink') },
      { label: t('layout.sidebar.instances'), key: 'Instances', icon: navIcon('播', 'blue') },
      { label: t('layout.sidebar.userManual'), key: 'UserManual', icon: navIcon('册', 'purple') },
    ],
  },
  {
    type: 'group', key: 'intelligence-group', label: t('layout.sidebar.groupIntelligence'),
    children: [
      { label: t('layout.sidebar.aiTemplates'), key: 'AITemplates', icon: navIcon('AI', 'purple') },
      { label: t('layout.sidebar.behaviorProfiles'), key: 'BehaviorProfiles', icon: navIcon('话', 'green') },
      { label: t('layout.sidebar.botAccounts'), key: 'BotAccounts', icon: navIcon('人', 'orange') },
    ],
  },
  {
    type: 'group', key: 'operations-group', label: t('layout.sidebar.groupOperations'),
    children: [
      { label: t('layout.sidebar.alerts'), key: 'Alerts', icon: navIcon('!', 'orange') },
      { label: t('layout.sidebar.logs'), key: 'Logs', icon: navIcon('记', 'gray') },
      { label: t('layout.sidebar.settings'), key: 'Settings', icon: navIcon('设', 'gray') },
      { label: t('layout.sidebar.system'), key: 'System', icon: navIcon('系', 'gray') },
    ],
  },
])
const handleMenuUpdate = (key: string) => {
  router.push({ name: key })
  if (isMobile.value) drawerActive.value = false
}

const userMenuOptions = computed(() => [
  { key: 'identity', type: 'render', render: () => h('div', { class: 'user-menu-identity' }, [h('strong', authStore.username || t('layout.header.user')), h('span', t('layout.header.signedIn'))]) },
  { type: 'divider', key: 'd1' },
  { label: t('layout.header.theme'), key: 'theme' },
  { label: t('layout.header.language'), key: 'language', children: [
    { label: t('common.language.zh'), key: 'lang-zh-CN' },
    { label: t('common.language.en'), key: 'lang-en-US' },
  ] },
  { type: 'divider', key: 'd2' },
  { label: t('layout.header.logout'), key: 'logout' },
])
const handleUserMenuSelect = async (key: string) => {
  if (key === 'logout') { await authStore.logout(); router.push('/login') }
  else if (key === 'theme') toggleTheme()
  else if (key.startsWith('lang-')) setLocale(key.replace('lang-', ''))
}
</script>

<style scoped>
.app-shell { background: var(--app-bg); }
.app-sidebar { background: var(--sidebar-bg); border-right: 1px solid var(--border-color); }
.brand { height: 82px; display: flex; align-items: center; gap: 12px; padding: 0 22px; }
.brand--collapsed { justify-content: center; padding: 0; }
.brand--drawer { height: auto; padding: 0; }
.brand-mark { width: 38px; height: 38px; flex: 0 0 38px; border-radius: 13px; display: grid; place-items: center; color: white; font-weight: 900; font-size: 20px; background: linear-gradient(135deg, #fb7299, #7c6ee6); box-shadow: 0 8px 20px rgba(251, 114, 153, .26); }
.brand-copy { min-width: 0; display: flex; flex-direction: column; }
.brand-copy strong { white-space: nowrap; font-size: 15px; letter-spacing: -.2px; }
.brand-copy span { color: var(--muted-color); font-size: 11px; margin-top: 2px; }
.main-menu { padding: 6px 10px; }
.sidebar-footer { position: absolute; left: 16px; right: 16px; bottom: 18px; display: flex; align-items: center; gap: 11px; padding: 13px; border-radius: 14px; background: var(--subtle-color); }
.sidebar-footer--collapsed { justify-content: center; left: 13px; right: 13px; }
.sidebar-footer strong, .sidebar-footer span { display: block; }
.sidebar-footer strong { font-size: 12px; }
.sidebar-footer span { font-size: 10px; color: var(--muted-color); margin-top: 2px; }
.status-dot { width: 9px; height: 9px; flex: 0 0 9px; border-radius: 50%; background: #18a058; box-shadow: 0 0 0 5px rgba(24, 160, 88, .13); }
.workspace { background: transparent; }
.app-header { height: 72px; padding: 0 28px; display: flex; align-items: center; justify-content: space-between; background: color-mix(in srgb, var(--surface-color) 88%, transparent); border-bottom: 1px solid var(--border-color); backdrop-filter: blur(14px); }
.header-left { display: flex; align-items: center; gap: 12px; }
.header-kicker { display: block; font-size: 11px; line-height: 1.2; }
.current-page { display: block; font-size: 17px; margin-top: 3px; }
.hamburger { font-size: 20px; }
.user-trigger { height: 42px; padding: 0 8px; }
.user-avatar { width: 32px; height: 32px; border-radius: 11px; display: grid; place-items: center; color: #e95a86; background: #fff0f5; font-weight: 800; }
.user-name { margin-left: 8px; font-weight: 600; }
.app-content { background: transparent; }
.content-inner { max-width: 1480px; margin: 0 auto; padding: 22px 30px 48px; }
.app-breadcrumb { margin-bottom: 18px; }
:deep(.nav-glyph) { width: 25px; height: 25px; display: grid; place-items: center; border-radius: 8px; font-size: 11px; font-weight: 800; }
:deep(.nav-glyph--pink) { color: #e95a86; background: #fff0f5; }
:deep(.nav-glyph--blue) { color: #4e73df; background: #edf2ff; }
:deep(.nav-glyph--purple) { color: #7c6ee6; background: #f1efff; }
:deep(.nav-glyph--green) { color: #18a058; background: #e8f8f0; }
:deep(.nav-glyph--orange) { color: #d98910; background: #fff4df; }
:deep(.nav-glyph--gray) { color: #657085; background: var(--subtle-color); }
:deep(.n-menu-item-group-title) { padding-left: 14px !important; font-size: 10px; font-weight: 700; letter-spacing: .12em; text-transform: uppercase; }
:deep(.n-menu-item-content) { border-radius: 11px; }
:deep(.n-menu-item-content--selected) { font-weight: 700; }
:global(.user-menu-identity) { padding: 9px 13px; display: flex; flex-direction: column; min-width: 150px; }
:global(.user-menu-identity span) { font-size: 11px; opacity: .6; margin-top: 2px; }
@media (max-width: 768px) {
  .app-header { height: 64px; padding: 0 14px; }
  .content-inner { padding: 18px 14px 36px; }
}
</style>
