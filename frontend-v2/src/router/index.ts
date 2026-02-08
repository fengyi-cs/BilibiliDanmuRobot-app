import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import pinia from '../stores'
import MainLayout from '../layouts/MainLayout.vue'
import Dashboard from '../views/Dashboard.vue'
import Instances from '../views/Instances.vue'
import Configs from '../views/Configs.vue'
import Alerts from '../views/Alerts.vue'
import Logs from '../views/Logs.vue'
import System from '../views/System.vue'

const routes: Array<RouteRecordRaw> = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/Login.vue')
  },
  {
    path: '/',
    component: MainLayout,
    children: [
      { path: '', name: 'Dashboard', component: Dashboard },
      { path: 'instances', name: 'Instances', component: Instances },
      { path: 'configs', name: 'Configs', component: Configs },
      { path: 'alerts', name: 'Alerts', component: Alerts },
      { path: 'logs', name: 'Logs', component: Logs },
      { path: 'system', name: 'System', component: System },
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
