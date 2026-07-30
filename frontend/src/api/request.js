// 网络请求封装
// 基于 uni.request，统一处理 token、错误、响应格式
// 响应体格式：{ code, message, data }

// H5 开发环境走 vite 代理（避免跨域）；小程序/App 直连后端
let BASE_URL
// #ifdef H5
BASE_URL = '/api/v1'
// #endif
// #ifndef H5
BASE_URL = 'http://127.0.0.1:8090/api/v1'
// #endif

// 防止多个并发请求同时 401 时重复跳转登录页
let isRedirectingToLogin = false

/**
 * 发起请求
 * @param {Object} options
 * @param {string} options.url 接口路径（不含 baseURL）
 * @param {string} [options.method] HTTP 方法，默认 GET
 * @param {Object} [options.data] 请求数据
 * @param {boolean} [options.auth] 是否附加 token，默认 true
 * @returns {Promise} resolve 响应体 { code, message, data }
 */
export function request({ url, method = 'GET', data, auth = true }) {
  return new Promise((resolve, reject) => {
    const header = { 'Content-Type': 'application/json' }
    let token = ''
    try { token = uni.getStorageSync('token') || '' } catch (e) { /* ignore */ }
    // #ifdef H5
    if (!token && typeof localStorage !== 'undefined') {
      token = localStorage.getItem('vibelock_token') || ''
    }
    // #endif
    if (auth && token) {
      header.Authorization = `Bearer ${token}`
    }

    uni.request({
      url: BASE_URL + url,
      method,
      data,
      header,
      timeout: 10000,
      success: (res) => {
        if (res.statusCode === 401) {
          // JWT 无效或过期：双端清除登录态
          uni.removeStorageSync('token')
          uni.removeStorageSync('user')
          // #ifdef H5
          if (typeof localStorage !== 'undefined') {
            localStorage.removeItem('vibelock_token')
            localStorage.removeItem('vibelock_user')
          }
          // #endif
          if (!isRedirectingToLogin) {
            isRedirectingToLogin = true
            uni.reLaunch({
              url: '/pages/auth/login',
              complete: () => { isRedirectingToLogin = false }
            })
          }
          return reject(res.data)
        }
        if (res.statusCode >= 200 && res.statusCode < 300) {
          return resolve(res.data)
        }
        reject(res.data)
      },
      fail: (err) => {
        reject({ code: -1, message: '网络异常，请稍后重试', raw: err })
      }
    })
  })
}
