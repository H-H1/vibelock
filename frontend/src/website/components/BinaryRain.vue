<template>
  <canvas id="binaryRain" aria-hidden="true"></canvas>
</template>

<script setup>
import { onMounted, onUnmounted } from 'vue'

let ctx = null, particles = [], running = true, rafId = null
let mouseX = 0, mouseY = 0
let isTouch = false, isMobile = false, reducedMotion = false
let currentDensity = 0.00007

function getCanvas() {
  // uni-app H5 wraps canvas in <uni-canvas>, need to find the actual <canvas> element
  // Try multiple strategies to find the canvas
  let canvas = document.getElementById('binaryRain')
  if (canvas && canvas.tagName === 'CANVAS') return canvas

  // uni-app may wrap canvas in <uni-canvas> with the id on the wrapper
  const uniCanvas = document.querySelector('uni-canvas canvas') ||
                    document.querySelector('#binaryRain canvas') ||
                    document.querySelector('canvas')
  if (uniCanvas) return uniCanvas

  return canvas
}

function initParticles() {
  const canvas = getCanvas()
  if (!canvas) return
  particles = []
  const count = Math.floor(canvas.width * canvas.height * currentDensity)
  for (let i = 0; i < count; i++) {
    particles.push({
      x: Math.random() * canvas.width,
      y: Math.random() * canvas.height,
      vx: (Math.random() - 0.5) * 0.25,
      vy: -Math.random() * 0.7 - 0.15,
      ch: Math.random() > 0.5 ? '0' : '1',
      size: 13 + Math.random() * 4,
      alpha: 0.08 + Math.random() * 0.3
    })
  }
}

function resize() {
  const canvas = getCanvas()
  if (!canvas) return
  canvas.width = window.innerWidth
  canvas.height = window.innerHeight
  initParticles()
}

function draw() {
  if (!running || !ctx) return
  const canvas = getCanvas()
  if (!canvas) return
  ctx.clearRect(0, 0, canvas.width, canvas.height)
  const mx = mouseX, my = mouseY

  for (let i = 0; i < particles.length; i++) {
    const p = particles[i]
    const dx = p.x - mx, dy = p.y - my
    const dist = Math.sqrt(dx * dx + dy * dy)
    const influence = Math.max(0, 1 - dist / 280)

    p.x += p.vx
    p.y += p.vy
    if (!isTouch && dist < 180 && dist > 0) {
      const force = (180 - dist) / 180
      p.x += (dx / dist) * force * 1.3
      p.y += (dy / dist) * force * 1.3
    }
    if (p.y < -20) { p.y = canvas.height + 20; p.x = Math.random() * canvas.width }
    if (p.x < -20) p.x = canvas.width + 20
    if (p.x > canvas.width + 20) p.x = -20

    const a = Math.min(1, p.alpha + influence * 0.55)
    ctx.font = (p.size + influence * 3) + 'px "JetBrains Mono", monospace'
    if (influence > 0.2) {
      ctx.fillStyle = 'rgba(0,255,136,' + (a * 0.85) + ')'
    } else {
      ctx.fillStyle = 'rgba(168,179,199,' + (a * 0.38) + ')'
    }
    ctx.fillText(p.ch, p.x, p.y)
  }
  rafId = requestAnimationFrame(draw)
}

function onMouseMove(e) {
  mouseX = e.clientX
  mouseY = e.clientY
}

function onVisibilityChange() {
  if (document.hidden) {
    running = false
    if (rafId) cancelAnimationFrame(rafId)
  } else {
    running = true
    draw()
  }
}

onMounted(() => {
  isTouch = window.matchMedia('(hover: none)').matches
  isMobile = window.innerWidth < 768
  reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  currentDensity = isMobile ? 0.000035 : 0.00007

  if (reducedMotion) return
  const canvas = getCanvas()
  if (!canvas) return
  if (typeof canvas.getContext !== 'function') return
  
  // 强制设置 canvas 样式，确保在 uni-app 环境中也能正确显示
  // 这是解决数字雨遮挡文字和按钮的关键修复
  canvas.style.position = 'fixed'
  canvas.style.top = '0'
  canvas.style.left = '0'
  canvas.style.width = '100vw'
  canvas.style.height = '100vh'
  canvas.style.zIndex = '0'
  canvas.style.pointerEvents = 'none'
  
  // 同时设置父元素（uni-canvas）的样式
  const uniCanvas = canvas.parentElement
  if (uniCanvas && uniCanvas.tagName === 'UNI-CANVAS') {
    uniCanvas.style.position = 'fixed'
    uniCanvas.style.top = '0'
    uniCanvas.style.left = '0'
    uniCanvas.style.width = '100vw'
    uniCanvas.style.height = '100vh'
    uniCanvas.style.zIndex = '0'
    uniCanvas.style.pointerEvents = 'none'
  }
  
  ctx = canvas.getContext('2d')
  document.addEventListener('mousemove', onMouseMove)
  document.addEventListener('visibilitychange', onVisibilityChange)
  window.addEventListener('resize', resize)
  resize()
  draw()
})

onUnmounted(() => {
  running = false
  if (rafId) cancelAnimationFrame(rafId)
  document.removeEventListener('mousemove', onMouseMove)
  document.removeEventListener('visibilitychange', onVisibilityChange)
  window.removeEventListener('resize', resize)
})
</script>