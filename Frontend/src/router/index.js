import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    name: 'Dashboard',
    component: () => import('@/components/Dashboard.vue')
  },
  {
    path: '/user-management',
    name: 'UserManagement',
    component: () => import('@/components/UserManagement.vue')
  },
  {
    path: '/token-management',
    name: 'TokenManagement',
    component: () => import('@/components/TokenManagement.vue')
  },
  {
    path: '/liquidity-pool',
    name: 'LiquidityPool',
    component: () => import('@/components/LiquidityPool.vue')
  },
  {
    path: '/trading',
    name: 'Trading',
    component: () => import('@/components/Trading.vue')
  },
  {
    path: '/transactions',
    name: 'Transactions',
    component: () => import('@/components/Transactions.vue')
  },
  {
    path: '/system',
    name: 'System',
    component: () => import('@/components/System.vue')
  },
  {
    path: '/search-user',
    name: 'UserSearch',
    component: () => import('@/components/UserSearch.vue')
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
