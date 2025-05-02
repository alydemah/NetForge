import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'dashboard',
      component: () => import('@/views/DashboardView.vue'),
    },
    {
      path: '/topology/:firewallId?',
      name: 'topology',
      component: () => import('@/views/TopologyView.vue'),
    },
    {
      path: '/rules/:firewallId?',
      name: 'rules',
      component: () => import('@/views/RulesView.vue'),
    },
    {
      path: '/network/:firewallId?',
      name: 'network',
      component: () => import('@/views/NetworkView.vue'),
    },
    {
      path: '/settings',
      name: 'settings',
      component: () => import('@/views/SettingsView.vue'),
    },
  ],
})

export default router
