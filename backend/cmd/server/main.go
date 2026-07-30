package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vibelock/vibelock-backend/internal/admin"
	"github.com/vibelock/vibelock-backend/internal/auth"
	"github.com/vibelock/vibelock-backend/internal/merchant"
	"github.com/vibelock/vibelock-backend/internal/middleware"
	"github.com/vibelock/vibelock-backend/internal/order"
	"github.com/vibelock/vibelock-backend/internal/payment"
	"github.com/vibelock/vibelock-backend/internal/product"
	"github.com/vibelock/vibelock-backend/internal/user"
	"github.com/vibelock/vibelock-backend/pkg/config"
	"github.com/vibelock/vibelock-backend/pkg/db"
	"github.com/vibelock/vibelock-backend/pkg/email"
)

func main() {
	// 1. 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Load config failed: %v", err)
	}
	gin.SetMode(cfg.Server.Mode)

	// 2. 连接数据库
	gormDB, err := db.Init(cfg)
	if err != nil {
		log.Fatalf("Init database failed: %v", err)
	}

	// 2.1 连接 Redis（prod 环境经环境变量指向 vibelock 网络下的 redis 容器）
	rdb, err := db.InitRedis(cfg)
	if err != nil {
		log.Fatalf("Init redis failed: %v", err)
	}
	defer rdb.Close()
	log.Printf("Redis connected: %s:%s", cfg.Redis.Host, cfg.Redis.Port)

	// 3. 自动迁移表结构（等价于 migrations/001 + 002 + 003 + 004）
	if err := gormDB.AutoMigrate(
		&user.User{},
		&user.Profile{},
		&user.OAuth{},
		&user.LoginLog{},
		&user.VerificationCode{},
		&product.Product{},
		&product.ProductPackage{},
		&product.ReviewLog{},
		&order.Order{},
		&payment.Payment{},
		&merchant.Merchant{},
		&merchant.Subscription{},
		&merchant.Plan{},
	); err != nil {
		log.Fatalf("AutoMigrate failed: %v", err)
	}
	log.Println("Database migrated")

	// 4. 初始化模块
	mailer := email.NewSender(cfg.Email.Host, cfg.Email.Port, cfg.Email.Address, cfg.Email.AuthCode)
	authSvc := auth.NewService(gormDB, rdb, cfg.JWT.Secret, cfg.JWT.ExpireHours, mailer, cfg.Server.Mode == "debug")
	authHandler := auth.NewHandler(authSvc)
	jwtMiddleware := middleware.JWTAuth(authSvc)

	// 商品 → 订单 → 支付（依赖链：order 依赖 product + payment）
	productSvc := product.NewService(gormDB)
	paymentSvc := payment.NewService(gormDB)
	orderSvc := order.NewService(gormDB, productSvc, paymentSvc)

	// 商家入驻服务（product handler 发布商品前需校验商家身份）
	merchantSvc := merchant.NewService(gormDB)
	// 初始化 4 档套餐数据（幂等，已存在则跳过）
	if err := merchantSvc.SeedPlans(); err != nil {
		log.Printf("Seed merchant plans failed: %v", err)
	}

	productHandler := product.NewHandler(productSvc, merchantSvc)
	orderHandler := order.NewHandler(orderSvc)
	paymentHandler := payment.NewHandler(paymentSvc)
	merchantHandler := merchant.NewHandler(merchantSvc)
	adminSvc := admin.NewService(gormDB)
	adminHandler := admin.NewHandler(adminSvc)

	r := gin.Default()

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API v1 route group
	v1 := r.Group("/api/v1")
	{
		v1.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "vibelock api v1"})
		})

		authHandler.RegisterRoutes(v1, jwtMiddleware)
		productHandler.RegisterRoutes(v1, jwtMiddleware)
		orderHandler.RegisterRoutes(v1, jwtMiddleware)
		paymentHandler.RegisterRoutes(v1, jwtMiddleware)
		merchantHandler.RegisterRoutes(v1, jwtMiddleware)
		adminHandler.RegisterRoutes(v1, middleware.AdminAuth(authSvc))
	}

	port := ":" + cfg.Server.Port
	fmt.Printf("VibeLock Backend starting on %s\n", port)
	if err := r.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
