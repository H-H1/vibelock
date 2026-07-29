<template>
  <view class="page">
    <!-- 主题切换 -->
    <ThemeFab :top="24" />

    <!-- 气泡背景 + Orb 光晕 -->
    <BubbleBackground />
    <view class="orb-bg" aria-hidden="true">
      <view class="orb orb-1"></view>
      <view class="orb orb-2"></view>
    </view>

    <view v-if="loading" class="loading">
      <view class="loader"></view>
      <text class="loading-text">加载中…</text>
    </view>

    <template v-else-if="product">
      <!-- 商品封面 -->
      <view class="cover-wrap">
        <image v-if="product.cover_image" class="cover-img" :src="product.cover_image" mode="aspectFill" />
        <view v-else class="cover-placeholder">
          <text class="cover-text">{{ product.name?.charAt(0) }}</text>
        </view>
      </view>

      <!-- 商品基本信息 -->
      <view class="info-card">
        <text class="product-name">{{ product.name }}</text>
        <text v-if="product.subtitle" class="product-sub">{{ product.subtitle }}</text>
        <view class="price-row">
          <text class="price">¥{{ product.price }}</text>
          <text class="license-tag">{{ licenseLabel(product.license_type) }}</text>
        </view>
        <view class="meta-row">
          <text class="meta-item">已售 {{ product.sales_count }}</text>
          <text v-if="product.max_devices > 1" class="meta-item">{{ product.max_devices }}台设备</text>
          <text v-if="product.license_duration_days" class="meta-item">{{ product.license_duration_days }}天授权</text>
        </view>
      </view>

      <!-- 授权方案 -->
      <view class="section-card">
        <text class="section-title">授权方案</text>
        <view class="license-info">
          <view class="license-row">
            <text class="license-label">授权类型</text>
            <text class="license-value">{{ licenseLabel(product.license_type) }}</text>
          </view>
          <view class="license-row">
            <text class="license-label">绑定设备</text>
            <text class="license-value">{{ product.max_devices }} 台</text>
          </view>
          <view v-if="product.license_duration_days" class="license-row">
            <text class="license-label">授权时长</text>
            <text class="license-value">{{ product.license_duration_days }} 天</text>
          </view>
          <view v-if="product.renewal_price" class="license-row">
            <text class="license-label">续费价格</text>
            <text class="license-value">¥{{ product.renewal_price }}</text>
          </view>
        </view>
      </view>

      <!-- 商品描述 -->
      <view v-if="product.description" class="section-card">
        <text class="section-title">商品详情</text>
        <text class="section-text">{{ product.description }}</text>
      </view>

      <!-- 系统要求 -->
      <view v-if="product.system_requirements" class="section-card">
        <text class="section-title">系统要求</text>
        <text class="section-text">{{ product.system_requirements }}</text>
      </view>

      <!-- 安装包列表 -->
      <view v-if="packages.length > 0" class="section-card">
        <text class="section-title">版本更新</text>
        <view v-for="pkg in packages" :key="pkg.season_id" class="pkg-item">
          <view class="pkg-header">
            <text class="pkg-version">v{{ pkg.version }}</text>
            <text v-if="pkg.is_latest" class="pkg-latest">最新</text>
          </view>
          <text v-if="pkg.changelog" class="pkg-changelog">{{ pkg.changelog }}</text>
          <text class="pkg-size">{{ formatSize(pkg.file_size) }} · {{ formatDate(pkg.created_at) }}</text>
        </view>
      </view>

      <!-- 底部购买栏 -->
      <view class="bottom-bar">
        <view class="bottom-price">
          <text class="bottom-price-label">价格</text>
          <text class="bottom-price-value">¥{{ product.price }}</text>
        </view>
        <button class="buy-btn" @tap="handleBuy">立即购买</button>
      </view>
    </template>

    <view v-else class="empty">
      <text class="empty-icon">😕</text>
      <text class="empty-title">商品不存在</text>
    </view>
    <MarketplaceSidebar />
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { getProductDetail } from '@/api/product'
import { requireAuth } from '@/utils/auth'
import BubbleBackground from '@/components/BubbleBackground.vue'
import ThemeFab from '@/components/ThemeFab.vue'
import MarketplaceSidebar from '@/components/MarketplaceSidebar.vue'

