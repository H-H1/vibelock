import { onMounted, onUnmounted } from 'vue'

export function useFunnelAndVsBars() {
  let funnelObserver = null
  let vsObserver = null

  function initFunnel() {
    if (funnelObserver) funnelObserver.disconnect()
    const funnel = document.querySelector('.funnel')
    if (!funnel) return
    funnelObserver = new IntersectionObserver((entries) => {
      entries.forEach((en) => {
        if (en.isIntersecting) {
          funnel.classList.add('lit')
          funnelObserver.unobserve(funnel)
        }
      })
    }, { threshold: 0.35 })
    funnelObserver.observe(funnel)
  }

  function initVsBars() {
    if (vsObserver) vsObserver.disconnect()
    const vsFills = document.querySelectorAll('.vs-fill')
    if (!vsFills.length) return
    vsObserver = new IntersectionObserver((entries) => {
      entries.forEach((en) => {
        if (!en.isIntersecting) return
        vsObserver.unobserve(en.target)
        const w = en.target.getAttribute('data-w') || '0%'
        requestAnimationFrame(() => { en.target.style.width = w })
      })
    }, { threshold: 0.5 })
    vsFills.forEach((el) => vsObserver.observe(el))
  }

  onMounted(() => {
    setTimeout(() => {
      initFunnel()
      initVsBars()
    }, 100)
  })

  onUnmounted(() => {
    if (funnelObserver) funnelObserver.disconnect()
    if (vsObserver) vsObserver.disconnect()
  })
}
