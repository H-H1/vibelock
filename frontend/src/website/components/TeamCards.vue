<template>
  <div class="team-grid">
    <div class="card team-card t1 reveal">
      <div class="team-avatar">熊</div>
      <div class="team-name">熊黎</div>
      <div class="team-role">创始人 · 产品战略 + 商业架构</div>
      <p class="team-bio">13 年 IT 高级工程师。负责 VibeLock 整体架构、License 授权引擎、Skill 与官网。</p>
    </div>
    <div class="card team-card t2 reveal" style="--d:.08s">
      <div class="team-avatar">黄</div>
      <div class="team-name">黄延中</div>
      <div class="team-role">联合创始人 · 全栈开发 + 部署</div>
      <p class="team-bio">前大厂后端开发工程师，全栈（Go/Rust/Vue），Vibe Coding 1.5 年。负责平台后端、商城与商家后台、云端部署。</p>
    </div>
  </div>
</template>

<script setup>
</script>

<style scoped>
.team-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 1.6rem;
  max-width: 900px;
  margin: 0 auto;
}

.team-card {
  text-align: left;
}

.team-avatar {
  width: 64px;
  height: 64px;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-family: var(--font-display);
  font-size: 1.5rem;
  font-weight: 700;
  margin-bottom: 1.2rem;
}

.team-card.t1 .team-avatar {
  background: var(--accent-soft);
  color: var(--accent);
  border: 1px solid rgba(0, 255, 136, 0.3);
}

.team-card.t2 .team-avatar {
  background: var(--blue-soft);
  color: var(--blue);
  border: 1px solid rgba(0, 180, 255, 0.3);
}

.team-name {
  font-size: 1.2rem;
  font-weight: 700;
}

.team-role {
  font-family: var(--font-mono);
  font-size: 0.8rem;
  color: var(--accent);
  margin: 0.25rem 0 0.9rem;
}

.team-card.t2 .team-role {
  color: var(--blue);
}

.team-bio {
  color: var(--text-1);
  font-size: 0.94rem;
}

@media (max-width: 768px) {
  .team-grid {
    grid-template-columns: 1fr;
  }
}
</style>