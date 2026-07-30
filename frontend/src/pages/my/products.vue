<template>
  <view class="page">
    <!-- 主题切换 -->
    <ThemeFab :top="24" />

    <!-- 背景特效层 -->
    <view class="orb-bg" aria-hidden="true">
      <view class="orb orb-1"></view>
      <view class="orb orb-2"></view>
    </view>

    <!-- Hero 头部 -->
    <view class="mp-hero">
      <view class="mp-hero-inner">
        <view class="mp-hero-badge"><view class="mp-dot"></view>商家工作台 · 商品管理</view>
        <text class="mp-hero-title">我发布的<text class="mp-green"> 商品</text></text>
        <text class="mp-hero-sub">管理你的商品上下架、价格与授权策略。每一件作品，都是商业化的起点。</text>
        <view class="mp-hero-actions">
          <view class="mp-btn-primary" @tap="goAdd">
            <text class="mp-btn-icon">+</text>
            <text>发布新商品</text>
          </view>
          <view class="mp-btn-ghost" @tap="goMarketplace">
            <text>前往商城 -></text>
          </view>
        </view>
      </view>
    </view>

    <!-- 数据统计带 -->
    <view class="stats-bar">
      <view class="stat-item">
        <text class="stat-num">{{ stats.total }}</text>
        <text class="stat-label">总商品</text>
      </view>
      <view class="stat-divider"></view>
      <view class="stat-item">
        <text class="stat-num stat-green">{{ stats.published }}</text>
        <text class="stat-label">已上架</text>
      </view>
      <view class="stat-divider"></view>
      <view class="stat-item">
        <text class="stat-num stat-pending">{{ stats.pending }}</text>
        <text class="stat-label">待审核</text>
      </view>
      <view class="stat-divider"></view>
      <view class="stat-item">
        <text class="stat-num stat-amber">{{ stats.draft }}</text>
        <text class="stat-label">草稿</text>
      </view>
      <view class="stat-divider"></view>
      <view class="stat-item">
        <text class="stat-num">{{ stats.sales }}</text>
        <text class="stat-label">总销量</text>
      </view>
    </view>

    <!-- 筛选 + 列表 -->
    <view class="content">
      <!-- 筛选条 -->
      <view class="filter-bar">
        <view class="filter-tabs">
          <view
            v-for="tab in tabs"
            :key="tab.value"
            class="filter-tab"
            :class="{ active: activeStatus === tab.value }"
            @tap="switchTab(tab.value)"
          >
            <text>{{ tab.label }}</text>
            <text v-if="tab.count !== undefined" class="tab-count">{{ tab.count }}</text>
          </view>
        </view>
      </view>

      <!-- 加载中 -->
      <view v-if="loading && list.length === 0" class="state-box">
        <view class="loader"></view>
        <text class="state-text">加载中…</text>
      </view>

      <!-- 空状态 -->
      <view v-else-if="list.length === 0" class="state-box">
        <view class="empty-icon-wrap">
          <text class="empty-icon">📦</text>
        </view>
        <text class="empty-title">还没有发布过商品</text>
        <text class="empty-desc">把你的 AI 工具变成商品，让代码开始赚钱</text>
        <view class="mp-btn-primary mp-btn-mt" @tap="goAdd">
          <text class="mp-btn-icon">+</text>
          <text>发布第一个商品</text>
        </view>
      </view>

      <!-- 商品列表 -->
      <view v-else class="product-list">
        <view
          v-for="(item, idx) in list"
          :key="item.season_id"
          class="product-card"
          :style="{ '--d': idx * 0.05 + 's' }"
        >
          <!-- 顶部色带（状态色） -->
          <view class="card-stripe" :class="statusClass(item.status)"></view>

          <view class="card-main">
            <!-- 封面 -->
            <view class="card-cover" @tap="goEdit(item.season_id)">
              <image v-if="item.cover_image" class="cover-img" :src="item.cover_image" mode="aspectFill" />
              <view v-else class="cover-placeholder">
                <text class="cover-text">{{ item.name?.charAt(0) }}</text>
                <view class="cover-grid"></view>
              </view>
              <view class="status-badge" :class="statusClass(item.status)">
                <view class="status-dot"></view>
                <text>{{ statusLabel(item.status) }}</text>
              </view>
            </view>

            <!-- 信息 -->
            <view class="card-info">
              <view class="info-top" @tap="goEdit(item.season_id)">
                <view class="info-meta">
                  <text class="meta-cat">{{ categoryLabel(item.category) }}</text>
                  <text class="meta-sep">·</text>
                  <text class="meta-license">{{ licenseLabel(item.license_type) }}</text>
                </view>
                <text class="info-name">{{ item.name }}</text>
                <text v-if="item.subtitle" class="info-sub">{{ item.subtitle }}</text>
              </view>

              <view class="info-stats">
                <view class="info-stat">
                  <text class="stat-key">售价</text>
                  <text class="stat-val price">¥{{ item.price }}</text>
                </view>
                <view class="info-stat">
                  <text class="stat-key">销量</text>
                  <text class="stat-val">{{ item.sales_count }}</text>
                </view>
                <view v-if="item.max_devices > 1" class="info-stat">
                  <text class="stat-key">设备数</text>
                  <text class="stat-val">{{ item.max_devices }}</text>
                </view>
              </view>

              <!-- 审核失败原因（草稿 + 有审核意见） -->
              <view v-if="item.status === 0 && item.review_remark" class="review-reject-box">
                <view class="reject-header">
                  <text class="reject-icon">⚠</text>
                  <text class="reject-title">审核未通过</text>
                </view>
                <text class="reject-reason">{{ item.review_remark }}</text>
              </view>

              <!-- 操作 -->
              <view class="card-actions">
                <view v-if="item.status !== 2 && item.status !== 1" class="act-btn primary" @tap.stop="handlePublish(item)">
                  <text>提交审核</text>
                </view>
                <view v-if="item.status === 2" class="act-btn" @tap.stop="handleUnpublish(item)">
                  <text>下架</text>
                </view>
                <view class="act-btn" @tap.stop="goEdit(item.season_id)">
                  <text>编辑</text>
                </view>
                <view class="act-btn danger" @tap.stop="handleDelete(item)">
                  <text>删除</text>
                </view>
              </view>
            </view>
          </view>
        </view>
      </view>

      <!-- 分页 -->
      <view v-if="total > pageSize" class="pagination">
        <view class="page-btn" :class="{ disabled: page <= 1 }" @tap="changePage(page - 1)">
          <text>← 上一页</text>
        </view>
        <text class="page-info">{{ page }} / {{ totalPages }}</text>
        <view class="page-btn" :class="{ disabled: page >= totalPages }" @tap="changePage(page + 1)">
          <text>下一页 -></text>
        </view>
      </view>
    </view>
    <MarketplaceSidebar />
  </view>
