<template>
  <view class="page">
    <ThemeFab :top="24" />

    <!-- 背景特效层 -->
    <view class="orb-bg" aria-hidden="true">
      <view class="orb orb-1"></view>
      <view class="orb orb-2"></view>
    </view>

    <!-- Hero 头部 -->
    <view class="mp-hero">
      <view class="mp-hero-inner">
        <view class="mp-hero-badge"><view class="mp-dot"></view>管理员后台 · 商品审核</view>
        <text class="mp-hero-title">商品<text class="mp-green"> 审核</text></text>
        <text class="mp-hero-sub">商家提交上架的商品需经审核通过后才会出现在商城。守住质量底线，是对每一位开发者的尊重。</text>
      </view>
    </view>

    <!-- 数据统计带 -->
    <view class="stats-bar">
      <view class="stat-item">
        <text class="stat-num stat-amber">{{ stats.pending }}</text>
        <text class="stat-label">待审核</text>
      </view>
      <view class="stat-divider"></view>
      <view class="stat-item">
        <text class="stat-num stat-green">{{ stats.approved }}</text>
        <text class="stat-label">本次已通过</text>
      </view>
      <view class="stat-divider"></view>
      <view class="stat-item">
        <text class="stat-num">{{ stats.rejected }}</text>
        <text class="stat-label">本次已拒绝</text>
      </view>
    </view>

    <!-- 筛选 + 列表 -->
    <view class="content">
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
          <text class="empty-icon">{{ activeStatus === '1' ? '✅' : '📦' }}</text>
        </view>
        <text class="empty-title">{{ activeStatus === '1' ? '没有待审核的商品' : '暂无商品' }}</text>
        <text class="empty-desc">{{ activeStatus === '1' ? '所有提交都已处理完毕' : '换个筛选条件看看' }}</text>
      </view>

      <!-- 商品列表 -->
      <view v-else class="product-list">
        <view
          v-for="(item, idx) in list"
          :key="item.season_id"
          class="product-card"
          :style="{ '--d': idx * 0.05 + 's' }"
        >
          <view class="card-stripe" :class="statusClass(item.status)"></view>

          <view class="card-main">
            <view class="card-cover" @tap="goDetail(item.season_id)">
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

            <view class="card-info">
              <view class="info-top" @tap="goDetail(item.season_id)">
                <view class="info-meta">
                  <text class="meta-cat">{{ categoryLabel(item.category) }}</text>
                  <text class="meta-sep">·</text>
                  <text class="meta-license">{{ licenseLabel(item.license_type) }}</text>
                  <text class="meta-sep">·</text>
                  <text class="meta-merchant">{{ item.merchant_season_id }}</text>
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
                  <text class="stat-key">授权</text>
                  <text class="stat-val">{{ licenseLabel(item.license_type) }}</text>
                </view>
                <view v-if="item.max_devices > 1" class="info-stat">
                  <text class="stat-key">设备数</text>
                  <text class="stat-val">{{ item.max_devices }}</text>
                </view>
                <view class="info-stat">
                  <text class="stat-key">提交时间</text>
                  <text class="stat-val time">{{ formatTime(item.created_at) }}</text>
                </view>
              </view>

              <!-- 审核意见（拒绝原因/通过备注） -->
              <view v-if="item.review_remark" class="remark-box">
                <text class="remark-label">审核意见：</text>
                <text class="remark-text">{{ item.review_remark }}</text>
              </view>

              <view v-if="item.description" class="desc-box">
                <text class="desc-text">{{ item.description }}</text>
              </view>

              <view class="card-actions-row">
                <view class="act-link" @tap.stop="goDetail(item.season_id)">
                  <text>查看详情 →</text>
                </view>
                <!-- 操作（仅待审核显示） -->
                <view v-if="item.status === 1" class="card-actions">
                  <view class="act-btn primary" @tap.stop="handleReview(item, 'approve')">
                    <text>通过上架</text>
                  </view>
                  <view class="act-btn danger" @tap.stop="openRejectModal(item)">
                    <text>退回草稿</text>
                  </view>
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
          <text>下一页 →</text>
        </view>
      </view>
    </view>
    <MarketplaceSidebar />

    <!-- 拒绝原因填写弹窗 -->
    <view v-if="rejectModal.visible" class="modal-overlay" @tap="closeRejectModal">
      <view class="modal-card" @tap.stop>
        <text class="modal-title">退回商品</text>
        <text class="modal-sub">请填写退回原因，商家将在商品详情页看到此意见</text>
        <textarea
          v-model="rejectModal.reason"
          class="modal-textarea"
          placeholder="例如：封面图不清晰、描述与实际不符、定价不合理等"
          placeholder-class="modal-placeholder"
          :maxlength="500"
          :auto-height="true"
        />
        <view class="modal-actions">
          <view class="act-btn" @tap="closeRejectModal">
            <text>取消</text>
          </view>
          <view
            class="act-btn primary"
            :class="{ disabled: !rejectModal.reason.trim() }"
            @tap="confirmReject"
          >
            <text>确认退回</text>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref, computed, reactive } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { getAdminProducts, reviewProduct } from '@/api/admin'
