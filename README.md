# VibeLock

AI 开发者商业化一站式平台 — 代码混淆 → 安装包加密 → 授权分发 → 软件商城。

## 技术栈

| 层 | 技术 |
|---|---|
| 后端 | Go 1.22+ / Gin / GORM / MySQL 8.0 |
| 前端 | Vue 3 + Vite / Pinia / Vue Router |
| 部署 | Docker + docker-compose |
| Skill | Python (Trae IDE 插件) |

## 项目结构

```
VibeLock/
├── backend/                          # 后端（Go）
│   ├── cmd/server/main.go            # 启动入口
│   ├── config/config.yaml            # 全局配置（支持环境变量覆盖）
│   ├── internal/                     # 业务模块
│   │   ├── auth/                     # 认证：注册/登录/JWT
│   │   ├── user/                     # 用户：CRUD / 商家申请
│   │   ├── product/                  # 商品：CRUD / 分类 / 搜索
│   │   ├── order/                    # 订单：创建/支付/续费/退款
│   │   ├── payment/                  # 支付：对接 / 交易记录
│   │   ├── license/                  # 授权：生成/激活/验证/封禁/迁移
│   │   ├── dashboard/                # 报表：商家概览/收入/授权统计
│   │   ├── admin/                    # 平台后台：用户管理/审核/配置
│   │   ├── course/                   # 课程/社区（飞书嵌入）
│   │   ├── notification/             # 通知：到期提醒/系统消息
│   │   └── middleware/               # 中间件：JWT/商家/管理员权限
│   ├── pkg/                          # 公共库
│   │   ├── config/                   # 读取配置
│   │   ├── db/                       # MySQL 连接 + GORM
│   │   ├── response/                 # 统一 API 响应
│   │   └── utils/                    # 硬件指纹/加密/哈希
│   ├── migrations/                   # SQL 建表脚本
│   └── go.mod
├── frontend/                         # 前端（Vue 3）
│   ├── src/
│   │   ├── views/                    # 页面
│   │   │   ├── home/                 # 官网首页       [熊黎]
│   │   │   ├── product/              # 产品介绍页     [熊黎]
│   │   │   ├── pricing/              # 定价页         [熊黎]
│   │   │   ├── about/                # 关于页         [熊黎]
│   │   │   ├── marketplace/          # 软件商城       [黄延中]
│   │   │   ├── dashboard/            # 商家后台       [黄延中]概览/商品/订单/报表 + [熊黎]授权管理
│   │   │   ├── admin/                # 平台后台       [黄延中]
│   │   │   ├── auth/                 # 登录/注册      [熊黎]
│   │   │   ├── courses/              # 课程/社区      [黄延中]
│   │   │   └── my/                   # 我的订单       [黄延中]
│   │   ├── router/index.js           # 路由配置
│   │   ├── api/index.js              # API 请求封装
│   │   ├── components/               # 公共组件       [黄延中]
│   │   ├── assets/                   # 资源
│   │   │   ├── icons/                # SVG 图标
│   │   │   └── images/               # 图片
│   │   ├── styles/global.css         # 全局样式       [熊黎]
│   │   ├── stores/                   # Pinia 状态管理
│   │   ├── App.vue
│   │   └── main.js
│   ├── public/
│   │   └── icons/                    # 公共图标（favicon）
│   ├── index.html
│   ├── vite.config.js
│   └── package.json
├── skill/                            #引导混淆、加密Skill  [熊黎]
│   ├── skill.json
│   ├── prompt.md
│   └── tools/
│       ├── obfuscator.py
│       ├── packager.py
│       └── security_check.py
├── Doc/                              # 文档
│   ├── VibeLock商业模式.md
│   ├── 产品设计.md
│   ├── demo.html
│   └── Plan/
│       ├── 主项目进度迭代计划.md
│       ├── 熊黎-分工进度计划.md
│       └── 黄延中-分工进度计划.md
├── docker-compose.yml
├── .gitignore
└── README.md
```

