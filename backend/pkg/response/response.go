// Package response - 统一 API 响应格式（熊黎）
// 负责：封装标准 JSON 响应 {code, message, data}
// 提供：Success(), Error(), Paginate() 等快捷函数
// 被依赖：所有 handler 模块
package response