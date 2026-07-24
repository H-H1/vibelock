// Package order - 订单模块
// 负责：订单创建/支付/续费/退款、订单状态管理
// 提供：POST /orders, GET /orders, GET /orders/:id, POST /orders/:id/pay, POST /orders/:id/renew
// 依赖：product 模块（商品信息）, license 模块（支付后自动生成授权码）
package order

// TODO: 黄延中 - Day 5-6 实现