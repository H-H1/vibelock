import { onMounted, onUnmounted, watch, nextTick } from 'vue'
import { useRoute } from 'vue-router'

export function useCountUp() {
  let observer = null
  const route = useRoute()

  function formatNum(v, targetVal) {
    if (targetVal % 1 !== 0) return v.toFixed(1)
    return Math.round(v).toLocaleString('en-US')
  }

  function initCounters() {
    if (observer) observer.disconnect()
    const counters = document.querySelectorAll('[data-count]')
    if (!counters.length) return

    observer = new IntersectionObserver((entries) => {
      entries.forEach((en) => {
        if (!en.isIntersecting) return
        observer.unobserve(en.target)
        const el = en.target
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
      })
    }, { threshold: 0.4 })

    counters.forEach((el) => observer.observe(el))
  }

  onMounted(() => {
    initCounters()
  })

  watch(() => route.path, async () => {
    await nextTick()
    setTimeout(() => initCounters(), 100)
  })

  onUnmounted(() => {
    if (observer) observer.disconnect()
  })
}