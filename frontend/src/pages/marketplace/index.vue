<template>
  <view class="page">
    <!-- 气泡背景 + Orb 光晕 -->
    <BubbleBackground />
    <view class="orb-bg" aria-hidden="true">
      <view class="orb orb-1"></view>
      <view class="orb orb-2"></view>
    </view>

    <!-- Hero 头部 -->
    <view class="ms-hero">
      <view class="ms-hero-inner">
        <view class="ms-hero-badge"><view class="ms-dot"></view>开发者商城 · 精选 AI 工具</view>
        <text class="ms-hero-title">发现好用的<text class="gradient-text"> AI 工具</text></text>
        <text class="ms-hero-sub">从效率提升到数据处理，每一件商品都来自真实开发者之手</text>
      </view>

      <!-- 搜索栏 -->
      <view class="ms-search-bar">
        <view class="ms-search-input-wrap">
          <input
            v-model.trim="keyword"
            class="ms-search-input"
            type="text"
            placeholder="搜索商品名称…"
            placeholder-class="placeholder"
            @confirm="handleSearch"
          />
        </view>
        <view class="ms-search-btn" @tap="handleSearch">
          <text>搜索</text>
        </view>
      </view>
    </view>

    <!-- 分类导航 -->
    <view class="content">
      <scroll-view class="category-bar" scroll-x :show-scrollbar="false">
        <view
          v-for="cat in categories"
          :key="cat.value"
          class="cat-item"
          :class="{ active: activeCategory === cat.value }"
          @tap="switchCategory(cat.value)"
        >
          <text class="cat-icon">{{ cat.icon }}</text>
          <text>{{ cat.label }}</text>
        </view>
      </scroll-view>

      <!-- 加载中 -->
      <view v-if="loading && list.length === 0" class="state-box">
        <view class="loader"></view>
        <text class="state-text">加载中…</text>
      </view>

      <!-- 空状态 -->
      <view v-else-if="list.length === 0" class="state-box">
        <view class="empty-icon-wrap">
          <text class="empty-icon">🛒</text>
        </view>
        <text class="empty-title">暂无商品</text>
        <text class="empty-desc">{{ keyword ? '换个关键词试试' : '商品即将上架' }}</text>
      </view>

      <!-- 商品网格 -->
      <view v-else class="product-grid">
        <view
          v-for="(item, idx) in list"
          :key="item.season_id"
          class="product-card"
          :style="{ '--d': idx * 0.05 + 's' }"
          @tap="goDetail(item.season_id)"
        >
          <!-- 顶部色带 -->
          <view class="card-stripe"></view>

          <view class="product-cover">
            <image v-if="item.cover_image" class="cover-img" :src="item.cover_image" mode="aspectFill" />
            <view v-else class="cover-placeholder">
              <text class="cover-text">{{ item.name.charAt(0) }}</text>
              <view class="cover-grid"></view>
            </view>
            <!-- 状态徽章 -->
            <view class="cover-badge">
              <text class="badge-text">{{ licenseLabel(item.license_type) }}</text>
            </view>
          </view>
          <view class="product-info">
            <text class="product-name">{{ item.name }}</text>
            <text v-if="item.subtitle" class="product-sub">{{ item.subtitle }}</text>
            <view class="product-meta">
              <text class="product-price">¥{{ item.price }}</text>
              <text class="product-sales">已售 {{ item.sales_count }}</text>
            </view>
            <view class="product-bottom">
              <text class="product-cat">{{ categoryLabel(item.category) }}</text>
              <text v-if="item.max_devices > 1" class="product-devices">{{ item.max_devices }}设备</text>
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
  </view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { getProducts } from '@/api/product'
import { useAuthStore } from '@/store/auth'
import BubbleBackground from '@/components/BubbleBackground.vue'
import MarketplaceSidebar from '@/components/MarketplaceSidebar.vue'

const authStore = useAuthStore()

const keyword = ref('')
const activeCategory = ref('')
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const loading = ref(false)

