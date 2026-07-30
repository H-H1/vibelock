<template>
  <view v-if="visible" class="guard-mask" @tap="onMaskTap">
    <view class="guard-modal" @tap.stop>
      <!-- 关闭按钮 -->
      <view class="close-btn" @tap="close">×</view>

      <!-- 头部品牌区 -->
      <view class="guard-header">
        <view class="brand-badge">
          <text class="brand-icon">V</text>
        </view>
        <text class="brand-title">Vibe<text class="accent">Lock</text></text>
        <text class="brand-sub">// 商家入驻</text>
      </view>

      <!-- 提示 -->
      <view class="intro">
        <text class="intro-text">选择适合你的套餐，支付后即可发布商品</text>
        <text class="intro-sub">入门套餐已含 VibeLock Skill 永久使用费</text>
      </view>

      <!-- 套餐卡片：4 档并排，可点选 -->
      <view class="tiers-grid">
        <view
          v-for="p in plans"
          :key="p.code"
          class="tier-card"
          :class="{ 'tier-card-active': selectedPlanCode === p.code }"
          @tap="selectPlan(p.code)"
        >
          <!-- 选中角标 -->
          <view v-if="selectedPlanCode === p.code" class="tier-check">✓</view>

          <text class="tier-name">{{ p.name }}</text>
          <text class="tier-range">{{ formatRange(p) }}</text>

          <view class="tier-price-row">
            <text class="tier-currency">¥</text>
            <text class="tier-amount">{{ formatPrice(p.unit_price_year) }}</text>
            <text class="tier-unit">/个/年</text>
          </view>
          <text class="tier-month">¥{{ formatPrice(p.unit_price_month) }}/个/月</text>

          <text class="tier-desc">{{ p.description }}</text>
        </view>
      </view>

      <!-- 席位数量调整 -->
      <view v-if="currentPlan" class="seats-row">
        <text class="seats-label">席位数量</text>
        <view class="seats-input">
          <view class="seats-btn" @tap="adjustSeats(-1)">−</view>
          <input
            class="seats-num"
            type="number"
            v-model.number="seats"
            @blur="clampSeats"
          />
          <view class="seats-btn" @tap="adjustSeats(1)">+</view>
        </view>
        <text class="seats-tip">{{ seatsRangeTip }}</text>
      </view>

      <!-- 总价展示 -->
      <view v-if="currentPlan" class="total-card">
        <view class="total-row">
          <text class="total-label">首年费用</text>
          <view class="total-price">
            <text class="total-currency">¥</text>
            <text class="total-amount">{{ formatPrice(totalAmount) }}</text>
          </view>
        </view>
        <text class="total-formula">{{ seats }} 席位 × ¥{{ formatPrice(currentPlan.unit_price_year) }}/个/年</text>
      </view>

      <!-- 加载态 -->
      <view v-if="loading" class="loading-row">
        <view class="mini-loader"></view>
        <text class="loading-text">{{ loadingText }}</text>
      </view>

      <!-- 操作按钮 -->
      <template v-else>
        <button v-if="!isMerchant" class="pay-btn" :disabled="!selectedPlanCode" @tap="handlePayNow">
          {{ payButtonText }}
        </button>
        <view v-else class="already-merchant">
          <text class="already-icon">✓</text>
          <text class="already-text">你已是商家，可正常发布商品</text>
          <button class="enter-btn" @tap="handleEnter">进入发布</button>
        </view>
        <text v-if="!isMerchant" class="pay-tip">支付使用微信模拟支付，点击按钮即刻完成</text>
      </template>
    </view>
  </view>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { getMerchantStatus, getPlans, createOnboarding, payOnboarding } from '@/api/merchant'

const props = defineProps({
  visible: { type: Boolean, default: false }
})

const emit = defineEmits(['close', 'paid'])

const loading = ref(false)
const loadingText = ref('')
const isMerchant = ref(false)
const pendingOrderId = ref('')

// 套餐列表 + 选中状态
const plans = ref([])
const selectedPlanCode = ref('')
const seats = ref(5)

