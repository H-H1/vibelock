// 管理员后台相关 API
import api from './index'

// 待审核商品列表（默认 status=1 待审核）
export function getAdminProducts(params = {}) {
  return api.get('/admin/products', params)
}

// 审核商品：action=approve 通过上架 / reject 退回草稿，reason 为审核意见（拒绝原因）
export function reviewProduct(seasonId, action, reason = '') {
  return api.post(`/admin/products/${seasonId}/review`, { action, reason })
}
