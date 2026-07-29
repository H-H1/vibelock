<template>
  <view class="page">
    <!-- 主题切换 -->
    <ThemeFab :top="24" />

    <!-- 状态筛选 -->
    <view class="tabs">
      <view
        v-for="tab in tabs"
        :key="tab.value"
        class="tab-item"
        :class="{ active: activeStatus === tab.value }"
        @tap="switchTab(tab.value)"
      >
        <text>{{ tab.label }}</text>
      </view>
    </view>

    <!-- 订单列表 -->
    <view v-if="loading && list.length === 0" class="loading">
      <text class="loading-text">加载中…</text>
    </view>

    <view v-else-if="list.length === 0" class="empty">
      <text class="empty-icon">📦</text>
      <text class="empty-title">暂无订单</text>
      <button class="empty-btn" @tap="goMarketplace">去商城逛逛</button>
    </view>

    <view v-else class="order-list">
      <view v-for="order in list" :key="order.season_id" class="order-card">
        <!-- 订单头 -->
        <view class="order-header">
          <text class="order-id">订单号: {{ shortId(order.season_id) }}</text>
          <text class="order-status" :class="statusClass(order.status)">{{ statusLabel(order.status) }}</text>
        </view>

        <!-- 商品信息 -->
        <view class="order-body">
          <view class="order-product">
            <view class="product-cover">
              <image v-if="order.product_cover" class="cover-img" :src="order.product_cover" mode="aspectFill" />
              <view v-else class="cover-placeholder">
                <text class="cover-text">{{ order.product_name?.charAt(0) }}</text>
              </view>
            </view>
            <view class="product-info">
              <text class="product-name">{{ order.product_name }}</text>
              <text class="product-meta">{{ licenseLabel(order.license_type) }} · {{ order.max_devices }}设备</text>
              <text class="product-price">¥{{ order.total_amount }}</text>
            </view>
          </view>
        </view>

        <!-- 授权码（已支付） -->
        <view v-if="order.license_code && (order.status === 1 || order.status === 2)" class="license-box">
          <text class="license-label">授权码</text>
          <text class="license-code" @tap="copyLicense(order.license_code)">{{ order.license_code }} 📋</text>
        </view>

        <!-- 到期时间 -->
        <view v-if="order.license_expires_at" class="order-footer">
          <text class="expire-text">授权到期: {{ formatDate(order.license_expires_at) }}</text>
        </view>

        <!-- 操作按钮 -->
        <view class="order-actions">
          <button v-if="order.status === 0" class="action-btn cancel" @tap="handleCancel(order)">取消</button>
          <button v-if="order.status === 0" class="action-btn primary" @tap="handlePay(order)">立即支付</button>
          <button v-if="canRenew(order)" class="action-btn primary" @tap="handleRenew(order)">续费</button>
        </view>
      </view>
    </view>

    <!-- 分页 -->
    <view v-if="total > pageSize" class="pagination">
      <button class="page-btn" :disabled="page <= 1" @tap="changePage(page - 1)">上一页</button>
      <text class="page-info">{{ page }} / {{ totalPages }}</text>
      <button class="page-btn" :disabled="page >= totalPages" @tap="changePage(page + 1)">下一页</button>
    </view>
    <MarketplaceSidebar />
  </view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { getOrders, payOrder, renewOrder, cancelOrder } from '@/api/order'
import ThemeFab from '@/components/ThemeFab.vue'
import MarketplaceSidebar from '@/components/MarketplaceSidebar.vue'

const tabs = [
  { label: '全部', value: '' },
  { label: '待支付', value: '0' },
  { label: '已支付', value: '1' },
  { label: '已过期', value: '3' }
]

const activeStatus = ref('')
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const loading = ref(false)

const totalPages = computed(() => Math.ceil(total.value / pageSize))

function statusLabel(status) {
  return { 0: '待支付', 1: '已支付', 2: '已激活', 3: '已过期', 4: '已退款', 5: '已取消' }[status] || '未知'
}

function statusClass(status) {
  return {
    0: 'st-pending',
    1: 'st-paid',
    2: 'st-paid',
    3: 'st-expired',
    4: 'st-refunded',
    5: 'st-cancelled'
  }[status] || ''
}

function licenseLabel(type) {
  return { 1: '永久授权', 2: '按年授权', 3: '按月授权' }[type] || '永久授权'
}

function shortId(seasonId) {
  return seasonId ? seasonId.slice(-12) : ''
}

function formatDate(dateStr) {
  if (!dateStr) return ''
  return dateStr.slice(0, 10)
}

function canRenew(order) {
  return (order.status === 1 || order.status === 2 || order.status === 3) && order.license_type !== 1
}

