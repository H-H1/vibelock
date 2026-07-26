<template>
  <footer class="footer">
    <div class="container">
      <div class="footer-grid">
        <div class="footer-brand">
          <a class="nav-logo" href="javascript:void(0)" @click.prevent="goTop">
            <span class="logo-icon">V</span>
            <span>Vibe<span class="accent">Lock</span></span>
          </a>
          <p>面向 Vibe Coding 时代的 AI 开发者商业化一站式平台。加密是钩子，授权是锁定，服务是纵深，资本是天花板。</p>
        </div>
        <div class="footer-col">
          <h4>产品</h4>
          <ul>
            <li><a href="javascript:void(0)" @click.prevent="goTop">首页</a></li>
            <li><a href="javascript:void(0)" @click.prevent="toastBuilding">产品</a></li>
            <li><a href="javascript:void(0)" @click.prevent="toastBuilding">定价</a></li>
            <li><a href="javascript:void(0)" @click.prevent="toastBuilding">关于</a></li>
          </ul>
        </div>
        <div class="footer-col">
          <h4>平台</h4>
          <ul>
            <li><span>软件商城<span class="soon">// 内测开放</span></span></li>
            <li><span>课程中心<span class="soon">// 内测开放</span></span></li>
            <li><span>开发者后台<span class="soon">// 内测开放</span></span></li>
          </ul>
        </div>
        <div class="footer-col">
          <h4>开始</h4>
          <ul>
            <li><a href="#beta" @click.prevent="scrollToBeta">加入内测</a></li>
            <li><span>VibeLock Skill<span class="soon">// 审核中</span></span></li>
          </ul>
        </div>
      </div>
      <div class="footer-bottom">
        <span>© 2026 VibeLock · AI 开发者的商业化操作系统</span>
        <span>v1.0 · 内测版</span>
      </div>
    </div>
  </footer>
</template>

<script setup>
function goTop() {
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function scrollToBeta() {
  document.getElementById('beta')?.scrollIntoView({ behavior: 'smooth' })
}

function goLogin() {
  if (typeof uni !== 'undefined' && uni.navigateTo) {
    uni.navigateTo({ url: '/pages/auth/login' })
  } else {
    window.location.href = '/pages/auth/login'
  }
}

function toastBuilding() {
  if (typeof uni !== 'undefined' && uni.showToast) {
    uni.showToast({ title: '页面建设中', icon: 'none' })
  }
}
</script>
