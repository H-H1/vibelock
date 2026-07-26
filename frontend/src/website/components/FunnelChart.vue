<template>
  <div class="funnel-wrap">
    <div class="reveal">
      <svg class="funnel-svg funnel" viewBox="0 0 600 450" role="img" aria-label="三层漏斗：入口层、服务层、资本层">
        <!-- 层间流动虚线 -->
        <line class="funnel-flow" x1="300" y1="145" x2="300" y2="165" stroke="#00ff88" stroke-width="2.5" stroke-dasharray="4,4"/>
        <line class="funnel-flow" x1="300" y1="295" x2="300" y2="315" stroke="#00b4ff" stroke-width="2.5" stroke-dasharray="4,4"/>
        
        <!-- 入口层 -->
        <g class="funnel-layer funnel-layer-1">
          <polygon points="40,30 560,30 480,140 120,140" fill="rgba(0,255,136,0.12)" stroke="#00ff88" stroke-width="2.5"/>
          <text x="300" y="75" text-anchor="middle" fill="#00ff88" font-size="24" font-weight="700" font-family="'Space Grotesk','PingFang SC',sans-serif">入口层</text>
          <text x="300" y="105" text-anchor="middle" fill="#cdd5e4" font-size="16" font-family="'PingFang SC',sans-serif">加密授权 + 软件商城 · 获客沉淀</text>
        </g>
        
        <!-- 服务层 -->
        <g class="funnel-layer funnel-layer-2">
          <polygon points="150,170 450,170 390,290 210,290" fill="rgba(0,180,255,0.12)" stroke="#00b4ff" stroke-width="2.5"/>
          <text x="300" y="220" text-anchor="middle" fill="#00b4ff" font-size="24" font-weight="700" font-family="'Space Grotesk','PingFang SC',sans-serif">服务层</text>
          <text x="300" y="250" text-anchor="middle" fill="#cdd5e4" font-size="16" font-family="'PingFang SC',sans-serif">商业化服务 · 深度绑定</text>
        </g>
        
        <!-- 资本层 -->
        <g class="funnel-layer funnel-layer-3">
          <polygon points="230,320 370,320 340,410 260,410" fill="rgba(255,189,46,0.12)" stroke="#ffbd2e" stroke-width="2.5"/>
          <text x="300" y="360" text-anchor="middle" fill="#ffbd2e" font-size="22" font-weight="700" font-family="'Space Grotesk','PingFang SC',sans-serif">资本层</text>
          <text x="300" y="385" text-anchor="middle" fill="#cdd5e4" font-size="15" font-family="'PingFang SC',sans-serif">投融资 · 天花板变现</text>
        </g>
      </svg>
    </div>
    <div class="funnel-list">
      <div class="funnel-item f1 reveal">
        <div class="fi-badge">L1</div>
        <div>
          <h3>入口层 · 加密授权<span class="tag">获客沉淀</span></h3>
          <p>Skill SOP 引导完成混淆、加密、授权、上架。授权额度续费是你的持续收入来源。</p>
        </div>
      </div>
      <div class="funnel-item f2 reveal" style="--d:.12s">
        <div class="fi-badge">L2</div>
        <div>
          <h3>服务层 · 商业化服务<span class="tag">深度绑定</span></h3>
          <p>企业注册、知识产权、财税、算力、AI 课程——开发者跑起来后的一站式需求，赚取差价与佣金。</p>
        </div>
      </div>
      <div class="funnel-item f3 reveal" style="--d:.24s">
        <div class="fi-badge">L3</div>
        <div>
          <h3>资本层 · 投融资<span class="tag">天花板变现</span></h3>
          <p>平台沉淀开发者数据，精准筛选优质项目：FA 撮合、直投、孵化，命中率远高于普通 VC。</p>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.funnel-svg {
  max-width: 600px;
}
</style>
