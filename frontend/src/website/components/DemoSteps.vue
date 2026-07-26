<template>
  <div class="demo-box reveal">
    <div class="demo-tabs">
      <button
        class="demo-tab"
        :class="{ active: activeStep === 0 }"
        data-step="0"
        @click="switchTab(0)"
      >// 第一步 · 唤起 Skill</button>
      <button
        class="demo-tab"
        :class="{ active: activeStep === 1 }"
        data-step="1"
        @click="switchTab(1)"
      >// 第二步 · 对话引导</button>
      <button
        class="demo-tab"
        :class="{ active: activeStep === 2 }"
        data-step="2"
        @click="switchTab(2)"
      >// 第三步 · 上架与授权</button>
    </div>

    <!-- 第一步 -->
    <div v-show="activeStep === 0" class="demo-step" :class="{ active: activeStep === 0 }">
      <h3>第一步 · 在 AI Agent 中唤起 VibeLock Skill</h3>
      <p class="subtitle">告诉 Skill 你要保护什么项目，它会在本地读取代码并完成后续流程。</p>
      <div class="chat-preview">
        <div
          v-for="(msg, i) in step0Messages"
          :key="i"
          class="chat-msg"
          :class="[msg.role, { visible: msg.visible }]"
        >
          <div v-if="msg.role === 'bot'" class="chat-avatar">V</div>
          <div class="chat-bubble">
            <div v-if="msg.name" class="chat-name">{{ msg.name }}</div>
            <div v-html="msg.text"></div>
          </div>
        </div>
      </div>
      <div class="code-block" :class="{ visible: step0CodeVisible }">
        <span class="c"># 本地项目路径</span>
        <span class="k">→</span> 项目: <span class="s">my_tool/</span>
        <span class="k">→</span> 状态: <span class="s">准备混淆与加密</span>
        <span class="k">→</span> 隐私: <span class="s">代码仅在本地处理 ✓</span>
      </div>
      <button class="btn btn-primary" :class="{ visible: step0BtnVisible }" @click="switchTab(1)">下一步：对话引导 →</button>
    </div>

    <!-- 第二步 -->
    <div v-show="activeStep === 1" class="demo-step" :class="{ active: activeStep === 1 }">
      <h3>第二步 · Skill 对话引导</h3>
      <p class="subtitle">你只需要选方案编号，Skill 明白每项技术细节并自动执行，全程在你本地运行。</p>
      <div class="chat-preview">
        <div
          v-for="(msg, i) in step1Messages"
          :key="i"
          class="chat-msg"
          :class="[msg.role, { visible: msg.visible }]"
        >
          <div v-if="msg.role === 'bot'" class="chat-avatar">V</div>
          <div class="chat-bubble">
            <div v-if="msg.name" class="chat-name">{{ msg.name }}</div>
            <div v-html="msg.text"></div>
          </div>
        </div>
      </div>
      <div class="code-block" :class="{ visible: step1CodeVisible }">
        <span class="c"># 你选择的方案</span>
        <span class="k">→</span> 打包方案: <span class="s">方案 C — PyInstaller + 代码混淆</span>
        <span class="k">→</span> 加密策略: <span class="s">方案 C — AES-256 + 硬件指纹 + 授权 API</span>
        <span class="k">→</span> 输出产物: <span class="s">my_tool.locked.exe（加密包，非源码）</span>
      </div>
      <button class="btn btn-primary" :class="{ visible: step1BtnVisible }" @click="switchTab(2)">下一步：上架与授权 →</button>
    </div>

    <!-- 第三步 -->
    <div v-show="activeStep === 2" class="demo-step" :class="{ active: activeStep === 2 }">
      <h3>第三步 · 平台后台 · 授权与上架管理</h3>
      <p class="subtitle">安装包生成后，你在 VibeLock 平台后台完成上架与授权分发——上传的只是加密包，源码始终在你本地。</p>
      <div class="demo-notice" :class="{ visible: step2NoticeVisible }">
        <span class="notice-icon">⚠</span>
        <span><strong>注意：以下为流程演示。</strong>真实操作在 VibeLock 平台后台完成，你上传的只有加密安装包，源码不会离开你的电脑。</span>
      </div>
      <ul class="feature-list" :class="{ visible: step2ListVisible }">
        <li><strong>上传安装包</strong>&nbsp;— 把加密包（非源码）上传到 VibeLock 平台</li>
        <li><strong>一键上架商城</strong>&nbsp;— 填写名称与定价，即刻开卖</li>
        <li><strong>给客户设置授权</strong>&nbsp;— 分配授权码、绑定设备指纹、设置授权期限</li>
        <li><strong>客户自助激活</strong>&nbsp;— 客户输入授权码即可完成激活，无需你介入</li>
      </ul>
      <div class="code-block" :class="{ visible: step2CodeVisible }">
        <span class="c"># 平台操作日志</span>
        <span class="k">$</span> <span v-text="logProgress"></span><span v-html="logLines"></span>
      </div>
      <div class="demo-output" v-if="showOutput">
        <div><span class="ok">✓</span> <span class="key">my_tool.locked.exe</span> 已上架（<span>2.3 MB</span>）</div>
        <div>→ 授权码: <span>VLCK-7F3A-9D2E-B1C4</span></div>
        <div>→ 设备绑定: <span>3 台（硬件指纹）</span></div>
        <div>→ 授权期限: <span>1 年</span></div>
        <div>→ 客户状态: <span>已自助激活</span></div>
        <br>
        <div class="ok">→ 后续续费、设备迁移、停用均可在平台后台一键管理</div>
      </div>
      <a href="#beta" class="btn btn-primary" :class="{ visible: step2BtnVisible }" @click.prevent="scrollToBeta">完成，进入商城 →</a>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onUnmounted, watch, nextTick } from 'vue'

