<template>
  <div>
    <!-- 页头 -->
    <section class="page-hero">
      <div class="container">
        <span class="section-eyebrow reveal">// 关于 VibeLock</span>
        <h1 class="section-title reveal" style="--d:.08s">我们是产品的<strong>第一批用户</strong></h1>
        <p class="section-desc reveal" style="--d:.16s">两人均深度使用 Vibe Coding——是产品的目标用户，也是产品的建造者。</p>
      </div>
    </section>

    <!-- 团队 -->
    <section class="section">
      <div class="container">
        <div class="section-header reveal">
          <span class="section-eyebrow">// 核心团队</span>
          <h2 class="section-title">一个小而完整的<strong>创始团队</strong></h2>
        </div>
        <TeamCards />
        <div class="section-header center reveal" style="--d:.16s">
          <p class="section-desc">技术栈互补：熊黎偏产品/商业，黄延中偏工程/全栈。项目已提交 AI 创造力大赛初赛作品。</p>
        </div>
      </div>
    </section>

    <!-- 演进路线 -->
    <section class="section section-alt">
      <div class="container">
        <div class="section-header reveal">
          <span class="section-eyebrow">// 演进路线</span>
          <h2 class="section-title">三层漏斗，<strong>逐层放大</strong>单客价值</h2>
        </div>
        <Roadmap />
      </div>
    </section>

    <!-- 愿景陈述 -->
    <section class="section">
      <div class="container">
        <VisionBox />
      </div>
    </section>

    <!-- 加入内测 CTA -->
    <section class="section" id="beta">
      <div class="container">
        <div class="cta-box reveal">
          <h2 class="cta-title"><span class="green">内测通道</span></h2>
          <p class="cta-desc">内测资格通过飞书内测群发放。扫码加入，首批种子用户可获 1V1 加密指导。</p>
          <div class="beta-qr reveal">
            <img :src="qrImgSrc" alt="VibeLock 飞书内测群二维码" />
            <div class="beta-qr-caption">扫码加入飞书内测群</div>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup>
import TeamCards from '../components/TeamCards.vue'
import Roadmap from '../components/Roadmap.vue'
import VisionBox from '../components/VisionBox.vue'
import qrcodeImg from '@/website/assets/vibelock-beta-qrcode.png'

const qrImgSrc = qrcodeImg
</script>

<style scoped>
.beta-qr img,
.beta-qr uni-image,
.beta-qr uni-image img {
  width: 240px !important;
  height: 240px !important;
  min-width: 240px !important;
  min-height: 240px !important;
  border-radius: 12px;
  background: #fff;
  padding: 12px;
  box-shadow: 0 0 50px rgba(0, 255, 136, 0.25);
  display: block;
  margin: 0 auto;
}
</style>