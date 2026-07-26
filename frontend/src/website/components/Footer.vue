<template>
  <footer class="footer">
    <div class="container">
      <div class="footer-grid">
        <div class="footer-brand">
          <router-link class="nav-logo" to="/">
            <span class="logo-icon">V</span>
            <span>Vibe<span class="accent">Lock</span></span>
          </router-link>
          <p>面向 Vibe Coding 时代的 AI 开发者商业化一站式平台。加密是钩子，授权是锁定，服务是纵深，资本是天花板。</p>
        </div>
        <div class="footer-col">
          <h4>产品</h4>
          <ul>
            <li><router-link to="/">首页</router-link></li>
            <li><router-link to="/product">产品</router-link></li>
            <li><router-link to="/pricing">定价</router-link></li>
            <li><router-link to="/about">关于</router-link></li>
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
            <li><router-link to="/about#beta">加入内测</router-link></li>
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