function scrollToBeta() {
  document.getElementById('beta')?.scrollIntoView({ behavior: 'smooth' })
}

const activeStep = ref(0)
const stepPlayed = reactive({ 0: false, 1: false, 2: false })

// 第一步消息
const step0Messages = reactive([
  { role: 'bot', name: 'VibeLock Skill', text: '已检测到你的项目目录。接下来我将引导你完成混淆、加密与授权配置。', visible: false },
  { role: 'user', text: '好的，开始吧。', visible: false }
])
const step0CodeVisible = ref(false)
const step0BtnVisible = ref(false)

// 第二步消息
const step1Messages = reactive([
  { role: 'bot', name: 'VibeLock Skill', text: '已识别你的项目：<strong>Python 3.11</strong>（PyQt5 依赖）。以下打包方案供你选择：<br><br><strong>方案 A</strong> — PyInstaller 单文件打包，体积小、启动快<br><strong>方案 B</strong> — Nuitka 编译打包，性能最优、逆向难度高<br><strong>方案 C</strong> — 推荐：方案 A + 代码混淆组合，兼顾性能与安全', visible: false },
  { role: 'user', text: '方案 C', visible: false },
  { role: 'bot', name: 'VibeLock Skill', text: '已选方案 C。接下来是加密与授权策略：<br><br><strong>方案 A</strong> — 标准保护：AES-256 加密 + 硬件指纹绑定，适合大多数场景<br><strong>方案 B</strong> — 深度保护：方案 A + 控制流混淆 + 反调试，适合高价值软件<br><strong>方案 C</strong> — 推荐：方案 A + VibeLock 授权 API 自动接入，客户可自助激活', visible: false },
  { role: 'user', text: '方案 C，确认', visible: false },
  { role: 'bot', name: 'VibeLock Skill', text: '✓ 全部配置完成，已在本地生成：<strong>my_tool.locked.exe</strong>（加密包，非源码）。下一步去平台 <strong>上架 + 给客户设置授权</strong>。', visible: false }
])
const step1CodeVisible = ref(false)
const step1BtnVisible = ref(false)

// 第三步
const step2NoticeVisible = ref(false)
const step2ListVisible = ref(false)
const step2CodeVisible = ref(false)
const step2BtnVisible = ref(false)
const logProgress = ref('')
const logLines = ref('')
const showOutput = ref(false)
const demoRan = ref(false)

let timers = []

function clearTimers() {
  timers.forEach(t => clearTimeout(t))
  timers = []
}

function resetStep0() {
  step0Messages.forEach(m => m.visible = false)
  step0CodeVisible.value = false
  step0BtnVisible.value = false
}

function resetStep1() {
  step1Messages.forEach(m => m.visible = false)
  step1CodeVisible.value = false
  step1BtnVisible.value = false
}

