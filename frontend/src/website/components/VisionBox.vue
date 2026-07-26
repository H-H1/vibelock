<template>
  <div class="vision-box reveal">
    <span class="section-eyebrow amber">// 为什么做 VibeLock</span>
    <div class="quote">AI 让普通人也能做软件，<br>但<strong>没人帮他们商业化</strong>。</div>
    <p class="section-desc">中国 AI 智能体市场约 311 亿元，AI 编程工具覆盖 3000 万+ 开发者，但仅 6% 实现变现。VibeLock 要填补的，就是这个商业化服务缺口。</p>
  </div>
</template>

<script setup>
</script>

<style scoped>
.vision-box {
  max-width: 820px;
  margin: 0 auto;
  text-align: center;
  border: 1px solid rgba(0, 255, 136, 0.2);
  border-radius: 20px;
  padding: 3.5rem 2.5rem;
  background: radial-gradient(ellipse 60% 80% at 50% 0%, rgba(0, 255, 136, 0.08), transparent 70%), var(--bg-1);
}

.vision-box .quote {
  font-family: var(--font-display);
  font-size: clamp(1.4rem, 2.8vw, 2rem);
  font-weight: 700;
  line-height: 1.4;
  margin-bottom: 1.2rem;
}

.vision-box .section-desc {
  margin: 0 auto;
}
</style>