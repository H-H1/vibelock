<template>
  <view class="theme-fab" :style="{ top: top + 'rpx' }">
    <ThemeSwitcher />
  </view>
</template>

<script setup>
import ThemeSwitcher from '@/components/ThemeSwitcher.vue'

defineProps({
  // 距离顶部偏移（rpx），默认 24rpx
  top: {
    type: Number,
    default: 24
  }
})
</script>

<style scoped>
.theme-fab {
  position: fixed;
  right: 24rpx;
  z-index: 999;
}
</style>
