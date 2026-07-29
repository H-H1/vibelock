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
      <!-- 商品信息 -->
      <view class="section-card">
        <view class="product-summary">
          <view class="product-cover">
            <image v-if="product.cover_image" class="cover-img" :src="product.cover_image" mode="aspectFill" />
            <view v-else class="cover-placeholder">
              <text class="cover-text">{{ product.name?.charAt(0) }}</text>
            </view>
          </view>
          <view class="product-detail">
            <text class="product-name">{{ product.name }}</text>
            <text class="product-license">{{ licenseLabel(product.license_type) }} · {{ product.max_devices }}设备</text>
            <text class="product-price">¥{{ product.price }}</text>
          </view>
        </view>
      </view>

      <!-- 购买数量 -->
      <view class="section-card">
        <view class="quantity-row">
          <text class="quantity-label">购买数量</text>
          <view class="quantity-control">
            <view class="qty-btn" @tap="changeQty(-1)"><text>−</text></view>
            <text class="qty-value">{{ quantity }}</text>
            <view class="qty-btn" @tap="changeQty(1)"><text>+</text></view>
          </view>
        </view>
      </view>

      <!-- 支付方式 -->
      <view class="section-card">
        <text class="section-title">支付方式</text>
        <view class="pay-methods">
          <view class="pay-method selected">
            <view class="pay-icon wechat-icon">
              <text class="pay-icon-text">微</text>
            </view>
            <text class="pay-name">微信支付</text>
            <view class="pay-check">✓</view>
          </view>
        </view>
      </view>

      <!-- 费用明细 -->
      <view class="section-card">
        <text class="section-title">费用明细</text>
        <view class="fee-row">
          <text class="fee-label">商品金额</text>
          <text class="fee-value">¥{{ (product.price * quantity).toFixed(2) }}</text>
        </view>
        <view class="fee-row total-row">
          <text class="fee-label">实付款</text>
          <text class="fee-value total-value">¥{{ (product.price * quantity).toFixed(2) }}</text>
        </view>
      </view>

      <!-- 底部支付栏 -->
      <view class="bottom-bar">
        <view class="bottom-amount">
          <text class="bottom-amount-label">应付</text>
          <text class="bottom-amount-value">¥{{ (product.price * quantity).toFixed(2) }}</text>
        </view>
        <button class="pay-btn" :disabled="paying" @tap="handlePay">
          {{ paying ? '支付中…' : '确认支付' }}
        </button>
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
import { createOrder, payOrder } from '@/api/order'
import BubbleBackground from '@/components/BubbleBackground.vue'
import ThemeFab from '@/components/ThemeFab.vue'
import MarketplaceSidebar from '@/components/MarketplaceSidebar.vue'

const product = ref(null)
const loading = ref(true)
const paying = ref(false)
const quantity = ref(1)
const productSeasonId = ref('')

function licenseLabel(type) {
  return { 1: '永久授权', 2: '按年授权', 3: '按月授权' }[type] || '永久授权'
}

function changeQty(delta) {
  const newVal = quantity.value + delta
  if (newVal >= 1 && newVal <= 99) {
    quantity.value = newVal
  }
}

