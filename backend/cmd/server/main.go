package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vibelock/vibelock-backend/internal/auth"
	"github.com/vibelock/vibelock-backend/internal/middleware"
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

	// 3. 自动迁移表结构（等价于 migrations/001_create_auth_tables.sql）
	if err := gormDB.AutoMigrate(
		&user.User{},
		&user.Profile{},
		&user.OAuth{},
		&user.LoginLog{},
		&user.VerificationCode{},
	); err != nil {
		log.Fatalf("AutoMigrate failed: %v", err)
	}
	log.Println("Database migrated")

	// 4. 初始化模块
	mailer := email.NewSender(cfg.Email.Host, cfg.Email.Port, cfg.Email.Address, cfg.Email.AuthCode)
	authSvc := auth.NewService(gormDB, rdb, cfg.JWT.Secret, cfg.JWT.ExpireHours, mailer, cfg.Server.Mode == "debug")
	authHandler := auth.NewHandler(authSvc)
	jwtMiddleware := middleware.JWTAuth(authSvc)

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
	}

	port := ":" + cfg.Server.Port
	fmt.Printf("VibeLock Backend starting on %s\n", port)
	if err := r.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
