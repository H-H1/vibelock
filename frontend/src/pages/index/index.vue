<template>
  <view class="page">
    <!-- Hero 区 -->
    <view class="hero">
      <text class="hero-badge">软件版权保护平台</text>
      <text class="hero-title">用代码守护<text class="accent">创意</text>的价值</text>
      <text class="hero-subtitle">VibeLock 为独立开发者提供授权管理、代码混淆与分发变现的一站式解决方案</text>
      <view class="hero-actions">
        <button v-if="!authStore.isLoggedIn" class="btn-primary" @tap="goLogin">免费开始</button>
        <button class="btn-ghost" @tap="goMarketplace">逛逛商城</button>
      </view>
    </view>

    <!-- 特性卡片 -->
    <view class="features">
      <view v-for="f in features" :key="f.title" class="feature-card">
        <text class="feature-icon">{{ f.icon }}</text>
        <text class="feature-title">{{ f.title }}</text>
        <text class="feature-desc">{{ f.desc }}</text>
      </view>
    </view>
  </view>
</template>

<script setup>
import { useAuthStore } from '@/store/auth'

const authStore = useAuthStore()

const features = [
  { icon: '🔐', title: '授权管理', desc: '设备绑定、到期提醒、续费核销全生命周期管理' },
  { icon: '🛡️', title: '代码混淆', desc: '一键加固你的软件，抵御逆向与破解' },
  { icon: '🛒', title: '开发者商城', desc: '上架你的软件，直达用户，平台担保交易' },
  { icon: '📚', title: '课程中心', desc: '从零学习软件商业化与版权保护实战' }
]

function goLogin() {
  uni.navigateTo({ url: '/pages/auth/login' })
}

function goMarketplace() {
  uni.switchTab({ url: '/pages/marketplace/index' })
}
</script>

<style scoped>
.page {
  min-height: 100vh;
  background: var(--bg-0);
  padding: 48rpx 32rpx;
}

.hero {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  padding: 64rpx 0;
}

.hero-badge {
  font-size: 22rpx;
  color: var(--accent);
  background: var(--accent-soft);
  border: 1rpx solid var(--accent);
  border-radius: 999rpx;
  padding: 8rpx 28rpx;
  margin-bottom: 40rpx;
}

.hero-title {
  font-size: 64rpx;
  font-weight: 700;
  color: var(--text-0);
  line-height: 1.3;
  margin-bottom: 24rpx;
}

.accent {
  color: var(--accent);
}

.hero-subtitle {
  font-size: 28rpx;
  color: var(--text-1);
  line-height: 1.6;
  margin-bottom: 56rpx;
  max-width: 600rpx;
}

.hero-actions {
  display: flex;
  gap: 24rpx;
}

.btn-primary {
  height: 88rpx;
  line-height: 88rpx;
  padding: 0 56rpx;
  background: var(--accent);
  border-radius: 16rpx;
  color: #050810;
  font-size: 28rpx;
  font-weight: 600;
}

.btn-primary::after {
  border: none;
}

.btn-ghost {
  height: 88rpx;
  line-height: 88rpx;
  padding: 0 56rpx;
  background: transparent;
  border: 1rpx solid var(--border);
  border-radius: 16rpx;
  color: var(--text-0);
  font-size: 28rpx;
}

.btn-ghost::after {
  border: none;
}

.features {
  display: flex;
  flex-direction: column;
  gap: 24rpx;
}

.feature-card {
  display: flex;
  flex-direction: column;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 24rpx;
  padding: 40rpx 32rpx;
}

.feature-icon {
  font-size: 48rpx;
  margin-bottom: 20rpx;
}

.feature-title {
  font-size: 32rpx;
  font-weight: 700;
  color: var(--text-0);
  margin-bottom: 12rpx;
}

.feature-desc {
  font-size: 26rpx;
  color: var(--text-1);
  line-height: 1.6;
}
</style>
