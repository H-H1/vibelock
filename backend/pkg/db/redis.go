// Redis 连接初始化
// 生产环境（docker）通过环境变量 REDIS_HOST=redis 指向 vibelock 网络下的 redis 容器；
// 本地开发默认 127.0.0.1（走宿主机端口映射）
package db

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/vibelock/vibelock-backend/pkg/config"
)

// InitRedis 建立 Redis 连接并 Ping 验证
func InitRedis(cfg *config.Config) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port),
		Password:     cfg.Redis.Password,
		DB:           cfg.Redis.DB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("ping redis %s:%s failed: %w", cfg.Redis.Host, cfg.Redis.Port, err)
	}
	return rdb, nil
}
