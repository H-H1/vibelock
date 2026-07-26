<template>
  <nav class="nav" :class="{ scrolled: isScrolled, 'nav-open': isMenuOpen }">
    <div class="nav-inner">
      <router-link class="nav-logo" to="/">
        <span class="logo-icon">V</span>
        <span>Vibe<span class="accent">Lock</span></span>
      </router-link>
      <div class="nav-links">
        <router-link to="/" exact-active-class="active">首页</router-link>
        <router-link to="/product" active-class="active">产品</router-link>
        <router-link to="/pricing" active-class="active">定价</router-link>
        <router-link to="/about" active-class="active">关于</router-link>
        <a href="/marketplace/" class="nav-placeholder" title="商城模块开发中">商城</a>
        <a href="/courses/" class="nav-placeholder" title="社区模块开发中">社区</a>
      </div>
      <div class="nav-actions">
        <span class="btn btn-disabled" title="内测即将开放">进入商城 · 即将开放</span>
        <router-link class="btn btn-primary" to="/about#beta">加入内测</router-link>
      </div>
      <button class="nav-burger" aria-label="菜单" @click="isMenuOpen = !isMenuOpen">☰</button>
    </div>
  </nav>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

const isScrolled = ref(false)
const isMenuOpen = ref(false)

function onScroll() {
  isScrolled.value = window.scrollY > 24
}

onMounted(() => {
  window.addEventListener('scroll', onScroll, { passive: true })
})

onUnmounted(() => {
  window.removeEventListener('scroll', onScroll)
})
</script>