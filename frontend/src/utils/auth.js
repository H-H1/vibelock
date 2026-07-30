// 登录态守卫工具
// uni-app 没有 vue-router 守卫，需在页面 onShow/onLoad 中手动调用

/**
 * 校验登录态，未登录则跳转登录页
 * @param {string} [redirect] 登录成功后的回跳路径（默认为当前页）
 * @returns {boolean} 是否已登录
 */
export function requireAuth(redirect) {
  let token = ''
  try { token = uni.getStorageSync('token') || '' } catch (e) { /* ignore */ }
  // #ifdef H5
  if (!token && typeof localStorage !== 'undefined') {
    token = localStorage.getItem('vibelock_token') || ''
  }
  // #endif
  if (!token) {
    const url = redirect
      ? `/pages/auth/login?redirect=${encodeURIComponent(redirect)}`
      : '/pages/auth/login'
    uni.navigateTo({ url })
    return false
  }
  return true
}

// 登录成功后按 redirect 回跳（tabBar 页面用 switchTab）
// 默认进入商城
export function redirectAfterLogin(redirect) {
  const tabBarPages = [
    '/pages/index/index',
    '/pages/marketplace/index',
    '/pages/courses/index',
    '/pages/my/index'
  ]
  const target = redirect || '/pages/marketplace/index'
  if (tabBarPages.includes(target)) {
    uni.switchTab({ url: target })
  } else {
    uni.redirectTo({ url: target })
  }
}
