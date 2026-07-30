// 商家入驻相关 API
import api from './index'

// 查询当前用户商家身份与入驻状态
export function getMerchantStatus() {
  return api.get('/merchant/status')
}

// 查询可用套餐列表（4 档阶梯）
export function getPlans() {
  return api.get('/merchant/plans')
}

// 创建商家入驻订单（按选中套餐）
// planCode: basic/advanced/scale/enterprise
// seats: 席位数量
export function createOnboarding(planCode, seats) {
  return api.post('/merchant/onboarding', {
    plan_code: planCode,
    seats
  })
}

// 微信 mock 支付完成入驻
export function payOnboarding(seasonId) {
  return api.post('/merchant/onboarding/pay', { season_id: seasonId })
}
