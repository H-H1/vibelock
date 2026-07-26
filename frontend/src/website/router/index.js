import { createRouter, createWebHistory } from 'vue-router'
import Index from '../views/Index.vue'
import Product from '../views/Product.vue'
import Pricing from '../views/Pricing.vue'
import About from '../views/About.vue'

const routes = [
  {
    path: '/',
    name: 'Index',
    component: Index,
    meta: { title: 'VibeLock · AI 开发者的商业化操作系统' }
  },
  {
    path: '/product',
    name: 'Product',
    component: Product,
    meta: { title: 'VibeLock 产品 · 从代码到收入的完整链路' }
  },
  {
    path: '/pricing',
    name: 'Pricing',
    component: Pricing,
    meta: { title: 'VibeLock 定价 · ¥99 解锁商家身份 + 授权额度续费' }
  },
  {
    path: '/about',
    name: 'About',
    component: About,
    meta: { title: '关于 VibeLock · 我们是产品的第一批用户' }
  }
]

const router = createRouter({
  history: createWebHistory('/'),
  routes,
  scrollBehavior(to, from, savedPosition) {
    if (to.hash) {
      return { el: to.hash, behavior: 'smooth' }
    }
    if (savedPosition) {
      return savedPosition
    }
    return { top: 0 }
  }
})

router.afterEach((to) => {
  document.title = to.meta.title || 'VibeLock'
})

export default router