import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  { path: '/', name: 'home', component: () => import('@/views/home/Index.vue') },
  { path: '/product', name: 'product', component: () => import('@/views/product/Index.vue') },
  { path: '/pricing', name: 'pricing', component: () => import('@/views/pricing/Index.vue') },
  { path: '/about', name: 'about', component: () => import('@/views/about/Index.vue') },
  { path: '/marketplace', name: 'marketplace', component: () => import('@/views/marketplace/Index.vue') },
  { path: '/marketplace/:id', name: 'marketplace-detail', component: () => import('@/views/marketplace/Detail.vue') },
  { path: '/marketplace/:id/checkout', name: 'marketplace-checkout', component: () => import('@/views/marketplace/Checkout.vue'), meta: { requiresAuth: true } },
  { path: '/courses', name: 'courses', component: () => import('@/views/courses/Index.vue') },
  { path: '/login', name: 'login', component: () => import('@/views/auth/Login.vue') },
  { path: '/register', name: 'register', component: () => import('@/views/auth/Register.vue') },
  { path: '/dashboard', name: 'dashboard', component: () => import('@/views/dashboard/Index.vue'), meta: { requiresAuth: true } },
  { path: '/admin', name: 'admin', component: () => import('@/views/admin/Index.vue'), meta: { requiresAuth: true, requiresAdmin: true } },
  { path: '/my/orders', name: 'my-orders', component: () => import('@/views/my/Orders.vue'), meta: { requiresAuth: true } },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router