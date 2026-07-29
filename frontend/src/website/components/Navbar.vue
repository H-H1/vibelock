<template>
  <nav class="nav" :class="{ scrolled: isScrolled, 'nav-open': isMenuOpen }">
    <div class="nav-inner">
      <a class="nav-logo" href="javascript:void(0)" @click.prevent="goTop">
        <span class="logo-icon">V</span>
        <span>Vibe<span class="accent">Lock</span></span>
      </a>
      <div class="nav-links">
        <a href="javascript:void(0)" :class="{ active: activePage === 'index' }" @click.prevent="navigateTo('/pages/index/index')">首页</a>
        <a href="javascript:void(0)" :class="{ active: activePage === 'product' }" @click.prevent="navigateTo('/pages/product/index')">产品</a>
        <a href="javascript:void(0)" :class="{ active: activePage === 'pricing' }" @click.prevent="navigateTo('/pages/pricing/index')">定价</a>
        <a href="javascript:void(0)" :class="{ active: activePage === 'about' }" @click.prevent="navigateTo('/pages/about/index')">关于</a>
        <a href="javascript:void(0)" :class="{ active: activePage === 'marketplace' }" @click.prevent="goMarketplace">商城</a>
        <a href="javascript:void(0)" class="nav-placeholder" title="社区模块开发中" @click.prevent="toastBuilding">社区</a>
      </div>
      <div class="nav-actions">
        <ThemeSwitcher />
        <span v-if="isLoggedIn" class="btn btn-primary" title="进入商城" @click="goMarketplace">进入商城</span>
        <span v-else class="btn btn-primary" title="登录后进入商城" @click="goLogin">登录 / 进入商城</span>
        <a class="btn btn-amber btn-lg" href="#beta" @click.prevent="scrollToBeta">加入内测</a>
      </div>
      <button class="nav-burger" aria-label="菜单" @click="isMenuOpen = !isMenuOpen">☰</button>
    </div>
  </nav>

  <!-- 官网页面底部快捷导航（使用统一组件） -->
  <MobileTabbar />
</template>

<script setup>
import { ref, onMounted, onUnmounted, computed } from 'vue'
import ThemeSwitcher from '@/components/ThemeSwitcher.vue'
import MobileTabbar from '@/components/MobileTabbar.vue'

const isScrolled = ref(false)
const isMenuOpen = ref(false)
const isLoggedIn = ref(false)

// 根据当前路径判断哪个导航项为 active
const activePage = computed(() => {
  const path = window.location.pathname.replace(/\/+$/, '') // 去掉末尾斜杠
  if (path.includes('/pages/product')) return 'product'
  if (path.includes('/pages/pricing')) return 'pricing'
  if (path.includes('/pages/about')) return 'about'
  if (path.includes('/pages/marketplace')) return 'marketplace'
  return 'index'
})

function refreshLoginState() {
  // 优先读 uni-app storage，回退到 localStorage（H5 浏览器环境）
  let token = ''
  if (typeof uni !== 'undefined' && uni.getStorageSync) {
    token = uni.getStorageSync('token')
  }
  if (!token && typeof localStorage !== 'undefined') {
    token = localStorage.getItem('token') || ''
  }
  isLoggedIn.value = !!token
}

function onScroll() {
  isScrolled.value = window.scrollY > 24
}

function goTop() {
  isMenuOpen.value = false
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function navigateTo(url) {
  isMenuOpen.value = false
  if (typeof uni !== 'undefined' && uni.navigateTo) {
    // tabBar 页面必须用 switchTab
    if (url.includes('/pages/index/index') || url.includes('/pages/marketplace/index') || url.includes('/pages/courses/index') || url.includes('/pages/my/index')) {
      uni.switchTab({ url })
    } else {
      uni.navigateTo({ url })
    }
  } else {
    window.location.href = url
  }
}

function scrollToBeta() {
  isMenuOpen.value = false
  document.getElementById('beta')?.scrollIntoView({ behavior: 'smooth' })
}

// 进入商城：已登录直接进，未登录跳登录页（登录后回跳商城）
function goMarketplace() {
  isMenuOpen.value = false
  refreshLoginState()
  if (isLoggedIn.value) {
    if (typeof uni !== 'undefined' && uni.switchTab) {
      uni.switchTab({ url: '/pages/marketplace/index' })
    } else {
      window.location.href = '/pages/marketplace/index'
    }
  } else {
    // 未登录：跳登录页，带 redirect 参数回跳商城
    if (typeof uni !== 'undefined' && uni.navigateTo) {
      uni.navigateTo({
        url: '/pages/auth/login?redirect=' + encodeURIComponent('/pages/marketplace/index')
      })
    } else {
      window.location.href = '/pages/auth/login?redirect=' + encodeURIComponent('/pages/marketplace/index')
    }
  }
}

function goLogin() {
  isMenuOpen.value = false
  // 兼容 uni-app 与浏览器环境
  if (typeof uni !== 'undefined' && uni.navigateTo) {
    uni.navigateTo({
      url: '/pages/auth/login?redirect=' + encodeURIComponent('/pages/marketplace/index')
    })
  } else {
    window.location.href = '/pages/auth/login?redirect=' + encodeURIComponent('/pages/marketplace/index')
  }
}

function toastBuilding() {
  isMenuOpen.value = false
  if (typeof uni !== 'undefined' && uni.showToast) {
    uni.showToast({ title: '页面建设中', icon: 'none' })
  }
}

onMounted(() => {
  window.addEventListener('scroll', onScroll, { passive: true })
  // 初始化登录态：storage 有 token 视为已登录
  refreshLoginState()
  // 监听 storage 变化（其他标签页登录/登出时同步状态）
  window.addEventListener('storage', refreshLoginState)
})

onUnmounted(() => {
  window.removeEventListener('scroll', onScroll)
  window.removeEventListener('storage', refreshLoginState)
})
</script>

<style scoped>
</style>
