<template>
  <nav class="mobile-tabbar">
    <a
      class="mtab-item"
      :class="{ active: current === 'index' }"
      @click.prevent="go('/pages/index/index', true)"
    >
      <span class="mtab-icon">⌂</span>
      <span class="mtab-text">首页</span>
    </a>
    <a
      class="mtab-item"
      :class="{ active: current === 'marketplace' }"
      @click.prevent="goMarketplace"
    >
      <span class="mtab-icon">🛒</span>
      <span class="mtab-text">商城</span>
    </a>
    <a
      class="mtab-item"
      :class="{ active: current === 'courses' }"
      @click.prevent="go('/pages/courses/index', true)"
    >
      <span class="mtab-icon">📚</span>
      <span class="mtab-text">课程</span>
    </a>
    <a
      class="mtab-item"
      :class="{ active: current === 'my' }"
      @click.prevent="goMy"
    >
      <span class="mtab-icon">👤</span>
      <span class="mtab-text">我的</span>
    </a>
  </nav>
</template>

<script setup>
import { computed } from 'vue'

const current = computed(() => {
  if (typeof window === 'undefined') return ''
  const path = window.location.pathname
  if (path.includes('/pages/marketplace')) return 'marketplace'
  if (path.includes('/pages/courses')) return 'courses'
  if (path.includes('/pages/my')) return 'my'
  if (path.includes('/pages/auth')) return 'my'
  return 'index'
})

function isLoggedIn() {
  if (typeof uni !== 'undefined' && uni.getStorageSync) {
    return !!uni.getStorageSync('token')
  }
  if (typeof localStorage !== 'undefined') {
    return !!localStorage.getItem('token')
  }
  return false
}

function go(url, isTab) {
  if (typeof uni !== 'undefined' && uni.navigateTo) {
    if (isTab) {
      uni.switchTab({ url })
    } else {
      uni.navigateTo({ url })
    }
  } else if (typeof window !== 'undefined') {
    window.location.href = url
  }
}

function goMarketplace() {
  if (isLoggedIn()) {
    go('/pages/marketplace/index', true)
  } else {
    go('/pages/auth/login?redirect=' + encodeURIComponent('/pages/marketplace/index'), false)
  }
}

function goMy() {
  if (isLoggedIn()) {
    go('/pages/my/index', true)
  } else {
    go('/pages/auth/login?redirect=' + encodeURIComponent('/pages/my/index'), false)
  }
}
</script>

<style scoped>
.mobile-tabbar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  z-index: 999;
  display: flex;
  justify-content: space-around;
  background: var(--glass);
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
  border-top: 1rpx solid var(--border);
  padding: 10rpx 0 calc(10rpx + env(safe-area-inset-bottom));
}

.mtab-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4rpx;
  padding: 8rpx 24rpx;
  color: var(--text-2);
  font-size: 22rpx;
  cursor: pointer;
  transition: color 0.2s;
}

.mtab-item.active {
  color: var(--accent);
}

.mtab-icon {
  font-size: 36rpx;
  line-height: 1;
}

.mtab-text {
  font-size: 22rpx;
}
</style>
