// Package license - 授权模块（核心，P0）
// 负责：授权码生成/激活/验证/封禁/续费/设备迁移
// 提供：POST /licenses/generate, POST /licenses/activate, POST /licenses/verify,
//       POST /licenses/:id/revoke, POST /licenses/:id/migrate, POST /licenses/buyout
// 依赖：user 模块（商家身份验证）
package license

// TODO: 熊黎 - Day 3-5 实现