</template>

<script setup>
import { ref, computed, reactive } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { getProducts, deleteProduct, updateProduct } from '@/api/product'
import { useAuthStore } from '@/store/auth'
import ThemeFab from '@/components/ThemeFab.vue'
import MarketplaceSidebar from '@/components/MarketplaceSidebar.vue'

const authStore = useAuthStore()
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const loading = ref(false)
const activeStatus = ref('')

const stats = reactive({ total: 0, published: 0, pending: 0, draft: 0, sales: 0 })

const tabs = computed(() => [
  { label: '全部', value: '', count: stats.total },
  { label: '已上架', value: '2', count: stats.published },
  { label: '待审核', value: '1', count: stats.pending },
  { label: '草稿', value: '0', count: stats.draft },
  { label: '已下架', value: '3' }
])

const totalPages = computed(() => Math.ceil(total.value / pageSize))

function licenseLabel(type) {
  return { 1: '永久授权', 2: '按年授权', 3: '按月授权' }[type] || '永久'
}

function categoryLabel(cat) {
  return {
    efficiency: '效率工具',
    data: '数据处理',
    ai: 'AI工具',
    office: '办公',
    other: '其他'
  }[cat] || '其他'
}

function statusLabel(status) {
  return { 0: '草稿', 1: '待审核', 2: '已上架', 3: '已下架', 4: '已封禁' }[status] || '未知'
}

