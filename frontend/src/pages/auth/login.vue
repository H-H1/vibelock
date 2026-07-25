<template>
  <view class="auth-page">
    <view class="auth-card">
      <view class="auth-header">
        <text class="logo" @tap="goHome">VibeLock</text>
        <text class="title">欢迎回来</text>
        <text class="subtitle">邮箱验证码登录，未注册邮箱将自动创建账号</text>
      </view>

      <view class="auth-form">
        <view class="form-item">
          <text class="label">邮箱</text>
          <input
            v-model.trim="form.email"
            class="input"
            type="text"
            placeholder="请输入邮箱"
            placeholder-class="placeholder"
          />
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
import { reactive, ref, onUnmounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { useAuthStore } from '@/store/auth'
import { sendCode } from '@/api/auth'
import { redirectAfterLogin } from '@/utils/auth'

const authStore = useAuthStore()

const form = reactive({ email: '', code: '' })
const loading = ref(false)
const sending = ref(false)
const counting = ref(false)
const countdown = ref(60)
const errorMsg = ref('')
const successMsg = ref('')
const redirect = ref('')
let timer = null

onLoad((options) => {
  redirect.value = options?.redirect ? decodeURIComponent(options.redirect) : ''
})

onUnmounted(() => { if (timer) clearInterval(timer) })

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
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) {
    errorMsg.value = '请输入正确的邮箱'
    successMsg.value = ''
    return
  }
  errorMsg.value = ''
  successMsg.value = ''
  sending.value = true
  try {
    const res = await sendCode({ email: form.email, type: 'login' })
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
  if (!form.email || !form.code) {
    errorMsg.value = '请输入邮箱和验证码'
    return
  }
  errorMsg.value = ''
  successMsg.value = ''
  loading.value = true
  try {
    await authStore.login(form.email, form.code)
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
  padding: 32rpx;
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
