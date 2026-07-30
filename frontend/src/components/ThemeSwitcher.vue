<template>
  <view class="theme-switcher">
    <!-- 触发按钮 -->
    <view class="trigger" @tap="togglePanel">
      <text class="trigger-icon">{{ currentIcon }}</text>
    </view>

    <!-- 下拉面板 -->
    <view v-if="showPanel" class="panel" @tap.stop>
      <view class="panel-header">
        <text class="panel-title">主题设置</text>
      </view>
      <view class="panel-list">
        <view
          v-for="opt in options"
          :key="opt.value"
          class="panel-item"
          :class="{ active: themeStore.mode === opt.value }"
          @tap="selectMode(opt.value)"
        >
          <text class="item-icon">{{ opt.icon }}</text>
          <view class="item-body">
            <text class="item-label">{{ opt.label }}</text>
            <text class="item-desc">{{ opt.desc }}</text>
          </view>
          <text v-if="themeStore.mode === opt.value" class="item-check">✓</text>
        </view>
      </view>
      <view class="panel-footer">
        <text class="footer-text">当前生效：{{ themeStore.effective === 'dark' ? '高级黑' : '高级白' }}</text>
      </view>
    </view>

    <!-- 遮罩（点击关闭） -->
    <view v-if="showPanel" class="mask" @tap="closePanel"></view>
  </view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useThemeStore } from '@/store/theme'

const themeStore = useThemeStore()
const showPanel = ref(false)

const options = [
  { value: 'dark', label: '高级黑', desc: '纯黑底 · 绿色强调', icon: '🌙' },
  { value: 'light', label: '高级白', desc: '纯白底 · 墨绿强调', icon: '☀️' },
  { value: 'system', label: '跟随系统', desc: '自动匹配系统深浅色', icon: '🖥️' }
]

const currentIcon = computed(() => {
  const opt = options.find(o => o.value === themeStore.mode)
  return opt ? opt.icon : '🌙'
})

function togglePanel() {
  showPanel.value = !showPanel.value
}

function closePanel() {
  showPanel.value = false
}

function selectMode(mode) {
  themeStore.setMode(mode)
  setTimeout(() => closePanel(), 200)
}
</script>

<style scoped>
.theme-switcher {
  position: relative;
  z-index: 1001;
}

/* 触发按钮 */
.trigger {
  width: 64rpx;
  height: 62rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 14rpx;
  cursor: pointer;
  transition: border-color 0.25s;
  margin-top: -10rpx; 
}

.trigger:active {
  border-color: var(--accent);
}

.trigger-icon {
  font-size: 32rpx;
}

/* 下拉面板 */
.panel {
  position: absolute;
  top: 76rpx;
  right: 0;
  width: 440rpx;
  background: var(--bg-1);
  border: 1rpx solid var(--border);
  border-radius: 20rpx;
  box-shadow: 0 20rpx 60rpx rgba(0, 0, 0, 0.4);
  overflow: hidden;
  z-index: 1002;
  animation: panelIn 0.2s ease-out;
}

@keyframes panelIn {
  from { opacity: 0; transform: translateY(-10rpx); }
  to { opacity: 1; transform: none; }
}

.panel-header {
  padding: 24rpx 28rpx 16rpx;
  border-bottom: 1rpx solid var(--border);
}

.panel-title {
  font-size: 24rpx;
  color: var(--text-2);
  letter-spacing: 2rpx;
  text-transform: uppercase;
}

.panel-list {
  padding: 12rpx 0;
}

.panel-item {
  display: flex;
  align-items: center;
  gap: 20rpx;
  padding: 20rpx 28rpx;
  transition: background 0.2s;
}

.panel-item:active {
  background: var(--bg-2);
}

.panel-item.active {
  background: var(--accent-soft);
}

.item-icon {
  font-size: 36rpx;
  flex-shrink: 0;
}

.item-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 4rpx;
}

.item-label {
  font-size: 28rpx;
  font-weight: 600;
  color: var(--text-0);
}

.panel-item.active .item-label {
  color: var(--accent);
}

.item-desc {
  font-size: 22rpx;
  color: var(--text-2);
}

.item-check {
  font-size: 28rpx;
  color: var(--accent);
  font-weight: 700;
}

.panel-footer {
  padding: 16rpx 28rpx;
  border-top: 1rpx solid var(--border);
}

.footer-text {
  font-size: 22rpx;
  color: var(--text-2);
}

/* 遮罩 */
.mask {
  position: fixed;
  inset: 0;
  z-index: 1000;
}
</style>
