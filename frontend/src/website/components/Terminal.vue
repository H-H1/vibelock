<template>
  <div ref="terminalRef" class="terminal" data-terminal>
    <div class="terminal-header">
      <span class="terminal-dot r"></span>
      <span class="terminal-dot y"></span>
      <span class="terminal-dot g"></span>
      <span class="terminal-title">vibelock-skill ~ AI Agent</span>
    </div>
    <div class="terminal-body">
      <div class="t-line t-hidden" data-type="vibelock pack my_tool.py"><span class="t-prompt">$</span> <span class="t-cmd"></span></div>
      <div class="t-line t-hidden"><span class="t-info">[信息]</span> <span class="t-gray">SOP 引导完成 · 读取项目: my_tool.py (2.1MB)</span></div>
      <div class="t-line t-hidden"><span class="t-info">[步骤 1/5]</span> <span class="t-gray">代码混淆：标识符重命名 + 控制流保护...</span></div>
      <div class="t-line t-hidden"><span class="t-ok">[成功]</span> 混淆完成 · 逆向门槛已抬高</div>
      <div class="t-line t-hidden"><span class="t-info">[步骤 2/5]</span> <span class="t-gray">AES-256 加密打包（本地完成，代码不上传）...</span></div>
      <div class="t-line t-hidden"><span class="t-ok">[成功]</span> 密钥已生成: <span class="t-warn">a7f3c9d2e8b1f4a6...</span></div>
      <div class="t-line t-hidden"><span class="t-info">[步骤 3/5]</span> <span class="t-gray">绑定硬件指纹（CPU + 主板 + 硬盘）...</span></div>
      <div class="t-line t-hidden"><span class="t-ok">[成功]</span> 授权策略: <span class="t-warn">3 台设备 · 1 年期 · 到期自动停用</span></div>
      <div class="t-line t-hidden"><span class="t-info">[步骤 4/5]</span> <span class="t-gray">注入授权验证 API...</span></div>
      <div class="t-line t-hidden"><span class="t-ok">[成功]</span> 已接入 VibeLock 授权引擎</div>
      <div class="t-line t-hidden"><span class="t-info">[步骤 5/5]</span> <span class="t-gray">编译受保护 EXE 并上传加密包到平台...</span></div>
      <div class="t-line t-hidden"><span class="t-ok">[成功]</span> 输出: <span class="t-warn">my_tool.locked.exe (2.3MB)</span></div>
      <div class="t-line t-hidden t-gap">&nbsp;</div>
      <div class="t-line t-hidden"><span class="t-ok">✓ 已上架 VibeLock 商城 · 几次对话，工具开始自己赚钱</span></div>
      <div class="t-line t-hidden t-gap">&nbsp;</div>
      <div class="t-line t-hidden"><span class="t-prompt">$</span> <span class="t-cursor"></span></div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

const terminalRef = ref(null)

const TYPING_CMD = 'vibelock pack my_tool.py'
const TYPING_SPEED = 55
const TYPING_START_DELAY = 60
const LINE_APPEAR_DELAY = 240
const GAP_LINE_DELAY = 420
const RESET_DELAY = 4000

let observer = null
let typingTimer = null
let resetTimer = null
let isRunning = false

function getHiddenLines() {
  if (!terminalRef.value) return []
  return terminalRef.value.querySelectorAll('.t-line.t-hidden')
}

function getCmdEl() {
  if (!terminalRef.value) return null
  return terminalRef.value.querySelector('.t-cmd')
}

function getCursorEl() {
  if (!terminalRef.value) return null
  return terminalRef.value.querySelector('.t-cursor')
}

function getPromptEl() {
  if (!terminalRef.value) return null
  return terminalRef.value.querySelectorAll('.t-prompt')[1]
}

function typeCommand(callback) {
  const cmdEl = getCmdEl()
  if (!cmdEl) { callback(); return }
  // 显示第一行（命令行）
  const firstLine = cmdEl.closest('.t-line')
  if (firstLine) firstLine.classList.remove('t-hidden')
  let i = 0
  const type = () => {
    if (i < TYPING_CMD.length) {
      cmdEl.textContent += TYPING_CMD[i]
      i++
      typingTimer = setTimeout(type, TYPING_SPEED)
    } else {
      callback()
    }
  }
  typingTimer = setTimeout(type, TYPING_START_DELAY)
}

function showLine(index, callback) {
  const lines = getHiddenLines()
  if (index >= lines.length) {
    callback()
    return
  }
  const line = lines[index]
  line.classList.remove('t-hidden')
  const isGap = line.classList.contains('t-gap')
  const delay = isGap ? GAP_LINE_DELAY : LINE_APPEAR_DELAY
  typingTimer = setTimeout(() => {
    showLine(index + 1, callback)
  }, delay)
}

function showCursor() {
  const cursorEl = getCursorEl()
  if (cursorEl) {
    cursorEl.classList.add('blink')
  }
}

function hideCursor() {
  const cursorEl = getCursorEl()
  const promptEl = getPromptEl()
  if (cursorEl) {
    cursorEl.classList.remove('blink')
  }
  if (promptEl) {
    promptEl.style.opacity = '0'
  }
}

function resetAll() {
  if (terminalRef.value) {
    const allLines = terminalRef.value.querySelectorAll('.t-line')
    allLines.forEach((line) => {
      line.classList.add('t-hidden')
    })
    const cmdEl = getCmdEl()
    if (cmdEl) cmdEl.textContent = ''
    const cursorEl = getCursorEl()
    if (cursorEl) cursorEl.classList.remove('blink')
    const promptEl = getPromptEl()
    if (promptEl) promptEl.style.opacity = '1'
  }
}

function startAnimation() {
  if (isRunning) return
  isRunning = true
  hideCursor()
  resetAll()

  setTimeout(() => {
    typeCommand(() => {
      showCursor()
      showLine(0, () => {
        resetTimer = setTimeout(() => {
          isRunning = false
          startAnimation()
        }, RESET_DELAY)
      })
    })
  }, 400)
}

function stopAnimation() {
  isRunning = false
  clearTimeout(typingTimer)
  clearTimeout(resetTimer)
  typingTimer = null
  resetTimer = null
}

onMounted(() => {
  // 延迟启动动画，确保 DOM 已渲染
  const startTimer = setTimeout(() => {
    startAnimation()
  }, 500)

  observer = new IntersectionObserver((entries) => {
    entries.forEach((entry) => {
      if (entry.isIntersecting) {
        clearTimeout(startTimer)
        if (!isRunning) startAnimation()
      } else {
        stopAnimation()
      }
    })
  }, { threshold: 0.25 })

  if (terminalRef.value) {
    observer.observe(terminalRef.value)
  }
})

onUnmounted(() => {
  stopAnimation()
  if (observer) {
    observer.disconnect()
    observer = null
  }
})
</script>
