# OSSViewer - 阿里云OSS管理工具

一个基于 Wails 框架开发的桌面应用，用于管理和操作阿里云OSS对象存储服务。

![OSSViewer](https://img.shields.io/badge/version-1.0.0-blue.svg)
![Go](https://img.shields.io/badge/Go-1.22-blue.svg)
![Wails](https://img.shields.io/badge/Wails-v2-green.svg)
![License](https://img.shields.io/badge/license-MIT-green.svg)

## 功能特性

- 🗂️ **对象管理**: 浏览、上传、下载、删除OSS对象
- 📁 **批量操作**: 支持批量下载和删除多个对象
- 👤 **多账户支持**: 支持配置多个阿里云账户快速切换
- 📊 **进度显示**: 实时显示上传/下载进度
- 🖥️ **跨平台**: 支持 Windows、macOS、Linux
- ⚙️ **配置管理**: 灵活的配置系统和环境变量支持
- 📝 **日志系统**: 完整的日志记录和错误追踪

## 技术栈

- **前端**: HTML5 + CSS3 + JavaScript (Vanilla)
- **后端**: Go 1.22+
- **框架**: Wails v2
- **阿里云SDK**: 阿里云OSS Go SDK
- **日志**: Uber Zap
- **配置**: JSON配置文件 + 环境变量

## 快速开始

### 系统要求

- Go 1.22+
- Node.js 16+ (用于前端开发)
- Wails CLI

### 安装 Wails CLI

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

### 克隆项目

```bash
git clone https://github.com/your-org/ossviewer.git
cd ossviewer
```

### 安装依赖

```bash
go mod tidy
```

### 开发模式

```bash
# 启动开发服务器（支持热重载）
wails dev

# 或者手动启动
go build -o bin/ossviewer .
./bin/ossviewer
```

### 构建生产版本

```bash
# 构建所有平台
wails build

# 构建特定平台
wails build -platform windows/amd64
wails build -platform darwin/amd64
wails build -platform linux/amd64
```

## 配置说明

### 环境变量配置

你可以通过环境变量配置应用：

```bash
# 阿里云OSS配置
export ALIYUN_ACCESS_KEY_ID="your-access-key-id"
export ALIYUN_ACCESS_KEY_SECRET="your-access-key-secret"
export ALIYUN_OSS_ENDPOINT="https://oss-cn-hangzhou.aliyuncs.com"
export ALIYUN_OSS_BUCKET="your-bucket-name"

# 应用配置
export OSSVIEWER_WINDOW_WIDTH=1200
export OSSVIEWER_WINDOW_HEIGHT=800
export OSSVIEWER_LANGUAGE="zh-CN"
export OSSVIEWER_THEME="light"

# 日志配置
export OSSVIEWER_LOG_LEVEL="info"
export OSSVIEWER_LOG_FILE="logs/ossviewer.log"
```

### 配置文件

应用启动后会在用户配置目录下创建 `config.json` 文件：

**Linux/macOS**: `~/.config/ossviewer/config.json`  
**Windows**: `%APPDATA%\ossviewer\config.json`

```json
{
  "aliyun": {
    "access_key_id": "",
    "access_key_secret": "",
    "endpoint": "https://oss-cn-hangzhou.aliyuncs.com",
    "bucket_name": "",
    "region": "cn-hangzhou",
    "profiles": []
  },
  "app": {
    "name": "OSSViewer",
    "version": "1.0.0",
    "window_width": 1200,
    "window_height": 800,
    "language": "zh-CN",
    "theme": "light"
  },
  "logger": {
    "level": "info",
    "format": "json",
    "output_file": "logs/ossviewer.log",
    "enable_console": true
  }
}
```

## 使用指南

### 1. 配置阿里云OSS

1. 打开应用，进入"设置"页面
2. 输入你的阿里云OSS配置信息：
   - AccessKey ID
   - AccessKey Secret
   - Endpoint (如: https://oss-cn-hangzhou.aliyuncs.com)
   - Bucket Name
3. 点击"测试连接"验证配置
4. 保存配置

### 2. 管理多个账户

1. 在侧边栏点击"添加"按钮
2. 填写新账户的配置信息
3. 保存后可以在下拉菜单中切换账户
4. 支持设置默认账户

### 3. 对象管理

- **浏览对象**: 在对象列表中查看所有文件
- **导航文件夹**: 点击文件夹名称进入子目录
- **过滤对象**: 使用前缀过滤功能
- **上传文件**: 拖拽或点击选择文件上传
- **下载文件**: 点击下载按钮或批量下载
- **删除对象**: 选择对象并删除

### 4. 批量操作

1. 勾选需要操作的对象
2. 底部会出现批量操作栏
3. 选择"批量下载"或"批量删除"
4. 确认操作

## 项目结构

```
ossviewer/
├── frontend/              # 前端文件
│   ├── index.html        # 主页面
│   ├── main.css          # 样式表
│   └── main.js           # JavaScript逻辑
├── internal/             # 内部模块
│   ├── app/              # 应用逻辑
│   │   └── app.go       # Wails应用绑定
│   ├── config/           # 配置管理
│   │   └── config.go
│   ├── logger/           # 日志系统
│   │   └── logger.go
│   └── storage/          # 存储接口
│       ├── interface.go  # 存储接口定义
│       └── aliyun/       # 阿里云实现
│           └── aliyun.go
├── main.go               # 主程序入口
├── go.mod               # Go模块定义
├── wails.json           # Wails配置
└── README.md            # 项目说明
```

## 开发指南

### 添加新的存储提供商

1. 在 `internal/storage/` 下创建新的目录
2. 实现 `ObjectStorage` 接口
3. 在 `app.go` 中添加新的存储类型
4. 更新前端以支持新的提供商

### 自定义主题

编辑 `frontend/main.css` 文件，修改CSS变量或添加新的样式规则。

### 扩展功能

- 添加新的API方法到 `internal/app/app.go`
- 在前端添加相应的UI和事件处理
- 更新文档说明新功能

## 故障排除

### 常见问题

**Q: 应用启动失败**  
A: 检查Go版本是否 >= 1.22，检查网络连接和依赖下载

**Q: 连接测试失败**  
A: 验证阿里云配置信息是否正确，检查网络连接

**Q: 文件上传失败**  
A: 检查权限设置，确保Bucket配置允许上传

**Q: 跨域问题**  
A: Wails应用运行在本机，不存在跨域问题

### 日志调试

应用日志保存在 `logs/ossviewer.log`，包含详细的操作记录和错误信息。

## 贡献指南

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 联系方式

- 项目地址: [https://github.com/your-org/ossviewer](https://github.com/your-org/ossviewer)
- 问题反馈: [https://github.com/your-org/ossviewer/issues](https://github.com/your-org/ossviewer/issues)

## 致谢

- [Wails](https://wails.app/) - 跨平台应用开发框架
- [阿里云](https://www.aliyun.com/) - 提供优质的云服务
- [Uber Zap](https://github.com/uber-go/zap) - 高性能日志库