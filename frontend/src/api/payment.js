// 支付相关 API
import api from './index'

// 支付记录列表
export function getPayments(params = {}) {
  return api.get('/payments', params)
}

// 支付详情
export function getPaymentDetail(seasonId) {
  return api.get(`/payments/${seasonId}`)
}
