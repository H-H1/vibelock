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
        <view class="mp-hero-badge"><view class="mp-dot"></view>{{ isEdit ? '编辑商品' : '发布新商品' }}</view>
        <text class="mp-hero-title">{{ isEdit ? '编辑 ' : '发布新 ' }}<text class="mp-green">商品</text></text>
        <text class="mp-hero-sub">{{ isEdit ? '修改商品信息、价格与授权策略' : '把你的 AI 工具变成可销售的商品，配置价格和授权方案' }}</text>
      </view>
    </view>

    <view v-if="loading" class="state-box">
      <view class="loader"></view>
      <text class="state-text">加载中…</text>
    </view>

    <view v-else class="content">
      <!-- 实时预览卡片 -->
      <view class="preview-section">
        <view class="section-eyebrow">// 实时预览</view>
        <view class="preview-card">
          <view class="card-stripe" :class="statusClass(form.status)"></view>
          <view class="preview-main">
            <view class="preview-cover">
              <image v-if="form.cover_image" class="cover-img" :src="form.cover_image" mode="aspectFill" />
              <view v-else class="cover-placeholder">
                <text class="cover-text">{{ form.name?.charAt(0) || '?' }}</text>
                <view class="cover-grid"></view>
              </view>
            </view>
            <view class="preview-info">
              <view class="info-meta">
                <text class="meta-cat">{{ categoryLabel(form.category) }}</text>
                <text class="meta-sep">·</text>
                <text class="meta-license">{{ licenseLabel(form.license_type) }}</text>
              </view>
              <text class="info-name">{{ form.name || '商品名称' }}</text>
              <text v-if="form.subtitle" class="info-sub">{{ form.subtitle }}</text>
              <view class="info-stats">
                <text class="stat-price">¥{{ form.price || 0 }}</text>
                <text class="stat-devices" v-if="form.max_devices > 1">{{ form.max_devices }}设备</text>
              </view>
            </view>
          </view>
        </view>
      </view>

      <!-- 基本信息分区 -->
      <view class="form-section">
        <view class="section-eyebrow">// 01 基本信息</view>
        <view class="form-card">
          <view class="form-item">
            <text class="label">商品名称 <text class="required">*</text></text>
            <input
              v-model.trim="form.name"
              class="input"
              type="text"
              placeholder="如：批量文件重命名工具"
              placeholder-class="placeholder"
              maxlength="128"
            />
          </view>

          <view class="form-item">
            <text class="label">副标题</text>
            <input
              v-model.trim="form.subtitle"
              class="input"
              type="text"
              placeholder="一句话描述商品卖点"
              placeholder-class="placeholder"
              maxlength="255"
            />
          </view>

          <view class="form-item">
            <text class="label">分类</text>
            <view class="option-grid">
              <view
                v-for="cat in categories"
                :key="cat.value"
                class="option-item"
                :class="{ active: form.category === cat.value }"
                @tap="form.category = cat.value"
              >
                <text class="option-icon">{{ cat.icon }}</text>
                <text class="option-text">{{ cat.label }}</text>
              </view>
            </view>
          </view>

          <view class="form-item">
            <text class="label">封面图 URL</text>
            <input
              v-model.trim="form.cover_image"
              class="input"
              type="text"
              placeholder="https://…（建议 800×600）"
              placeholder-class="placeholder"
            />
          </view>

          <view class="form-item">
            <text class="label">商品详情</text>
            <textarea
              v-model="form.description"
              class="textarea"
              placeholder="详细描述商品功能、特色、使用场景…"
              placeholder-class="placeholder"
              maxlength="2000"
              :auto-height="true"
            />
            <text class="char-count">{{ (form.description || '').length }}/2000</text>
          </view>

          <view class="form-item">
            <text class="label">系统要求</text>
            <input
              v-model.trim="form.system_requirements"
              class="input"
              type="text"
              placeholder="如 Windows 10+ / macOS 11+"
              placeholder-class="placeholder"
            />
          </view>
        </view>
      </view>

      <!-- 定价授权分区 -->
      <view class="form-section">
        <view class="section-eyebrow">// 02 定价与授权</view>
        <view class="form-card">
          <view class="form-item">
            <text class="label">售价（元） <text class="required">*</text></text>
            <input
              v-model.number="form.price"
              class="input"
              type="digit"
              placeholder="0.00"
              placeholder-class="placeholder"
            />
          </view>

          <view class="form-item">
            <text class="label">授权类型</text>
            <view class="option-grid">
              <view
                v-for="opt in licenseTypes"
                :key="opt.value"
                class="option-item"
                :class="{ active: form.license_type === opt.value }"
                @tap="selectLicense(opt.value)"
              >
                <text class="option-icon">{{ opt.icon }}</text>
                <text class="option-text">{{ opt.label }}</text>
              </view>
            </view>
          </view>

          <view v-if="form.license_type !== 1" class="form-item">
            <text class="label">授权时长（天）</text>
            <input
              v-model.number="form.license_duration_days"
              class="input"
              type="number"
              placeholder="如 365 天"
              placeholder-class="placeholder"
            />
          </view>

          <view class="form-item">
            <text class="label">绑定设备数</text>
            <view class="stepper">
              <view class="stepper-btn" @tap="form.max_devices = Math.max(1, (form.max_devices || 1) - 1)"><text>−</text></view>
              <input
                v-model.number="form.max_devices"
                class="stepper-input"
                type="number"
              />
              <view class="stepper-btn" @tap="form.max_devices = (form.max_devices || 1) + 1"><text>+</text></view>
            </view>
          </view>

          <view v-if="form.license_type !== 1" class="form-item">
            <text class="label">续费价格（元）</text>
            <input
              v-model.number="form.renewal_price"
              class="input"
              type="digit"
              placeholder="留空表示不支持续费"
              placeholder-class="placeholder"
            />
          </view>
        </view>
      </view>

      <!-- 状态分区（仅编辑时） -->
      <view v-if="isEdit" class="form-section">
        <view class="section-eyebrow">// 03 上下架状态</view>
        <view class="form-card">
          <view class="form-item">
            <view class="option-grid">
              <view
                v-for="opt in statusOptions"
                :key="opt.value"
                class="option-item"
                :class="{ active: form.status === opt.value }"
                @tap="form.status = opt.value"
              >
                <text class="option-icon">{{ opt.icon }}</text>
                <text class="option-text">{{ opt.label }}</text>
              </view>
            </view>
          </view>
        </view>
      </view>

      <!-- 操作栏 -->
      <view class="action-bar">
        <view class="mp-btn-ghost" @tap="goBack">
          <text>取消</text>
        </view>
        <view class="mp-btn-draft" :class="{ disabled: submitting }" @tap="handleSaveDraft">
          <text v-if="submitting" class="loader-sm"></text>
          <text>{{ isEdit ? '保存修改' : '保存草稿' }}</text>
        </view>
        <view class="mp-btn-primary" :class="{ disabled: submitting }" @tap="handleSubmitForReview">
          <text v-if="submitting" class="loader-sm"></text>
          <text>提交审核</text>
        </view>
      </view>
    </view>
    <MarketplaceSidebar />

    <!-- 商家身份校验弹窗：非商家用户进入时弹出 ¥99 入驻引导 -->
    <MerchantGuardModal
      :visible="guardVisible"
      @close="onGuardClose"
      @paid="onGuardPaid"
    />
  </view>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { createProduct, updateProduct, getProductDetail } from '@/api/product'
