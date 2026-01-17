# OSSViewer

OSSViewer 是一个多对象存储服务管理工具，支持在不同云平台（如阿里云、腾讯云、AWS等）之间管理和查看对象存储资源。

## 项目特性

- 🚀 支持多对象存储提供商
- 🔐 安全的凭证管理
- 📁 文件上传、下载、删除和列表操作
- 🎯 高性能的日志系统
- ⚙️ 灵活的配置管理
- 🖥️ 跨平台支持（后续将添加GUI界面）

## 技术栈

- **编程语言**: Go 1.21+
- **日志库**: Zap (高性能结构化日志)
- **UI框架**: Fyne (跨平台GUI框架)
- **云存储SDK**: 
  - 阿里云 OSS SDK
  - 其他云提供商SDK (计划中)

## 项目结构

```
ossviewer/
├── cmd/
│   └── main.go              # 应用程序入口
├── internal/
│   ├── config/              # 配置管理
│   │   └── config.go
│   ├── logger/              # 日志系统
│   │   └── logger.go
│   └── storage/             # 存储接口和实现
│       ├── interface.go     # 存储接口定义
│       └── aliyun/          # 阿里云实现
│           └── aliyun.go
├── go.mod
├── go.sum
├── README.md
└── ARCHITECTURE.md
```

## 快速开始

### 前置要求

- Go 1.21 或更高版本
- 有效的阿里云 OSS 凭证

### 安装步骤

1. 克隆项目到本地：
```bash
git clone https://github.com/ossviewer/ossviewer.git
cd ossviewer
```

2. 安装依赖：
```bash
go mod download
```

3. 设置环境变量（或创建配置文件）：
```bash
export ALIYUN_ACCESS_KEY="your-access-key"
export ALIYUN_SECRET_KEY="your-secret-key"
export ALIYUN_ENDPOINT="oss-cn-hangzhou.aliyuncs.com"
export ALIYUN_BUCKET_NAME="your-bucket-name"
export LOG_LEVEL="info"
```

4. 编译并运行：
```bash
go build -o ossviewer cmd/main.go
./ossviewer
```

### 开发模式运行

```bash
go run cmd/main.go
```

## 配置说明

项目支持通过以下方式配置：

1. **环境变量**：
   - `ALIYUN_ACCESS_KEY`: 阿里云访问密钥
   - `ALIYUN_SECRET_KEY`: 阿里云密钥
   - `ALIYUN_ENDPOINT`: OSS 服务端点
   - `ALIYUN_BUCKET_NAME`: 存储桶名称
   - `LOG_LEVEL`: 日志级别 (debug, info, warn, error)
   - `APP_ENV`: 应用环境 (development, production)

2. **配置文件**：（后续版本支持）

## API 使用示例

```go
package main

import (
    "context"
    "github.com/ossviewer/ossviewer/internal/config"
    "github.com/ossviewer/ossviewer/internal/logger"
    "github.com/ossviewer/ossviewer/internal/storage/aliyun"
)

func main() {
    // 加载配置
    cfg, err := config.Load()
    if err != nil {
        panic(err)
    }

    // 初始化日志
    log, err := logger.New(cfg.LogLevel)
    if err != nil {
        panic(err)
    }

    // 初始化存储
    storage := aliyun.New()
    err = storage.SetCredentials(cfg.AccessKey, cfg.SecretKey, cfg.Endpoint)
    if err != nil {
        log.Error("Failed to initialize storage", err)
        return
    }

    // 使用存储接口
    ctx := context.Background()
    
    // 上传文件
    err = storage.Upload(ctx, cfg.BucketName, "test.txt", "/path/to/local/file.txt")
    if err != nil {
        log.Error("Upload failed", err)
    }

    // 列出对象
    objects, err := storage.ListObjects(ctx, cfg.BucketName, "")
    if err != nil {
        log.Error("List objects failed", err)
    }

    for _, obj := range objects {
        log.Info("Object found", 
            zap.String("key", obj.Key),
            zap.Int64("size", obj.Size))
    }
}
```

## 支持的存储操作

### 通用操作（ObjectStorage 接口）

- `SetCredentials`: 设置访问凭证
- `Upload`: 上传文件
- `Download`: 下载文件
- `Delete`: 删除文件
- `ListObjects`: 列出对象
- `GetObjectInfo`: 获取对象信息
- `GetObjectReader`: 获取对象读取流

## 开发指南

### 添加新的存储提供商

1. 在 `internal/storage/` 目录下创建新的子目录（如 `tencent/`）
2. 实现 `ObjectStorage` 接口
3. 在应用初始化时选择对应的存储实现

### 日志使用

```go
// 记录调试信息
log.Debug("Processing request", zap.String("request_id", "123"))

// 记录错误
log.Error("Operation failed", zap.Error(err))

// 带字段的记录
log.Info("File uploaded", 
    zap.String("filename", "test.txt"),
    zap.Int64("size", 1024))
```

## 故障排除

### 常见问题

1. **凭证错误**：
   - 检查 AccessKey 和 SecretKey 是否正确
   - 确认密钥有足够的权限

2. **网络问题**：
   - 检查 Endpoint 是否正确
   - 确认网络连接正常

3. **权限问题**：
   - 确认存储桶策略允许相应操作
   - 检查 RAM 权限配置

### 调试模式

设置环境变量启用调试日志：
```bash
export LOG_LEVEL=debug
```

## 贡献指南

欢迎提交 Issue 和 Pull Request！

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add some amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 开启 Pull Request

## 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件

## 联系方式

- 项目地址: [https://github.com/ossviewer/ossviewer](https://github.com/ossviewer/ossviewer)
- 问题反馈: [Issues](https://github.com/ossviewer/ossviewer/issues)