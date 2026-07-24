// Package db - 数据库连接管理（熊黎）
// 负责：MySQL 连接初始化、GORM 配置、连接池管理
// 提供：Init() 初始化函数 + 全局 DB 实例
// 被依赖：所有后端模块
package db