// 当前选中套餐
const currentPlan = computed(() =>
  plans.value.find(p => p.code === selectedPlanCode.value)
)

// 总价 = 席位数量 × 年费单价
const totalAmount = computed(() => {
  if (!currentPlan.value) return 0
  return seats.value * currentPlan.value.unit_price_year
})

// 席位范围提示
const seatsRangeTip = computed(() => {
  if (!currentPlan.value) return ''
  const p = currentPlan.value
  if (p.max_seats === 0) return `最少 ${p.min_seats} 个席位`
  return `${p.min_seats}-${p.max_seats} 个席位`
})

// 支付按钮文案
const payButtonText = computed(() => {
  if (!selectedPlanCode.value) return '请先选择套餐'
  return `立即支付 ¥${formatPrice(totalAmount.value)}`
})

// 弹窗打开时拉取套餐列表 + 入驻状态
watch(() => props.visible, async (v) => {
  if (!v) return
  await Promise.all([loadPlans(), refreshStatus()])
})

async function loadPlans() {
  try {
    const res = await getPlans()
    plans.value = res.data?.plans || []
    // 默认选中基础档
    if (plans.value.length > 0 && !selectedPlanCode.value) {
      const basic = plans.value.find(p => p.code === 'basic')
      selectedPlanCode.value = basic ? basic.code : plans.value[0].code
      seats.value = currentPlan.value?.min_seats || 5
    }
  } catch (e) {
    // 静默失败
  }
}

async function refreshStatus() {
  try {
    const res = await getMerchantStatus()
    const m = res.data?.merchant || {}
    isMerchant.value = !!m.is_merchant
    pendingOrderId.value = m.pending_order_id || ''
  } catch (e) {
    // 静默失败
  }
}

function selectPlan(code) {
  selectedPlanCode.value = code
  // 切换套餐时把席位数重置为当前套餐的最小值
  const p = plans.value.find(x => x.code === code)
  if (p) seats.value = p.min_seats
}

function adjustSeats(delta) {
  if (!currentPlan.value) return
  seats.value = seats.value + delta
  clampSeats()
}

function clampSeats() {
  if (!currentPlan.value) return
  const p = currentPlan.value
  let n = parseInt(seats.value) || p.min_seats
  if (n < p.min_seats) n = p.min_seats
  if (p.max_seats > 0 && n > p.max_seats) n = p.max_seats
  seats.value = n
}

async function handlePayNow() {
  if (!selectedPlanCode.value || !currentPlan.value) return
  clampSeats()

  loading.value = true
  loadingText.value = '创建入驻订单…'
  try {
    const res = await createOnboarding(selectedPlanCode.value, seats.value)
    const seasonId = res.data?.merchant?.season_id
    if (!seasonId) throw new Error('订单创建失败')

    loadingText.value = '微信支付中…'
    await payOnboarding(seasonId)

    isMerchant.value = true
    pendingOrderId.value = ''
    uni.showToast({ title: '入驻成功', icon: 'success' })
    setTimeout(() => {
      emit('paid')
      close()
    }, 800)
  } catch (e) {
    uni.showToast({ title: e?.message || '支付失败', icon: 'none' })
  } finally {
    loading.value = false
    loadingText.value = ''
  }
}

function handleEnter() {
  emit('paid')
  close()
}

function onMaskTap() {
  if (!isMerchant.value) return
  close()
}

function close() {
  emit('close')
}

// 格式化席位范围
function formatRange(p) {
  if (p.max_seats === 0) return `${p.min_seats}+ 席位`
  return `${p.min_seats}-${p.max_seats} 席位`
}

// 格式化价格（整数不带小数，小数保留 1 位）
function formatPrice(n) {
  if (n == null) return '0'
  return n % 1 === 0 ? String(n) : n.toFixed(1)
}
</script>

<style scoped>
.guard-mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.78);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  z-index: 9999;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 32rpx;
}