import { useAuthStore } from '@/store/auth'
import ThemeFab from '@/components/ThemeFab.vue'
import MarketplaceSidebar from '@/components/MarketplaceSidebar.vue'

const authStore = useAuthStore()
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const loading = ref(false)
const activeStatus = ref('1') // 默认待审核

const rejectModal = reactive({
  visible: false,
  seasonId: '',
  reason: ''
})

const stats = reactive({ pending: 0, approved: 0, rejected: 0 })

const tabs = [
  { label: '待审核', value: '1' },
  { label: '已上架', value: '2' },
  { label: '草稿', value: '0' },
  { label: '已下架', value: '3' }
]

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

function formatTime(t) {
  if (!t) return '-'
  const d = new Date(t)
  if (isNaN(d.getTime())) return '-'
  const mm = String(d.getMonth() + 1).padStart(2, '0')
  const dd = String(d.getDate()).padStart(2, '0')
  const hh = String(d.getHours()).padStart(2, '0')
  const mi = String(d.getMinutes()).padStart(2, '0')
  return `${mm}-${dd} ${hh}:${mi}`
}

async function fetchList() {
  if (!authStore.isLoggedIn) {
    uni.navigateTo({ url: '/pages/auth/login?redirect=' + encodeURIComponent('/pages/admin/review') })
    return
  }
  if (!authStore.user?.is_admin) {
    uni.showToast({ title: '无权访问', icon: 'none' })
    setTimeout(() => uni.switchTab({ url: '/pages/index/index' }), 800)
    return
  }
  loading.value = true
  try {
    const params = { page: page.value, page_size: pageSize, status: activeStatus.value }
    const res = await getAdminProducts(params)
    list.value = res.data.list || []
    total.value = res.data.total || 0
    if (activeStatus.value === '1') {
      stats.pending = total.value
    }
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

function goDetail(seasonId) {
  uni.navigateTo({ url: `/pages/marketplace/detail?id=${seasonId}` })
}

function openRejectModal(item) {
  rejectModal.seasonId = item.season_id
  rejectModal.reason = ''
  rejectModal.visible = true
}

function closeRejectModal() {
  rejectModal.visible = false
  rejectModal.seasonId = ''
  rejectModal.reason = ''
}

async function confirmReject() {
  const reason = rejectModal.reason.trim()
  if (!reason) return
  try {
    await reviewProduct(rejectModal.seasonId, 'reject', reason)
    uni.showToast({ title: '已退回草稿', icon: 'success' })
    stats.rejected++
    closeRejectModal()
    fetchList()
  } catch (err) {
    uni.showToast({ title: err?.message || '操作失败', icon: 'none' })
  }
}

async function handleReview(item, action) {
  const label = '通过上架'
  uni.showModal({
    title: '确认审核',
    content: `确定要${label}商品"${item.name}"吗？`,
    confirmColor: '#00ff88',
    success: async (res) => {
      if (!res.confirm) return
      try {
        await reviewProduct(item.season_id, action)
        uni.showToast({ title: `已${label}`, icon: 'success' })
        stats.approved++
        fetchList()
      } catch (err) {
        uni.showToast({ title: err?.message || '操作失败', icon: 'none' })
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
  background: radial-gradient(circle, rgba(255, 165, 0, 0.28), transparent 70%);
  top: -8%; left: 4%;
}
.orb-2 {
  width: 560rpx; height: 560rpx;
  background: radial-gradient(circle, rgba(0, 255, 136, 0.18), transparent 70%);
  bottom: -18%; right: 4%;
  animation-delay: -6s;
}
@keyframes orbFloat {
  0%, 100% { transform: translate(0, 0) scale(1); }
  50% { transform: translate(40rpx, -30rpx) scale(1.08); }
}

/* ============ Hero 头部 ============ */
.mp-hero {
  position: relative;
  z-index: 5;
  padding: 48rpx 32rpx 32rpx;
  border-bottom: 1rpx solid var(--border);
}

.mp-hero-badge {
  display: inline-flex;
  align-items: center;
  gap: 12rpx;
  padding: 8rpx 20rpx;
  background: rgba(255, 165, 0, 0.12);
  border: 1rpx solid rgba(255, 165, 0, 0.25);
  border-radius: 100rpx;
  font-size: 22rpx;
  color: #ffa500;
  letter-spacing: 1rpx;
  margin-bottom: 20rpx;
}

.mp-dot {
  width: 12rpx;
  height: 12rpx;
  border-radius: 50%;
  background: #ffa500;
  box-shadow: 0 0 12rpx #ffa500;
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
.stat-num.stat-amber { color: #ffa500; }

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
.filter-bar { margin-bottom: 36rpx; }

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

/* ============ 状态盒 ============ */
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

.empty-icon { font-size: 72rpx; }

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

.card-cover {
  position: relative;
  width: 180rpx;
  height: 180rpx;
  border-radius: 16rpx;
  overflow: hidden;
  flex-shrink: 0;
  background: var(--bg-2);
}

.cover-img { width: 100%; height: 100%; }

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

.card-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.info-top { flex: 1; }

.info-meta {
  display: flex;
  align-items: center;
  gap: 10rpx;
  margin-bottom: 10rpx;
  flex-wrap: wrap;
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

.meta-merchant {
  font-size: 20rpx;
  color: var(--text-2);
  font-family: 'SF Mono', 'Menlo', monospace;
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

.info-stats {
  display: flex;
  gap: 28rpx;
  padding: 16rpx 0;
  margin: 12rpx 0;
  border-top: 1rpx solid var(--border);
  border-bottom: 1rpx solid var(--border);
  flex-wrap: wrap;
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

.stat-val.time {
  font-size: 22rpx;
  font-weight: 500;
  color: var(--text-1);
  font-family: 'SF Mono', 'Menlo', monospace;
}

.desc-box {
  padding: 12rpx 16rpx;
  background: var(--bg-2);
  border-radius: 10rpx;
  margin-bottom: 16rpx;
}

.desc-text {
  font-size: 22rpx;
  color: var(--text-1);
  line-height: 1.6;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

/* 审核意见 */
.remark-box {
  padding: 16rpx;
  background: rgba(255, 51, 102, 0.08);
  border: 1rpx solid rgba(255, 51, 102, 0.2);
  border-radius: 10rpx;
  margin-bottom: 16rpx;
}

.remark-label {
  font-size: 20rpx;
  color: var(--danger);
  font-weight: 600;
}

.remark-text {
  font-size: 22rpx;
  color: var(--text-1);
  line-height: 1.6;
}

/* 操作行：查看详情 + 审核按钮 */
.card-actions-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12rpx;
}

.act-link {
  font-size: 22rpx;
  color: var(--accent);
  padding: 12rpx 0;
  cursor: pointer;
}

.act-link:active { opacity: 0.7; }

/* 操作按钮 */
.card-actions {
  display: flex;
  gap: 12rpx;
}

.act-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 64rpx;
  padding: 0 28rpx;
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

.act-btn:active { transform: scale(0.96); }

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

.page-btn.disabled { opacity: 0.3; }

.page-info {
  font-size: 26rpx;
  color: var(--text-1);
  letter-spacing: 1rpx;
}

/* ============ 拒绝原因弹窗 ============ */
.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 999;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--overlay);
  backdrop-filter: blur(8px);
}

.modal-card {
  width: 600rpx;
  max-width: 90vw;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 20rpx;
  padding: 40rpx;
  display: flex;
  flex-direction: column;
  gap: 20rpx;
}

.modal-title {
  font-size: 36rpx;
  font-weight: 700;
  color: var(--text-0);
}

.modal-sub {
  font-size: 24rpx;
  color: var(--text-2);
  line-height: 1.5;
}

.modal-textarea {
  width: 100%;
  min-height: 160rpx;
  padding: 20rpx;
  background: var(--bg-2);
  border: 1rpx solid var(--border);
  border-radius: 12rpx;
  font-size: 26rpx;
  color: var(--text-0);
  box-sizing: border-box;
}

.modal-placeholder {
  color: var(--text-2);
  font-size: 24rpx;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 16rpx;
}
</style>
