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
        <a href="javascript:void(0)" class="nav-placeholder" title="商城模块开发中" @click.prevent="toastBuilding">商城</a>
        <a href="javascript:void(0)" class="nav-placeholder" title="社区模块开发中" @click.prevent="toastBuilding">社区</a>
      </div>
      <div class="nav-actions">
        <span class="btn btn-primary" title="登录后进入商城" @click="goLogin">进入商城 · 即将开放</span>
        <a class="btn btn-amber btn-lg" href="#beta" @click.prevent="scrollToBeta">加入内测</a>
      </div>
      <button class="nav-burger" aria-label="菜单" @click="isMenuOpen = !isMenuOpen">☰</button>
    </div>
  </nav>
</template>

<script setup>
import { ref, onMounted, onUnmounted, computed } from 'vue'

const isScrolled = ref(false)
const isMenuOpen = ref(false)

// 根据当前路径判断哪个导航项为 active
const activePage = computed(() => {
  const path = window.location.pathname.replace(/\/+$/, '') // 去掉末尾斜杠
  if (path.includes('/pages/product')) return 'product'
  if (path.includes('/pages/pricing')) return 'pricing'
  if (path.includes('/pages/about')) return 'about'
  return 'index'
})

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
    if (url.includes('/pages/index/index')) {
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

function goLogin() {
  isMenuOpen.value = false
  // 兼容 uni-app 与浏览器环境
  if (typeof uni !== 'undefined' && uni.navigateTo) {
    uni.navigateTo({ url: '/pages/auth/login' })
  } else {
    window.location.href = '/pages/auth/login'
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
})

onUnmounted(() => {
  window.removeEventListener('scroll', onScroll)
})
</script>
