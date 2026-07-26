<template>
  <header class="hero">
    <div class="hero-grid-bg" aria-hidden="true"></div>
    <div class="container hero-content">
      <div>
        <div class="hero-badge"><span class="dot"></span>v1.0 · 面向 Vibe Coding 时代</div>
        <h1 class="hero-title">
          给你的 AI 作品
          <span class="green">一把版权锁</span>
          <span class="gray">加密是钩子 · 授权是锁定 · 服务是纵深 · 资本是天花板</span>
        </h1>
        <p class="hero-sub">
          AI 让普通人也能做软件，但没人帮他们商业化。VibeLock 以代码加密授权为入口，
          为 AI 开发者提供从打包、加密、授权、分发到企业服务的一站式商业化解决方案。
        </p>
        <div class="hero-slogan">
          <span>Skill 引导 <b>→</b></span>
          <span>本地加密打包 <b>→</b></span>
          <span>授权分发 <b>→</b></span>
          <span>商城曝光 · 商业赋能</span>
        </div>
        <div class="hero-actions">
          <a href="#beta" class="btn btn-amber btn-lg" @click.prevent="scrollToBeta">加入内测</a>
          <a href="javascript:void(0)" class="btn btn-ghost btn-lg" @click.prevent="toastBuilding">了解产品 →</a>
        </div>
        <div class="hero-stats">
          <div class="hero-stat">
            <div class="num"><span class="green">AES</span>-256</div>
            <div class="label">加密强度</div>
          </div>
          <div class="hero-stat">
            <div class="num"><span class="green">几次</span> 对话</div>
            <div class="label">全程上手</div>
          </div>
          <div class="hero-stat">
            <div class="num">¥<span class="green">99</span></div>
            <div class="label">一次性入门费</div>
          </div>
        </div>
      </div>

      <!-- Hero 终端：SOP 全流程打字动画 -->
      <Terminal />
    </div>
  </header>
</template>

<script setup>
import Terminal from './Terminal.vue'

function scrollToBeta() {
  document.getElementById('beta')?.scrollIntoView({ behavior: 'smooth' })
}

function toastBuilding() {
  if (typeof uni !== 'undefined' && uni.showToast) {
    uni.showToast({ title: '页面建设中', icon: 'none' })
  }
}
</script>