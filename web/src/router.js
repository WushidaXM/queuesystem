import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  { path: '/', redirect: '/admin' },
  {
    path: '/admin/login',
    name: 'AdminLogin',
    component: () => import('./views/admin/Login.vue'),
  },
  {
    path: '/admin',
    component: () => import('./views/admin/Layout.vue'),
    meta: { requiresAdmin: true },
    children: [
      { path: '', redirect: '/admin/dashboard' },
      { path: 'dashboard', component: () => import('./views/admin/Dashboard.vue') },
      { path: 'orders', component: () => import('./views/admin/Orders.vue') },
      { path: 'orders/:id', component: () => import('./views/admin/OrderDetail.vue') },
      { path: 'users', component: () => import('./views/admin/Users.vue') },
      { path: 'config', component: () => import('./views/admin/Config.vue') },
      { path: 'ledgers', component: () => import('./views/admin/Ledgers.vue') },
      { path: 'ledgers/order/:id', component: () => import('./views/admin/LedgerOrderDetail.vue') },
    ],
  },
  {
    path: '/screen/login',
    name: 'ScreenLogin',
    component: () => import('./views/screen/Login.vue'),
  },
  {
    path: '/screen',
    name: 'Screen',
    component: () => import('./views/screen/Board.vue'),
    meta: { requiresScreen: true },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to, _from, next) => {
  if (to.meta.requiresAdmin) {
    if (!localStorage.getItem('admin_token')) return next('/admin/login')
  }
  if (to.meta.requiresScreen) {
    if (!localStorage.getItem('screen_token')) return next('/screen/login')
  }
  next()
})

export default router