const categories = [
  { label: '全部', value: '', icon: '✦' },
  { label: '效率工具', value: 'efficiency', icon: '⚡' },
  { label: '数据处理', value: 'data', icon: '📊' },
  { label: 'AI工具', value: 'ai', icon: '🤖' },
  { label: '办公', value: 'office', icon: '💼' },
  { label: '其他', value: 'other', icon: '📦' }
]

const totalPages = computed(() => Math.ceil(total.value / pageSize))

function licenseLabel(type) {
  return { 1: '永久', 2: '按年', 3: '按月' }[type] || '永久'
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

async function fetchList() {
  loading.value = true
  try {
    const res = await getProducts({
      keyword: keyword.value,
      category: activeCategory.value,
      page: page.value,
      page_size: pageSize
    })
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (err) {
    uni.showToast({ title: err?.message || '加载失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  page.value = 1
  fetchList()
}

function switchCategory(cat) {
  activeCategory.value = cat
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

onShow(() => {
  // JWT 登录守卫：未登录跳转登录页，登录后回跳商城
  if (!authStore.isLoggedIn) {
    uni.navigateTo({
      url: '/pages/auth/login?redirect=' + encodeURIComponent('/pages/marketplace/index')
    })
    return
  }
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

/* ============ Orb 光晕背景（去蓝调，纯黑+绿） ============ */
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
  opacity: 0.3;
  animation: orbFloat 16s ease-in-out infinite;
}
.orb-1 {
  width: 460rpx; height: 460rpx;
  background: radial-gradient(circle, rgba(0, 255, 136, 0.3), transparent 70%);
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

/* ============ Hero 头部 ============ */
.ms-hero {
  position: relative;
  z-index: 5;
  padding: 48rpx 32rpx 32rpx;
  border-bottom: 1rpx solid var(--border);
}

.ms-hero-inner {
  margin-bottom: 28rpx;
}

.ms-hero-badge {
  display: inline-flex;
  align-items: center;
  gap: 10rpx;
  padding: 6rpx 16rpx;
  background: var(--accent-soft);
  border: 1rpx solid rgba(0, 255, 136, 0.22);
  border-radius: 100rpx;
  font-size: 20rpx;
  color: var(--accent);
  letter-spacing: 1rpx;
  margin-bottom: 16rpx;
}

.ms-dot {
  width: 10rpx;
  height: 10rpx;
  border-radius: 50%;
  background: var(--accent);
  box-shadow: 0 0 10rpx var(--accent);
  animation: msDotPulse 2s ease-in-out infinite;
}
@keyframes msDotPulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.4; }
}

.ms-hero-title {
  display: block;
  font-size: 52rpx;
  font-weight: 800;
  color: var(--text-0);
  line-height: 1.15;
  letter-spacing: -2rpx;
  margin-bottom: 12rpx;
}

/* 渐变文字：绿 -> 青绿 -> 白/黑 */
.gradient-text {
  background: linear-gradient(135deg, var(--accent), #5effc8, var(--accent));
  background-size: 200% 200%;
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  animation: gradientShift 4s ease-in-out infinite;
}

@keyframes gradientShift {
  0%, 100% { background-position: 0% 50%; }
  50% { background-position: 100% 50%; }
}

.ms-hero-sub {
  display: block;
  font-size: 24rpx;
  color: var(--text-1);
  line-height: 1.6;
}

/* ============ 搜索栏 ============ */
.ms-search-bar {
  display: flex;
  align-items: center;
  gap: 16rpx;
  width: 100%;
}

.ms-search-input-wrap {
  flex: 1;
  min-width: 0;
  height: 84rpx;
  background: var(--input-bg);
  border: 1rpx solid var(--border);
  border-radius: 14rpx;
  backdrop-filter: blur(10px);
  overflow: hidden;
}

.ms-search-input {
  width: 100%;
  height: 84rpx;
  padding: 0 28rpx;
  background: transparent;
  border: none;
  border-radius: 14rpx;
  color: var(--text-0);
  font-size: 28rpx;
  box-sizing: border-box;
}

.placeholder { color: var(--text-2); }

.ms-search-btn {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  height: 84rpx;
  padding: 0 40rpx;
  background: var(--accent);
  border-radius: 14rpx;
  color: #050810;
  font-size: 26rpx;
  font-weight: 700;
  box-shadow: 0 0 20rpx rgba(0, 255, 136, 0.25);
}

/* ============ 内容区 ============ */
.content {
  position: relative;
  z-index: 5;
  padding: 32rpx 32rpx 80rpx;
}

/* ============ 分类导航 ============ */
.category-bar {
  white-space: nowrap;
  margin-bottom: 32rpx;
}

.cat-item {
  display: inline-flex;
  align-items: center;
  gap: 8rpx;
  padding: 14rpx 28rpx;
  margin-right: 16rpx;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 12rpx;
  font-size: 26rpx;
  color: var(--text-1);
  transition: all 0.25s;
}

.cat-item.active {
  background: var(--accent-soft);
  border-color: var(--accent);
  color: var(--accent);
  box-shadow: 0 0 16rpx rgba(0, 255, 136, 0.18);
}

.cat-icon {
  font-size: 40rpx;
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

/* ============ 商品网格 ============ */
.product-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 20rpx;
}

.product-card {
  width: calc(50% - 10rpx);
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 20rpx;
  overflow: hidden;
  position: relative;
  transition: transform 0.3s, border-color 0.3s, box-shadow 0.3s;
  animation: cardIn 0.6s cubic-bezier(0.22, 1, 0.36, 1) both;
  animation-delay: var(--d, 0s);
}

@keyframes cardIn {
  from { opacity: 0; transform: translateY(20rpx); }
  to { opacity: 1; transform: none; }
}

.product-card:active {
  transform: translateY(-4rpx);
  border-color: rgba(0, 255, 136, 0.3);
  box-shadow: 0 18rpx 44rpx rgba(0, 0, 0, 0.4);
}

/* 顶部色带 */
.card-stripe {
  height: 3rpx;
  width: 100%;
  background: linear-gradient(90deg, transparent, var(--accent), transparent);
  opacity: 0.5;
}

/* 封面 */
.product-cover {
  position: relative;
  width: 100%;
  height: 240rpx;
  background: var(--bg-2);
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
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

/* 封面徽章 */
.cover-badge {
  position: absolute;
  top: 12rpx;
  right: 12rpx;
  padding: 4rpx 14rpx;
  border-radius: 8rpx;
  background: var(--glass);
  backdrop-filter: blur(10rpx);
}

.badge-text {
  font-size: 20rpx;
  color: var(--accent);
  font-weight: 600;
}

/* 商品信息 */
.product-info {
  padding: 20rpx;
}

.product-name {
  font-size: 28rpx;
  font-weight: 700;
  color: var(--text-0);
  display: -webkit-box;
  -webkit-line-clamp: 1;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.product-sub {
  font-size: 22rpx;
  color: var(--text-2);
  margin-top: 6rpx;
  display: -webkit-box;
  -webkit-line-clamp: 1;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.product-meta {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-top: 12rpx;
}

.product-price {
  font-size: 34rpx;
  font-weight: 700;
  color: var(--accent);
  text-shadow: 0 0 16rpx rgba(0, 255, 136, 0.3);
}

.product-sales {
  font-size: 22rpx;
  color: var(--text-2);
}

.product-bottom {
  display: flex;
  gap: 12rpx;
  margin-top: 10rpx;
}

.product-cat {
  font-size: 20rpx;
  padding: 4rpx 12rpx;
  border-radius: 6rpx;
  background: var(--accent-soft);
  color: var(--accent);
}

.product-devices {
  font-size: 20rpx;
  padding: 4rpx 12rpx;
  border-radius: 6rpx;
  background: var(--bg-2);
  color: var(--text-1);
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

.page-btn.disabled { opacity: 0.3; }

.page-info {
  font-size: 26rpx;
  color: var(--text-1);
  letter-spacing: 1rpx;
}
</style>
