// API 实例：基于 request 封装，提供 get/post 快捷方法
import { request } from './request'

export default {
  get(url, data, options = {}) {
    return request({ url, method: 'GET', data, ...options })
  },
  post(url, data, options = {}) {
    return request({ url, method: 'POST', data, ...options })
  }
}
