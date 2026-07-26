<template>
  <view class="website-page">
    <BinaryRain />
    <OrbBackground />
    <Navbar />

    <PricingView />

    <BetaSection />

    <Footer />
  </view>
</template>

<script setup>
import { onShow, onHide } from '@dcloudio/uni-app'
import '@/website/assets/style.css'

import BinaryRain from '@/website/components/BinaryRain.vue'
import OrbBackground from '@/website/components/OrbBackground.vue'
import Navbar from '@/website/components/Navbar.vue'
import Footer from '@/website/components/Footer.vue'
import PricingView from '@/website/views/Pricing.vue'
import BetaSection from '@/website/components/BetaSection.vue'

import { useScrollReveal } from '@/website/composables/useScrollReveal'
import { useCountUp } from '@/website/composables/useCountUp'
import { useCursorGlow } from '@/website/composables/useCursorGlow'
import { useFunnelAndVsBars } from '@/website/composables/useFunnelAndVsBars'

const scrollReveal = useScrollReveal()
const countUp = useCountUp()
const funnelAndVsBars = useFunnelAndVsBars()
useCursorGlow()

onShow(() => {
  if (typeof uni !== 'undefined' && uni.hideTabBar) {
    uni.hideTabBar({ animation: false })
  }
  // uni-app tab 页面切换时重新初始化动画
  scrollReveal.init()
  countUp.init()
  funnelAndVsBars.init()
})

onHide(() => {
  if (typeof uni !== 'undefined' && uni.showTabBar) {
    uni.showTabBar({ animation: false })
  }
})
</script>

<style>
.website-page {
  min-height: 100vh;
  background: var(--bg-0);
  color: var(--text-0);
  font-family: var(--font-sans);
  position: relative;
  z-index: 0;
  overflow-x: hidden;
}
page,
uni-page-body {
  background: var(--bg-0) !important;
}
.nav-links a.active {
  color: var(--accent);
}
.nav-links a.active::after {
  transform: scaleX(1);
}
</style>
