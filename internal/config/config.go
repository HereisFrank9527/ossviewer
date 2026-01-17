package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config 包含应用程序的所有配置
type Config struct {
	// 阿里云 OSS 配置
	AccessKey  string
	SecretKey  string
	Endpoint   string
	BucketName string

	// 日志配置
	LogLevel string // debug, info, warn, error

	// 应用配置
	AppName    string
	AppVersion string
}

// Load 从环境变量加载配置
func Load() (*Config, error) {
	cfg := &Config{
		// 默认值
		LogLevel:   "info",
		AppName:    "ossviewer",
		AppVersion: "1.0.0",
	}

	// 从环境变量加载配置
	if err := cfg.loadFromEnv(); err != nil {
		return nil, fmt.Errorf("failed to load configuration from environment: %w", err)
	}

	// 验证必要配置
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}

// loadFromEnv 从环境变量加载配置
func (c *Config) loadFromEnv() error {
	// 阿里云 OSS 配置
	if v := os.Getenv("ALIYUN_ACCESS_KEY"); v != "" {
		c.AccessKey = v
	}

	if v := os.Getenv("ALIYUN_SECRET_KEY"); v != "" {
		c.SecretKey = v
	}

	if v := os.Getenv("ALIYUN_ENDPOINT"); v != "" {
		c.Endpoint = v
	}

	if v := os.Getenv("ALIYUN_BUCKET_NAME"); v != "" {
		c.BucketName = v
	}

	// 日志配置
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		c.LogLevel = v
	}

	// 应用配置
	if v := os.Getenv("APP_NAME"); v != "" {
		c.AppName = v
	}

	if v := os.Getenv("APP_VERSION"); v != "" {
		c.AppVersion = v
	}

	return nil
}

// validate 验证配置的有效性
func (c *Config) validate() error {
	if c.AccessKey == "" {
		return fmt.Errorf("ALIYUN_ACCESS_KEY is required")
	}

	if c.SecretKey == "" {
		return fmt.Errorf("ALIYUN_SECRET_KEY is required")
	}

	if c.Endpoint == "" {
		return fmt.Errorf("ALIYUN_ENDPOINT is required")
	}

	if c.BucketName == "" {
		return fmt.Errorf("ALIYUN_BUCKET_NAME is required")
	}

	// 验证日志级别
	validLogLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}

	if !validLogLevels[c.LogLevel] {
		return fmt.Errorf("invalid log level: %s (must be debug, info, warn, or error)", c.LogLevel)
	}

	return nil
}

// IsDebug 检查是否启用调试模式
func (c *Config) IsDebug() bool {
	return c.LogLevel == "debug"
}

// IsDevelopment 检查是否为开发环境
func (c *Config) IsDevelopment() bool {
	// 可以根据环境变量或其他方式判断
	env := os.Getenv("APP_ENV")
	return env == "development" || env == "dev"
}

// IsProduction 检查是否为生产环境
func (c *Config) IsProduction() bool {
	env := os.Getenv("APP_ENV")
	return env == "production" || env == "prod"
}

// GetIntEnv 从环境变量获取整数值
func GetIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// GetBoolEnv 从环境变量获取布尔值
func GetBoolEnv(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}