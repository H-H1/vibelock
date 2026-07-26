import { onMounted, onUnmounted } from 'vue'

export function useCountUp() {
  let observer = null
  let initialized = false

  function formatNum(v, targetVal) {
    if (targetVal % 1 !== 0) return v.toFixed(1)
    return Math.round(v).toLocaleString('en-US')
  }

  function animateCounter(el) {
    const target = parseFloat(el.getAttribute('data-count'))
    const suffix = el.getAttribute('data-suffix') || ''
    const prefix = el.getAttribute('data-prefix') || ''
    const dur = 1200
    let start = null

    function tick(ts) {
      if (!start) start = ts
      const t = Math.min(1, (ts - start) / dur)
      const eased = 1 - Math.pow(1 - t, 3)
      const val = target * eased
      el.textContent = prefix + formatNum(val, target) + suffix
      if (t < 1) requestAnimationFrame(tick)
    }
    requestAnimationFrame(tick)
  }

  function initCounters() {
    if (initialized) return
    initialized = true
    if (observer) observer.disconnect()
    const counters = document.querySelectorAll('[data-count]')
    if (!counters.length) return

    try {
      observer = new IntersectionObserver((entries) => {
        entries.forEach((en) => {
          if (!en.isIntersecting) return
          observer.unobserve(en.target)
          animateCounter(en.target)
        })
      }, { threshold: 0.1 })

      counters.forEach((el) => {
        try { observer.observe(el) } catch (e) { /* ignore */ }
      })

      // Fallback: 300ms 后强制触发所有计数器
      setTimeout(() => {
        counters.forEach((el) => {
          // 如果还没被动画过（textContent 仍为 "0"），强制触发
          if (el.textContent === '0' || el.textContent === '') {
            animateCounter(el)
          }
        })
      }, 300)
    } catch (e) {
      observer = null
    }
  }

  function doInit() {
    // 允许外部调用（如 onShow）重新初始化
    initialized = false
    if (observer) { observer.disconnect(); observer = null }
    setTimeout(() => {
      initCounters()
    }, 200)
  }

  function doDestroy() {
    if (observer) observer.disconnect()
    initialized = false
  }

  onMounted(doInit)
  onUnmounted(doDestroy)

  return { init: doInit, destroy: doDestroy }
}