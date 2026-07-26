<template>
  <section class="section cta-section">
    <div class="container">
      <div class="cta-box reveal">
        <h2 class="cta-title" v-html="title"></h2>
        <p class="cta-desc">{{ description }}</p>
        <div class="cta-actions">
          <router-link :to="primaryLink" class="btn btn-amber btn-lg">{{ primaryText }}</router-link>
          <router-link :to="secondaryLink" class="btn btn-ghost btn-lg">{{ secondaryText }}</router-link>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
defineProps({
  title: { type: String, required: true },
  description: { type: String, required: true },
  primaryLink: { type: String, default: '/about#beta' },
  primaryText: { type: String, default: '加入内测' },
  secondaryLink: { type: String, default: '/pricing' },
  secondaryText: { type: String, default: '查看定价 →' }
})
</script>