const product = ref(null)
const packages = ref([])
const loading = ref(true)
const productSeasonId = ref('')

function licenseLabel(type) {
  return { 1: '永久授权', 2: '按年授权', 3: '按月授权' }[type] || '永久授权'
}

function formatSize(bytes) {
  if (!bytes) return '0 B'
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / 1024 / 1024).toFixed(1) + ' MB'
}

function formatDate(dateStr) {
  if (!dateStr) return ''
  return dateStr.slice(0, 10)
}

async function fetchDetail() {
  loading.value = true
  try {
    const res = await getProductDetail(productSeasonId.value)
    product.value = res.data.product
    packages.value = res.data.product.packages || []
  } catch (err) {
    uni.showToast({ title: err?.message || '加载失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

function handleBuy() {
  if (!requireAuth(`/pages/marketplace/detail?id=${productSeasonId.value}`)) return
  uni.navigateTo({ url: `/pages/marketplace/checkout?id=${productSeasonId.value}` })
}

onLoad((options) => {
  productSeasonId.value = options?.id || ''
  if (productSeasonId.value) {
    fetchDetail()
  }
})
</script>

<style scoped>
.page {
  min-height: 100vh;
  background: var(--bg-0);
  padding-bottom: 280rpx;
  position: relative;
  overflow: hidden;
}

/* H5 端为左侧边栏腾出空间 */
/* #ifdef H5 */
@media (min-width: 481px) {
  .page {
    padding-left: 260rpx;
    transition: padding-left 0.25s ease;
  }
  /* 底部购买栏也跟随侧边栏右移，避免遮挡 */
  .bottom-bar {
    left: 260rpx;
    transition: left 0.25s ease;
  }
  /* 侧边栏收起时减小留白 */
  .mp-sidebar-collapsed .page {
    padding-left: 96rpx;
  }
  .mp-sidebar-collapsed .bottom-bar {
    left: 96rpx;
  }
}
/* #endif */

/* Orb 光晕背景（去蓝调，纯黑+绿） */
.orb-bg {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  overflow: hidden;
}
.orb {
  position: absolute;
  border-radius: 50%;
  filter: blur(110px);
  opacity: 0.26;
  animation: orbFloat 16s ease-in-out infinite;
}
.orb-1 {
  width: 420rpx; height: 420rpx;
  background: radial-gradient(circle, rgba(0, 255, 136, 0.28), transparent 70%);
  top: -6%; right: 4%;
}
.orb-2 {
  width: 520rpx; height: 520rpx;
  background: radial-gradient(circle, rgba(255, 255, 255, 0.05), transparent 70%);
  bottom: -14%; left: 4%;
  animation-delay: -6s;
}
@keyframes orbFloat {
  0%, 100% { transform: translate(0, 0) scale(1); }
  50% { transform: translate(40rpx, -30rpx) scale(1.08); }
}

/* 加载动画 */
.loader {
  width: 56rpx;
  height: 56rpx;
  border: 3rpx solid var(--border);
  border-top-color: var(--accent);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
  margin-bottom: 24rpx;
}
@keyframes spin { to { transform: rotate(360deg); } }

/* 封面 */
.cover-wrap {
  position: relative;
  z-index: 5;
  width: 100%;
  height: 400rpx;
  background: var(--bg-2);
}

.cover-img {
  width: 100%;
  height: 100%;
}

.cover-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, var(--bg-2), var(--accent-soft));
}

.cover-text {
  font-size: 120rpx;
  font-weight: 700;
  color: var(--accent);
  opacity: 0.4;
}

/* 基本信息 */
.info-card {
  position: relative;
  z-index: 5;
  background: var(--bg-1);
  border-bottom: 1rpx solid var(--border);
  padding: 32rpx 24rpx;
}

.product-name {
  font-size: 36rpx;
  font-weight: 700;
  color: var(--text-0);
  display: block;
}

.product-sub {
  font-size: 26rpx;
  color: var(--text-1);
  margin-top: 10rpx;
  display: block;
}

.price-row {
  display: flex;
  align-items: baseline;
  gap: 16rpx;
  margin-top: 20rpx;
}

.price {
  font-size: 44rpx;
  font-weight: 700;
  color: var(--accent);
}

.license-tag {
  font-size: 22rpx;
  padding: 4rpx 16rpx;
  border-radius: 8rpx;
  background: var(--accent-soft);
  color: var(--accent);
}

.meta-row {
  display: flex;
  gap: 24rpx;
  margin-top: 16rpx;
}

.meta-item {
  font-size: 24rpx;
  color: var(--text-2);
}

/* 通用 section */
.section-card {
  position: relative;
  z-index: 5;
  background: var(--bg-1);
  border-bottom: 1rpx solid var(--border);
  padding: 32rpx 24rpx;
}

.section-title {
  font-size: 30rpx;
  font-weight: 600;
  color: var(--text-0);
  display: block;
  margin-bottom: 20rpx;
}

.section-text {
  font-size: 26rpx;
  color: var(--text-1);
  line-height: 1.7;
  white-space: pre-wrap;
}

/* 授权信息 */
.license-info {
  display: flex;
  flex-direction: column;
  gap: 16rpx;
}

.license-row {
  display: flex;
  justify-content: space-between;
}

.license-label {
  font-size: 26rpx;
  color: var(--text-2);
}

.license-value {
  font-size: 26rpx;
  color: var(--text-0);
  font-weight: 500;
}

/* 安装包 */
.pkg-item {
  padding: 20rpx 0;
  border-bottom: 1rpx solid var(--border);
}

.pkg-item:last-child {
  border-bottom: none;
}

.pkg-header {
  display: flex;
  align-items: center;
  gap: 12rpx;
  margin-bottom: 8rpx;
}

.pkg-version {
  font-size: 28rpx;
  font-weight: 600;
  color: var(--accent);
}

.pkg-latest {
  font-size: 20rpx;
  padding: 2rpx 12rpx;
  border-radius: 6rpx;
  background: var(--accent);
  color: #050810;
}

.pkg-changelog {
  font-size: 24rpx;
  color: var(--text-1);
  line-height: 1.5;
  display: block;
  margin-bottom: 8rpx;
}

.pkg-size {
  font-size: 22rpx;
  color: var(--text-2);
}

/* 底部购买栏 */
.bottom-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20rpx 24rpx;
  background: var(--bg-1);
  border-top: 1rpx solid var(--border);
  z-index: 100;
}

.bottom-price {
  display: flex;
  flex-direction: column;
}

.bottom-price-label {
  font-size: 22rpx;
  color: var(--text-2);
}

.bottom-price-value {
  font-size: 40rpx;
  font-weight: 700;
  color: var(--accent);
}

.buy-btn {
  height: 88rpx;
  line-height: 88rpx;
  padding: 0 64rpx;
  background: var(--accent);
  border-radius: 16rpx;
  color: #050810;
  font-size: 30rpx;
  font-weight: 600;
}

.buy-btn::after {
  border: none;
}

/* 状态 */
.loading,
.empty {
  position: relative;
  z-index: 5;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 300rpx;
}

.loading-text {
  font-size: 28rpx;
  color: var(--text-2);
}

.empty-icon {
  font-size: 80rpx;
  margin-bottom: 16rpx;
}

.empty-title {
  font-size: 30rpx;
  color: var(--text-1);
}
</style>