function statusClass(status) {
  return {
    0: 'st-draft',
    1: 'st-pending',
    2: 'st-published',
    3: 'st-unpublished',
    4: 'st-banned'
  }[status] || ''
}

async function fetchList() {
  if (!authStore.isLoggedIn) {
    uni.navigateTo({
      url: '/pages/auth/login?redirect=' + encodeURIComponent('/pages/my/products')
    })
    return
  }
  loading.value = true
  try {
    const params = {
      merchant: authStore.user?.season_id || '',
      page: page.value,
      page_size: pageSize
    }
    if (activeStatus.value !== '') {
      params.status = activeStatus.value
    }
    const res = await getProducts(params)
    list.value = res.data.list || []
    total.value = res.data.total || 0
    // 统计数据
    stats.total = total.value
    stats.sales = list.value.reduce((s, i) => s + (i.sales_count || 0), 0)
    stats.published = list.value.filter(i => i.status === 2).length
    stats.pending = list.value.filter(i => i.status === 1).length
    stats.draft = list.value.filter(i => i.status === 0).length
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

function goAdd() {
  uni.navigateTo({ url: '/pages/my/product-edit' })
}

function goEdit(seasonId) {
  uni.navigateTo({ url: `/pages/my/product-edit?id=${seasonId}` })
}

function goMarketplace() {
  uni.switchTab({ url: '/pages/marketplace/index' })
}

async function handlePublish(item) {
  try {
    await updateProduct(item.season_id, { status: 2 })
    uni.showToast({ title: '已提交审核', icon: 'success' })
    fetchList()
  } catch (err) {
    uni.showToast({ title: err?.message || '上架失败', icon: 'none' })
  }
}

async function handleUnpublish(item) {
  try {
    await updateProduct(item.season_id, { status: 3 })
    uni.showToast({ title: '已下架', icon: 'success' })
    fetchList()
  } catch (err) {
    uni.showToast({ title: err?.message || '下架失败', icon: 'none' })
  }
}

async function handleDelete(item) {
  uni.showModal({
    title: '确认删除',
    content: `确定要删除商品"${item.name}"吗？此操作不可恢复。`,
    confirmColor: '#ff3366',
    success: async (res) => {
      if (!res.confirm) return
      try {
        await deleteProduct(item.season_id)
        uni.showToast({ title: '已删除', icon: 'success' })
        fetchList()
      } catch (err) {
        uni.showToast({ title: err?.message || '删除失败', icon: 'none' })
      }
    }
  })
}

onShow(() => {
  fetchList()
})
</script>

<style scoped>
/* ============ 页面容器 ============ */
.page {
  min-height: 100vh;
  background: var(--bg-0);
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
  /* 侧边栏收起时减小留白 */
  .mp-sidebar-collapsed .page {
    padding-left: 96rpx;
  }
}
/* #endif */

/* ============ 背景特效 ============ */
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
  opacity: 0.34;
  animation: orbFloat 16s ease-in-out infinite;
}
.orb-1 {
  width: 460rpx; height: 460rpx;
  background: radial-gradient(circle, rgba(0, 255, 136, 0.32), transparent 70%);
  top: -8%; left: 4%;
}
.orb-2 {
  width: 560rpx; height: 560rpx;
  background: radial-gradient(circle, rgba(255, 255, 255, 0.06), transparent 70%);
  bottom: -18%; right: 4%;
  animation-delay: -6s;
}
@keyframes orbFloat {
  0%, 100% { transform: translate(0, 0) scale(1); }
  50% { transform: translate(40rpx, -30rpx) scale(1.08); }
}

/* ============ Hero 头部（mp- 前缀避免全局冲突） ============ */
.mp-hero {
  position: relative;
  z-index: 5;
  padding: 48rpx 32rpx 32rpx;
  border-bottom: 1rpx solid var(--border);
}

.mp-hero-inner {
  /* 不限宽，满宽显示 */
}

.mp-hero-badge {
  display: inline-flex;
  align-items: center;
  gap: 12rpx;
  padding: 8rpx 20rpx;
  background: var(--accent-soft);
  border: 1rpx solid rgba(0, 255, 136, 0.22);
  border-radius: 100rpx;
  font-size: 22rpx;
  color: var(--accent);
  letter-spacing: 1rpx;
  margin-bottom: 20rpx;
}

.mp-dot {
  width: 12rpx;
  height: 12rpx;
  border-radius: 50%;
  background: var(--accent);
  box-shadow: 0 0 12rpx var(--accent);
  animation: mpDotPulse 2s ease-in-out infinite;
}
@keyframes mpDotPulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.4; }
}

