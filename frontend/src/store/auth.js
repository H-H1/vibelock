// 认证状态管理（Pinia）
// JWT token 双重持久化：uni.storage + localStorage（H5 端保证跨标签页不丢失）
import { defineStore } from 'pinia'
import { loginByCode, getMe, logout as apiLogout } from '@/api/auth'
import { getProductStats } from '@/api/product'

// 获取 token：优先 uni.storage，H5 回退 localStorage
function getStoredToken() {
  let t = ''
  try { t = uni.getStorageSync('token') || '' } catch (e) { /* ignore */ }
  // #ifdef H5
  if (!t && typeof localStorage !== 'undefined') {
    t = localStorage.getItem('vibelock_token') || ''
  }
  // #endif
  return t
}

// 获取 user 对象
function getStoredUser() {
  try {
    const u = uni.getStorageSync('user')
    if (u && typeof u === 'object') return u
  } catch (e) { /* ignore */ }
  // #ifdef H5
  if (typeof localStorage !== 'undefined') {
    try {
      const raw = localStorage.getItem('vibelock_user')
      if (raw) return JSON.parse(raw)
    } catch (e) { /* ignore */ }
  }
  // #endif
  return null
}

// 持久化写入：同时写 uni.storage 和 localStorage（H5）
function persistToken(token) {
  try { uni.setStorageSync('token', token) } catch (e) { /* ignore */ }
  // #ifdef H5
  if (typeof localStorage !== 'undefined') {
    localStorage.setItem('vibelock_token', token)
  }
  // #endif
}

function persistUser(user) {
  try { uni.setStorageSync('user', user) } catch (e) { /* ignore */ }
  // #ifdef H5
  if (typeof localStorage !== 'undefined') {
    localStorage.setItem('vibelock_user', JSON.stringify(user))
  }
  // #endif
}

function removePersistedAuth() {
  try { uni.removeStorageSync('token') } catch (e) { /* ignore */ }
  try { uni.removeStorageSync('user') } catch (e) { /* ignore */ }
  // #ifdef H5
  if (typeof localStorage !== 'undefined') {
    localStorage.removeItem('vibelock_token')
    localStorage.removeItem('vibelock_user')
  }
  // #endif
}

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: getStoredToken(),
    user: getStoredUser(),
    // 登录时自动拉取的商品状态统计缓存 { total, draft, pending, published }
    productStats: { total: 0, draft: 0, pending: 0, published: 0 }
  }),

  getters: {
    isLoggedIn: (state) => !!state.token
  },

  actions: {
    // 邮箱验证码登录
    async login(email, code) {
      const res = await loginByCode({ email, code })
      this.setAuth(res.data.token, res.data.user)
      this.fetchProductStats()
      return res
    },

    // 拉取当前用户信息（启动后恢复登录态 / 验证 JWT 是否仍有效）
    // 仅在 JWT 明确过期（401）时清除登录态；网络错误不注销
    async fetchMe() {
      if (!this.token) return null
      try {
        const res = await getMe()
        this.user = res.data.user
        persistUser(this.user)
        this.fetchProductStats()
        return this.user
      } catch (e) {
        // 401: JWT 过期 / 失效，清除登录态
        if (e && (e.code === 401 || (e.data && e.data.code === 401))) {
          this.clearAuth()
        }
        // 网络异常等不清理 token，保留登录态
        return null
      }
    },

    // 拉取商品状态统计并缓存
    async fetchProductStats() {
      if (!this.token) return
      try {
        const res = await getProductStats()
        this.productStats = res.data
      } catch (_) {
        // 统计查询失败不影响主流程
      }
    },

    // 退出登录
    async logout() {
      try {
        await apiLogout()
      } finally {
        this.clearAuth()
      }
    },

    setAuth(token, user) {
      this.token = token
      this.user = user
      persistToken(token)
      persistUser(user)
    },

    clearAuth() {
      this.token = ''
      this.user = null
      removePersistedAuth()
    }
  }
})
