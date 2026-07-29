<template>
  <view class="page">
    <!-- 主题切换 -->
    <ThemeFab :top="24" />

    <view class="header">
      <text class="title">课程中心</text>
      <text class="subtitle">软件商业化实战课程即将上线，敬请期待</text>
    </view>

    <!-- 快捷入口 -->
    <view class="entries">
      <view class="entry-card" @tap="goMarketplace">
        <view class="entry-icon">🛒</view>
        <view class="entry-body">
          <text class="entry-title">逛商城</text>
          <text class="entry-desc">发现好用的开发者工具</text>
        </view>
        <text class="entry-arrow">›</text>
      </view>

      <view class="entry-card" @tap="goOrders">
        <view class="entry-icon">📦</view>
        <view class="entry-body">
          <text class="entry-title">我的订单</text>
          <text class="entry-desc">查看订单与授权码</text>
        </view>
        <text class="entry-arrow">›</text>
      </view>

      <view class="entry-card" @tap="goHome">
        <view class="entry-icon">⌂</view>
        <view class="entry-body">
          <text class="entry-title">返回首页</text>
          <text class="entry-desc">了解 VibeLock 平台</text>
        </view>
        <text class="entry-arrow">›</text>
      </view>
    </view>

    <!-- 课程预告 -->
    <view class="preview-card">
      <text class="preview-eyebrow">// 即将上线</text>
      <text class="preview-title">从代码到现金：开发者商业化实战</text>
      <text class="preview-desc">10 节课讲透：定价策略、加密授权、私域分发、长期变现。内测用户免费。</text>
      <button class="preview-btn" @tap="toastBuilding">预约课程</button>
    </view>
    <MarketplaceSidebar />
  </view>
</template>

<script setup>
import { useAuthStore } from '@/store/auth'
import ThemeFab from '@/components/ThemeFab.vue'
import MarketplaceSidebar from '@/components/MarketplaceSidebar.vue'

const authStore = useAuthStore()

function goMarketplace() {
  if (!authStore.isLoggedIn) {
    uni.navigateTo({
      url: '/pages/auth/login?redirect=' + encodeURIComponent('/pages/marketplace/index')
    })
    return
  }
  uni.switchTab({ url: '/pages/marketplace/index' })
}

function goOrders() {
  if (!authStore.isLoggedIn) {
    uni.navigateTo({
      url: '/pages/auth/login?redirect=' + encodeURIComponent('/pages/my/orders')
    })
    return
  }
  uni.navigateTo({ url: '/pages/my/orders' })
}

function goHome() {
  uni.switchTab({ url: '/pages/index/index' })
}

function toastBuilding() {
  uni.showToast({ title: '课程预约功能开发中', icon: 'none' })
}
</script>

<style scoped>
.page {
  min-height: 100vh;
  background: var(--bg-0);
  padding: 40rpx 24rpx 180rpx;
}

/* H5 端为左侧边栏腾出空间 */
/* #ifdef H5 */
@media (min-width: 481px) {
  .page {
    padding-left: 260rpx;
    transition: padding-left 0.25s ease;
  }
  /* 侧边栏收起时减小留白 */
  .mp-sidebar-collapsed .page {
    padding-left: 96rpx;
  }
}
/* #endif */

.header {
  text-align: center;
  margin-bottom: 48rpx;
  padding-top: 40rpx;
}

.title {
  display: block;
  font-size: 44rpx;
  font-weight: 700;
  color: var(--text-0);
  margin-bottom: 16rpx;
}

.subtitle {
  display: block;
  font-size: 26rpx;
  color: var(--text-2);
}

/* 快捷入口 */
.entries {
  display: flex;
  flex-direction: column;
  gap: 20rpx;
  margin-bottom: 56rpx;
}

.entry-card {
  display: flex;
  align-items: center;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 20rpx;
  padding: 32rpx 28rpx;
}

.entry-icon {
  width: 88rpx;
  height: 88rpx;
  border-radius: 20rpx;
  background: var(--accent-soft);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 44rpx;
  margin-right: 24rpx;
  flex-shrink: 0;
}

.entry-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.entry-title {
  font-size: 30rpx;
  font-weight: 600;
  color: var(--text-0);
  margin-bottom: 6rpx;
}

.entry-desc {
  font-size: 24rpx;
  color: var(--text-2);
}

.entry-arrow {
  font-size: 40rpx;
  color: var(--text-2);
  flex-shrink: 0;
}

/* 预告卡片 */
.preview-card {
  background: linear-gradient(135deg, var(--bg-1), var(--accent-soft));
  border: 1rpx solid var(--border);
  border-radius: 24rpx;
  padding: 48rpx 36rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.preview-eyebrow {
  font-size: 22rpx;
  color: var(--accent);
  letter-spacing: 2rpx;
  margin-bottom: 20rpx;
}

.preview-title {
  font-size: 34rpx;
  font-weight: 700;
  color: var(--text-0);
  margin-bottom: 16rpx;
  line-height: 1.4;
}

.preview-desc {
  font-size: 26rpx;
  color: var(--text-1);
  line-height: 1.6;
  margin-bottom: 36rpx;
}

.preview-btn {
  height: 80rpx;
  line-height: 80rpx;
  padding: 0 64rpx;
  background: var(--accent);
  border-radius: 16rpx;
  color: #050810;
  font-size: 28rpx;
  font-weight: 600;
}

.preview-btn::after {
  border: none;
}
</style>