.mp-hero-title {
  display: block;
  font-size: 52rpx;
  font-weight: 800;
  color: var(--text-0);
  line-height: 1.15;
  letter-spacing: -2rpx;
  margin-bottom: 12rpx;
}

.mp-green {
  background: linear-gradient(135deg, var(--accent), #5effc8, var(--accent));
  background-size: 200% 200%;
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  animation: mpGradientShift 4s ease-in-out infinite;
}

@keyframes mpGradientShift {
  0%, 100% { background-position: 0% 50%; }
  50% { background-position: 100% 50%; }
}

.mp-hero-sub {
  display: block;
  font-size: 24rpx;
  color: var(--text-1);
  line-height: 1.6;
  margin-bottom: 28rpx;
}

.mp-hero-actions {
  display: flex;
  gap: 20rpx;
  flex-wrap: wrap;
}

/* ============ 按钮 ============ */
.mp-btn-primary {
  display: inline-flex;
  align-items: center;
  gap: 10rpx;
  height: 84rpx;
  padding: 0 36rpx;
  background: var(--accent);
  color: #050810;
  border-radius: 12rpx;
  font-size: 28rpx;
  font-weight: 700;
  box-shadow: 0 0 26rpx rgba(0, 255, 136, 0.28);
  transition: transform 0.25s, box-shadow 0.25s;
}

.mp-btn-primary:active {
  transform: translateY(-2rpx);
  box-shadow: 0 0 44rpx rgba(0, 255, 136, 0.5);
}

.mp-btn-mt {
  margin-top: 32rpx;
}

.mp-btn-icon {
  font-size: 32rpx;
  font-weight: 700;
}

.mp-btn-ghost {
  display: inline-flex;
  align-items: center;
  height: 84rpx;
  padding: 0 36rpx;
  background: transparent;
  color: var(--text-0);
  border: 1rpx solid var(--border);
  border-radius: 12rpx;
  font-size: 28rpx;
  font-weight: 600;
  transition: border-color 0.25s, color 0.25s;
}

.mp-btn-ghost:active {
  border-color: var(--accent);
  color: var(--accent);
}

/* ============ 数据统计带 ============ */
.stats-bar {
  position: relative;
  z-index: 5;
  display: flex;
  align-items: center;
  justify-content: space-around;
  padding: 36rpx 32rpx;
  background: linear-gradient(180deg, var(--glass), transparent);
  border-bottom: 1rpx solid var(--border);
}

.stat-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8rpx;
}

.stat-num {
  font-size: 44rpx;
  font-weight: 700;
  color: var(--text-0);
  letter-spacing: -1rpx;
}

