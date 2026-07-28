<template>
  <section class="section cta-section">
    <div class="container">
      <div class="cta-box reveal">
        <h2 class="cta-title" v-html="title"></h2>
        <p class="cta-desc">{{ description }}</p>
        <div class="cta-actions">
          <a :href="primaryLink" class="btn btn-amber btn-lg" @click.prevent="handlePrimary">{{ primaryText }}</a>
          <a :href="secondaryLink" class="btn btn-ghost btn-lg" @click.prevent="handleSecondary">{{ secondaryText }}</a>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
const props = defineProps({
  title: { type: String, required: true },
  description: { type: String, required: true },
  primaryText: { type: String, default: '加入内测' },
  secondaryText: { type: String, default: '查看定价 →' },
  primaryLink: { type: String, default: '#beta' },
  secondaryLink: { type: String, default: '/pages/pricing/index' }
})

function handlePrimary() {
  if (props.primaryLink.startsWith('#')) {
    document.getElementById(props.primaryLink.slice(1))?.scrollIntoView({ behavior: 'smooth' })
  } else {
    navigateTo(props.primaryLink)
  }
}

function handleSecondary() {
  navigateTo(props.secondaryLink)
}

function navigateTo(url) {
  // 检测是否为 uni-app 环境
  const isUniApp = typeof uni !== 'undefined' && uni.navigateTo
  
  if (isUniApp) {
    // uni-app 环境：转换路径格式
    let uniUrl = url
    if (url === '/pricing') uniUrl = '/pages/pricing/index'
    else if (url === '/product') uniUrl = '/pages/product/index'
    else if (url === '/about') uniUrl = '/pages/about/index'
    else if (url === '/about#beta') uniUrl = '/pages/about/index'
    
    // 判断是否为 tabBar 页面
    if (uniUrl.includes('/pages/index/index')) {
      uni.switchTab({ url: uniUrl })
    } else {
      uni.navigateTo({ url: uniUrl })
    }
  } else {
    // Vue SPA 环境：直接使用原路径
    window.location.href = url
  }
}
</script>
