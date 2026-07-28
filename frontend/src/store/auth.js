// 认证状态管理（Pinia）
// JWT token 持久化到 uni.storage，每次请求由 request.js 自动附加 Authorization header
import { defineStore } from 'pinia'
import { loginByCode, getMe, logout as apiLogout } from '@/api/auth'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: uni.getStorageSync('token') || '',
    user: uni.getStorageSync('user') || null
  }),

  getters: {
    isLoggedIn: (state) => !!state.token
  },

  actions: {
    // 邮箱验证码登录
    async login(email, code) {
      const res = await loginByCode({ email, code })
      this.setAuth(res.data.token, res.data.user)
      return res
    },

    // 拉取当前用户信息（启动后恢复登录态 / 验证 JWT 是否仍有效）
    async fetchMe() {
      if (!this.token) return null
      try {
        const res = await getMe()
        this.user = res.data.user
        uni.setStorageSync('user', this.user)
        return this.user
      } catch {
        // JWT 失效或过期，清除登录态
        this.clearAuth()
        return null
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
      uni.setStorageSync('token', token)
      uni.setStorageSync('user', user)
    },

    clearAuth() {
      this.token = ''
      this.user = null
      uni.removeStorageSync('token')
      uni.removeStorageSync('user')
    }
  }
})