import { getMerchantStatus } from '@/api/merchant'
import ThemeFab from '@/components/ThemeFab.vue'
import MarketplaceSidebar from '@/components/MarketplaceSidebar.vue'
import MerchantGuardModal from '@/components/MerchantGuardModal.vue'

const isEdit = ref(false)
const loading = ref(false)
const submitting = ref(false)
const editId = ref('')

// 商家身份校验
const guardVisible = ref(false)
const isMerchant = ref(false)

const form = reactive({
  name: '',
  subtitle: '',
  category: 'efficiency',
  cover_image: '',
  description: '',
  system_requirements: '',
  price: 0,
  license_type: 1,
  license_duration_days: null,
  max_devices: 1,
  renewal_price: null,
  status: 0
})

const categories = [
  { label: '效率工具', value: 'efficiency', icon: '⚡' },
  { label: '数据处理', value: 'data', icon: '📊' },
  { label: 'AI工具', value: 'ai', icon: '🤖' },
  { label: '办公', value: 'office', icon: '💼' },
  { label: '其他', value: 'other', icon: '📦' }
]

const licenseTypes = [
  { label: '永久授权', value: 1, icon: '∞' },
  { label: '按年授权', value: 2, icon: '📅' },
  { label: '按月授权', value: 3, icon: '🗓️' }
]

