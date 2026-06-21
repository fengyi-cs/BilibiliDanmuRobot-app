import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import pinia from '../stores'
import MainLayout from '../layouts/MainLayout.vue'
import Dashboard from '../views/Dashboard.vue'
import Instances from '../views/Instances.vue'
import Alerts from '../views/Alerts.vue'
import Logs from '../views/Logs.vue'
import System from '../views/System.vue'

const routes: Array<RouteRecordRaw> = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/Login.vue'),
    meta: { breadcrumb: 'views.login.title' }
  },
  {
    path: '/',
    component: MainLayout,
    meta: { breadcrumb: 'layout.home' },
    children: [
      { path: '', name: 'Dashboard', component: Dashboard, meta: { breadcrumb: 'views.dashboard.title' } },
      { path: 'instances', name: 'Instances', component: Instances, meta: { breadcrumb: 'views.instances.title' } },
      { path: 'instances/new', name: 'InstanceNew', component: () => import('../views/InstanceWizard.vue'), meta: { breadcrumb: 'views.instances.new' } },
      { path: 'instances/:roomId', name: 'InstanceDetail', component: () => import('../views/InstanceDetail.vue'), meta: { breadcrumb: 'views.instances.detail' } },
      { path: 'bot-accounts', name: 'BotAccounts', component: () => import('../views/BotAccounts.vue'), meta: { breadcrumb: 'views.botAccounts.title' } },
      { path: 'ai-templates', name: 'AITemplates', component: () => import('../views/AITemplates.vue'), meta: { breadcrumb: 'views.aiTemplates.title' } },
      { path: 'behavior-profiles', name: 'BehaviorProfiles', component: () => import('../views/BehaviorProfiles.vue'), meta: { breadcrumb: 'views.behaviorProfiles.title' } },
      { path: 'alerts', name: 'Alerts', component: Alerts, meta: { breadcrumb: 'views.alerts.title' } },
      { path: 'logs', name: 'Logs', component: Logs, meta: { breadcrumb: 'views.logs.title' } },
      { path: 'system', name: 'System', component: System, meta: { breadcrumb: 'views.system.title' } },
      { path: 'settings', name: 'Settings', component: () => import('../views/Settings.vue'), meta: { breadcrumb: 'views.settings.title' } },
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach(async (to, _from, next) => {
  const authStore = useAuthStore(pinia)

  if (to.name === 'Login') {
    if (authStore.isLoggedIn) {
      next({ path: '/' })
      return
    }
    
    await authStore.checkLoginStatus()
    if (authStore.isLoggedIn) {
       next({ path: '/' })
       return
    }
    next()
    return
  }

  if (!authStore.isLoggedIn) {
    await authStore.checkLoginStatus()
    if (!authStore.isLoggedIn) {
      next({ name: 'Login' })
      return
    }
  }

  next()
})

export default router
