<template>
  <view class="website-page">
    <!-- 背景特效层 -->
    <BinaryRain />
    <OrbBackground />

    <!-- 导航栏 -->
    <Navbar />

    <!-- Hero -->
    <HeroSection />

    <!-- 痛点区 -->
    <section class="section">
      <view class="container">
        <view class="section-header reveal">
          <span class="section-eyebrow">// 核心痛点</span>
          <h2 class="section-title">AI 开发者做出产品后，<br><strong>变现</strong>成了最后一公里难题</h2>
          <p class="section-desc">市面上现有加密授权方案全部面向企业客户，价格高、门槛高、操作复杂——没有人在服务“AI 做出的个人小工具”。</p>
        </view>
        <PainCards />
      </view>
    </section>

    <!-- 核心能力 -->
    <section class="section section-alt" id="caps">
      <view class="container">
        <view class="section-header reveal">
          <span class="section-eyebrow">// 核心能力</span>
          <h2 class="section-title">不只是加密，<br>是<strong>商业化</strong>的完整链路</h2>
          <p class="section-desc">混淆打包是入口，授权绑定是控制，商城分发是变现——三段链路缺一不可。</p>
        </view>
        <CapabilityCards />
      </view>
    </section>

    <!-- 三层漏斗 -->
    <section class="section" id="funnel">
      <view class="container">
        <view class="section-header reveal">
          <span class="section-eyebrow">// 整体架构</span>
          <h2 class="section-title">三层漏斗：<br>从工具到服务到资本的<strong>价值放大器</strong></h2>
        </view>
        <FunnelChart />
      </view>
    </section>

    <!-- 数据看板 -->
    <section class="section section-alt">
      <view class="container">
        <view class="section-header center reveal">
          <span class="section-eyebrow blue">// 平台实时看板</span>
          <h2 class="section-title">每一行代码，都在变成<strong>真金白银</strong></h2>
        </view>
        <DataBoard />
      </view>
    </section>

    <!-- 典型场景 -->
    <section class="section">
      <view class="container">
        <view class="section-header reveal">
          <span class="section-eyebrow">// 典型场景</span>
          <h2 class="section-title">只要你想<strong>用代码赚钱</strong>，<br>这套方案都能用</h2>
        </view>
        <ScenarioCards />
      </view>
    </section>

    <!-- CTA -->
    <CTASection
      title="几次对话，让你的 AI 工具<br><span class='green'>自己会赚钱</span>"
      description="一次性 ¥99 解锁商家身份，赠送安装包制作 Skill + 5 年授权额度。后续按需购买额度，¥20/年。"
      primary-text="加入内测"
      secondary-text="查看定价 →"
    />

    <!-- 内测通道 -->
    <view id="beta">
      <section class="section cta-section">
        <view class="container">
          <view class="cta-box reveal">
            <h2 class="cta-title"><span class="green">内测通道</span></h2>
            <p class="cta-desc">内测资格通过飞书内测群发放。扫码加入，首批种子用户可获 1V1 加密指导。</p>
            <view class="beta-qr reveal">
              <img :src="qrcodeImg" alt="VibeLock 飞书内测群二维码">
              <view class="beta-qr-caption">扫码加入飞书内测群</view>
            </view>
          </view>
        </view>
      </section>
    </view>

    <!-- Footer -->
    <Footer />
  </view>
</template>

<script setup>
import { onShow, onHide } from '@dcloudio/uni-app'
// 官网设计系统样式（全局，含 :root 变量、container、btn、section 等）
import '@/website/assets/style.css'

// 内测二维码图片
import qrcodeImg from '@/website/assets/vibelock-beta-qrcode.png'

// 全局背景特效与导航/页脚
import BinaryRain from '@/website/components/BinaryRain.vue'
import OrbBackground from '@/website/components/OrbBackground.vue'
import Navbar from '@/website/components/Navbar.vue'
import Footer from '@/website/components/Footer.vue'

// 首页各 section 组件
import HeroSection from '@/website/components/HeroSection.vue'
import PainCards from '@/website/components/PainCards.vue'
import CapabilityCards from '@/website/components/CapabilityCards.vue'
import FunnelChart from '@/website/components/FunnelChart.vue'
import DataBoard from '@/website/components/DataBoard.vue'
import ScenarioCards from '@/website/components/ScenarioCards.vue'
import CTASection from '@/website/components/CTASection.vue'

// 交互 composables
import { useScrollReveal } from '@/website/composables/useScrollReveal'
import { useCountUp } from '@/website/composables/useCountUp'
import { useCursorGlow } from '@/website/composables/useCursorGlow'
import { useFunnelAndVsBars } from '@/website/composables/useFunnelAndVsBars'

useScrollReveal()
useCountUp()
useCursorGlow()
useFunnelAndVsBars()

// 官网首页隐藏底部 tabBar，避免遮挡长页面内容；离开时恢复
onShow(() => {
  if (typeof uni !== 'undefined' && uni.hideTabBar) {
    uni.hideTabBar({ animation: false })
  }
  // 覆盖 uni-app 默认标题，使用官网 SEO 标题
  if (typeof document !== 'undefined') {
    document.title = 'VibeLock · AI 开发者的商业化操作系统'
  }
})

onHide(() => {
  if (typeof uni !== 'undefined' && uni.showTabBar) {
    uni.showTabBar({ animation: false })
  }
})
</script>

<style>
/* 官网页面根容器：确保深色背景与字体覆盖整页 */
.website-page {
  min-height: 100vh;
  background: var(--bg-0);
  color: var(--text-0);
  font-family: var(--font-sans);
  position: relative;
  z-index: 0;
  overflow-x: hidden;
}

/* 覆盖 uni-app page 默认背景，让官网深色背景生效 */
page,
uni-page-body {
  background: var(--bg-0) !important;
}

/* Navbar “首页”激活态（原 style.css 用 router-link-active，uni-app 无 router-link） */
.nav-links a.active {
  color: var(--accent);
}
.nav-links a.active::after {
  transform: scaleX(1);
}
</style>