const statusOptions = [
  { label: '草稿', value: 0, icon: '✏️' },
  { label: '上架', value: 2, icon: '🚀' },
  { label: '下架', value: 3, icon: '⏸️' }
]

function licenseLabel(type) {
  return { 1: '永久授权', 2: '按年授权', 3: '按月授权' }[type] || '永久授权'
}

function categoryLabel(cat) {
  return { efficiency: '效率工具', data: '数据处理', ai: 'AI工具', office: '办公', other: '其他' }[cat] || '其他'
}

function statusClass(status) {
  return { 0: 'st-draft', 2: 'st-published', 3: 'st-unpublished' }[status] || ''
}

function selectLicense(value) {
  form.license_type = value
  if (value === 1) {
    form.license_duration_days = null
    form.renewal_price = null
  } else if (!form.license_duration_days) {
    form.license_duration_days = value === 2 ? 365 : 30
  }
}

async function fetchDetail() {
  loading.value = true
  try {
    const res = await getProductDetail(editId.value)
    const p = res.data.product
    Object.assign(form, {
      name: p.name || '',
      subtitle: p.subtitle || '',
      category: p.category || 'efficiency',
      cover_image: p.cover_image || '',
      description: p.description || '',
      system_requirements: p.system_requirements || '',
      price: p.price || 0,
      license_type: p.license_type || 1,
      license_duration_days: p.license_duration_days || null,
      max_devices: p.max_devices || 1,
      renewal_price: p.renewal_price || null,
      status: p.status ?? 0
    })
  } catch (err) {
    uni.showToast({ title: err?.message || '加载失败', icon: 'none' })
    setTimeout(() => uni.navigateBack(), 1000)
  } finally {
    loading.value = false
  }
}

function validate() {
  if (!form.name) {
    uni.showToast({ title: '请输入商品名称', icon: 'none' })
    return false
  }
  if (form.price === '' || form.price === null || form.price < 0) {
    uni.showToast({ title: '请输入有效售价', icon: 'none' })
    return false
  }
  if (form.license_type !== 1 && (!form.license_duration_days || form.license_duration_days <= 0)) {
    uni.showToast({ title: '请输入授权时长', icon: 'none' })
    return false
  }
  if (!form.max_devices || form.max_devices <= 0) {
    form.max_devices = 1
  }
  return true
}

async function doSave(statusValue) {
  if (submitting.value) return
  if (!validate()) return
  submitting.value = true
  try {
    if (isEdit.value) {
      const updates = {
        name: form.name,
        subtitle: form.subtitle,
        category: form.category,
        cover_image: form.cover_image,
        description: form.description,
        system_requirements: form.system_requirements,
        price: form.price,
        license_type: form.license_type,
        license_duration_days: form.license_duration_days ? Number(form.license_duration_days) : null,
        max_devices: Number(form.max_devices),
        renewal_price: form.renewal_price !== null && form.renewal_price !== '' ? Number(form.renewal_price) : null,
        status: statusValue
      }
      await updateProduct(editId.value, updates)
      uni.showToast({ title: statusValue === 1 ? '已提交审核' : '保存成功', icon: 'success' })
    } else {
      const data = {
        name: form.name,
        subtitle: form.subtitle,
        category: form.category,
        cover_image: form.cover_image,
        description: form.description,
        system_requirements: form.system_requirements,
        price: Number(form.price),
        license_type: Number(form.license_type),
        license_duration_days: form.license_duration_days ? Number(form.license_duration_days) : null,
        max_devices: Number(form.max_devices),
        renewal_price: form.renewal_price !== null && form.renewal_price !== '' ? Number(form.renewal_price) : null,
        status: statusValue
      }
      await createProduct(data)
      uni.showToast({ title: statusValue === 1 ? '已提交审核' : '已保存草稿', icon: 'success' })
    }
    // 跳转到我发布的商品页，按操作类型定位到对应tab
    uni.redirectTo({ url: `/pages/my/products?status=${statusValue}` })
  } catch (err) {
    uni.showToast({ title: err?.message || '保存失败', icon: 'none' })
  } finally {
    submitting.value = false
  }
}

// 保存草稿：status=0
function handleSaveDraft() {
  doSave(0)
}

// 提交审核：status=1
function handleSubmitForReview() {
  doSave(1)
}

function goBack() {
  uni.navigateBack()
}

