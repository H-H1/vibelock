<template>
  <view class="page">
    <!-- 主题切换 -->
    <ThemeFab :top="24" />

    <!-- 已登录：用户信息卡片 -->
    <template v-if="authStore.isLoggedIn && authStore.user">
      <view class="user-card">
        <view class="avatar">
          <text class="avatar-text">{{ avatarInitial }}</text>
        </view>
        <view class="user-info">
          <text class="nickname">{{ authStore.user.profile?.nickname || authStore.user.username }}</text>
          <text class="uuid">ID: {{ authStore.user.uuid }}</text>
          <text v-if="authStore.user.email" class="email">{{ authStore.user.email }}</text>
        </view>
      </view>

      <!-- 快捷入口 -->
      <view class="quick-grid">
        <view class="quick-item" @tap="goMarketplace">
          <text class="quick-icon">🛒</text>
          <text class="quick-text">逛商城</text>
        </view>
        <view class="quick-item" @tap="goOrders">
          <text class="quick-icon">📦</text>
          <text class="quick-text">我的订单</text>
        </view>
        <view class="quick-item" @tap="goMyProducts">
          <text class="quick-icon">🏷️</text>
          <text class="quick-text">我的商品</text>
        </view>
        <view class="quick-item" @tap="goHome">
          <text class="quick-icon">⌂</text>
          <text class="quick-text">回首页</text>
        </view>
      </view>

      <view class="menu-list">
        <view class="menu-item" @tap="goOrders">
          <text class="menu-text">我的订单</text>
          <text class="menu-arrow">›</text>
        </view>
        <view class="menu-item" @tap="goMyProducts">
          <text class="menu-text">我发布的商品</text>
          <text class="menu-arrow">›</text>
        </view>
        <view class="menu-item" @tap="goMarketplace">
          <text class="menu-text">进入商城</text>
          <text class="menu-arrow">›</text>
        </view>
        <view class="menu-item" @tap="todo">
          <text class="menu-text">我的授权</text>
          <text class="menu-arrow">›</text>
        </view>
        <view class="menu-item" @tap="todo">
          <text class="menu-text">账号设置</text>
          <text class="menu-arrow">›</text>
        </view>
      </view>

      <button class="logout-btn" :disabled="loggingOut" @tap="handleLogout">
        {{ loggingOut ? '退出中…' : '退出登录' }}
      </button>
    </template>

    <!-- 未登录：引导登录 -->
    <view v-else class="guest">
      <view class="guest-logo">
        <text class="guest-logo-text">VibeLock</text>
      </view>
      <text class="guest-tip">登录后可管理你的授权与订单</text>
      <button class="login-btn" @tap="goLogin">登 录 / 注 册</button>

      <!-- 未登录也提供入口 -->
      <view class="guest-entries">
        <view class="guest-entry" @tap="goHome">⌂ 返回首页</view>
        <view class="guest-entry" @tap="goLogin">🛒 逛商城</view>
      </view>
    </view>
    <MarketplaceSidebar />
  </view>
</template>

