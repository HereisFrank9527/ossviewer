# OSSViewer 架构设计

本文档详细说明了 OSSViewer 项目的架构设计和技术实现。

## 架构概览

OSSViewer 采用分层架构设计，使用 Wails 框架将 Go 后端和 Web 前端无缝集成。

```
┌─────────────────┐
│   前端 (HTML/CSS/JS)   │  ← 用户界面层
├─────────────────┤
│   Wails 运行时绑定    │  ← 通信层
├─────────────────┤
│   应用逻辑层          │  ← 业务逻辑层
│  (internal/app)      │
├─────────────────┤
│   存储抽象层          │  ← 接口层
│ (internal/storage)    │
├─────────────────┤
│   基础设施层          │  ← 支持层
│  (config/logger)      │
├─────────────────┤
│   阿里云OSS SDK      │  ← 第三方集成
└─────────────────┘
```

## 核心组件

### 1. 前端层 (frontend/)

**技术栈**: HTML5 + CSS3 + Vanilla JavaScript

**主要文件**:
- `index.html`: 主页面结构
- `main.css`: 样式表
- `main.js`: 前端逻辑

**设计原则**:
- 响应式设计，支持不同屏幕尺寸
- 组件化布局，易于维护
- 异步通信，与后端无阻塞交互
- 进度反馈，用户体验友好

### 2. 应用逻辑层 (internal/app/)

**主要职责**:
- Wails 应用生命周期管理
- 前后端通信桥梁
- 业务逻辑处理
- 错误处理和日志记录

**核心结构体**:
```go
type App struct {
    ctx           context.Context
    configMgr     *config.ConfigManager
    aliyunStorage *aliyun.AliyunStorage
    logger        *logger.Logger
}
```

**主要方法**:
- `startup()`: 应用启动初始化
- `shutdown()`: 应用关闭清理
- `LoadConfig()`: 加载配置
- `ListObjects()`: 列出对象
- `UploadFile()`: 上传文件
- `DownloadFile()`: 下载文件
- `TestConnection()`: 测试连接

### 3. 存储抽象层 (internal/storage/)

#### 3.1 接口设计 (interface.go)

**核心接口**:
```go
type ObjectStorage interface {
    SetCredentials(accessKey, secretKey, endpoint string) error
    Upload(ctx context.Context, bucketName, objectKey, filePath string) (progress chan int, error)
    Download(ctx context.Context, bucketName, objectKey, savePath string) (progress chan int, error)
    Delete(ctx context.Context, bucketName, objectKey string) error
    ListObjects(ctx context.Context, bucketName, prefix string) ([]ObjectInfo, error)
    GetObjectInfo(ctx context.Context, bucketName, objectKey string) (*ObjectInfo, error)
    GetObjectReader(ctx context.Context, bucketName, objectKey string) (io.ReadCloser, error)
    BatchDelete(ctx context.Context, bucketName string, keys []string) error
    CreateBucket(ctx context.Context, bucketName string) error
    BucketExists(ctx context.Context, bucketName string) (bool, error)
}
```

**设计优势**:
- 统一的接口抽象，支持多种存储提供商
- 支持异步进度反馈
- 上下文支持，便于取消操作
- 批量操作支持

#### 3.2 阿里云实现 (aliyun/)

**核心结构体**:
```go
type AliyunStorage struct {
    client     *oss.Client
    bucket     *oss.Bucket
    logger     *logger.Logger
    config     *Config
}
```

**技术特点**:
- 集成官方阿里云 OSS SDK
- 支持进度跟踪
- 完善的错误处理
- 日志记录

### 4. 配置管理层 (internal/config/)

**设计理念**: 支持环境变量、配置文件双重配置方式

**核心功能**:
- JSON 配置文件管理
- 环境变量支持
- 多配置文件档案支持
- 配置验证和默认值

**配置结构**:
```go
type Config struct {
    Aliyun AliyunConfig `json:"aliyun"`
    App    AppConfig    `json:"app"`
    Logger LoggerConfig `json:"logger"`
}
```

**配置档案功能**:
- 支持多个阿里云账户
- 默认档案设置
- 档案切换
- 档案管理 (增删改查)

### 5. 日志系统 (internal/logger/)

**基于 Uber Zap 的高性能日志库**

**核心功能**:
- 多级别日志 (Debug, Info, Warn, Error, Fatal)
- 结构化日志输出
- 文件和控制台双重输出
- 动态配置调整

