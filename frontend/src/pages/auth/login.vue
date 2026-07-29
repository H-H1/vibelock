<template>
  <view class="auth-page">
    <!-- 主题切换 -->
    <ThemeFab :top="24" />

    <view class="auth-card">
      <view class="auth-header">
        <text class="logo" @tap="goHome">VibeLock</text>
        <text class="title">欢迎回来</text>
        <text class="subtitle">邮箱验证码登录，未注册邮箱将自动创建账号</text>
      </view>

      <view class="auth-form">
        <view class="form-item">
          <text class="label">邮箱</text>
          <view class="email-row">
            <input
              v-model.trim="form.emailPrefix"
              class="input email-prefix-input"
              type="text"
              placeholder="请输入邮箱前缀"
              placeholder-class="placeholder"
              @input="showSuffixList = true"
              @focus="showSuffixList = true"
              @blur="onEmailBlur"
            />
            <view class="suffix-current" @tap="showSuffixList = !showSuffixList">
              <text class="suffix-current-text">{{ form.suffix }}</text>
              <text class="suffix-arrow">{{ showSuffixList ? '▲' : '▼' }}</text>
            </view>
          </view>
          <!-- 后缀下拉列表 -->
          <view v-if="showSuffixList && (filteredSuffixes.length || showCustomInput)" class="suffix-list">
            <view
              v-for="s in filteredSuffixes"
              :key="s"
              class="suffix-item"
              @tap="pickSuffix(s)"
            >
              <text class="suffix-item-text">{{ form.emailPrefix || 'example' }}{{ s }}</text>
            </view>
            <!-- 手动输入自定义后缀 -->
            <view class="suffix-item suffix-custom" @tap="startCustomInput">
              <text class="suffix-item-text" style="color: var(--accent)">✏️ 手动输入</text>
            </view>
          </view>
          <!-- 自定义后缀输入框 -->
          <view v-if="showCustomInput" class="custom-suffix-row">
            <text class="custom-at">@</text>
            <input
              v-model.trim="customDomain"
              class="input custom-domain-input"
              type="text"
              placeholder="example.com"
              placeholder-class="placeholder"
              @confirm="confirmCustomSuffix"
            />
            <button class="custom-confirm-btn" @tap="confirmCustomSuffix">确认</button>
          </view>
        </view>

        <view class="form-item">
          <text class="label">验证码</text>
          <view class="code-row">
            <input
              v-model.trim="form.code"
              class="input code-input"
              type="number"
              maxlength="6"
              placeholder="6 位验证码"
              placeholder-class="placeholder"
            />
            <button
              class="code-btn"
              :disabled="counting || sending"
              @tap="handleSendCode"
            >
              {{ counting ? `${countdown}s 后重发` : (sending ? '发送中…' : '获取验证码') }}
            </button>
          </view>
        </view>

        <text v-if="errorMsg" class="error-msg">{{ errorMsg }}</text>
        <text v-if="successMsg" class="success-msg">{{ successMsg }}</text>

        <button class="submit-btn" :disabled="loading" @tap="handleSubmit">
          {{ loading ? '登录中…' : '登录 / 注册' }}
        </button>
      </view>

      <view class="auth-footer">
        <text class="footer-text">未注册的邮箱验证通过后将自动创建账号</text>
      </view>
    </view>
  </view>
</template>

