<template>
  <canvas ref="canvasRef" id="binaryRain" aria-hidden="true"></canvas>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

const canvasRef = ref(null)
let ctx = null, particles = [], running = true, rafId = null
let mouseX = 0, mouseY = 0

const isTouch = window.matchMedia('(hover: none)').matches
const isMobile = window.innerWidth < 768
const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
const DENSITY = isMobile ? 0.000035 : 0.00007

function initParticles() {
  const canvas = canvasRef.value
  if (!canvas) return
  particles = []
  const count = Math.floor(canvas.width * canvas.height * DENSITY)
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
  const canvas = canvasRef.value
  if (!canvas) return
  canvas.width = window.innerWidth
  canvas.height = window.innerHeight
  initParticles()
}

function draw() {
  if (!running || !ctx) return
  const canvas = canvasRef.value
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
  if (reducedMotion) return
  const canvas = canvasRef.value
  if (!canvas) return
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