function resetStep2() {
  step2NoticeVisible.value = false
  step2ListVisible.value = false
  step2CodeVisible.value = false
  step2BtnVisible.value = false
  logProgress.value = ''
  logLines.value = ''
  showOutput.value = false
  demoRan.value = false
}

function playStep0() {
  if (stepPlayed[0]) return
  stepPlayed[0] = true
  clearTimers()

  let delay = 300
  step0Messages.forEach((msg, i) => {
    timers.push(setTimeout(() => { msg.visible = true }, delay))
    delay += 800
  })
  timers.push(setTimeout(() => { step0CodeVisible.value = true }, delay))
  delay += 400
  timers.push(setTimeout(() => { step0BtnVisible.value = true }, delay))
}

function playStep1() {
  if (stepPlayed[1]) return
  stepPlayed[1] = true
  clearTimers()

  let delay = 300
  step1Messages.forEach((msg, i) => {
    timers.push(setTimeout(() => { msg.visible = true }, delay))
    delay += 900
  })
  timers.push(setTimeout(() => { step1CodeVisible.value = true }, delay))
  delay += 400
  timers.push(setTimeout(() => { step1BtnVisible.value = true }, delay))
}

function playStep2() {
  if (stepPlayed[2]) return
  stepPlayed[2] = true
  clearTimers()

  let delay = 300
  timers.push(setTimeout(() => { step2NoticeVisible.value = true }, delay))
  delay += 400
  timers.push(setTimeout(() => { step2ListVisible.value = true }, delay))
  delay += 400
  timers.push(setTimeout(() => { step2CodeVisible.value = true; runDemoAnimation() }, delay))
}

function switchTab(idx) {
  activeStep.value = idx
  stepPlayed[idx] = false
  nextTick(() => {
    if (idx === 0) { resetStep0(); playStep0() }
    else if (idx === 1) { resetStep1(); playStep1() }
    else if (idx === 2) { resetStep2(); playStep2() }
  })
}

function runDemoAnimation() {
  if (demoRan.value) return
  demoRan.value = true
  const totalSteps = 15
  let step = 0
  const progressTimer = setInterval(() => {
    step++
    const filled = '█'.repeat(step)
    const empty = '░'.repeat(totalSteps - step)
    const pct = Math.round((step / totalSteps) * 100)
    logProgress.value = `正在连接 VibeLock 平台 [${filled}${empty}] ${pct}% `
    if (step >= totalSteps) {
      clearInterval(progressTimer)
      logProgress.value = 'vibelock publish --package my_tool.locked.exe '
      runLogLines()
    }
  }, 100)
  timers.push(progressTimer)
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
  const lineTimer = setInterval(() => {
    if (idx < lines.length) {
      logLines.value += '<div>' + lines[idx] + '</div>'
      idx++
    } else {
      clearInterval(lineTimer)
      showOutput.value = true
      timers.push(setTimeout(() => { step2BtnVisible.value = true }, 300))
    }
  }, 160)
  timers.push(lineTimer)
}

// 初始播放第一步
nextTick(() => {
  playStep0()
})

onUnmounted(() => {
  clearTimers()
})
</script>

<style scoped>
.chat-msg {
  opacity: 0;
  transform: translateY(12px);
  transition: opacity 0.5s ease, transform 0.5s ease;
}
.chat-msg.visible {
  opacity: 1;
  transform: translateY(0);
}
.code-block {
  opacity: 0;
  transform: translateY(10px);
  transition: opacity 0.4s ease, transform 0.4s ease;
}
.code-block.visible {
  opacity: 1;
  transform: translateY(0);
}
.btn {
  opacity: 0;
  transform: translateY(8px);
  transition: opacity 0.4s ease, transform 0.4s ease;
}
.btn.visible {
  opacity: 1;
  transform: translateY(0);
}
.demo-notice {
  opacity: 0;
  transform: translateY(10px);
  transition: opacity 0.4s ease, transform 0.4s ease;
}
.demo-notice.visible {
  opacity: 1;
  transform: translateY(0);
}
.feature-list {
  opacity: 0;
  transform: translateY(10px);
  transition: opacity 0.4s ease, transform 0.4s ease;
}
.feature-list.visible {
  opacity: 1;
  transform: translateY(0);
}
</style>
