<template>
  <div>
    <!-- 页头 -->
    <section class="page-hero">
      <div class="container">
        <span class="section-eyebrow">// 定价方案</span>
        <h1 class="section-title">¥99 解锁商家身份，<strong>授权额度随需购买</strong></h1>
        <p class="section-desc">一次性 ¥99 成为商家，获得全部上架与管理能力。赠送 5 年授权额度，用完按需购买，¥20/年/额度。</p>
      </div>
    </section>

    <!-- 统一收费模型 -->
    <section class="section">
      <div class="container">
        <div class="section-header reveal">
          <span class="section-eyebrow">// 统一收费模型</span>
          <h2 class="section-title">四个收费项，<br><strong>一眼看懂</strong></h2>
          <p class="section-desc">没有隐藏费用。商家身份 + 额度续费 + 交易抽佣 + 增值服务，每一分钱都对应明确价值。</p>
        </div>
        <PricingCards />
      </div>
    </section>

    <!-- 授权额度说明 -->
    <section class="section section-alt">
      <div class="container">
        <div class="section-header reveal">
          <span class="section-eyebrow">// 授权额度说明</span>
          <h2 class="section-title">授权额度，<strong>灵活拆分使用</strong></h2>
        </div>
        <table class="tier-table reveal">
          <thead>
            <tr><th>额度使用方式</th><th>说明</th></tr>
          </thead>
          <tbody>
            <tr><td>1 位客户 × 5 年</td><td>给一位客户一次性授权 5 年</td></tr>
            <tr><td>5 位客户 × 1 年</td><td>拆分为 5 位客户，每人 1 年授权</td></tr>
            <tr><td>2+2+1 组合</td><td>任意组合，总额度不超过 5 年</td></tr>
            <tr><td>后续购买</td><td>¥20/年/额度，随买随用</td></tr>
          </tbody>
        </table>
      </div>
    </section>

    <!-- 费用计算器 -->
    <section class="section" id="calculator">
      <div class="container">
        <div class="section-header reveal">
          <span class="section-eyebrow blue">// 费用计算器</span>
          <h2 class="section-title">算一算你的<strong>授权成本</strong></h2>
        </div>
        <PriceCalculator />
      </div>
    </section>

    <!-- "授权额度"图解 -->
    <section class="section section-alt">
      <div class="container">
        <div class="section-header center reveal">
          <span class="section-eyebrow">// 计费模式图解</span>
          <h2 class="section-title">1 个客户每年 = <strong>1 个授权额度</strong></h2>
        </div>
        <div class="seat-flow reveal">
          <div class="seat-node"><div class="ico">🧑‍💻</div><h4>你（开发者）</h4><p>购买额度，加密上架</p></div>
          <div class="seat-arrow">→</div>
          <div class="seat-node"><div class="ico">🔑</div><h4>N 个授权额度</h4><p>¥20/年/额度，可拆分</p></div>
          <div class="seat-arrow">→</div>
          <div class="seat-node"><div class="ico">👥</div><h4>N 个终端客户</h4><p>1 额度 = 1 客户·1 年</p></div>
          <div class="seat-arrow">→</div>
          <div class="seat-node"><div class="ico">💰</div><h4>持续收入</h4><p>客户续费 → 你续购额度</p></div>
        </div>
      </div>
    </section>

    <!-- 竞品价格对比条 -->
    <section class="section">
      <div class="container">
        <div class="section-header center reveal">
          <span class="section-eyebrow">// 价格对比</span>
          <h2 class="section-title">和<strong>传统方案</strong>比一比</h2>
        </div>
        <div class="vs-bars reveal">
          <div class="vs-row"><div class="name">硬件加密狗<span class="sub">圣天诺·超级狗</span></div><div class="vs-track"><div class="vs-fill" data-w="92%"></div></div><div class="val">数千-数万/年</div></div>
          <div class="vs-row"><div class="name">企业加密软件<span class="sub">域智盾·安秉</span></div><div class="vs-track"><div class="vs-fill" data-w="78%"></div></div><div class="val">数万/年</div></div>
          <div class="vs-row"><div class="name">视频加密工具<span class="sub">飞星加密</span></div><div class="vs-track"><div class="vs-fill" data-w="30%"></div></div><div class="val">几百/年</div></div>
          <div class="vs-row mine"><div class="name">VibeLock<span class="sub">AI 个人开发者</span></div><div class="vs-track"><div class="vs-fill" data-w="4%"></div></div><div class="val">¥99 起</div></div>
        </div>
      </div>
    </section>

    <!-- CTA -->
    <CTASection
      title="¥99，开启你的<br><span class='green'>变现之路</span>"
      description="一次性 ¥99 解锁商家身份，赠送安装包制作 Skill + 5 年授权额度。后续按需购买额度，¥20/年。"
      primary-link="/about#beta"
      primary-text="加入内测"
      secondary-link="/product"
      secondary-text="了解产品 →"
    />
  </div>
</template>

<script setup>
import PricingCards from '../components/PricingCards.vue'
import PriceCalculator from '../components/PriceCalculator.vue'
import CTASection from '../components/CTASection.vue'
</script>