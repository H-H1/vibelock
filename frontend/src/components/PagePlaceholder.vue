<template>
  <div class="page-placeholder">
    <h1>{{ title }}</h1>
    <p>{{ description }}</p>
    <p class="note">🚧 模块开发中，请参考 Doc/产品设计.md</p>
  </div>
</template>

<script setup>
defineProps({
  title: { type: String, default: '页面标题' },
  description: { type: String, default: '页面描述' },
})
</script>

<style scoped>
.page-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 60vh;
  text-align: center;
  padding: 2rem;
}
.page-placeholder h1 {
  font-size: 2rem;
  margin-bottom: 1rem;
}
.page-placeholder p {
  color: var(--text-1);
  margin-bottom: 0.5rem;
}
.page-placeholder .note {
  margin-top: 2rem;
  padding: 0.8rem 1.5rem;
  background: var(--bg-2);
  border: 1px solid var(--border);
  border-radius: 8px;
  font-family: var(--font-mono);
  font-size: 0.85rem;
  color: var(--text-2);
}
</style>