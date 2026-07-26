<template>
  <div class="demo-box reveal">
    <div class="demo-tabs">
      <button
        class="demo-tab"
        :class="{ active: activeStep === 0 }"
        data-step="0"
        @click="activeStep = 0"
      >// 第一步 · 唤起 Skill</button>
      <button
        class="demo-tab"
        :class="{ active: activeStep === 1 }"
        data-step="1"
        @click="activeStep = 1"
      >// 第二步 · 对话引导</button>
      <button
        class="demo-tab"
        :class="{ active: activeStep === 2 }"
        data-step="2"
        @click="activeStep = 2"
      >// 第三步 · 上架与授权</button>
    </div>

    <div v-if="activeStep === 0" class="demo-step active" id="demo-step-0">
      <h3>第一步 · 在 AI Agent 中唤起 VibeLock Skill</h3>
      <p class="subtitle">告诉 Skill 你要保护什么项目，它会在本地读取代码并完成后续流程。</p>
      <div class="chat-preview">
        <div class="chat-msg bot">
          <div class="chat-avatar">V</div>
          <div class="chat-bubble">
            <div class="chat-name">VibeLock Skill</div>
            <div>已检测到你的项目目录。接下来我将引导你完成混淆、加密与授权配置。</div>
          </div>
        </div>
        <div class="chat-msg user">
          <div class="chat-bubble">好的，开始吧。</div>
        </div>
      </div>
      <div class="code-block"><span class="c"># 本地项目路径</span>
<span class="k">→</span> 项目: <span class="s">my_tool/</span>
<span class="k">→</span> 状态: <span class="s">准备混淆与加密</span>
<span class="k">→</span> 隐私: <span class="s">代码仅在本地处理 ✓</span></div>
      <button class="btn btn-primary" id="btnToConfig" @click="activeStep = 1">下一步：对话引导 →</button>
    </div>

    <div v-if="activeStep === 1" class="demo-step active" id="demo-step-1">
      <h3>第二步 · Skill 对话引导</h3>
      <p class="subtitle">你只需要选方案编号，Skill 明白每项技术细节并自动执行，全程在你本地运行。</p>
      <div class="chat-preview">
        <div class="chat-msg bot">
          <div class="chat-avatar">V</div>
          <div class="chat-bubble">
            <div class="chat-name">VibeLock Skill</div>
            <div>已识别你的项目：<strong>Python 3.11</strong>（PyQt5 依赖）。以下打包方案供你选择：<br><br>
              <strong>方案 A</strong> — PyInstaller 单文件打包，体积小、启动快<br>
              <strong>方案 B</strong> — Nuitka 编译打包，性能最优、逆向难度高<br>
              <strong>方案 C</strong> — 推荐：方案 A + 代码混淆组合，兼顾性能与安全</div>
          </div>
        </div>
        <div class="chat-msg user">
          <div class="chat-bubble">方案 C</div>
        </div>
        <div class="chat-msg bot">
          <div class="chat-avatar">V</div>
          <div class="chat-bubble">
            <div class="chat-name">VibeLock Skill</div>
            <div>已选方案 C。接下来是加密与授权策略：<br><br>
              <strong>方案 A</strong> — 标准保护：AES-256 加密 + 硬件指纹绑定，适合大多数场景<br>
              <strong>方案 B</strong> — 深度保护：方案 A + 控制流混淆 + 反调试，适合高价值软件<br>
              <strong>方案 C</strong> — 推荐：方案 A + VibeLock 授权 API 自动接入，客户可自助激活</div>
          </div>
        </div>
        <div class="chat-msg user">
          <div class="chat-bubble">方案 C，确认</div>
        </div>
        <div class="chat-msg bot">
          <div class="chat-avatar">V</div>
          <div class="chat-bubble">
            <div class="chat-name">VibeLock Skill</div>
            <div>✓ 全部配置完成，已在本地生成：<strong>my_tool.locked.exe</strong>（加密包，非源码）。下一步去平台 <strong>上架 + 给客户设置授权</strong>。</div>
          </div>
        </div>
      </div>
      <div class="code-block"><span class="c"># 你选择的方案</span>