onLoad(async (options) => {
  // 1. 先校验商家身份（非商家弹入驻引导）
  await checkMerchant()

  // 2. 编辑模式：拉取商品详情
  if (options?.id) {
    isEdit.value = true
    editId.value = options.id
    fetchDetail()
  }
})

// 商家身份校验：非商家弹出入驻弹窗
async function checkMerchant() {
  loading.value = true
  try {
    const res = await getMerchantStatus()
    const m = res.data?.merchant || {}
    isMerchant.value = !!m.is_merchant
    if (!isMerchant.value) {
      // 非商家：弹出入驻引导
      guardVisible.value = true
    }
  } catch (e) {
    // 静默失败，后续提交时后端会再次拦截
  } finally {
    loading.value = false
  }
}

// 入驻弹窗关闭：非商家直接返回上一页，不允许停留
function onGuardClose() {
  guardVisible.value = false
  if (!isMerchant.value) {
    uni.navigateBack()
  }
}

// 入驻支付成功：标记为商家，允许发布商品
function onGuardPaid() {
  isMerchant.value = true
  guardVisible.value = false
  uni.showToast({ title: '已开通商家身份，可发布商品', icon: 'none' })
}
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

/* ============ 背景特效（去蓝调，纯黑+绿） ============ */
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
  width: 440rpx; height: 440rpx;
  background: radial-gradient(circle, rgba(0, 255, 136, 0.3), transparent 70%);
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

/* ============ Hero（mp- 前缀避免全局冲突） ============ */
.mp-hero {
  position: relative;
  z-index: 5;
  padding: 48rpx 32rpx 32rpx;
  border-bottom: 1rpx solid var(--border);
}

.mp-hero-inner {
  /* 不限宽 */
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
}

/* ============ 内容区 ============ */
.content {
  position: relative;
  z-index: 5;
  padding: 40rpx 32rpx 340rpx;
}

/* 区块眉标 */
.section-eyebrow {
  display: inline-block;
  font-size: 22rpx;
  color: var(--accent);
  letter-spacing: 2rpx;
  margin-bottom: 20rpx;
  padding: 4rpx 16rpx;
  background: var(--accent-soft);
  border: 1rpx solid rgba(0, 255, 136, 0.18);
  border-radius: 8rpx;
}

/* ============ 预览卡片 ============ */
.preview-section {
  margin-bottom: 48rpx;
}

.preview-card {
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 20rpx;
  overflow: hidden;
}

.card-stripe {
  height: 4rpx;
  width: 100%;
  background: var(--border);
}
.card-stripe.st-published { background: linear-gradient(90deg, transparent, var(--accent), transparent); }
.card-stripe.st-draft { background: linear-gradient(90deg, transparent, var(--amber), transparent); }
.card-stripe.st-unpublished { background: var(--border); }

.preview-main {
  display: flex;
  gap: 24rpx;
  padding: 28rpx;
}

.preview-cover {
  width: 160rpx;
  height: 160rpx;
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
  font-size: 56rpx;
  font-weight: 700;
  color: var(--accent);
  opacity: 0.6;
  z-index: 1;
}

.preview-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  min-width: 0;
}

.info-meta {
  display: flex;
  align-items: center;
  gap: 10rpx;
  margin-bottom: 8rpx;
}

.meta-cat {
  font-size: 20rpx;
  color: var(--accent);
  padding: 2rpx 10rpx;
  background: var(--accent-soft);
  border-radius: 6rpx;
}

.meta-sep { color: var(--text-2); font-size: 20rpx; }
.meta-license { font-size: 20rpx; color: var(--text-2); }

.info-name {
  display: block;
  font-size: 30rpx;
  font-weight: 700;
  color: var(--text-0);
  margin-bottom: 4rpx;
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
  margin-bottom: 12rpx;
}

.info-stats {
  display: flex;
  align-items: baseline;
  gap: 16rpx;
}

.stat-price {
  font-size: 34rpx;
  font-weight: 700;
  color: var(--accent);
}

.stat-devices {
  font-size: 22rpx;
  color: var(--text-2);
  padding: 2rpx 12rpx;
  background: var(--bg-2);
  border-radius: 6rpx;
}

/* ============ 表单分区 ============ */
.form-section {
  margin-bottom: 48rpx;
}

.form-card {
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 20rpx;
  padding: 36rpx 28rpx;
}

.form-item {
  display: flex;
  flex-direction: column;
  margin-bottom: 32rpx;
}

.form-item:last-child {
  margin-bottom: 0;
}