.stat-num.stat-green { color: var(--accent); }
.stat-num.stat-amber { color: var(--amber); }
.stat-num.stat-pending { color: #ffa500; }

.stat-label {
  font-size: 22rpx;
  color: var(--text-2);
  letter-spacing: 1rpx;
}

.stat-divider {
  width: 1rpx;
  height: 56rpx;
  background: var(--border);
}

/* ============ 内容区 ============ */
.content {
  position: relative;
  z-index: 5;
  padding: 40rpx 32rpx 260rpx;
}

/* ============ 筛选条 ============ */
.filter-bar {
  margin-bottom: 36rpx;
}

.filter-tabs {
  display: flex;
  gap: 16rpx;
  overflow-x: auto;
  padding-bottom: 4rpx;
}

.filter-tab {
  display: inline-flex;
  align-items: center;
  gap: 10rpx;
  padding: 16rpx 28rpx;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 12rpx;
  font-size: 26rpx;
  color: var(--text-1);
  flex-shrink: 0;
  transition: all 0.25s;
}

.filter-tab.active {
  background: var(--accent-soft);
  border-color: var(--accent);
  color: var(--accent);
}

.tab-count {
  font-size: 20rpx;
  padding: 2rpx 10rpx;
  border-radius: 100rpx;
  background: var(--bg-2);
  color: var(--text-2);
}

.filter-tab.active .tab-count {
  background: var(--accent);
  color: #050810;
}

/* ============ 状态盒（加载/空） ============ */
.state-box {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 120rpx 0 80rpx;
}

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

.state-text {
  font-size: 26rpx;
  color: var(--text-2);
}

.empty-icon-wrap {
  width: 160rpx;
  height: 160rpx;
  border-radius: 50%;
  background: var(--accent-soft);
  border: 1rpx solid rgba(0, 255, 136, 0.18);
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 32rpx;
}

.empty-icon {
  font-size: 72rpx;
}

.empty-title {
  font-size: 32rpx;
  font-weight: 700;
  color: var(--text-0);
  margin-bottom: 12rpx;
}

.empty-desc {
  font-size: 24rpx;
  color: var(--text-2);
}

/* ============ 商品卡片 ============ */
.product-list {
  display: flex;
  flex-direction: column;
  gap: 24rpx;
}

.product-card {
  position: relative;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 20rpx;
  overflow: hidden;
  transition: transform 0.3s, border-color 0.3s, box-shadow 0.3s;
  animation: cardIn 0.6s cubic-bezier(0.22, 1, 0.36, 1) both;
  animation-delay: var(--d, 0s);
}

@keyframes cardIn {
  from { opacity: 0; transform: translateY(20rpx); }
  to { opacity: 1; transform: none; }
}

.product-card:active {
  transform: translateY(-2rpx);
  border-color: rgba(0, 255, 136, 0.3);
  box-shadow: 0 18rpx 44rpx rgba(0, 0, 0, 0.4);
}

/* 顶部色带 */
.card-stripe {
  height: 4rpx;
  width: 100%;
  background: var(--border);
}
.card-stripe.st-published { background: linear-gradient(90deg, transparent, var(--accent), transparent); }
.card-stripe.st-draft { background: linear-gradient(90deg, transparent, var(--amber), transparent); }
.card-stripe.st-pending { background: linear-gradient(90deg, transparent, #ffa500, transparent); }
.card-stripe.st-unpublished { background: var(--border); }
.card-stripe.st-banned { background: linear-gradient(90deg, transparent, var(--danger), transparent); }

.card-main {
  display: flex;
  gap: 24rpx;
  padding: 28rpx;
}

/* 封面 */
.card-cover {
  position: relative;
  width: 180rpx;
  height: 180rpx;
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
  position: relative;
  background: linear-gradient(135deg, var(--bg-2), var(--accent-soft));
}

.cover-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(0, 255, 136, 0.08) 1rpx, transparent 1rpx),
    linear-gradient(90deg, rgba(0, 255, 136, 0.08) 1rpx, transparent 1rpx);
  background-size: 24rpx 24rpx;
}

.cover-text {
  position: relative;
  font-size: 64rpx;
  font-weight: 700;
  color: var(--accent);
  opacity: 0.6;
  z-index: 1;
}

/* 状态徽章 */
.status-badge {
  position: absolute;
  top: 12rpx;
  left: 12rpx;
  display: flex;
  align-items: center;
  gap: 6rpx;
  padding: 4rpx 12rpx;
  border-radius: 8rpx;
  font-size: 20rpx;
  backdrop-filter: blur(10rpx);
  background: var(--glass);
}

.status-dot {
  width: 8rpx;
  height: 8rpx;
  border-radius: 50%;
}

.status-badge.st-published { color: var(--accent); }
.status-badge.st-published .status-dot { background: var(--accent); box-shadow: 0 0 8rpx var(--accent); }
.status-badge.st-draft { color: var(--amber); }
.status-badge.st-draft .status-dot { background: var(--amber); }
.status-badge.st-pending { color: #ffa500; }
.status-badge.st-pending .status-dot { background: #ffa500; }
.status-badge.st-unpublished { color: var(--text-2); }
.status-badge.st-unpublished .status-dot { background: var(--text-2); }
.status-badge.st-banned { color: var(--danger); }
.status-badge.st-banned .status-dot { background: var(--danger); }

/* 卡片信息 */
.card-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.info-top {
  flex: 1;
}

.info-meta {
  display: flex;
  align-items: center;
  gap: 10rpx;
  margin-bottom: 10rpx;
}

.meta-cat {
  font-size: 22rpx;
  color: var(--accent);
  padding: 2rpx 12rpx;
  background: var(--accent-soft);
  border-radius: 6rpx;
}

.meta-sep {
  color: var(--text-2);
  font-size: 20rpx;
}

.meta-license {
  font-size: 22rpx;
  color: var(--text-2);
}

.info-name {
  display: block;
  font-size: 32rpx;
  font-weight: 700;
  color: var(--text-0);
  margin-bottom: 6rpx;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.info-sub {
  display: block;
  font-size: 22rpx;
  color: var(--text-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 统计行 */
.info-stats {
  display: flex;
  gap: 28rpx;
  padding: 16rpx 0;
  margin: 12rpx 0;
  border-top: 1rpx solid var(--border);
  border-bottom: 1rpx solid var(--border);
}

.info-stat {
  display: flex;
  flex-direction: column;
  gap: 4rpx;
}

.stat-key {
  font-size: 20rpx;
  color: var(--text-2);
  letter-spacing: 1rpx;
}

.stat-val {
  font-size: 26rpx;
  font-weight: 600;
  color: var(--text-0);
}

.stat-val.price {
  color: var(--accent);
  font-size: 30rpx;
}

/* 审核失败原因 */
.review-reject-box {
  padding: 16rpx;
  background: rgba(255, 51, 102, 0.07);
  border: 1rpx solid rgba(255, 51, 102, 0.18);
  border-radius: 10rpx;
  margin-top: 14rpx;
}

.reject-header {
  display: flex;
  align-items: center;
  gap: 8rpx;
  margin-bottom: 8rpx;
}

.reject-icon {
  font-size: 22rpx;
}

.reject-title {
  font-size: 22rpx;
  font-weight: 700;
  color: var(--danger);
}

.reject-reason {
  font-size: 22rpx;
  color: var(--text-1);
  line-height: 1.5;
}

/* 操作按钮 */
.card-actions {
  display: flex;
  gap: 12rpx;
}

.act-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 60rpx;
  padding: 0 24rpx;
  background: var(--bg-2);
  border: 1rpx solid var(--border);
  border-radius: 10rpx;
  font-size: 24rpx;
  color: var(--text-1);
  transition: all 0.25s;
}

.act-btn.primary {
  background: var(--accent);
  border-color: var(--accent);
  color: #050810;
  font-weight: 700;
  box-shadow: 0 0 16rpx rgba(0, 255, 136, 0.22);
}

.act-btn.danger {
  border-color: rgba(255, 51, 102, 0.3);
  color: var(--danger);
}

.act-btn:active {
  transform: scale(0.96);
}

/* ============ 分页 ============ */
.pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 28rpx;
  margin-top: 56rpx;
}

.page-btn {
  display: flex;
  align-items: center;
  height: 72rpx;
  padding: 0 32rpx;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 12rpx;
  font-size: 26rpx;
  color: var(--text-0);
}

.page-btn.disabled {
  opacity: 0.3;
}

.page-info {
  font-size: 26rpx;
  color: var(--text-1);
  letter-spacing: 1rpx;
}
</style>
