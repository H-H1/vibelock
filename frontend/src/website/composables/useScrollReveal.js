import { onMounted, onUnmounted, watch, nextTick } from 'vue'
import { useRoute } from 'vue-router'

export function useScrollReveal() {
  let observer = null
  const route = useRoute()

  function initObserver() {
    if (observer) observer.disconnect()
    observer = new IntersectionObserver((entries) => {
      entries.forEach((en) => {
        if (en.isIntersecting) {
          en.target.classList.add('in')
          observer.unobserve(en.target)
        }
      })
    }, { threshold: 0.12, rootMargin: '0px 0px -6% 0px' })
  }

  function observeElements() {
    if (!observer) return
    const revealEls = document.querySelectorAll('.reveal:not(.in)')
    revealEls.forEach((el) => observer.observe(el))
  }

  onMounted(() => {
    initObserver()
    // 延迟观察，确保 router-view 子组件已渲染
    setTimeout(() => observeElements(), 100)
  })

  // 路由切换时重新观察新页面的元素
  watch(() => route.path, async () => {
    await nextTick()
    setTimeout(() => observeElements(), 100)
  })

  onUnmounted(() => {
    if (observer) observer.disconnect()
  })
}