## 分工

| 成员 | 负责 |
|---|---|
| **熊黎** | 整体架构、DB Schema、pkg 公共库、**License 授权引擎**、Skill、官网前端、登录/注册页、**商家后台-授权管理页**、域名/HTTPS、内测运营 |
| **黄延中** | Auth、User、Product、Order、Payment、Dashboard、Admin、Course、Notification、Middleware、**商城前端**、**商家后台前端（概览/商品/订单/报表）**、**平台后台前端**、**课程/社区前端**、公共组件、云服务器部署 |

## 协作模式

```
黄延中先搭所有后端 API（Day 1-7）
    ↓
熊黎官网前端（Day 3-5）
    ↓
熊黎 License 引擎（Day 6-8）
    ↓
熊黎 Skill 开发（Day 9-10）
    ↓
熊黎核心链路收尾：授权管理页 + 登录注册（Day 11-12）
```

---

## 环境管理

### 环境清单

| 环境 | 服务器 | 用途 | 数据库 | 访问地址 |
|---|---|---|---|---|
| **本地开发** | 各自电脑 | 日常开发调试 | 云端 MySQL（docker-compose） | `云ip:3000` / `云ip:8080` |
| **测试环境** | 云服务器（待定） | 联调测试 / 内测 | 云服务器 MySQL | 待定 |
| **生产环境** | 云服务器（待定） | 正式上线 | 云服务器 MySQL | `vibelock.cn` |

### 环境同步记录

> 每次在测试/生产环境执行数据库变更、配置修改、部署操作时，必须在此记录。AI 执行的操作同样需要留痕。

| 日期 | 操作人 | 环境 | 操作类型 | 操作内容 | 结果 |
|---|---|---|---|---|---|
| 示例 | 熊黎 | 测试 | DB迁移 | 执行 001_init.sql 建表 | ✅ |
| 示例 | 黄延中 | 测试 | 部署 | docker-compose up -d 后端 | ✅ |
| 示例 | 黄延中 | 生产 | 配置 | 更新 JWT_SECRET 为生产密钥 | ✅ |
| | | | | | |

### 环境迁移检查清单

> 从测试环境迁移到生产环境时，逐项确认：

- [ ] 数据库已备份（`mysqldump`）
- [ ] 迁移 SQL 已在测试环境验证通过
- [ ] `config.yaml` 已切换为生产配置（`mode: release`）
- [ ] JWT_SECRET 已更换为生产密钥
- [ ] 数据库密码已更换为生产密码
- [ ] 域名已解析到服务器 IP
- [ ] HTTPS 证书已配置
- [ ] 支付回调 URL 已切换为生产地址
- [ ] 飞书群/社区链接已更新为正式群
- [ ] 冒烟测试通过（注册/登录/购买/激活）

### 服务器操作留痕规则

由于所有开发和服务器操作均由 AI 辅助完成，以下操作执行后**必须记录到上方的环境同步记录表**：

1. 数据库结构变更（DDL / 迁移）
2. 配置文件修改（config.yaml / .env / nginx.conf）
3. Docker 部署 / 重启
4. 数据库备份 / 恢复
5. 服务器环境变更（安装软件、开放端口、防火墙规则）
6. 域名 / DNS 变更

---

## 快速开始

```bash
# 后端
cd backend
go mod tidy
go run cmd/server/main.go

# 前端
cd frontend
npm install
npm run dev

# 一键 Docker 部署
docker-compose up -d
```

## 协作规范

- 分支：`main`（稳定） ← `feature/模块名`（开发）
- 提交：一个模块阶段完成则及时 commit，格式 `[模块] 简述`
- 合并前先 `git pull origin main`，解决冲突后再 push
- 互不修改对方模块代码，通过 API 接口协作
- 每日 22:00 飞书群同步进度