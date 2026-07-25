// 认证状态管理（Pinia）
import { defineStore } from 'pinia'
import { loginByCode, getMe, logout as apiLogout } from '@/api/auth'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: uni.getStorageSync('token') || '',
    user: null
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

    // 拉取当前用户信息（启动后恢复登录态）
    async fetchMe() {
      if (!this.token) return null
      try {
        const res = await getMe()
        this.user = res.data.user
        return this.user
      } catch {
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
    },

    clearAuth() {
      this.token = ''
      this.user = null
      uni.removeStorageSync('token')
    }
  }
})
