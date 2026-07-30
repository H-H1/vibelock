<template>
  <aside class="mp-sidebar" :class="{ collapsed }">
    <!-- 品牌 Logo -->
    <view class="sidebar-logo" @tap="goHome">
      <text class="logo-icon">V</text>
      <text v-if="!collapsed" class="logo-text">Vibe<text class="accent">Lock</text></text>
    </view>

    <!-- 展开/收起切换条（悬浮在侧边栏右侧边缘） -->
    <view class="collapse-toggle" :title="collapsed ? '展开侧边栏' : '收起侧边栏'" @tap.stop="toggleCollapse">
      <text class="collapse-arrow">{{ collapsed ? '▶' : '◀' }}</text>
    </view>

    <!-- 主导航 -->
    <view class="sidebar-group">
      <text v-if="!collapsed" class="group-title">// 主导航</text>
      <view
        v-for="item in mainNav"
        :key="item.key"
        class="nav-item"
        :class="{ active: current === item.key }"
        :title="item.label"
        @tap="go(item)"
      >
        <text class="nav-icon">{{ item.icon }}</text>
        <text v-if="!collapsed" class="nav-text">{{ item.label }}</text>
        <view v-if="!collapsed && current === item.key" class="nav-active-dot"></view>
      </view>
    </view>

    <!-- 我的中心（仅登录后显示） -->
    <view v-if="isLoggedIn" class="sidebar-group">
      <text v-if="!collapsed" class="group-title">// 我的中心</text>
      <view
        v-for="item in userNav"
        :key="item.key"
        class="nav-item"
        :class="{ active: current === item.key }"
        :title="item.label"
        @tap="go(item)"
      >
        <text class="nav-icon">{{ item.icon }}</text>
        <text v-if="!collapsed" class="nav-text">{{ item.label }}</text>
        <view v-if="!collapsed && current === item.key" class="nav-active-dot"></view>
      </view>
    </view>

    <!-- 管理员后台（仅管理员可见） -->
    <view v-if="isAdmin" class="sidebar-group">
      <text v-if="!collapsed" class="group-title">// 管理员</text>
      <view
        v-for="item in adminNav"
        :key="item.key"
        class="nav-item"
        :class="{ active: current === item.key }"
        :title="item.label"
        @tap="go(item)"
      >
        <text class="nav-icon">{{ item.icon }}</text>
        <text v-if="!collapsed" class="nav-text">{{ item.label }}</text>
        <view v-if="!collapsed && current === item.key" class="nav-active-dot"></view>
      </view>
    </view>

    <!-- 底部：用户信息 / 登录入口 -->
    <view class="sidebar-footer">
      <view v-if="isLoggedIn" class="user-mini">
        <view class="user-avatar">{{ avatarInitial }}</view>
        <view v-if="!collapsed" class="user-meta">
          <text class="user-name">{{ nickname }}</text>
          <text class="user-action" @tap="handleLogout">退出登录</text>
        </view>
      </view>
      <view v-else class="login-btn" :title="collapsed ? '登录 / 注册' : ''" @tap="goLogin()">
        <text v-if="collapsed" class="login-btn-icon">➜</text>
        <text v-else class="login-btn-text">登录 / 注册</text>
      </view>
    </view>
  </aside>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useAuthStore } from '@/store/auth'

const authStore = useAuthStore()

const isLoggedIn = computed(() => authStore.isLoggedIn)
const isAdmin = computed(() => !!(authStore.user?.is_admin))
const nickname = computed(() => authStore.user?.profile?.nickname || authStore.user?.username || '用户')
const avatarInitial = computed(() => {
  const name = authStore.user?.profile?.nickname || authStore.user?.username || ''
  return name ? name.charAt(0).toUpperCase() : '?'
})

// ============ 展开 / 收起 ============
// 状态持久化到 storage，跨页面保持一致
const STORAGE_KEY = 'mpSidebarCollapsed'
const BODY_CLASS = 'mp-sidebar-collapsed'

const collapsed = ref(false)
try {
  collapsed.value = uni.getStorageSync(STORAGE_KEY) === '1'
} catch (e) { /* 忽略 */ }

// 联动 body class：让各页面的 .page padding-left 跟着侧边栏宽度变化
function syncBodyClass() {
  if (typeof document === 'undefined') return
  document.body.classList.toggle(BODY_CLASS, collapsed.value)
  document.documentElement.classList.toggle(BODY_CLASS, collapsed.value)
}

watch(collapsed, syncBodyClass)
onMounted(syncBodyClass)

function toggleCollapse() {
  collapsed.value = !collapsed.value
  try {
    uni.setStorageSync(STORAGE_KEY, collapsed.value ? '1' : '0')
  } catch (e) { /* 忽略 */ }
}

