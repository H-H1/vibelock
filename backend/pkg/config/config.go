// Package config - 配置管理（熊黎）
// 负责：读取 config.yaml 配置文件，提供全局配置访问
// 提供：Config 结构体 + Load() 初始化函数
// 被依赖：所有模块
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"gopkg.in/yaml.v3"
)

// Config 全局配置
type Config struct {
	Server struct {
		Port string `yaml:"port"`
		Mode string `yaml:"mode"`
	} `yaml:"server"`
	Database struct {
		Driver   string `yaml:"driver"`
		Host     string `yaml:"host"`
		Port     string `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Name     string `yaml:"name"`
	} `yaml:"database"`
	Redis struct {
		Host     string `yaml:"host"`
		Port     string `yaml:"port"`
		Password string `yaml:"password"`
		DB       int    `yaml:"db"`
	} `yaml:"redis"`
	JWT struct {
		Secret      string `yaml:"secret"`
		ExpireHours int    `yaml:"expire_hours"`
	} `yaml:"jwt"`
	Email struct {
		Type     string `yaml:"type"`
		Address  string `yaml:"address"`
		AuthCode string `yaml:"auth_code"`
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
	} `yaml:"email"`
}

var globalConfig *Config

// envPattern 匹配 ${VAR:-default} 形式的占位符
var envPattern = regexp.MustCompile(`\$\{([A-Z0-9_]+)(?::-([^}]*))?\}`)

// Load 加载配置文件，支持 ${ENV:-default} 环境变量占位符
// 查找顺序：./config/config.yaml -> ../config/config.yaml -> ../../config/config.yaml
// 如果存在 config.local.yaml（gitignore），会合并覆盖 config.yaml 中的同名配置
func Load() (*Config, error) {
	if globalConfig != nil {
		return globalConfig, nil
	}

	paths := []string{
		filepath.Join("config", "config.yaml"),
		filepath.Join("..", "config", "config.yaml"),
		filepath.Join("..", "..", "config", "config.yaml"),
	}

	var raw []byte
	var err error
	for _, p := range paths {
		raw, err = os.ReadFile(p)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("config.yaml not found: %w", err)
	}

	// 环境变量占位符替换：${VAR:-default}
	expanded := envPattern.ReplaceAllStringFunc(string(raw), func(m string) string {
		sub := envPattern.FindStringSubmatch(m)
		if v := os.Getenv(sub[1]); v != "" {
			return v
		}
		return sub[2]
	})

	cfg := &Config{}
	if err := yaml.Unmarshal([]byte(expanded), cfg); err != nil {
		return nil, fmt.Errorf("parse config.yaml: %w", err)
	}

	// 加载本地配置覆盖（gitignore，仅本地开发使用）
	localPaths := []string{
		filepath.Join("config", "config.local.yaml"),
		filepath.Join("..", "config", "config.local.yaml"),
		filepath.Join("..", "..", "config", "config.local.yaml"),
	}
	for _, p := range localPaths {
		localRaw, localErr := os.ReadFile(p)
		if localErr == nil {
			localExpanded := envPattern.ReplaceAllStringFunc(string(localRaw), func(m string) string {
				sub := envPattern.FindStringSubmatch(m)
				if v := os.Getenv(sub[1]); v != "" {
					return v
				}
				return sub[2]
			})
			if err := yaml.Unmarshal([]byte(localExpanded), cfg); err != nil {
				fmt.Printf("[CONFIG] warn: parse config.local.yaml failed: %v\n", err)
			} else {
				fmt.Printf("[CONFIG] loaded local override: %s\n", p)
			}
			break
		}
	}

	globalConfig = cfg
	return cfg, nil
}

// Get 获取全局配置（需先调用 Load）
func Get() *Config {
	return globalConfig
}
