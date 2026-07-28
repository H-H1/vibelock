import { onMounted, onUnmounted } from 'vue'

export function useCursorGlow() {
  let isTouch = false, reducedMotion = false
  let glow = null, mouseX = 0, mouseY = 0, gx = 0, gy = 0, rafId = null

  function onMouseMove(e) {
    mouseX = e.clientX
    mouseY = e.clientY
  }

  function animateGlow() {
    gx += (mouseX - gx) * 0.12
    gy += (mouseY - gy) * 0.12
    if (glow) {
      glow.style.left = gx + 'px'
      glow.style.top = gy + 'px'
    }
    rafId = requestAnimationFrame(animateGlow)
  }

  onMounted(() => {
    if (typeof window === 'undefined') return
    isTouch = window.matchMedia('(hover: none)').matches
    reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    if (isTouch || reducedMotion) return
    glow = document.createElement('div')
    glow.className = 'cursor-glow'
    document.body.appendChild(glow)
    document.addEventListener('mousemove', onMouseMove)
    animateGlow()
  })

  onUnmounted(() => {
    if (rafId) cancelAnimationFrame(rafId)
    document.removeEventListener('mousemove', onMouseMove)
    if (glow && glow.parentNode) glow.parentNode.removeChild(glow)
  })
}