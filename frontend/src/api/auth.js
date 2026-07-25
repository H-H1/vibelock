// 认证相关 API
import api from './index'

// 发送邮箱验证码
export function sendCode(data) {
  return api.post('/auth/send-code', data)
}

// 邮箱验证码登录
export function loginByCode(data) {
  return api.post('/auth/login-code', data)
}

// 密码登录（暂保留，前端当前不使用）
export function login(data) {
  return api.post('/auth/login', data)
}

// 获取当前登录用户信息
export function getMe() {
  return api.get('/auth/me')
}

// 退出登录
export function logout() {
  return api.post('/auth/logout')
}