<script setup>
import { computed, ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { useAuthStore } from '@/store/auth'
import ThemeFab from '@/components/ThemeFab.vue'
import MarketplaceSidebar from '@/components/MarketplaceSidebar.vue'

const authStore = useAuthStore()
const loggingOut = ref(false)

const avatarInitial = computed(() => {
  const name = authStore.user?.profile?.nickname || authStore.user?.username || ''
  return name ? name.charAt(0).toUpperCase() : '?'
})

// 每次进入页面刷新用户信息
onShow(() => {
  if (authStore.isLoggedIn) {
    authStore.fetchMe()
  }
})

async function handleLogout() {
  if (loggingOut.value) return
  loggingOut.value = true
  try {
    await authStore.logout()
    uni.showToast({ title: '已退出登录', icon: 'none' })
  } finally {
    loggingOut.value = false
  }
}

function goLogin() {
  uni.navigateTo({ url: '/pages/auth/login?redirect=' + encodeURIComponent('/pages/my/index') })
}

function goOrders() {
  uni.navigateTo({ url: '/pages/my/orders' })
}

function goMyProducts() {
  uni.navigateTo({ url: '/pages/my/products' })
}

function goMarketplace() {
  uni.switchTab({ url: '/pages/marketplace/index' })
}

function goHome() {
  uni.switchTab({ url: '/pages/index/index' })
}

function todo() {
  uni.showToast({ title: '功能开发中', icon: 'none' })
}
</script>

<style scoped>
.page {
  min-height: 100vh;
  padding: 32rpx 32rpx 140rpx;
  background: var(--bg-0);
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

.user-card {
  display: flex;
  align-items: center;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 24rpx;
  padding: 40rpx 32rpx;
  margin-bottom: 24rpx;
}

.avatar {
  width: 120rpx;
  height: 120rpx;
  border-radius: 50%;
  background: var(--accent-soft);
  border: 2rpx solid var(--accent);
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 28rpx;
  flex-shrink: 0;
}

.avatar-text {
  font-size: 48rpx;
  font-weight: 700;
  color: var(--accent);
}

.user-info {
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.nickname {
  font-size: 36rpx;
  font-weight: 700;
  color: var(--text-0);
  margin-bottom: 8rpx;
}

.uuid {
  font-size: 22rpx;
  color: var(--text-2);
  margin-bottom: 6rpx;
}

.email {
  font-size: 24rpx;
  color: var(--text-1);
}

/* 快捷入口 — 移动端竖排列表，PC 端横向网格 */
.quick-grid {
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 24rpx;
  padding: 12rpx 0;
  margin-bottom: 24rpx;
  overflow: hidden;
}

.quick-item {
  display: flex;
  align-items: center;
  gap: 20rpx;
  padding: 28rpx 32rpx;
  border-bottom: 1rpx solid var(--border);
}

.quick-item:last-child {
  border-bottom: none;
}

.quick-icon {
  font-size: 40rpx;
  width: 52rpx;
  text-align: center;
  flex-shrink: 0;
}

.quick-text {
  flex: 1;
  font-size: 28rpx;
  color: var(--text-0);
}

.menu-list {
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 24rpx;
  margin-bottom: 48rpx;
  overflow: hidden;
}

.menu-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 32rpx;
  border-bottom: 1rpx solid var(--border);
}

.menu-item:last-child {
  border-bottom: none;
}

.menu-text {
  font-size: 28rpx;
  color: var(--text-0);
}

.menu-arrow {
  font-size: 32rpx;
  color: var(--text-2);
}

.logout-btn {
  width: 100%;
  height: 92rpx;
  line-height: 92rpx;
  background: transparent;
  border: 1rpx solid var(--danger);
  border-radius: 16rpx;
  color: var(--danger);
  font-size: 30rpx;
}

.logout-btn[disabled] {
  opacity: 0.6;
}

.logout-btn::after {
  border: none;
}

.guest {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 160rpx;
}

.guest-logo {
  width: 160rpx;
  height: 160rpx;
  border-radius: 32rpx;
  background: var(--accent-soft);
  border: 2rpx solid var(--accent);
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 32rpx;
}

.guest-logo-text {
  font-size: 28rpx;
  font-weight: 700;
  color: var(--accent);
}

.guest-tip {
  font-size: 26rpx;
  color: var(--text-1);
  margin-bottom: 64rpx;
}

.login-btn {
  width: 60%;
  height: 92rpx;
  line-height: 92rpx;
  background: var(--accent);
  border-radius: 16rpx;
  color: #050810;
  font-size: 30rpx;
  font-weight: 600;
  margin-bottom: 48rpx;
}

.login-btn::after {
  border: none;
}

/* 未登录底部入口 */
.guest-entries {
  display: flex;
  gap: 24rpx;
}

.guest-entry {
  padding: 20rpx 32rpx;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 16rpx;
  font-size: 26rpx;
  color: var(--text-1);
}
</style>