<script setup>
import { reactive, ref, computed, onUnmounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { useAuthStore } from '@/store/auth'
import { sendCode } from '@/api/auth'
import { redirectAfterLogin } from '@/utils/auth'
import ThemeFab from '@/components/ThemeFab.vue'

const authStore = useAuthStore()

// 常见邮箱后缀
const EMAIL_SUFFIXES = [
  '@qq.com',
  '@163.com',
  '@126.com',
  '@gmail.com',
  '@outlook.com',
  '@hotmail.com',
  '@foxmail.com',
  '@sina.com',
  '@sohu.com',
  '@139.com',
  '@aliyun.com',
  '@yeah.net',
  '@icloud.com',
  '@tom.com',
  '@189.cn',
  '@wo.cn'
]

const form = reactive({ emailPrefix: '', suffix: '@qq.com', code: '' })
const loading = ref(false)
const sending = ref(false)
const counting = ref(false)
const countdown = ref(60)
const errorMsg = ref('')
const successMsg = ref('')
const redirect = ref('')
const showSuffixList = ref(false)
const showCustomInput = ref(false)
const customDomain = ref('')
let timer = null

// 完整邮箱地址
const fullEmail = computed(() => {
  // 用户若直接输入了含 @ 的完整邮箱，优先使用输入值
  if (form.emailPrefix.includes('@')) return form.emailPrefix.trim().toLowerCase()
  return form.emailPrefix ? (form.emailPrefix + form.suffix).toLowerCase() : ''
})

// 前缀里输入了 @ 时，按用户输入的部分后缀过滤列表
const filteredSuffixes = computed(() => {
  const atIndex = form.emailPrefix.indexOf('@')
  if (atIndex === -1) return EMAIL_SUFFIXES
  const partial = form.emailPrefix.slice(atIndex).toLowerCase()
  const list = EMAIL_SUFFIXES.filter(s => s.startsWith(partial))
  return list.length ? list : EMAIL_SUFFIXES
})

onLoad((options) => {
  redirect.value = options?.redirect ? decodeURIComponent(options.redirect) : ''

  // 已有登录态（storage 中存在 token/user）：无需重复登录，直接跳转商城或 redirect 目标页
  if (authStore.isLoggedIn && authStore.user) {
    redirectAfterLogin(redirect.value)
  }
})

onUnmounted(() => { if (timer) clearInterval(timer) })

function pickSuffix(s) {
  // 去掉前缀中已输入的 @ 及以后部分，统一由选择器拼接
  const atIndex = form.emailPrefix.indexOf('@')
  if (atIndex !== -1) form.emailPrefix = form.emailPrefix.slice(0, atIndex)
  form.suffix = s
  showSuffixList.value = false
}

function startCustomInput() {
  showCustomInput.value = true
  customDomain.value = ''
  // 保留列表不收起，方便用户看清当前在做什么
}

function confirmCustomSuffix() {
  if (!customDomain.value) {
    if (typeof uni !== 'undefined' && uni.showToast) {
      uni.showToast({ title: '请输入域名', icon: 'none' })
    }
    return
  }
  const domain = customDomain.value.startsWith('.')
    ? customDomain.value
    : '.' + customDomain.value
  // 提取 @ 之后的主域名部分（用户可能输入完整域名如 qq.com）
  const suffix = '@' + domain.replace(/^\./, '')
  form.suffix = suffix
  showCustomInput.value = false
  showSuffixList.value = false
}

function onEmailBlur() {
  // 延迟收起，避免点击列表项时 blur 先触发导致 tap 失效
  setTimeout(() => { showSuffixList.value = false }, 150)
}

function validEmail() {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(fullEmail.value)
}

function startCountdown() {
  counting.value = true
  countdown.value = 60
  timer = setInterval(() => {
    countdown.value--
    if (countdown.value <= 0) {
      clearInterval(timer)
      counting.value = false
    }
  }, 1000)
}

async function handleSendCode() {
  if (counting.value || sending.value) return
  if (!validEmail()) {
    errorMsg.value = '请输入正确的邮箱'
    successMsg.value = ''
    return
  }
  errorMsg.value = ''
  successMsg.value = ''
  sending.value = true
  try {
    const res = await sendCode({ email: fullEmail.value, type: 'login' })
    successMsg.value = res.message || '验证码已发送，请查收邮件'
    startCountdown()
  } catch (err) {
    errorMsg.value = err?.message || '验证码发送失败'
  } finally {
    sending.value = false
  }
}

async function handleSubmit() {
  if (loading.value) return
  if (!validEmail() || !form.code) {
    errorMsg.value = '请输入邮箱和验证码'
    return
  }
  errorMsg.value = ''
  successMsg.value = ''
  loading.value = true
  try {
    await authStore.login(fullEmail.value, form.code)
    uni.showToast({ title: '登录成功', icon: 'success' })
    setTimeout(() => redirectAfterLogin(redirect.value), 500)
  } catch (err) {
    errorMsg.value = err?.message || '登录失败，请稍后重试'
  } finally {
    loading.value = false
  }
}

function goHome() {
  uni.switchTab({ url: '/pages/index/index' })
}
</script>

<style scoped>
.auth-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 32rpx 32rpx 140rpx;
  background: var(--bg-0);
}