// 当前高亮项：按路径匹配
const current = computed(() => {
  if (typeof window === 'undefined') return ''
  const path = window.location.pathname
  if (path.includes('/pages/marketplace')) return 'marketplace'
  if (path.includes('/pages/courses')) return 'courses'
  if (path.includes('/pages/admin/review')) return 'admin-review'
  if (path.includes('/pages/my/orders')) return 'orders'
  if (path.includes('/pages/my/products')) return 'products'
  if (path.includes('/pages/my/product-edit')) return 'product-edit'
  if (path.includes('/pages/my')) return 'my'
  if (path.includes('/pages/index')) return 'index'
  return ''
})

const mainNav = [
  { key: 'index', label: '首页', icon: '⌂', path: '/pages/index/index', isTab: true },
  { key: 'marketplace', label: '商城', icon: '🛒', path: '/pages/marketplace/index', isTab: true, needAuth: true },
  { key: 'courses', label: '课程', icon: '📚', path: '/pages/courses/index', isTab: true },
  { key: 'my', label: '我的', icon: '👤', path: '/pages/my/index', isTab: true, needAuth: true }
]

const userNav = [
  { key: 'orders', label: '我的订单', icon: '📦', path: '/pages/my/orders', isTab: false },
  { key: 'products', label: '我发布的商品', icon: '🏷️', path: '/pages/my/products', isTab: false },
  { key: 'product-edit', label: '发布新商品', icon: '➕', path: '/pages/my/product-edit', isTab: false }
]

const adminNav = [
  { key: 'admin-review', label: '商品审核', icon: '🛡️', path: '/pages/admin/review', isTab: false }
]

function go(item) {
  // 商城与"我的"需要登录
  if (item.needAuth && !isLoggedIn.value) {
    goLogin(item.path)
    return
  }
  if (typeof uni !== 'undefined' && uni.navigateTo) {
    if (item.isTab) {
      uni.switchTab({ url: item.path })
    } else {
      uni.navigateTo({ url: item.path })
    }
  } else if (typeof window !== 'undefined') {
    window.location.href = item.path
  }
}

function goHome() {
  if (typeof uni !== 'undefined' && uni.switchTab) {
    uni.switchTab({ url: '/pages/index/index' })
  } else if (typeof window !== 'undefined') {
    window.location.href = '/pages/index/index'
  }
}

function goLogin(redirect) {
  const target = redirect || '/pages/marketplace/index'
  const url = '/pages/auth/login?redirect=' + encodeURIComponent(target)
  if (typeof uni !== 'undefined' && uni.navigateTo) {
    uni.navigateTo({ url })
  } else if (typeof window !== 'undefined') {
    window.location.href = url
  }
}

async function handleLogout() {
  try {
    await authStore.logout()
    if (typeof uni !== 'undefined' && uni.showToast) {
      uni.showToast({ title: '已退出登录', icon: 'none' })
    }
  } catch (e) {
    // 静默失败
  }
}
</script>

<style scoped>
.mp-sidebar {
  position: fixed;
  top: 0;
  left: 0;
  bottom: 0;
  width: 260rpx;
  z-index: 100;
  display: flex;
  flex-direction: column;
  background: var(--glass);
  backdrop-filter: blur(24px);
  -webkit-backdrop-filter: blur(24px);
  border-right: 1rpx solid var(--border);
  padding: 32rpx 0 24rpx;
  box-shadow: 4rpx 0 32rpx rgba(0, 0, 0, 0.25);
  transition: width 0.25s ease;
  overflow: hidden;
}

/* 收起状态：仅显示图标 */
.mp-sidebar.collapsed {
  width: 96rpx;
}

/* ============ Logo + 收起按钮 ============ */
.sidebar-logo {
  position: relative;
  display: flex;
  align-items: center;
  gap: 12rpx;
  padding: 0 28rpx 32rpx;
  cursor: pointer;
  border-bottom: 1rpx solid var(--border);
  margin-bottom: 24rpx;
}

.collapsed .sidebar-logo {
  padding: 0 0 32rpx;
  justify-content: center;
}

.logo-icon {
  width: 48rpx;
  height: 48rpx;
  line-height: 48rpx;
  text-align: center;
  background: var(--accent);
  color: #050810;
  font-size: 32rpx;
  font-weight: 800;
  border-radius: 12rpx;
  box-shadow: 0 0 20rpx rgba(0, 255, 136, 0.35);
  flex-shrink: 0;
}

.logo-text {
  font-size: 28rpx;
  font-weight: 800;
  color: var(--text-0);
  letter-spacing: -1rpx;
  white-space: nowrap;
}

