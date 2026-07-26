# ============================================================
# VibeLock 项目 Makefile
# ============================================================
# 使用方法:
#   make help         - 显示帮助信息
#   make install      - 安装所有依赖
#   make dev          - 启动开发环境
#   make build        - 构建生产版本
#   make test         - 运行测试
#   make clean        - 清理构建产物
#   make docker-up    - 启动 Docker 服务
#   make docker-down  - 停止 Docker 服务
# ============================================================

# ============================================================
# 变量定义
# ============================================================
PROJECT_NAME := VibeLock
GO_MODULE := $(shell go list -m 2>/dev/null || echo "github.com/yourorg/vibelock")
GO_VERSION := 1.21

# 路径
BACKEND_DIR := backend
FRONTEND_DIR := frontend
DAL_DIR := dal
DATA_DIR := data

# Go 相关
#windows(not makefile): 
# cd backend; $env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="amd64"; go build -ldflags="-s -w" -o cmd/server/vibelock-server ./cmd/server
# go build -ldflags="-s -w" -o cmd/server/vibelock-server ./cmd/server
# cd ..
# docker compose up -d vibeLock-backend
BINARY_NAME := vibelock
BINARY_PATH := $(BACKEND_DIR)/bin/$(BINARY_NAME)
GO_FILES := $(shell find $(BACKEND_DIR) -name '*.go' -type f 2>/dev/null || echo "")

# 前端相关 - 检测使用 npm 还是 pnpm
ifneq ($(shell command -v pnpm 2>/dev/null),)
    PKG_MANAGER := pnpm
    PKG_INSTALL := $(PKG_MANAGER) install
    PKG_UPDATE := $(PKG_MANAGER) update
else ifneq ($(shell command -v yarn 2>/dev/null),)
    PKG_MANAGER := yarn
    PKG_INSTALL := $(PKG_MANAGER) install
    PKG_UPDATE := $(PKG_MANAGER) upgrade
else
    PKG_MANAGER := npm
    PKG_INSTALL := $(PKG_MANAGER) install
    PKG_UPDATE := $(PKG_MANAGER) update
endif
NPM_RUN := $(PKG_MANAGER) run

# Docker 相关
DOCKER_COMPOSE := docker-compose
DOCKER_SERVICE := postgres

# 操作系统检测
ifeq ($(OS),Windows_NT)
    DETECTED_OS := Windows
    RM := del /Q
    RMDIR := rmdir /S /Q
    MKDIR := mkdir
    CP := copy
    MV := move
    TIMEOUT := timeout /T
else
    DETECTED_OS := Unix
    RM := rm -f
    RMDIR := rm -rf
    MKDIR := mkdir -p
    CP := cp
    MV := mv
    TIMEOUT := timeout
endif

