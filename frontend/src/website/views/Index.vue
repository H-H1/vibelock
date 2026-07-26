<template>
  <div>
    <!-- Hero -->
    <HeroSection />

    <!-- 痛点区 -->
    <section class="section">
      <div class="container">
        <div class="section-header reveal">
          <span class="section-eyebrow">// 核心痛点</span>
          <h2 class="section-title">AI 开发者做出产品后，<br><strong>变现</strong>成了最后一公里难题</h2>
          <p class="section-desc">市面上现有加密授权方案全部面向企业客户，价格高、门槛高、操作复杂——没有人在服务"AI 做出的个人小工具"。</p>
        </div>
        <PainCards />
      </div>
    </section>

    <!-- 核心能力 -->
    <section class="section section-alt" id="caps">
      <div class="container">
        <div class="section-header reveal">
          <span class="section-eyebrow">// 核心能力</span>
          <h2 class="section-title">不只是加密，<br>是<strong>商业化</strong>的完整链路</h2>
          <p class="section-desc">混淆打包是入口，授权绑定是控制，商城分发是变现——三段链路缺一不可。</p>
        </div>
        <CapabilityCards />
      </div>
    </section>

    <!-- 三层漏斗 -->
    <section class="section" id="funnel">
      <div class="container">
        <div class="section-header reveal">
          <span class="section-eyebrow">// 整体架构</span>
          <h2 class="section-title">三层漏斗：<br>从工具到服务到资本的<strong>价值放大器</strong></h2>
        </div>
        <FunnelChart />
      </div>
    </section>

    <!-- 数据看板 -->
    <section class="section section-alt">
      <div class="container">
        <div class="section-header center reveal">
          <span class="section-eyebrow blue">// 平台实时看板</span>
          <h2 class="section-title">每一行代码，都在变成<strong>真金白银</strong></h2>
        </div>
        <DataBoard />
      </div>
    </section>

    <!-- 典型场景 -->
    <section class="section">
      <div class="container">
        <div class="section-header reveal">
          <span class="section-eyebrow">// 典型场景</span>
          <h2 class="section-title">只要你想<strong>用代码赚钱</strong>，<br>这套方案都能用</h2>
        </div>
        <ScenarioCards />
      </div>
    </section>

    <!-- CTA -->
    <CTASection
      title="几次对话，让你的 AI 工具<br><span class='green'>自己会赚钱</span>"
      description="一次性 ¥99 解锁商家身份，赠送安装包制作 Skill + 5 年授权额度。后续按需购买额度，¥20/年。"
      primary-link="/about#beta"
      primary-text="加入内测"
      secondary-link="/pricing"
      secondary-text="查看定价 →"
    />
  </div>
</template>

<script setup>
import HeroSection from '../components/HeroSection.vue'
import PainCards from '../components/PainCards.vue'
import CapabilityCards from '../components/CapabilityCards.vue'
import FunnelChart from '../components/FunnelChart.vue'
import DataBoard from '../components/DataBoard.vue'
import ScenarioCards from '../components/ScenarioCards.vue'
import CTASection from '../components/CTASection.vue'
</script>