.accent {
  color: var(--accent);
}

/* 展开/收起切换条 — 悬浮在侧边栏右侧边缘，始终可见 */
.collapse-toggle {
  position: absolute;
  right: 0;
  top: 50%;
  transform: translateY(-50%);
  width: 32rpx;
  height: 80rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-2);
  border: 1rpx solid var(--border);
  border-right: none;
  border-radius: 10rpx 0 0 10rpx;
  cursor: pointer;
  z-index: 101;
  transition: background 0.2s, border-color 0.2s;
  box-shadow: -2rpx 0 12rpx rgba(0, 0, 0, 0.15);
}

.collapse-toggle:hover {
  background: var(--accent-soft);
  border-color: var(--accent);
}

.collapse-arrow {
  font-size: 18rpx;
  color: var(--text-1);
  line-height: 1;
}

.collapse-toggle:hover .collapse-arrow {
  color: var(--accent);
}

/* ============ 分组 ============ */
.sidebar-group {
  padding: 0 16rpx 24rpx;
}

.collapsed .sidebar-group {
  padding: 0 12rpx 24rpx;
}

.group-title {
  display: block;
  font-size: 18rpx;
  color: var(--accent);
  letter-spacing: 1rpx;
  padding: 0 16rpx 12rpx;
  font-family: 'SF Mono', 'Menlo', monospace;
  white-space: nowrap;
  opacity: 0.75;
}

/* ============ 导航项 ============ */
.nav-item {
  position: relative;
  display: flex;
  align-items: center;
  gap: 14rpx;
  padding: 16rpx 16rpx;
  margin-bottom: 4rpx;
  border-radius: 12rpx;
  cursor: pointer;
  transition: background 0.2s, color 0.2s;
}

.collapsed .nav-item {
  justify-content: center;
  padding: 16rpx 0;
  gap: 0;
}

.nav-item:hover {
  background: var(--bg-2);
}

.nav-item.active {
  background: var(--accent-soft);
  color: var(--accent);
}

.nav-item.active::before {
  content: '';
  position: absolute;
  left: 0;
  top: 50%;
  transform: translateY(-50%);
  width: 4rpx;
  height: 32rpx;
  background: var(--accent);
  border-radius: 0 4rpx 4rpx 0;
  box-shadow: 0 0 12rpx var(--accent);
}

.nav-icon {
  font-size: 28rpx;
  line-height: 1;
  width: 36rpx;
  text-align: center;
  flex-shrink: 0;
}

.nav-text {
  font-size: 24rpx;
  color: var(--text-1);
  flex: 1;
  white-space: nowrap;
  overflow: hidden;
}

.nav-item.active .nav-text {
  color: var(--accent);
  font-weight: 600;
}

.nav-active-dot {
  width: 8rpx;
  height: 8rpx;
  border-radius: 50%;
  background: var(--accent);
  box-shadow: 0 0 8rpx var(--accent);
}

/* ============ 底部 ============ */
.sidebar-footer {
  margin-top: auto;
  padding: 24rpx 16rpx 0;
  border-top: 1rpx solid var(--border);
}

.collapsed .sidebar-footer {
  padding: 24rpx 12rpx 0;
}

.user-mini {
  display: flex;
  align-items: center;
  gap: 12rpx;
  padding: 12rpx;
  border-radius: 12rpx;
  background: var(--bg-1);
}

.collapsed .user-mini {
  justify-content: center;
  padding: 8rpx;
}

.user-avatar {
  width: 56rpx;
  height: 56rpx;
  line-height: 56rpx;
  text-align: center;
  border-radius: 50%;
  background: var(--accent-soft);
  border: 1rpx solid var(--accent);
  color: var(--accent);
  font-size: 26rpx;
  font-weight: 700;
  flex-shrink: 0;
}

.user-meta {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4rpx;
}

.user-name {
  font-size: 22rpx;
  color: var(--text-0);
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.user-action {
  font-size: 18rpx;
  color: var(--text-2);
  cursor: pointer;
}

.user-action:active {
  color: var(--danger);
}

.login-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 64rpx;
  background: var(--accent);
  border-radius: 12rpx;
  cursor: pointer;
  box-shadow: 0 0 16rpx rgba(0, 255, 136, 0.25);
}

.login-btn-text {
  font-size: 22rpx;
  font-weight: 700;
  color: #050810;
  white-space: nowrap;
}

.login-btn-icon {
  font-size: 28rpx;
  font-weight: 700;
  color: #050810;
}

/* ============ 响应式：窄屏隐藏，避免遮挡内容 ============ */
@media (max-width: 480px) {
  .mp-sidebar {
    display: none;
  }
}
</style>
