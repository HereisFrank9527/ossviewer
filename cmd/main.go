package main

import (
	"context"
	"fmt"
	"os"

	"github.com/ossviewer/ossviewer/internal/config"
	"github.com/ossviewer/ossviewer/internal/logger"
	"github.com/ossviewer/ossviewer/internal/storage/aliyun"
)

func main() {
	// 初始化配置
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	log, err := logger.New(cfg.LogLevel)
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	log.Info("Starting ossviewer application")

	// 初始化阿里云存储
	storage := aliyun.New()
	if err := storage.SetCredentials(cfg.AccessKey, cfg.SecretKey, cfg.Endpoint); err != nil {
		log.Error("Failed to set Aliyun credentials", err)
		os.Exit(1)
	}

	// TODO: 添加实际的业务逻辑
	log.Info("Application started successfully")

	// 示例：测试上下文
	ctx := context.Background()
	_ = ctx
}