async function fetchList() {
  loading.value = true
  try {
    const params = {
      role: 'buyer',
      page: page.value,
      page_size: pageSize
    }
    if (activeStatus.value !== '') {
      params.status = activeStatus.value
    }
    const res = await getOrders(params)
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (err) {
    uni.showToast({ title: err?.message || '加载失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

function switchTab(value) {
  activeStatus.value = value
  page.value = 1
  fetchList()
}

function changePage(p) {
  if (p < 1 || p > totalPages.value) return
  page.value = p
  fetchList()
}

function copyLicense(code) {
  uni.setClipboardData({ data: code, success: () => uni.showToast({ title: '已复制', icon: 'success' }) })
}

function goMarketplace() {
  uni.switchTab({ url: '/pages/marketplace/index' })
}

async function handlePay(order) {
  uni.showLoading({ title: '支付中…' })
  try {
    const res = await payOrder(order.season_id, { method: 'wechat' })
    uni.hideLoading()
    uni.showModal({
      title: '支付成功',
      content: `授权码：${res.data.license_code}`,
      showCancel: false,
      success: () => fetchList()
    })
  } catch (err) {
    uni.hideLoading()
    uni.showToast({ title: err?.message || '支付失败', icon: 'none' })
  }
}

async function handleRenew(order) {
  uni.showLoading({ title: '续费中…' })
  try {
    const res = await renewOrder(order.season_id)
    uni.hideLoading()
    uni.showModal({
      title: '续费成功',
      content: `新授权码：${res.data.license_code}\n授权已延期`,
      showCancel: false,
      success: () => fetchList()
    })
  } catch (err) {
    uni.hideLoading()
    uni.showToast({ title: err?.message || '续费失败', icon: 'none' })
  }
}

async function handleCancel(order) {
  uni.showModal({
    title: '确认取消',
    content: '确定要取消此订单吗？',
    success: async (res) => {
      if (!res.confirm) return
      try {
        await cancelOrder(order.season_id)
        uni.showToast({ title: '已取消', icon: 'success' })
        fetchList()
      } catch (err) {
        uni.showToast({ title: err?.message || '取消失败', icon: 'none' })
      }
    }
  })
}

onShow(() => {
  fetchList()
})
</script>

<style scoped>
.page {
  min-height: 100vh;
  background: var(--bg-0);
  padding: 24rpx 24rpx 140rpx;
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

/* 状态筛选 */
.tabs {
  display: flex;
  gap: 12rpx;
  margin-bottom: 24rpx;
  overflow-x: auto;
}

.tab-item {
  flex-shrink: 0;
  padding: 14rpx 28rpx;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 12rpx;
  font-size: 26rpx;
  color: var(--text-1);
}

.tab-item.active {
  background: var(--accent-soft);
  border-color: var(--accent);
  color: var(--accent);
}

/* 订单卡片 */
.order-list {
  display: flex;
  flex-direction: column;
  gap: 20rpx;
}

.order-card {
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 20rpx;
  overflow: hidden;
}

.order-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20rpx 24rpx;
  border-bottom: 1rpx solid var(--border);
}

.order-id {
  font-size: 22rpx;
  color: var(--text-2);
}

.order-status {
  font-size: 24rpx;
  font-weight: 600;
}

.st-pending { color: #ffa500; }
.st-paid { color: var(--accent); }
.st-expired { color: var(--danger); }
.st-refunded { color: var(--text-2); }
.st-cancelled { color: var(--text-2); }

/* 商品信息 */
.order-body {
  padding: 20rpx 24rpx;
}

.order-product {
  display: flex;
  gap: 20rpx;
}

.product-cover {
  width: 120rpx;
  height: 120rpx;
  border-radius: 12rpx;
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
  font-size: 40rpx;
  font-weight: 700;
  color: var(--accent);
}

.product-info {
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
  -webkit-line-clamp: 1;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.product-meta {
  font-size: 22rpx;
  color: var(--text-2);
  margin-top: 6rpx;
}

.product-price {
  font-size: 30rpx;
  font-weight: 700;
  color: var(--accent);
  margin-top: 8rpx;
}

/* 授权码 */
.license-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16rpx 24rpx;
  background: var(--accent-soft);
  border-top: 1rpx solid var(--border);
  border-bottom: 1rpx solid var(--border);
}

.license-label {
  font-size: 24rpx;
  color: var(--text-1);
}

.license-code {
  font-size: 26rpx;
  font-weight: 600;
  color: var(--accent);
  font-family: monospace;
}

/* 到期时间 */
.order-footer {
  padding: 12rpx 24rpx;
  border-top: 1rpx solid var(--border);
}

.expire-text {
  font-size: 22rpx;
  color: var(--text-2);
}

/* 操作按钮 */
.order-actions {
  display: flex;
  justify-content: flex-end;
  gap: 16rpx;
  padding: 16rpx 24rpx;
}

.action-btn {
  height: 64rpx;
  line-height: 64rpx;
  padding: 0 32rpx;
  border-radius: 12rpx;
  font-size: 26rpx;
}

.action-btn::after {
  border: none;
}

.action-btn.primary {
  background: var(--accent);
  color: #050810;
  font-weight: 600;
}

.action-btn.cancel {
  background: transparent;
  border: 1rpx solid var(--border);
  color: var(--text-1);
}

/* 空状态/加载 */
.loading,
.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 200rpx;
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

.empty-btn {
  margin-top: 32rpx;
  height: 80rpx;
  line-height: 80rpx;
  padding: 0 56rpx;
  background: var(--accent);
  border-radius: 16rpx;
  color: #050810;
  font-size: 28rpx;
  font-weight: 600;
}

.empty-btn::after {
  border: none;
}

/* 分页 */
.pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 24rpx;
  margin-top: 40rpx;
  padding-bottom: 40rpx;
}

.page-btn {
  height: 72rpx;
  line-height: 72rpx;
  padding: 0 32rpx;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 12rpx;
  color: var(--text-0);
  font-size: 26rpx;
}

.page-btn[disabled] {
  opacity: 0.4;
}

.page-btn::after {
  border: none;
}

.page-info {
  font-size: 26rpx;
  color: var(--text-1);
}
</style>
