// 订单相关 API
import api from './index'

// 创建订单
export function createOrder(data) {
  return api.post('/orders', data)
}

// 订单列表（role: buyer|merchant）
export function getOrders(params = {}) {
  return api.get('/orders', params)
}

// 订单详情
export function getOrderDetail(seasonId) {
  return api.get(`/orders/${seasonId}`)
}

// 支付订单（微信模拟支付）
export function payOrder(seasonId, data = {}) {
  return api.post(`/orders/${seasonId}/pay`, data)
}

// 续费
export function renewOrder(seasonId) {
  return api.post(`/orders/${seasonId}/renew`)
}

// 取消订单
export function cancelOrder(seasonId) {
  return api.post(`/orders/${seasonId}/cancel`)
}
