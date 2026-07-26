<template>
  <div class="roadmap">
    <div class="road-item r1 reveal">
      <div class="phase">L1 · 入口层 — 已就绪</div>
      <h3>加密授权 + 软件商城</h3>
      <p>AI Agent Skill 切入，代码混淆、AES-256 加密、硬件指纹授权、商城分发。授权额度续费是你的持续收入来源。</p>
    </div>
    <div class="road-item r2 reveal" style="--d:.08s">
      <div class="phase">L2 · 服务层 — 展示 + 对接</div>
      <h3>商业化一站式服务</h3>
      <p>企业注册、知识产权、财税、算力资源、AI 课程。初期平台展示 + 合作方对接，后期逐步自营。</p>
    </div>
    <div class="road-item r3 reveal" style="--d:.16s">
      <div class="phase">L3 · 资本层 — 远期规划</div>
      <h3>投融资对接</h3>
      <p>平台沉淀开发者数据，精准筛选优质项目：FA 撮合、直投、孵化。第一层验证产品力，第二层验证商业化能力。</p>
    </div>
  </div>
</template>

<script setup>
</script>

<style scoped>
.roadmap {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 1.6rem;
}

.road-item {
  position: relative;
}

.road-item .phase {
  font-family: var(--font-mono);
  font-size: 0.76rem;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  margin-bottom: 0.8rem;
}

.road-item.r1 .phase {
  color: var(--accent);
}

.road-item.r2 .phase {
  color: var(--blue);
}

.road-item.r3 .phase {
  color: var(--amber);
}

.road-item h3 {
  font-size: 1.15rem;
  margin-bottom: 0.5rem;
}

.road-item p {
  font-size: 0.92rem;
  color: var(--text-1);
}

@media (max-width: 768px) {
  .roadmap {
    grid-template-columns: 1fr;
  }
}
</style>