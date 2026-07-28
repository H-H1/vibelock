<template>
  <view class="bubble-bg" aria-hidden="true">
    <view
      v-for="b in bubbles"
      :key="b.id"
      class="bubble"
      :class="b.color"
      :style="{
        left: b.left + '%',
        width: b.size + 'rpx',
        height: b.size + 'rpx',
        animationDuration: b.duration + 's',
        animationDelay: b.delay + 's'
      }"
    ></view>
  </view>
</template>

<script setup>
import { ref, onMounted } from 'vue'

const bubbles = ref([])

onMounted(() => {
  // 生成 18 个气泡，随机位置、大小、速度、延迟
  // 仅绿色 + 白色透明，去除蓝色，保持高级感
  const colors = ['green', 'white', 'white', 'green']
  const arr = []
  for (let i = 0; i < 18; i++) {
    arr.push({
      id: i,
      left: Math.random() * 100,
      size: 20 + Math.random() * 80, // 20~100rpx
      duration: 14 + Math.random() * 16, // 14~30s
      delay: -Math.random() * 20, // 负延迟让气泡错峰出现
      color: colors[i % colors.length]
    })
  }
  bubbles.value = arr
})
</script>

<style scoped>
.bubble-bg {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  overflow: hidden;
}

.bubble {
  position: absolute;
  bottom: -200rpx;
  border-radius: 50%;
  opacity: 0;
  animation: bubbleRise linear infinite;
  filter: blur(2px);
}

/* 颜色变体：去蓝调，仅绿色 + 白色透明 */
/* 暗色主题：绿色 + 白色气泡 */
.bubble.green {
  background: radial-gradient(circle at 30% 30%, rgba(0, 255, 136, 0.4), rgba(0, 255, 136, 0.08) 60%, transparent);
  box-shadow: 0 0 24rpx rgba(0, 255, 136, 0.15);
}
.bubble.white {
  background: radial-gradient(circle at 30% 30%, rgba(255, 255, 255, 0.18), rgba(255, 255, 255, 0.04) 60%, transparent);
  box-shadow: 0 0 24rpx rgba(255, 255, 255, 0.08);
}

/* 亮色主题：绿色 + 灰色气泡（白色在白底不可见） */
[data-theme="light"] .bubble.green {
  background: radial-gradient(circle at 30% 30%, rgba(0, 179, 100, 0.3), rgba(0, 179, 100, 0.06) 60%, transparent);
  box-shadow: 0 0 24rpx rgba(0, 179, 100, 0.12);
}
[data-theme="light"] .bubble.white {
  background: radial-gradient(circle at 30% 30%, rgba(0, 0, 0, 0.08), rgba(0, 0, 0, 0.02) 60%, transparent);
  box-shadow: 0 0 24rpx rgba(0, 0, 0, 0.05);
}

@keyframes bubbleRise {
  0% {
    bottom: -200rpx;
    opacity: 0;
    transform: translateX(0) scale(0.6);
  }
  10% {
    opacity: 0.5;
  }
  50% {
    transform: translateX(40rpx) scale(1);
    opacity: 0.4;
  }
  90% {
    opacity: 0.2;
  }
  100% {
    bottom: 120%;
    opacity: 0;
    transform: translateX(-30rpx) scale(0.8);
  }
}
</style>