.guard-modal {
  position: relative;
  width: 100%;
  max-width: 720rpx;
  max-height: 90vh;
  overflow-y: auto;
  background: var(--bg-1);
  border: 1rpx solid var(--border-strong);
  border-radius: 28rpx;
  padding: 48rpx 40rpx 40rpx;
  box-shadow: 0 24rpx 80rpx rgba(0, 0, 0, 0.5);
}

.close-btn {
  position: absolute;
  top: 20rpx;
  right: 24rpx;
  width: 56rpx;
  height: 56rpx;
  line-height: 52rpx;
  text-align: center;
  font-size: 40rpx;
  color: var(--text-2);
  border-radius: 50%;
  cursor: pointer;
  z-index: 10;
}

.close-btn:hover {
  background: var(--bg-2);
  color: var(--text-0);
}

/* 头部品牌区 */
.guard-header {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8rpx;
  margin-bottom: 24rpx;
}

.brand-badge {
  width: 80rpx;
  height: 80rpx;
  border-radius: 20rpx;
  background: var(--accent-soft);
  border: 2rpx solid var(--accent);
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 8rpx;
  box-shadow: 0 0 24rpx rgba(0, 255, 136, 0.3);
}

.brand-icon {
  font-size: 44rpx;
  font-weight: 800;
  color: var(--accent);
}

.brand-title {
  font-size: 36rpx;
  font-weight: 800;
  color: var(--text-0);
  letter-spacing: -1rpx;
}

.accent {
  color: var(--accent);
}

.brand-sub {
  font-size: 22rpx;
  color: var(--text-2);
  font-family: 'SF Mono', 'Menlo', monospace;
}

/* 提示 */
.intro {
  text-align: center;
  margin-bottom: 32rpx;
}

.intro-text {
  display: block;
  font-size: 26rpx;
  color: var(--text-0);
  margin-bottom: 6rpx;
}

.intro-sub {
  display: block;
  font-size: 20rpx;
  color: var(--text-2);
}

/* 套餐卡片：4 档并排 */
.tiers-grid {
  display: flex;
  gap: 12rpx;
  margin-bottom: 24rpx;
}

.tier-card {
  position: relative;
  flex: 1;
  background: var(--bg-0);
  border: 2rpx solid var(--border);
  border-radius: 16rpx;
  padding: 24rpx 16rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 6rpx;
  min-width: 0;
  cursor: pointer;
  transition: all 0.2s ease;
}

.tier-card:hover {
  border-color: var(--accent);
  transform: translateY(-2rpx);
}

.tier-card-active {
  background: var(--accent-soft);
  border-color: var(--accent);
  box-shadow: 0 0 20rpx rgba(0, 255, 136, 0.2);
}

.tier-check {
  position: absolute;
  top: -2rpx;
  right: -2rpx;
  width: 36rpx;
  height: 36rpx;
  line-height: 36rpx;
  text-align: center;
  background: var(--accent);
  color: #050810;
  font-size: 22rpx;
  font-weight: 800;
  border-radius: 0 14rpx 0 14rpx;
}

.tier-name {
  font-size: 24rpx;
  font-weight: 700;
  color: var(--text-0);
}

.tier-card-active .tier-name {
  color: var(--accent);
}

.tier-range {
  font-size: 18rpx;
  color: var(--text-2);
}

.tier-price-row {
  display: flex;
  align-items: baseline;
  justify-content: center;
  gap: 2rpx;
  margin: 4rpx 0;
}

.tier-currency {
  font-size: 20rpx;
  color: var(--accent);
  font-weight: 700;
}

.tier-amount {
  font-size: 44rpx;
  color: var(--accent);
  font-weight: 800;
  line-height: 1;
}

.tier-unit {
  font-size: 16rpx;
  color: var(--text-2);
}

.tier-month {
  font-size: 18rpx;
  color: var(--text-1);
}

.tier-desc {
  font-size: 16rpx;
  color: var(--text-2);
  line-height: 1.3;
  margin-top: 4rpx;
}

