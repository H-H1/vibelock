import { onMounted, onUnmounted } from 'vue'

export function useFunnelAndVsBars() {
  let funnelObserver = null
  let vsObserver = null
  let initialized = false

  function initFunnel() {
    console.log('[Funnel] initFunnel 被调用')
    if (funnelObserver) funnelObserver.disconnect()
    
    // 重试机制：等待 DOM 元素出现
    let attempts = 0
    const maxAttempts = 50
    
    function tryInit() {
      attempts++
      const funnel = document.querySelector('.funnel')
      
      if (!funnel) {
        console.log(`[Funnel] 尝试 ${attempts}/${maxAttempts}：未找到 .funnel 元素`)
        if (attempts < maxAttempts) {
          setTimeout(tryInit, 100)
        } else {
          // 最终兜底：直接查找所有 funnel-layer 并强制显示
          console.log('[Funnel] 兜底：强制显示漏斗层')
          const layers = document.querySelectorAll('.funnel-layer')
          layers.forEach(l => l.style.opacity = '1')
        }
        return
      }
      
      console.log('[Funnel] 找到漏斗元素，设置观察器')
      
      try {
        funnelObserver = new IntersectionObserver((entries) => {
          entries.forEach((en) => {
            if (en.isIntersecting) {
              console.log('[Funnel] 漏斗进入视口，添加 lit 类')
              funnel.classList.add('lit')
              funnelObserver.unobserve(funnel)
            }
          })
        }, { threshold: 0.1 })
        funnelObserver.observe(funnel)

        // Fallback: 延迟检查漏斗是否已在视口中
        setTimeout(() => {
          const rect = funnel.getBoundingClientRect()
          const vh = window.innerHeight
          console.log('[Funnel] Fallback 检查:', rect.top, vh * 0.9)
          if (rect.top < vh * 0.9 && rect.bottom > 0) {
            console.log('[Funnel] Fallback：添加 lit 类')
            funnel.classList.add('lit')
          }
        }, 300)
        
        // 最终兜底：500ms 后强制显示
        setTimeout(() => {
          console.log('[Funnel] 最终兜底执行')
          if (!funnel.classList.contains('lit')) {
            console.log('[Funnel] 最终兜底：强制添加 lit 类')
            funnel.classList.add('lit')
          }
          // 直接在 SVG 元素上设置内联样式，确保万无一失
          const layers = funnel.querySelectorAll('.funnel-layer')
          console.log('[Funnel] 找到', layers.length, '个 funnel-layer 元素')
          layers.forEach((l, i) => {
            l.style.opacity = '1'
            l.style.transition = `opacity 0.8s ease ${i * 0.25}s`
          })
          const flows = funnel.querySelectorAll('.funnel-flow')
          flows.forEach(f => { f.style.opacity = '1' })
        }, 500)
      } catch (e) {
        console.error('[Funnel] 错误:', e)
        funnelObserver = null
      }
    }
    
    tryInit()
  }

  function initVsBars() {
    if (vsObserver) vsObserver.disconnect()
    const vsFills = document.querySelectorAll('.vs-fill')
    if (!vsFills.length) return
    try {
      vsObserver = new IntersectionObserver((entries) => {
        entries.forEach((en) => {
          if (!en.isIntersecting) return
          vsObserver.unobserve(en.target)
          const w = en.target.getAttribute('data-w') || '0%'
          requestAnimationFrame(() => { en.target.style.width = w })
        })
      }, { threshold: 0.5 })
      vsFills.forEach((el) => {
        try { vsObserver.observe(el) } catch (e) { /* ignore */ }
      })
    } catch (e) {
      vsObserver = null
    }
  }

  function doInit() {
    // 重置状态，允许外部调用（如 onShow）重新初始化
    initialized = false
    if (funnelObserver) { funnelObserver.disconnect(); funnelObserver = null }
    if (vsObserver) { vsObserver.disconnect(); vsObserver = null }
    setTimeout(() => {
      initFunnel()
      initVsBars()
    }, 150)
  }

  function doDestroy() {
    if (funnelObserver) funnelObserver.disconnect()
    if (vsObserver) vsObserver.disconnect()
    initialized = false
  }

  onMounted(doInit)
  onUnmounted(doDestroy)

  return { init: doInit, destroy: doDestroy }
}
