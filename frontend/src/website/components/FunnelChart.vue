<template>
  <div class="funnel-wrap">
    <div class="reveal">
      <div class="funnel-svg-wrap">
        <svg class="funnel-svg funnel" viewBox="0 0 460 340" role="img" aria-label="三层漏斗：入口层、服务层、资本层">
          <!-- 层间流动虚线 -->
          <line class="funnel-flow" x1="230" y1="114" x2="230" y2="126" stroke="#00ff88" stroke-width="2"/>
          <line class="funnel-flow" x1="230" y1="224" x2="230" y2="236" stroke="#00b4ff" stroke-width="2"/>
          <!-- 入口层 -->
          <g class="funnel-layer funnel-layer-1">
            <polygon points="20,20 440,20 380,110 80,110" fill="rgba(0,255,136,0.1)" stroke="#00ff88" stroke-width="1.5"/>
          </g>
          <!-- 服务层 -->
          <g class="funnel-layer funnel-layer-2">
            <polygon points="100,130 360,130 320,220 140,220" fill="rgba(0,180,255,0.1)" stroke="#00b4ff" stroke-width="1.5"/>
          </g>
          <!-- 资本层 -->
          <g class="funnel-layer funnel-layer-3">
            <polygon points="160,240 300,240 272,320 188,320" fill="rgba(255,189,46,0.1)" stroke="#ffbd2e" stroke-width="1.5"/>
          </g>
        </svg>
        <!-- HTML文字叠加层 -->
        <div class="funnel-text-overlay">
          <div class="ft-layer ft-l1">
            <div class="ft-title">入口层</div>
            <div class="ft-desc">加密授权 + 软件商城 · 获客沉淀</div>
          </div>
          <div class="ft-layer ft-l2">
            <div class="ft-title">服务层</div>
            <div class="ft-desc">商业化服务 · 深度绑定</div>
          </div>
          <div class="ft-layer ft-l3">
            <div class="ft-title">资本层</div>
            <div class="ft-desc">投融资 · 天花板变现</div>
          </div>
        </div>
      </div>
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
.funnel-svg-wrap {
  position: relative;
  max-width: 460px;
  margin: 0 auto;
}
.funnel-svg {
  display: block;
  width: 100%;
  height: auto;
}
.funnel-text-overlay {
  position: absolute;
  top: 0; left: 0; right: 0; bottom: 0;
  pointer-events: none;
}
.ft-layer {
  position: absolute;
  left: 0; right: 0;
  text-align: center;
}
.ft-l1 { top: 12%; }
.ft-l2 { top: 44%; }
.ft-l3 { top: 75%; }
.ft-title {
  font-family: 'Space Grotesk','PingFang SC',sans-serif;
  font-weight: 700;
  font-size: 17px;
  margin-bottom: 4px;
}
.ft-l1 .ft-title { color: #00ff88; }
.ft-l2 .ft-title { color: #00b4ff; }
.ft-l3 .ft-title { color: #ffbd2e; font-size: 15px; }
.ft-desc {
  font-family: 'PingFang SC',sans-serif;
  font-size: 12.5px;
  color: #b6c1d4;
}
.ft-l3 .ft-desc { font-size: 11px; }
</style>