.label {
  font-size: 24rpx;
  color: var(--text-1);
  margin-bottom: 14rpx;
  letter-spacing: 1rpx;
}

.required { color: var(--danger); }

.input {
  width: 100%;
  height: 88rpx;
  padding: 0 28rpx;
  background: var(--bg-2);
  border: 1rpx solid var(--border);
  border-radius: 14rpx;
  color: var(--text-0);
  font-size: 28rpx;
  box-sizing: border-box;
  transition: border-color 0.25s;
}

.input:focus {
  border-color: var(--accent);
}

.textarea {
  width: 100%;
  min-height: 220rpx;
  padding: 24rpx 28rpx;
  background: var(--bg-2);
  border: 1rpx solid var(--border);
  border-radius: 14rpx;
  color: var(--text-0);
  font-size: 28rpx;
  box-sizing: border-box;
  line-height: 1.6;
}

.placeholder { color: var(--text-2); }

.char-count {
  align-self: flex-end;
  font-size: 20rpx;
  color: var(--text-2);
  margin-top: 8rpx;
}

/* 选项网格（分类/授权类型/状态） */
.option-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}

.option-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8rpx;
  padding: 20rpx 28rpx;
  background: var(--bg-2);
  border: 1rpx solid var(--border);
  border-radius: 14rpx;
  min-width: 140rpx;
  transition: all 0.25s;
}

.option-item.active {
  background: var(--accent-soft);
  border-color: var(--accent);
  box-shadow: 0 0 20rpx rgba(0, 255, 136, 0.15);
}

.option-icon {
  font-size: 32rpx;
}

.option-text {
  font-size: 24rpx;
  color: var(--text-1);
}

.option-item.active .option-text {
  color: var(--accent);
  font-weight: 600;
}

/* 步进器 */
.stepper {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.stepper-btn {
  width: 80rpx;
  height: 80rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-2);
  border: 1rpx solid var(--border);
  border-radius: 14rpx;
  font-size: 36rpx;
  color: var(--text-0);
}

.stepper-btn:active {
  background: var(--accent-soft);
  border-color: var(--accent);
  color: var(--accent);
}

.stepper-input {
  flex: 1;
  height: 80rpx;
  text-align: center;
  background: var(--bg-2);
  border: 1rpx solid var(--border);
  border-radius: 14rpx;
  color: var(--text-0);
  font-size: 30rpx;
  font-weight: 600;
}

/* ============ 操作栏 ============ */
.action-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  gap: 16rpx;
  padding: 20rpx 32rpx calc(20rpx + env(safe-area-inset-bottom));
  background: var(--glass);
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
  border-top: 1rpx solid var(--border);
  z-index: 100;
}

/* H5 端避开左侧边栏 */
/* #ifdef H5 */
@media (min-width: 481px) {
  .action-bar {
    left: 260rpx;
    transition: left 0.25s ease;
  }
}
/* #endif */

.mp-btn-ghost {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 1;
  height: 88rpx;
  background: transparent;
  color: var(--text-0);
  border: 1rpx solid var(--border);
  border-radius: 14rpx;
  font-size: 28rpx;
  font-weight: 600;
}

.mp-btn-draft {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12rpx;
  flex: 2;
  height: 88rpx;
  background: var(--bg-2);
  color: var(--text-0);
  border: 1rpx solid var(--border);
  border-radius: 14rpx;
  font-size: 28rpx;
  font-weight: 600;
}

.mp-btn-draft:active {
  background: var(--accent-soft);
  border-color: var(--accent);
}

.mp-btn-primary {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12rpx;
  flex: 3;
  height: 88rpx;
  background: var(--accent);
  color: #050810;
  border-radius: 14rpx;
  font-size: 28rpx;
  font-weight: 700;
  box-shadow: 0 0 26rpx rgba(0, 255, 136, 0.28);
}

.mp-btn-primary.disabled,
.mp-btn-draft.disabled {
  opacity: 0.6;
}

.mp-btn-primary:active,
.mp-btn-draft:active {
  transform: translateY(-2rpx);
}

/* ============ 状态盒 ============ */
.state-box {
  position: relative;
  z-index: 5;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 200rpx 0 80rpx;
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

.loader-sm {
  width: 24rpx;
  height: 24rpx;
  border: 2rpx solid var(--border);
  border-top-color: #050810;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin { to { transform: rotate(360deg); } }

.state-text {
  font-size: 26rpx;
  color: var(--text-2);
}
</style>
