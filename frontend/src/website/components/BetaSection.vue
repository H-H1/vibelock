<template>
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
</template>

<script setup>
import qrcodeImg from '@/website/assets/vibelock-beta-qrcode.png'
</script>