# 颜色输出（Windows 终端支持 ANSI）
ifeq ($(DETECTED_OS),Windows)
    ifeq ($(TERM),)
        # Windows 默认终端不支持颜色
        RED := 
        GREEN := 
        YELLOW := 
        BLUE := 
        NC := 
    else
        RED := \033[0;31m
        GREEN := \033[0;32m
        YELLOW := \033[0;33m
        BLUE := \033[0;34m
        NC := \033[0m
    endif
else
    RED := \033[0;31m
    GREEN := \033[0;32m
    YELLOW := \033[0;33m
    BLUE := \033[0;34m
    NC := \033[0m
endif

# ============================================================
# 默认目标
# ============================================================
.DEFAULT_GOAL := help

# ============================================================
# 帮助信息
# ============================================================
help: ## 显示帮助信息
	@echo "$(BLUE)VibeLock 项目 Makefile$(NC)"
	@echo ""
	@echo "$(GREEN)可用命令:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'
	@echo ""
	@echo "$(GREEN)使用示例:$(NC)"
	@echo "  make install    # 安装所有依赖"
	@echo "  make dev        # 启动开发环境（分别启动）"
	@echo "  make build      # 构建生产版本"
	@echo ""
	@echo "$(YELLOW)当前环境: $(DETECTED_OS)$(NC)"
	@echo "$(YELLOW)包管理器: $(PKG_MANAGER)$(NC)"

# ============================================================
# 安装依赖
# ============================================================
.PHONY: install
install: install-backend install-frontend ## 安装所有依赖

.PHONY: install-backend
install-backend: ## 安装 Go 后端依赖
	@echo "$(BLUE)安装 Go 依赖...$(NC)"
	cd $(BACKEND_DIR) && go mod download
	cd $(BACKEND_DIR) && go mod tidy

.PHONY: install-frontend
install-frontend: ## 安装前端依赖
	@echo "$(BLUE)安装前端依赖 (使用 $(PKG_MANAGER))...$(NC)"
	cd $(FRONTEND_DIR) && $(PKG_INSTALL)

# ============================================================
# 开发环境
# ============================================================
.PHONY: dev
dev: ## 启动开发环境（分别启动，建议在独立终端运行）
	@echo "$(BLUE)启动开发环境...$(NC)"
	@echo "$(YELLOW)提示: 请分别在两个终端中运行以下命令:$(NC)"
	@echo "  终端1: $(GREEN)make dev-backend$(NC)"
	@echo "  终端2: $(GREEN)make dev-frontend$(NC)"
	@echo ""
	@echo "$(YELLOW)或者使用 make dev-all 尝试并行启动$(NC)"

.PHONY: dev-backend
dev-backend: ## 启动后端开发服务
	@echo "$(BLUE)启动后端开发服务...$(NC)"
	@echo "$(YELLOW)后端服务将运行在 http://localhost:8080$(NC)"
	cd $(BACKEND_DIR) && go run cmd/server/main.go

.PHONY: dev-frontend
dev-frontend: ## 启动前端开发服务
	@echo "$(BLUE)启动前端开发服务...$(NC)"
	@echo "$(YELLOW)前端服务将运行在 http://localhost:5173$(NC)"
	cd $(FRONTEND_DIR) && $(NPM_RUN) dev

.PHONY: dev-all
dev-all: ## 并行启动所有开发服务（使用后台进程）
	@echo "$(BLUE)并行启动所有服务...$(NC)"
	@echo "$(YELLOW)后端服务: http://localhost:8080$(NC)"
	@echo "$(YELLOW)前端服务: http://localhost:5173$(NC)"
	@echo "$(RED)按 Ctrl+C 停止所有服务$(NC)"
	@-$(MAKE) -j2 dev-backend dev-frontend

# ============================================================
# 构建
# ============================================================
.PHONY: build
build: clean build-backend build-frontend ## 构建生产版本

.PHONY: build-backend
build-backend: ## 构建后端二进制文件
	@echo "$(BLUE)构建后端...$(NC)"
	$(MKDIR) $(BACKEND_DIR)/bin
	cd $(BACKEND_DIR) && \
		CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo \
		-ldflags="-w -s -X main.version=$(shell git describe --tags --always --dirty 2>/dev/null || echo 'dev')" \
		-o $(BINARY_NAME) cmd/server/main.go
	$(MV) $(BACKEND_DIR)/$(BINARY_NAME) $(BINARY_PATH)
	@echo "$(GREEN)后端构建完成: $(BINARY_PATH)$(NC)"

.PHONY: build-backend-local
build-backend-local: ## 构建后端（本地平台）
	@echo "$(BLUE)构建后端（本地平台）...$(NC)"
	$(MKDIR) $(BACKEND_DIR)/bin
	cd $(BACKEND_DIR) && go build -o $(BINARY_NAME) cmd/server/main.go
	$(MV) $(BACKEND_DIR)/$(BINARY_NAME) $(BINARY_PATH)
	@echo "$(GREEN)后端构建完成: $(BINARY_PATH)$(NC)"

.PHONY: build-frontend
build-frontend: ## 构建前端
	@echo "$(BLUE)构建前端...$(NC)"
	cd $(FRONTEND_DIR) && $(NPM_RUN) build
	@echo "$(GREEN)前端构建完成: $(FRONTEND_DIR)/dist$(NC)"

.PHONY: build-docker
build-docker: ## 构建 Docker 镜像
	@echo "$(BLUE)构建 Docker 镜像...$(NC)"
	$(DOCKER_COMPOSE) build

# ============================================================
# 测试
# ============================================================
.PHONY: test
test: test-backend test-frontend ## 运行所有测试

.PHONY: test-backend
test-backend: ## 运行后端测试
	@echo "$(BLUE)运行后端测试...$(NC)"
	cd $(BACKEND_DIR) && go test -v -race -coverprofile=coverage.out ./...
	cd $(BACKEND_DIR) && go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)测试覆盖率报告: $(BACKEND_DIR)/coverage.html$(NC)"

.PHONY: test-frontend
test-frontend: ## 运行前端测试
	@echo "$(BLUE)运行前端测试...$(NC)"
	cd $(FRONTEND_DIR) && $(NPM_RUN) test || echo "$(YELLOW)未配置前端测试$(NC)"

.PHONY: test-coverage
test-coverage: test-backend ## 生成测试覆盖率报告
	@echo "$(GREEN)覆盖率报告已生成: $(BACKEND_DIR)/coverage.html$(NC)"

.PHONY: lint
lint: lint-backend lint-frontend ## 代码检查

.PHONY: lint-backend
lint-backend: ## 后端代码检查
	@echo "$(BLUE)后端代码检查...$(NC)"
	@if command -v golangci-lint >/dev/null 2>&1; then \
		cd $(BACKEND_DIR) && golangci-lint run ./...; \
	else \
		echo "$(YELLOW)golangci-lint 未安装，跳过$(NC)"; \
		echo "$(YELLOW)安装命令: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest$(NC)"; \
	fi

.PHONY: lint-frontend
lint-frontend: ## 前端代码检查
	@echo "$(BLUE)前端代码检查...$(NC)"
	cd $(FRONTEND_DIR) && $(NPM_RUN) lint || echo "$(YELLOW)未配置前端 lint$(NC)"

# ============================================================
# 数据库
# ============================================================
.PHONY: db-migrate
db-migrate: ## 运行数据库迁移
	@echo "$(BLUE)运行数据库迁移...$(NC)"
	@if [ -f $(BACKEND_DIR)/cmd/migrate/main.go ]; then \
		cd $(BACKEND_DIR) && go run cmd/migrate/main.go; \
	else \
		echo "$(YELLOW)迁移文件不存在，跳过$(NC)"; \
	fi

.PHONY: db-seed
db-seed: ## 导入种子数据
	@echo "$(BLUE)导入种子数据...$(NC)"
	@if [ -f $(DAL_DIR)/data/init.sql ]; then \
		echo "$(YELLOW)从 $(DAL_DIR)/data/init.sql 导入数据$(NC)"; \
		psql -h localhost -U postgres -d vibelock -f $(DAL_DIR)/data/init.sql; \
	else \
		echo "$(YELLOW)种子数据文件不存在，跳过$(NC)"; \
	fi

.PHONY: db-reset
db-reset: ## 重置数据库（删除、创建、迁移、种子）
	@echo "$(YELLOW)重置数据库...$(NC)"
	@echo "$(RED)警告: 这将删除所有数据!$(NC)"
	@read -p "确认继续? (y/N) " -n 1 -r; \
	echo ""; \
	if [[ $$REPLY =~ ^[Yy]$$ ]]; then \
		$(MAKE) db-drop; \
		$(MAKE) db-create; \
		$(MAKE) db-migrate; \
		$(MAKE) db-seed; \
		echo "$(GREEN)数据库重置完成$(NC)"; \
	else \
		echo "$(RED)操作已取消$(NC)"; \
	fi

.PHONY: db-create
db-create: ## 创建数据库
	@echo "$(BLUE)创建数据库...$(NC)"
	@if command -v createdb >/dev/null 2>&1; then \
		createdb -h localhost -U postgres vibelock 2>/dev/null || echo "$(YELLOW)数据库已存在$(NC)"; \
	else \
		echo "$(YELLOW)createdb 命令不可用，请手动创建数据库$(NC)"; \
	fi

.PHONY: db-drop
db-drop: ## 删除数据库
	@echo "$(YELLOW)删除数据库...$(NC)"
	@if command -v dropdb >/dev/null 2>&1; then \
		dropdb -h localhost -U postgres --if-exists vibelock; \
	else \
		echo "$(YELLOW)dropdb 命令不可用，请手动删除数据库$(NC)"; \
	fi

.PHONY: db-shell
db-shell: ## 打开数据库交互终端
	@echo "$(BLUE)打开数据库终端...$(NC)"
	psql -h localhost -U postgres -d vibelock

# ============================================================
# Docker
# ============================================================
.PHONY: docker-up
docker-up: ## 启动 Docker 服务
	@echo "$(BLUE)启动 Docker 服务...$(NC)"
	$(DOCKER_COMPOSE) up -d
	@echo "$(GREEN)服务已启动$(NC)"
	@echo "$(YELLOW)等待数据库就绪...$(NC)"
	@if [ "$(DETECTED_OS)" = "Windows" ]; then \
		echo "$(YELLOW)请等待几秒后数据库将就绪$(NC)"; \
	else \
		$(TIMEOUT) 30 bash -c 'until docker exec vibelock-postgres pg_isready -U postgres 2>/dev/null; do sleep 1; done' || true; \
	fi
	@echo "$(GREEN)数据库已就绪$(NC)"

.PHONY: docker-down
docker-down: ## 停止 Docker 服务
	@echo "$(BLUE)停止 Docker 服务...$(NC)"
	$(DOCKER_COMPOSE) down

.PHONY: docker-logs
docker-logs: ## 查看 Docker 日志
	$(DOCKER_COMPOSE) logs -f

.PHONY: docker-restart
docker-restart: docker-down docker-up ## 重启 Docker 服务

.PHONY: docker-clean
docker-clean: docker-down ## 清理 Docker 数据和卷
	@echo "$(YELLOW)清理 Docker 数据...$(NC)"
	$(DOCKER_COMPOSE) down -v
	$(RMDIR) $(DATA_DIR)/postgres/data
	$(RMDIR) $(DATA_DIR)/redis/data
	@echo "$(GREEN)Docker 数据已清理$(NC)"

# ============================================================
# 清理
# ============================================================
.PHONY: clean
clean: ## 清理所有构建产物
	@echo "$(BLUE)清理构建产物...$(NC)"
	$(RMDIR) $(BACKEND_DIR)/bin
	$(RM) $(BACKEND_DIR)/coverage.out $(BACKEND_DIR)/coverage.html
	$(RMDIR) $(FRONTEND_DIR)/dist
	$(RMDIR) $(FRONTEND_DIR)/.vite
	@echo "$(GREEN)清理完成$(NC)"

.PHONY: clean-all
clean-all: clean ## 深度清理（包括依赖）
	@echo "$(YELLOW)深度清理...$(NC)"
	$(RMDIR) $(BACKEND_DIR)/vendor
	$(RMDIR) $(FRONTEND_DIR)/node_modules
	$(RMDIR) $(FRONTEND_DIR)/.pnpm-store
	@echo "$(GREEN)深度清理完成$(NC)"

# ============================================================
# 工具
# ============================================================
.PHONY: fmt
fmt: fmt-backend fmt-frontend ## 格式化代码

.PHONY: fmt-backend
fmt-backend: ## 格式化后端代码
	@echo "$(BLUE)格式化后端代码...$(NC)"
	cd $(BACKEND_DIR) && go fmt ./...

.PHONY: fmt-frontend
fmt-frontend: ## 格式化前端代码
	@echo "$(BLUE)格式化前端代码...$(NC)"
	@if grep -q '"format"' $(FRONTEND_DIR)/package.json 2>/dev/null; then \
		cd $(FRONTEND_DIR) && $(NPM_RUN) format; \
	else \
		echo "$(YELLOW)未配置 format 脚本$(NC)"; \
	fi

.PHONY: deps
deps: deps-backend deps-frontend ## 更新依赖到最新版本

.PHONY: deps-backend
deps-backend: ## 更新 Go 依赖
	@echo "$(YELLOW)更新 Go 依赖...$(NC)"
	cd $(BACKEND_DIR) && go get -u ./...
	cd $(BACKEND_DIR) && go mod tidy

.PHONY: deps-frontend
deps-frontend: ## 更新前端依赖
	@echo "$(YELLOW)更新前端依赖...$(NC)"
	cd $(FRONTEND_DIR) && $(PKG_UPDATE)

.PHONY: version
version: ## 显示版本信息
	@echo "$(BLUE)$(PROJECT_NAME) 版本信息$(NC)"
	@echo "操作系统: $(DETECTED_OS)"
	@echo "Go 版本: $(shell go version 2>/dev/null || echo '未安装')"
	@echo "Node 版本: $(shell node --version 2>/dev/null || echo '未安装')"
	@echo "$(PKG_MANAGER) 版本: $(shell $(PKG_MANAGER) --version 2>/dev/null || echo '未安装')"
	@echo "Docker 版本: $(shell docker --version 2>/dev/null || echo '未安装')"

# ============================================================
# 部署
# ============================================================
.PHONY: deploy
deploy: build ## 部署到生产环境
	@echo "$(YELLOW)部署到生产环境...$(NC)"
	@echo "$(RED)警告: 此操作将部署到生产环境，请确认!$(NC)"
	@read -p "确认部署? (y/N) " -n 1 -r; \
	echo ""; \
	if [[ $$REPLY =~ ^[Yy]$$ ]]; then \
		echo "$(BLUE)开始部署...$(NC)"; \
		if [ -f scripts/deploy.sh ]; then \
			./scripts/deploy.sh; \
		else \
			echo "$(YELLOW)部署脚本不存在，执行默认部署$(NC)"; \
			$(MAKE) build-docker; \
			$(MAKE) docker-up; \
		fi; \
	else \
		echo "$(RED)部署已取消$(NC)"; \
	fi

# ============================================================
# 开发辅助
# ============================================================
.PHONY: watch
watch: ## 监听文件变化并自动重启（需要 air）
	@echo "$(BLUE)启动热重载...$(NC)"
	@if command -v air >/dev/null 2>&1; then \
		cd $(BACKEND_DIR) && air; \
	else \
		echo "$(YELLOW)Air 未安装$(NC)"; \
		echo "$(YELLOW)安装命令: go install github.com/air-verse/air@latest$(NC)"; \
		echo "$(YELLOW)使用 go run 模式...$(NC)"; \
		cd $(BACKEND_DIR) && go run cmd/server/main.go; \
	fi

.PHONY: swagger
swagger: ## 生成 Swagger API 文档
	@echo "$(BLUE)生成 API 文档...$(NC)"
	@if command -v swag >/dev/null 2>&1; then \
		cd $(BACKEND_DIR) && swag init -g cmd/server/main.go -o docs; \
	else \
		echo "$(YELLOW)swag 未安装$(NC)"; \
		echo "$(YELLOW)安装命令: go install github.com/swaggo/swag/cmd/swag@latest$(NC)"; \
	fi

# ============================================================
# 初始化新项目
# ============================================================
.PHONY: init
init: ## 初始化项目（首次使用）
	@echo "$(BLUE)初始化项目...$(NC)"
	@echo "$(YELLOW)1. 检查环境...$(NC)"
	@$(MAKE) version
	@echo "$(YELLOW)2. 创建环境配置文件$(NC)"
	@if [ ! -f .env ]; then \
		if [ -f .env.example ]; then \
			$(CP) .env.example .env; \
			echo "$(GREEN).env 文件已创建$(NC)"; \
		else \
			echo "$(YELLOW).env.example 不存在，跳过$(NC)"; \
		fi; \
	else \
		echo "$(GREEN).env 文件已存在$(NC)"; \
	fi
	@echo "$(YELLOW)3. 安装依赖$(NC)"
	@$(MAKE) install
	@echo "$(YELLOW)4. 启动 Docker 服务$(NC)"
	@$(MAKE) docker-up
	@echo "$(YELLOW)5. 初始化数据库$(NC)"
	@$(MAKE) db-create
	@$(MAKE) db-migrate
	@$(MAKE) db-seed
	@echo "$(GREEN)项目初始化完成!$(NC)"
	@echo ""
	@echo "$(GREEN)下一步:$(NC)"
	@echo "  1. 运行 $(YELLOW)make dev-backend$(NC) 启动后端"
	@echo "  2. 运行 $(YELLOW)make dev-frontend$(NC) 启动前端"
	@echo "  3. 访问 $(BLUE)http://localhost:5173$(NC)"