**日志格式**:
```json
{
  "timestamp": "2024-01-17T06:07:00Z",
  "level": "INFO",
  "logger": "app",
  "message": "Application started",
  "caller": "app.go:45",
  "function": "startup"
}
```

## 数据流设计

### 1. 应用启动流程

```
启动 → 初始化配置管理器 → 加载配置 → 初始化日志系统 → 
初始化存储连接 → 启动 Wails 服务 → 等待用户交互
```

### 2. 典型操作流程

#### 2.1 列出对象流程

```
用户点击刷新 → 前端调用 backend.ListObjects() → 
App.ListObjects() → AliyunStorage.ListObjects() → 
阿里云 OSS API → 转换为 ObjectInfo → 
返回给前端 → 更新 UI
```

#### 2.2 文件上传流程

```
用户选择文件 → 前端显示上传界面 → backend.UploadFile() → 
AliyunStorage.Upload() → 阿里云 OSS API → 
进度更新 → 完成通知 → 刷新对象列表
```

#### 2.3 配置切换流程

```
用户选择档案 → backend.SwitchProfile() → 
配置管理器切换档案 → 重新初始化存储连接 → 
测试连接 → 更新前端显示
```

## 安全设计

### 1. 认证信息管理

- **本地存储**: 配置文件加密存储（可扩展）
- **环境变量**: 避免在代码中硬编码
- **内存管理**: 使用后及时清理敏感信息

### 2. 网络安全

- **HTTPS**: 所有 OSS 操作使用 HTTPS
- **临时凭证**: 支持 STS 临时访问凭证
- **签名 URL**: 文件预览使用签名 URL（待实现）

### 3. 文件安全

- **路径验证**: 防止路径遍历攻击
- **文件类型检查**: 验证上传文件类型
- **大小限制**: 限制单文件大小（可配置）

## 性能优化

### 1. 并发处理

- **异步操作**: 文件上传下载支持并发
- **进度回调**: 实时进度反馈，不阻塞 UI
- **批量操作**: 支持批量删除等操作

### 2. 内存优化

- **流式处理**: 大文件使用流式上传下载
- **资源清理**: 及时释放资源连接
- **缓存机制**: 对象列表缓存（可扩展）

### 3. 用户体验

- **响应式 UI**: 操作即时反馈
- **加载状态**: 明确的加载指示
- **错误处理**: 友好的错误提示

## 扩展性设计

### 1. 多存储提供商支持

- **接口抽象**: 统一的 ObjectStorage 接口
- **插件化**: 易于添加新的存储提供商
- **配置驱动**: 通过配置选择存储类型

### 2. 功能扩展点

- **预览器**: 可扩展的文件预览功能
- **过滤器**: 高级搜索和过滤功能
- **同步**: 与本地文件系统同步（待实现）

### 3. 主题和本地化

- **CSS 变量**: 支持主题切换
- **国际化**: 多语言支持框架
- **自定义**: 用户自定义界面（可扩展）

## 错误处理

### 1. 分层错误处理

- **存储层**: SDK 错误转换为统一错误
- **应用层**: 业务逻辑错误处理
- **表现层**: 用户友好的错误展示

### 2. 错误分类

- **网络错误**: 连接超时、网络不可达
- **认证错误**: AccessKey 错误、权限不足
- **业务错误**: 文件不存在、存储空间不足
- **系统错误**: 内存不足、磁盘空间不足

### 3. 错误恢复

- **重试机制**: 网络错误自动重试
- **降级策略**: 部分功能失败不影响其他功能
- **状态恢复**: 应用异常恢复状态

## 未来扩展

### 1. 功能增强

- **文件夹同步**: 与本地文件夹双向同步
- **版本管理**: OSS 对象版本管理
- **权限管理**: 更细粒度的权限控制

### 2. 平台扩展

- **移动端**: 响应式设计支持移动设备
- **Web 版本**: 支持纯 Web 部署
- **CLI 工具**: 命令行工具支持

### 3. 集成扩展

- **IDE 插件**: VSCode、IntelliJ 插件
- **自动化**: CI/CD 集成
- **监控**: 性能监控和告警

## 总结

OSSViewer 的架构设计遵循以下原则：

1. **模块化**: 清晰的模块划分，低耦合高内聚
2. **可扩展**: 易于添加新功能和新存储提供商
3. **易维护**: 清晰的代码结构，完善的文档
4. **用户体验**: 响应式设计，友好的交互
5. **安全性**: 多层次的安全防护机制
6. **性能**: 并发处理，优化资源使用

该架构为项目的长期发展奠定了坚实的基础。