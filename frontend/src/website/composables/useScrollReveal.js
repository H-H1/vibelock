import { onMounted, onUnmounted } from 'vue'

export function useScrollReveal() {
  let observer = null
  let mutationObserver = null
  let fallbackTimers = []
  let initialized = false

  function getScrollRoot() {
    const selectors = ['.uni-page-body', '#app', 'body']
    for (const sel of selectors) {
      const el = document.querySelector(sel)
      if (el) {
        const style = getComputedStyle(el)
        if (style.overflow === 'auto' || style.overflow === 'scroll' ||
            style.overflowY === 'auto' || style.overflowY === 'scroll' ||
            sel === 'body') {
          return el
        }
      }
    }
    return null
  }

  function initObserver() {
    if (observer) observer.disconnect()
    try {
      // Use viewport as root (null). In uni-app H5, body scrolls but
      // IntersectionObserver with root: body may not fire callbacks reliably.
      // We rely on fallbackReveal() for actual reveal triggering.
      observer = new IntersectionObserver((entries) => {
        entries.forEach((en) => {
          if (en.isIntersecting) {
            en.target.classList.add('in')
            observer.unobserve(en.target)
          }
        })
      }, {
        threshold: 0.12,
        rootMargin: '0px 0px -6% 0px',
        root: null
      })
    } catch (e) {
      observer = null
    }
  }

  function observeElements() {
    if (!observer) return
    try {
      const revealEls = document.querySelectorAll('.reveal:not(.in)')
      revealEls.forEach((el) => observer.observe(el))
    } catch (e) { /* ignore */ }
  }

  function fallbackReveal() {
    try {
      const revealEls = document.querySelectorAll('.reveal:not(.in)')
      revealEls.forEach((el) => {
        const rect = el.getBoundingClientRect()
        const vh = window.innerHeight
        if (rect.top < vh * 0.9 && rect.bottom > 0) {
          el.classList.add('in')
        }
      })
    } catch (e) { /* ignore */ }
  }

  function scheduleFallback(delay) {
    const t = setTimeout(() => {
      observeElements()
      fallbackReveal()
    }, delay)
    fallbackTimers.push(t)
  }

  function initMutationObserver() {
    if (mutationObserver) mutationObserver.disconnect()
    mutationObserver = new MutationObserver((mutations) => {
      let hasNewReveal = false
      mutations.forEach((m) => {
        m.addedNodes.forEach((node) => {
          if (node.nodeType === 1) {
            if (node.classList && node.classList.contains('reveal')) {
              hasNewReveal = true
            }
            if (node.querySelectorAll) {
              const reveals = node.querySelectorAll('.reveal')
              if (reveals.length > 0) hasNewReveal = true
            }
          }
        })
      })
      if (hasNewReveal) {
        observeElements()
        setTimeout(fallbackReveal, 50)
      }
    })
    mutationObserver.observe(document.body || document.documentElement, {
      childList: true,
      subtree: true
    })
  }

  function doInit() {
    if (!initialized) {
      initialized = true
      initObserver()
      initMutationObserver()

      scheduleFallback(50)
      scheduleFallback(200)
      scheduleFallback(500)
      scheduleFallback(1000)
      scheduleFallback(2000)
      scheduleFallback(3000)

      window.addEventListener('scroll', fallbackReveal, { passive: true })
      document.body.addEventListener('scroll', fallbackReveal, { passive: true })
      document.documentElement.addEventListener('scroll', fallbackReveal, { passive: true })
    }
    // Always re-observe elements (uni-app tab switch may add new elements)
    observeElements()
    // Also run fallback immediately
    fallbackReveal()
  }

  function doDestroy() {
    if (observer) observer.disconnect()
    if (mutationObserver) mutationObserver.disconnect()
    fallbackTimers.forEach(t => clearTimeout(t))
    fallbackTimers = []
    window.removeEventListener('scroll', fallbackReveal)
    document.body.removeEventListener('scroll', fallbackReveal)
    document.documentElement.removeEventListener('scroll', fallbackReveal)
    initialized = false
  }

  // Try Vue onMounted first
  onMounted(doInit)
  onUnmounted(doDestroy)

  // Also expose for uni-app lifecycle
  // In uni-app, onMounted may not fire for page-level components
  // The caller should also call init() from onShow/onReady
  return { init: doInit, destroy: doDestroy }
}