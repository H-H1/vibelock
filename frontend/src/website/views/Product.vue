<template>
  <div>
    <!-- 页头 -->
    <header class="page-hero">
      <div class="container">
        <div class="reveal">
          <span class="section-eyebrow">// 产品详解</span>
          <h1 class="section-title">从代码到收入，<strong>一条完整链路</strong></h1>
          <p class="section-desc">开发者在 AI Agent 中调用 VibeLock Skill，按 SOP 引导完成混淆、加密、授权、上架——平台负责后续的客户、授权与续费管理。</p>
        </div>
      </div>
    </header>

    <!-- 加密流程 6 步 -->
    <section class="section">
      <div class="container">
        <div class="section-header center reveal">
          <span class="section-eyebrow">// 加密流程</span>
          <h2 class="section-title">6 步完成<strong>从源码到受保护产品</strong></h2>
          <p class="section-desc">每一步都由 Skill 在 AI Agent 内引导完成，你不需要懂任何加密技术。</p>
        </div>
        <TimelineSteps />
      </div>
    </section>

    <!-- 交互式 3 步演示 -->
    <section class="section section-alt" id="demo">
      <div class="container">
        <div class="section-header center reveal">
          <span class="section-eyebrow">// 流程预览</span>
          <h2 class="section-title">Skill 工作流程预览：<br>3 步了解<strong>从保护到上架</strong></h2>
          <p class="section-desc">以下展示 Skill 如何在 AI Agent 中引导你完成本地保护，以及生成安装包后在平台上的授权管理——无需上传源码，代码全程只在你自己的电脑上运行。</p>
        </div>
        <DemoSteps />
      </div>
    </section>

    <!-- 对比传统方案 -->
    <section class="section">
      <div class="container">
        <div class="section-header reveal">
          <span class="section-eyebrow">// 竞争分析</span>
          <h2 class="section-title">传统加密方案，<br>从来不是为<strong>个人开发者</strong>准备的</h2>
        </div>
        <div class="reveal">
          <CompareTable />
        </div>
      </div>
    </section>

    <!-- 平台能力双栏 -->
    <section class="section section-alt">
      <div class="container">
        <div class="section-header reveal">
          <span class="section-eyebrow">// 平台能力</span>
          <h2 class="section-title">加密只是开始，<br><strong>客户与收入</strong>才是主线</h2>
        </div>
        <div class="dual-grid">
          <div class="card reveal">
            <div class="card-icon">📊</div>
            <h3 class="card-title">授权管理后台</h3>
            <ul class="feature-list">
              <li>客户管理</li>
              <li>授权码批量下发</li>
              <li>团单核销</li>
              <li>客户自助激活</li>
              <li>到期前 7·3·1 天自动提醒</li>
              <li>到期自动停用</li>
              <li>一键续费</li>
            </ul>
          </div>
          <div class="card reveal" style="--d:.16s">
            <div class="card-icon">🛒</div>
            <h3 class="card-title">软件商城</h3>
            <ul class="feature-list">
              <li>一键上架</li>
              <li>分类浏览与搜索</li>
              <li>客户自助选购激活</li>
              <li>评价反馈</li>
              <li>平台仅抽 10% 交易额</li>
            </ul>
          </div>
        </div>
      </div>
    </section>

    <!-- FAQ -->
    <section class="section section-alt">
      <div class="container">
        <div class="section-header center reveal">
          <span class="section-eyebrow">// 常见问题</span>
          <h2 class="section-title">你可能想问</h2>
        </div>
        <FAQSection />
      </div>
    </section>

    <!-- CTA -->
    <CTASection
      title="现在就给作品<br><span class='green'>上锁</span>"
      description="一次性 ¥99 解锁商家身份，赠送安装包制作 Skill + 5 年授权额度。后续按需购买额度，¥20/年。"
      primary-link="/about#beta"
      primary-text="加入内测"
      secondary-link="/pricing"
      secondary-text="查看定价 →"
    />
  </div>
</template>

<script setup>
import TimelineSteps from '../components/TimelineSteps.vue'
import DemoSteps from '../components/DemoSteps.vue'
import CompareTable from '../components/CompareTable.vue'
import FAQSection from '../components/FAQSection.vue'
import CTASection from '../components/CTASection.vue'
</script>