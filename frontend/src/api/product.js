// 商品相关 API
import api from './index'

// 商品列表（搜索+分类+分页）
export function getProducts(params = {}) {
  return api.get('/products', params)
}

// 商品状态统计（需登录，返回 {total, draft, pending, published}）
export function getProductStats() {
  return api.get('/products/stats')
}

// 商品详情
export function getProductDetail(seasonId) {
  return api.get(`/products/${seasonId}`)
}

// 发布商品（需登录）
export function createProduct(data) {
  return api.post('/products', data)
}

// 编辑商品（需登录）
export function updateProduct(seasonId, data) {
  return api.put(`/products/${seasonId}`, data)
}

// 删除商品（需登录）
export function deleteProduct(seasonId) {
  return api.delete(`/products/${seasonId}`)
}

// 安装包列表
export function getPackages(seasonId) {
  return api.get(`/products/${seasonId}/packages`)
}

// 上传安装包（需登录）
export function uploadPackage(seasonId, data) {
  return api.post(`/products/${seasonId}/packages`, data)
}
