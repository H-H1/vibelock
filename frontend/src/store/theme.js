// 主题状态管理（Pinia）
// 三种模式：dark（高级黑）/ light（高级白）/ system（跟随系统）
import { defineStore } from 'pinia'

export const useThemeStore = defineStore('theme', {
  state: () => ({
    // 主题模式：dark / light / system
    mode: uni.getStorageSync('themeMode') || 'dark',
    // 实际生效的主题（system 模式下根据系统偏好解析为 dark 或 light）
    effective: 'dark',
    // MutationObserver 实例引用（避免重复创建）
    _observer: null,
    _applying: false
  }),

  getters: {
    isDark: (state) => state.effective === 'dark'
  },

  actions: {
    // 初始化主题：解析 system 模式 + 应用到 DOM + 监听系统主题变化
    init() {
      this.resolve()
      this.applyToDocument()
      this.watchSystem()
      this.startObserver()
    },

    // 设置主题模式
    setMode(mode) {
      this.mode = mode
      uni.setStorageSync('themeMode', mode)
      this.resolve()
      this.applyToDocument()
    },

    // 解析实际生效的主题
    resolve() {
      if (this.mode === 'system') {
        this.effective = this.getSystemTheme()
      } else {
        this.effective = this.mode
      }
    },

    // 获取系统主题偏好
    getSystemTheme() {
      if (typeof window !== 'undefined' && window.matchMedia) {
        return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
      }
      return 'dark'
    },

    // 监听系统主题变化（仅 system 模式下生效）
    watchSystem() {
      if (typeof window === 'undefined' || !window.matchMedia) return
      const mql = window.matchMedia('(prefers-color-scheme: dark)')
      const handler = (e) => {
        if (this.mode === 'system') {
          this.effective = e.matches ? 'dark' : 'light'
          this.applyToDocument()
        }
      }
      if (mql.addEventListener) {
        mql.addEventListener('change', handler)
      } else if (mql.addListener) {
        mql.addListener(handler)
      }
    },

    // 启动 MutationObserver 持续监听 DOM 变化
    // uni-app 页面切换会重建 uni-page-body，导致 data-theme 属性丢失
    // Observer 会在 DOM 变化时自动重新应用主题
    startObserver() {
      if (typeof document === 'undefined' || this._observer) return
      this._observer = new MutationObserver(() => {
        // 避免循环触发
        if (this._applying) return
        this.applyToDocument()
      })
      this._observer.observe(document.body, {
        childList: true,
        subtree: true,
        attributes: true,
        attributeFilter: ['data-theme']
      })
    },

    // 将主题应用到所有相关 DOM 元素
    applyToDocument() {
      if (typeof document === 'undefined') return
      this._applying = true

      const apply = () => {
        // 1. documentElement（<html>）
        document.documentElement.setAttribute('data-theme', this.effective)
        // 2. body
        document.body.setAttribute('data-theme', this.effective)
        // 3. 所有 uni-page-body（uni-app H5 page 选择器对应的元素）
        const pageEls = document.querySelectorAll('uni-page-body')
        pageEls.forEach(el => el.setAttribute('data-theme', this.effective))
        // 4. 所有 uni-page（外层容器）
        const uniPages = document.querySelectorAll('uni-page')
        uniPages.forEach(el => el.setAttribute('data-theme', this.effective))
      }

      apply()
      // 延迟再执行一次：uni-app 页面切换动画期间元素可能还未就绪
      setTimeout(() => {
        apply()
        this._applying = false
      }, 50)
    }
  }
})