<span class="k">→</span> 打包方案: <span class="s">方案 C — PyInstaller + 代码混淆</span>
<span class="k">→</span> 加密策略: <span class="s">方案 C — AES-256 + 硬件指纹 + 授权 API</span>
<span class="k">→</span> 输出产物: <span class="s">my_tool.locked.exe（加密包，非源码）</span></div>
      <button class="btn btn-primary" id="btnBuild" @click="activeStep = 2">下一步：上架与授权 →</button>
    </div>

    <div v-if="activeStep === 2" class="demo-step active" id="demo-step-2">
      <h3>第三步 · 平台后台 · 授权与上架管理</h3>
      <p class="subtitle">安装包生成后，你在 VibeLock 平台后台完成上架与授权分发——上传的只是加密包，源码始终在你本地。</p>
      <div class="demo-notice">
          <span class="notice-icon">⚠</span>
          <span><strong>注意：以下为流程演示。</strong>真实操作在 VibeLock 平台后台完成，你上传的只有加密安装包，源码不会离开你的电脑。</span>
        </div>
        <ul class="feature-list">
          <li><strong>上传安装包</strong>&nbsp;— 把加密包（非源码）上传到 VibeLock 平台</li>
          <li><strong>一键上架商城</strong>&nbsp;— 填写名称与定价，即刻开卖</li>
          <li><strong>给客户设置授权</strong>&nbsp;— 分配授权码、绑定设备指纹、设置授权期限</li>
          <li><strong>客户自助激活</strong>&nbsp;— 客户输入授权码即可完成激活，无需你介入</li>
        </ul>
        <div class="code-block" id="encryptLog"><span class="c"># 平台操作日志</span>
<span class="k">$</span> <span id="logProgress" v-text="logProgress"></span><span id="logLines" v-html="logLines"></span></div>
      <div class="demo-output" id="demoOutput" v-if="showOutput">
        <div><span class="ok">✓</span> <span class="key" id="outName">my_tool.locked.exe</span> 已上架（<span id="outSize">2.3 MB</span>）</div>
        <div>→ 授权码: <span id="outKey">VLCK-7F3A-9D2E-B1C4</span></div>
        <div>→ 设备绑定: <span id="outDev">3 台（硬件指纹）</span></div>
        <div>→ 授权期限: <span id="outExp">1 年</span></div>
        <div>→ 客户状态: <span id="outStatus">已自助激活</span></div>
        <br>
        <div class="ok">→ 后续续费、设备迁移、停用均可在平台后台一键管理</div>
      </div>
      <a href="#beta" class="btn btn-primary" @click.prevent="scrollToBeta">完成，进入商城 →</a>
    </div>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'

function scrollToBeta() {
  document.getElementById('beta')?.scrollIntoView({ behavior: 'smooth' })
}

const activeStep = ref(0)
const demoRan = ref(false)
const logProgress = ref('')
const logLines = ref('')
const showOutput = ref(false)

watch(activeStep, (val) => {
  if (val === 2 && !demoRan.value) {
    demoRan.value = true
    runDemoAnimation()
  }
})

function runDemoAnimation() {
  const totalSteps = 15
  let step = 0
  const progressInterval = setInterval(() => {
    step++
    const filled = '█'.repeat(step)
    const empty = '░'.repeat(totalSteps - step)
    const pct = Math.round((step / totalSteps) * 100)
    logProgress.value = `正在连接 VibeLock 平台 [${filled}${empty}] ${pct}%`
    if (step >= totalSteps) {
      clearInterval(progressInterval)
      logProgress.value = 'vibelock publish --package my_tool.locked.exe'
      runLogLines()
    }
  }, 100)
}

function runLogLines() {
  const lines = [
    '<span class="c">[信息]</span> 正在上传加密安装包（非源码）...',
    '<span class="k">[成功]</span> 上传完成: <span class="s">my_tool.locked.exe (2.3 MB)</span>',
    '<span class="c">[信息]</span> 正在上架 VibeLock 商城...',
    '<span class="k">[成功]</span> 上架成功，客户已可搜索购买',
    '<span class="c">[信息]</span> 正在为客户生成授权码...',
    '<span class="k">[成功]</span> 授权码: <span class="s">VLCK-7F3A-9D2E-B1C4</span>（1 年 · 3 台设备）',
    '<span class="c">[信息]</span> 已绑定设备指纹（CPU + 主板 + 硬盘）',
    '<span class="k">✓ 客户已自助激活，授权生效</span>'
  ]
  let idx = 0
  const lineInterval = setInterval(() => {
    if (idx < lines.length) {
      logLines.value += '<div>' + lines[idx] + '</div>'
      idx++
    } else {
      clearInterval(lineInterval)
      showOutput.value = true
    }
  }, 160)
}
</script>