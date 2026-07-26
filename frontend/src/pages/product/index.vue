<template>
  <view class="website-page">
    <BinaryRain />
    <OrbBackground />
    <Navbar />

    <ProductView />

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
import ProductView from '@/website/views/Product.vue'
import BetaSection from '@/website/components/BetaSection.vue'

import { useScrollReveal } from '@/website/composables/useScrollReveal'
import { useCountUp } from '@/website/composables/useCountUp'
import { useCursorGlow } from '@/website/composables/useCursorGlow'
import { useFunnelAndVsBars } from '@/website/composables/useFunnelAndVsBars'

useScrollReveal()
useCountUp()
useCursorGlow()
useFunnelAndVsBars()

onShow(() => {
  if (typeof uni !== 'undefined' && uni.hideTabBar) {
    uni.hideTabBar({ animation: false })
  }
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