async function fetchProduct() {
  loading.value = true
  try {
    const res = await getProductDetail(productSeasonId.value)
    product.value = res.data.product
  } catch (err) {
    uni.showToast({ title: err?.message || '加载失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

async function handlePay() {
  if (paying.value) return
  paying.value = true
  try {
    // 1. 创建订单
    const orderRes = await createOrder({
      product_season_id: productSeasonId.value,
      quantity: quantity.value
    })
    const order = orderRes.data.order

    // 2. 微信支付
    const payRes = await payOrder(order.season_id, { method: 'wechat' })

    // 3. 支付成功，显示授权码
    uni.showModal({
      title: '支付成功',
      content: `授权码：${payRes.data.license_code}\n\n请在软件激活时输入此授权码`,
      showCancel: false,
      confirmText: '查看订单',
      success: () => {
        uni.redirectTo({ url: '/pages/my/orders' })
      }
    })
  } catch (err) {
    uni.showToast({ title: err?.message || '支付失败', icon: 'none' })
  } finally {
    paying.value = false
  }
}

onLoad((options) => {
  productSeasonId.value = options?.id || ''
  if (productSeasonId.value) {
    fetchProduct()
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
  opacity: 0.24;
  animation: orbFloat 16s ease-in-out infinite;
}
.orb-1 {
  width: 400rpx; height: 400rpx;
  background: radial-gradient(circle, rgba(0, 255, 136, 0.26), transparent 70%);
  top: -6%; left: 4%;
}
.orb-2 {
  width: 500rpx; height: 500rpx;
  background: radial-gradient(circle, rgba(255, 255, 255, 0.05), transparent 70%);
  bottom: -14%; right: 4%;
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

/* 商品信息 */
.section-card {
  position: relative;
  z-index: 5;
  background: var(--bg-1);
  border-bottom: 1rpx solid var(--border);
  padding: 28rpx 24rpx;
}

.product-summary {
  display: flex;
  gap: 20rpx;
}

.product-cover {
  width: 140rpx;
  height: 140rpx;
  border-radius: 16rpx;
  overflow: hidden;
  flex-shrink: 0;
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
  background: var(--accent-soft);
}

.cover-text {
  font-size: 48rpx;
  font-weight: 700;
  color: var(--accent);
}

.product-detail {
  display: flex;
  flex-direction: column;
  justify-content: center;
  overflow: hidden;
}

.product-name {
  font-size: 28rpx;
  font-weight: 600;
  color: var(--text-0);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.product-license {
  font-size: 22rpx;
  color: var(--text-2);
  margin-top: 8rpx;
}

.product-price {
  font-size: 32rpx;
  font-weight: 700;
  color: var(--accent);
  margin-top: 8rpx;
}

/* 数量选择 */
.quantity-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.quantity-label {
  font-size: 28rpx;
  color: var(--text-0);
}

.quantity-control {
  display: flex;
  align-items: center;
  gap: 20rpx;
}

.qty-btn {
  width: 56rpx;
  height: 56rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-2);
  border: 1rpx solid var(--border);
  border-radius: 12rpx;
  color: var(--text-0);
  font-size: 32rpx;
}

.qty-value {
  font-size: 30rpx;
  color: var(--text-0);
  min-width: 48rpx;
  text-align: center;
}

/* 支付方式 */
.section-title {
  font-size: 28rpx;
  font-weight: 600;
  color: var(--text-0);
  display: block;
  margin-bottom: 20rpx;
}

.pay-methods {
  display: flex;
  flex-direction: column;
  gap: 16rpx;
}

.pay-method {
  display: flex;
  align-items: center;
  padding: 24rpx;
  background: var(--bg-2);
  border: 1rpx solid var(--border);
  border-radius: 16rpx;
}

.pay-method.selected {
  border-color: var(--accent);
  background: var(--accent-soft);
}

.pay-icon {
  width: 64rpx;
  height: 64rpx;
  border-radius: 12rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 20rpx;
}

.wechat-icon {
  background: #07c160;
}

.pay-icon-text {
  color: #fff;
  font-size: 28rpx;
  font-weight: 700;
}

.pay-name {
  flex: 1;
  font-size: 28rpx;
  color: var(--text-0);
}

.pay-check {
  color: var(--accent);
  font-size: 32rpx;
  font-weight: 700;
}

/* 费用明细 */
.fee-row {
  display: flex;
  justify-content: space-between;
  margin-bottom: 16rpx;
}

.fee-label {
  font-size: 26rpx;
  color: var(--text-1);
}

.fee-value {
  font-size: 26rpx;
  color: var(--text-0);
}

.total-row {
  margin-top: 16rpx;
  padding-top: 16rpx;
  border-top: 1rpx solid var(--border);
}

.total-value {
  font-size: 32rpx;
  font-weight: 700;
  color: var(--accent);
}

/* 底部支付栏 */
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

.bottom-amount {
  display: flex;
  flex-direction: column;
}

.bottom-amount-label {
  font-size: 22rpx;
  color: var(--text-2);
}

.bottom-amount-value {
  font-size: 40rpx;
  font-weight: 700;
  color: var(--accent);
}

.pay-btn {
  height: 88rpx;
  line-height: 88rpx;
  padding: 0 64rpx;
  background: var(--accent);
  border-radius: 16rpx;
  color: #050810;
  font-size: 30rpx;
  font-weight: 600;
}

.pay-btn[disabled] {
  opacity: 0.6;
}

.pay-btn::after {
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
