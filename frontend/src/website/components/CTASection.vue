<template>
  <section class="section cta-section">
    <div class="container">
      <div class="cta-box reveal">
        <h2 class="cta-title" v-html="title"></h2>
        <p class="cta-desc">{{ description }}</p>
        <div class="cta-actions">
          <a href="#beta" class="btn btn-amber btn-lg" @click.prevent="scrollToBeta">{{ primaryText }}</a>
          <a href="javascript:void(0)" class="btn btn-ghost btn-lg" @click.prevent="toastBuilding">{{ secondaryText }}</a>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
defineProps({
  title: { type: String, required: true },
  description: { type: String, required: true },
  primaryText: { type: String, default: '加入内测' },
  secondaryText: { type: String, default: '查看定价 →' }
})

function scrollToBeta() {
  document.getElementById('beta')?.scrollIntoView({ behavior: 'smooth' })
}

function toastBuilding() {
  if (typeof uni !== 'undefined' && uni.showToast) {
    uni.showToast({ title: '页面建设中', icon: 'none' })
  }
}
</script>