.auth-card {
  width: 100%;
  max-width: 640rpx;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 24rpx;
  padding: 56rpx 48rpx;
}

.auth-header {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin-bottom: 48rpx;
}

.logo {
  font-size: 36rpx;
  font-weight: 700;
  color: var(--accent);
  margin-bottom: 32rpx;
}

.title {
  font-size: 48rpx;
  font-weight: 700;
  color: var(--text-0);
  margin-bottom: 12rpx;
}

.subtitle {
  font-size: 26rpx;
  color: var(--text-1);
}

.form-item {
  margin-bottom: 32rpx;
}

.label {
  display: block;
  font-size: 26rpx;
  color: var(--text-1);
  margin-bottom: 16rpx;
}

.input {
  width: 100%;
  height: 88rpx;
  padding: 0 28rpx;
  background: var(--bg-2);
  border: 1rpx solid var(--border);
  border-radius: 16rpx;
  color: var(--text-0);
  font-size: 28rpx;
  box-sizing: border-box;
}

.placeholder {
  color: var(--text-2);
}

/* 邮箱前缀 + 后缀选择 */
.email-row {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.email-prefix-input {
  flex: 1;
}

.suffix-current {
  flex-shrink: 0;
  height: 88rpx;
  display: flex;
  align-items: center;
  gap: 8rpx;
  padding: 0 24rpx;
  background: var(--bg-2);
  border: 1rpx solid var(--border);
  border-radius: 16rpx;
}

.suffix-current-text {
  color: var(--text-0);
  font-size: 28rpx;
}

.suffix-arrow {
  color: var(--text-2);
  font-size: 20rpx;
}

.suffix-list {
  margin-top: 12rpx;
  background: var(--bg-2);
  border: 1rpx solid var(--border);
  border-radius: 16rpx;
  max-height: 480rpx;
  overflow-y: auto;
}

.suffix-item {
  padding: 24rpx 28rpx;
  border-bottom: 1rpx solid var(--border);
}

.suffix-item:last-child {
  border-bottom: none;
}

.suffix-item:active {
  background: var(--accent-soft);
}

/* 手动输入自定义后缀 */
.custom-suffix-row {
  margin-top: 12rpx;
  display: flex;
  align-items: center;
  gap: 12rpx;
}

.custom-at {
  flex-shrink: 0;
  color: var(--text-1);
  font-size: 28rpx;
  font-weight: 600;
}

.custom-domain-input {
  flex: 1;
}

.custom-confirm-btn {
  flex-shrink: 0;
  height: 88rpx;
  line-height: 88rpx;
  padding: 0 28rpx;
  background: var(--accent);
  border-radius: 16rpx;
  color: #050810;
  font-size: 24rpx;
  font-weight: 600;
}

.custom-confirm-btn::after {
  border: none;
}

.suffix-item-text {
  color: var(--text-0);
  font-size: 28rpx;
}

.code-row {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.code-input {
  flex: 1;
}

.code-btn {
  flex-shrink: 0;
  height: 88rpx;
  line-height: 88rpx;
  padding: 0 24rpx;
  background: transparent;
  border: 1rpx solid var(--accent);
  border-radius: 16rpx;
  color: var(--accent);
  font-size: 24rpx;
  white-space: nowrap;
}

.code-btn[disabled] {
  opacity: 0.5;
}

.code-btn::after {
  border: none;
}

.error-msg {
  display: block;
  color: var(--danger);
  font-size: 26rpx;
  text-align: center;
  margin-bottom: 24rpx;
}

.success-msg {
  display: block;
  color: var(--accent);
  font-size: 26rpx;
  text-align: center;
  margin-bottom: 24rpx;
}

.submit-btn {
  width: 100%;
  height: 92rpx;
  line-height: 92rpx;
  background: var(--accent);
  border-radius: 16rpx;
  color: #050810;
  font-size: 30rpx;
  font-weight: 600;
}

.submit-btn[disabled] {
  opacity: 0.6;
}

.submit-btn::after {
  border: none;
}

.auth-footer {
  margin-top: 36rpx;
  text-align: center;
  font-size: 26rpx;
}

.footer-text {
  color: var(--text-1);
}

.footer-link {
  color: var(--accent);
}
</style>