/* 席位数量 */
.seats-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16rpx;
  background: var(--bg-0);
  border: 1rpx solid var(--border);
  border-radius: 16rpx;
  padding: 20rpx 24rpx;
  margin-bottom: 16rpx;
}

.seats-label {
  font-size: 24rpx;
  color: var(--text-0);
  font-weight: 600;
}

.seats-input {
  display: flex;
  align-items: center;
  gap: 8rpx;
}

.seats-btn {
  width: 48rpx;
  height: 48rpx;
  line-height: 44rpx;
  text-align: center;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 8rpx;
  font-size: 28rpx;
  color: var(--text-0);
  cursor: pointer;
  user-select: none;
}

.seats-btn:hover {
  border-color: var(--accent);
  color: var(--accent);
}

.seats-num {
  width: 80rpx;
  height: 48rpx;
  line-height: 48rpx;
  text-align: center;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 8rpx;
  font-size: 26rpx;
  color: var(--text-0);
}

.seats-tip {
  font-size: 18rpx;
  color: var(--text-2);
  flex-shrink: 0;
}

/* 总价卡片 */
.total-card {
  background: linear-gradient(135deg, rgba(0, 255, 136, 0.08) 0%, rgba(0, 255, 136, 0.02) 100%);
  border: 1rpx solid var(--accent);
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 24rpx;
  text-align: center;
}

.total-row {
  display: flex;
  align-items: baseline;
  justify-content: center;
  gap: 12rpx;
  margin-bottom: 8rpx;
}

.total-label {
  font-size: 22rpx;
  color: var(--text-1);
}

.total-price {
  display: flex;
  align-items: baseline;
  gap: 4rpx;
}

.total-currency {
  font-size: 24rpx;
  color: var(--accent);
  font-weight: 700;
}

.total-amount {
  font-size: 56rpx;
  color: var(--accent);
  font-weight: 800;
  line-height: 1;
}

.total-formula {
  font-size: 20rpx;
  color: var(--text-2);
}

/* 加载态 */
.loading-row {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12rpx;
  padding: 24rpx 0;
}

.mini-loader {
  width: 28rpx;
  height: 28rpx;
  border: 3rpx solid var(--border);
  border-top-color: var(--accent);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.loading-text {
  font-size: 24rpx;
  color: var(--text-1);
}

/* 支付按钮 */
.pay-btn {
  width: 100%;
  height: 96rpx;
  line-height: 96rpx;
  background: var(--accent);
  color: #050810;
  border-radius: 16rpx;
  font-size: 30rpx;
  font-weight: 700;
  box-shadow: 0 8rpx 24rpx rgba(0, 255, 136, 0.3);
}

.pay-btn[disabled] {
  opacity: 0.5;
}

.pay-btn::after {
  border: none;
}

.pay-tip {
  display: block;
  text-align: center;
  font-size: 20rpx;
  color: var(--text-2);
  margin-top: 16rpx;
}

/* 已是商家 */
.already-merchant {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12rpx;
  padding: 16rpx 0;
}

.already-icon {
  width: 64rpx;
  height: 64rpx;
  line-height: 64rpx;
  text-align: center;
  background: var(--accent-soft);
  color: var(--accent);
  border-radius: 50%;
  font-size: 36rpx;
  font-weight: 800;
}

.already-text {
  font-size: 24rpx;
  color: var(--text-1);
}

.enter-btn {
  margin-top: 8rpx;
  width: 60%;
  height: 80rpx;
  line-height: 80rpx;
  background: var(--accent);
  color: #050810;
  border-radius: 12rpx;
  font-size: 26rpx;
  font-weight: 700;
}

.enter-btn::after {
  border: none;
}

/* 窄屏：4 档改为 2x2 网格 */
@media (max-width: 480px) {
  .tiers-grid {
    flex-wrap: wrap;
  }
  .tier-card {
    flex: 0 0 calc(50% - 6rpx);
  }
  .seats-row {
    flex-direction: column;
    align-items: stretch;
    gap: 12rpx;
  }
  .seats-input {
    justify-content: center;
  }
}
</style>
