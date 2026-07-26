<template>
  <div class="website-app">
    <BinaryRain />
    <OrbBackground />
    <Navbar />
    <router-view />
    <Footer />
  </div>
</template>

<script setup>
import Navbar from './components/Navbar.vue'
import Footer from './components/Footer.vue'
import BinaryRain from './components/BinaryRain.vue'
import OrbBackground from './components/OrbBackground.vue'
import { useScrollReveal } from './composables/useScrollReveal'
import { useCountUp } from './composables/useCountUp'
import { useCursorGlow } from './composables/useCursorGlow'
import { useFunnelAndVsBars } from './composables/useFunnelAndVsBars'

// 全局初始化特效，所有页面共享
useScrollReveal()
useCountUp()
useCursorGlow()
useFunnelAndVsBars()
</script>