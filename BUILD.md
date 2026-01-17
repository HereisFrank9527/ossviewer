# OSSViewer 构建和打包指南

本文档详细说明了如何构建、测试、打包和发布 OSSViewer 应用。

## 构建环境要求

### 系统要求

- **Go**: 1.22 或更高版本
- **Node.js**: 16+ (用于前端开发和构建)
- **Wails**: 最新版本
- **操作系统**: Windows 10+, macOS 10.15+, Ubuntu 18.04+ 或其他现代 Linux 发行版

### 安装构建依赖

#### 1. 安装 Go

```bash
# Ubuntu/Debian
sudo apt install golang-go

# macOS (使用 Homebrew)
brew install go

# Windows (使用 Chocolatey)
choco install golang

# 或从官网下载安装包
# https://golang.org/dl/
```

#### 2. 安装 Node.js

```bash
# Ubuntu/Debian
curl -fsSL https://deb.nodesource.com/setup_18.x | sudo -E bash -
sudo apt-get install -y nodejs

# macOS (使用 Homebrew)
brew install node

# Windows (使用 Chocolatey)
choco install nodejs
```

#### 3. 安装 Wails CLI

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

确保 `GOPATH/bin` 添加到你的 `PATH` 环境变量中：

```bash
export PATH=$PATH:$(go env GOPATH)/bin
```

## 开发构建

### 1. 克隆项目

```bash
git clone https://github.com/your-org/ossviewer.git
cd ossviewer
```

### 2. 安装依赖

```bash
# 安装 Go 依赖
go mod tidy

# 安装前端依赖（如果需要）
npm install
```

### 3. 开发模式运行

#### 方式一：使用 Wails 开发模式（推荐）

```bash
# 启动开发服务器，支持热重载
wails dev

# 指定端口
wails dev -port 8080

# 指定主机地址
wails dev -host 0.0.0.0
```

#### 方式二：手动构建

```bash
# 构建 Go 程序
go build -o bin/ossviewer .

# 运行程序
./bin/ossviewer
```

### 4. 开发模式特性

- **热重载**: 前端代码修改后自动刷新
- **Go 代码重新编译**: Go 代码修改后自动重新编译
- **调试信息**: 详细的调试日志输出
- **开发工具**: 内置开发者工具

## 生产构建

### 1. 基本构建命令

```bash
# 构建当前平台
wails build

# 查看所有可用选项
wails build --help
```

### 2. 跨平台构建

#### 构建 Windows 版本

```bash
# Windows AMD64
wails build -platform windows/amd64

# Windows ARM64
wails build -platform windows/arm64

# 同时构建多个架构
wails build -platform windows/amd64,windows/arm64
```

#### 构建 macOS 版本

```bash
# macOS AMD64
wails build -platform darwin/amd64

# macOS ARM64 (Apple Silicon)
wails build -platform darwin/arm64

# 通用二进制文件 (同时支持 Intel 和 Apple Silicon)
wails build -platform darwin/universal

# 打包为 .dmg 文件
wails build -platform darwin/universal -package
```

#### 构建 Linux 版本

```bash
# Linux AMD64
wails build -platform linux/amd64

# Linux ARM64
wails build -platform linux/arm64

# 同时构建多个架构
wails build -platform linux/amd64,linux/arm64
```

### 3. 高级构建选项

```bash
# 自定义应用名称
wails build -name "MyOSSManager"

# 指定输出目录
wails build -output-dir ./release

# 构建时传递 Go 标签
wails build -tags "production,secure"

# 包含调试信息
wails build -debug

# 构建前端时使用生产模式
wails build -ldflags "-s -w"
```

### 4. 构建输出

构建完成后，可执行文件将生成在 `build/bin/` 目录下：

```
build/
├── bin/
│   ├── ossviewer.exe     (Windows)
│   ├── ossviewer        (Linux)
│   └── ossviewer.app    (macOS)
├── darwin/
│   ├── ossviewer.app    (macOS 应用包)
│   └── ossviewer.dmg    (macOS 安装包)
└── windows/
    ├── ossviewer.exe    (Windows 应用)
    └── ossviewer.msi    (Windows 安装包)
```

## 代码质量检查

### 1. 代码格式化

```bash
# 格式化 Go 代码
go fmt ./...

# 格式化前端代码
npm run format
```

### 2. 代码检查

```bash
# Go 代码检查
go vet ./...

# 安装并运行 golangci-lint
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
golangci-lint run
```

### 3. 安全检查

```bash
# Go 安全检查
go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
gosec ./...

# 前端安全检查
npm audit
```

### 4. 测试

```bash
# 运行 Go 测试
go test ./... -v

# 生成测试覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# 前端测试
npm test
```

## 打包和分发

### 1. 自动化打包脚本

创建 `scripts/build.sh` 脚本：

```bash
#!/bin/bash
set -e

# 变量定义
APP_NAME="ossviewer"
VERSION=$(git describe --tags --always --dirty)
BUILD_TIME=$(date +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS="-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}"

echo "Building OSSViewer version ${VERSION}"

# 清理旧构建
rm -rf build/

# 跨平台构建
echo "Building for multiple platforms..."

# Windows
wails build -platform windows/amd64 -ldflags "${LDFLAGS}" -o "${APP_NAME}-windows-amd64.exe"

# macOS
wails build -platform darwin/universal -ldflags "${LDFLAGS}" -o "${APP_NAME}-darwin-universal.app"

# Linux
wails build -platform linux/amd64 -ldflags "${LDFLAGS}" -o "${APP_NAME}-linux-amd64"

# 打包发布文件
mkdir -p release
cp build/bin/*.{exe,app} release/ 2>/dev/null || true
cp build/bin/ossviewer release/ossviewer-linux-amd64
cp build/bin/ossviewer release/ossviewer-darwin-universal

# 生成校验和
cd release
sha256sum * > checksums.txt
cd ..

echo "Build completed. Output in release/"
```

### 2. GitHub Actions 自动化

创建 `.github/workflows/build.yml`：

```yaml
name: Build and Release

on:
  push:
    tags:
      - 'v*'

jobs:
  build:
    strategy:
      matrix:
        platform: [windows/amd64, darwin/universal, linux/amd64]

    runs-on: ${{ matrix.platform == 'darwin/universal' && 'macos-latest' || 'ubuntu-latest' }}

    steps:
      - uses: actions/checkout@v3

      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.22'

      - name: Setup Node.js
        uses: actions/setup-node@v3
        with:
          node-version: '18'

      - name: Install Wails
        run: go install github.com/wailsapp/wails/v2/cmd/wails@latest

      - name: Install dependencies
        run: go mod tidy

      - name: Run tests
        run: go test ./...

      - name: Build application
        env:
          VERSION: ${{ github.ref_name }}
        run: |
          wails build -platform ${{ matrix.platform }} -ldflags "-X main.Version=${VERSION}"

      - name: Upload artifacts
        uses: actions/upload-artifact@v3
        with:
          name: ossviewer-${{ matrix.platform }}
          path: build/bin/
```

### 3. 版本发布流程

#### 3.1 版本号管理

采用语义化版本控制 (Semantic Versioning):

- **主版本号**: 不兼容的 API 修改
- **次版本号**: 向下兼容的功能性新增
- **修订版本号**: 向下兼容的问题修正

```bash
# 查看当前版本
git describe --tags --always --dirty

# 创建新版本标签
git tag -a v1.0.0 -m "Release version 1.0.0"
git push origin v1.0.0
```

#### 3.2 发布步骤

1. **代码准备**:
   ```bash
   # 更新版本信息
   git pull origin main
   
   # 运行完整测试
   go test ./...
   npm test
   
   # 代码质量检查
   go vet ./...
   golangci-lint run
   ```

2. **构建发布版本**:
   ```bash
   # 运行构建脚本
   ./scripts/build.sh
   
   # 验证构建结果
   ls -la release/
   ```

3. **创建 GitHub Release**:
   - 上传构建产物
   - 编写发布说明
   - 添加校验和文件

## 故障排除

### 1. 常见构建错误

#### Go 版本不匹配

```bash
# 错误信息: requires go >= 1.22.0
# 解决方案:
go install golang.org/dl/go1.22@latest
go1.22 download
```

#### Wails 命令未找到

```bash
# 确保 GOPATH/bin 在 PATH 中
export PATH=$PATH:$(go env GOPATH)/bin

# 重新安装 Wails
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

#### 前端依赖问题

```bash
# 清理 node_modules
rm -rf node_modules package-lock.json
npm install

# 重新安装前端依赖
cd frontend && npm install
```

#### 跨平台构建问题

```bash
# Windows 构建需要设置 CGO_ENABLED
export CGO_ENABLED=1

# Linux 构建需要安装必要工具
sudo apt install gcc libc6-dev
```

### 2. 调试技巧

#### 启用详细日志

```bash
# 构建时启用调试信息
wails build -debug

# 运行时查看详细日志
./ossviewer --verbose
```

#### 性能分析

```bash
# CPU 性能分析
go build -tags profile
./ossviewer -cpuprofile=cpu.prof

# 内存分析
./ossviewer -memprofile=mem.prof
```

### 3. 平台特定问题

#### Windows

- **防病毒误报**: 打包时使用代码签名证书
- **权限问题**: 确保应用有文件系统访问权限

#### macOS

- **Gatekeeper**: 可能需要用户手动允许运行
- **代码签名**: 生产发布需要 Apple Developer 证书

#### Linux

- **桌面集成**: 可能需要额外的 .desktop 文件
- **权限问题**: 确保有执行权限

## 持续集成

### 1. 代码质量门禁

```yaml
# .github/workflows/quality.yml
name: Code Quality

on: [push, pull_request]

jobs:
  quality:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.22'
      
      - name: Run tests
        run: go test ./...
      
      - name: Run linting
        run: golangci-lint run
      
      - name: Security scan
        run: gosec ./...
```

### 2. 构建验证

每个 Pull Request 自动运行构建测试：

```yaml
# .github/workflows/build-test.yml
name: Build Test

on: [pull_request]

jobs:
  build:
    strategy:
      matrix:
        platform: [ubuntu-latest, macos-latest, windows-latest]
    
    runs-on: ${{ matrix.platform }}
    
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.22'
      
      - name: Install Wails
        run: go install github.com/wailsapp/wails/v2/cmd/wails@latest
      
      - name: Build
        run: wails build -debug
```

## 总结

本构建指南涵盖了从开发到生产的完整流程。遵循这些最佳实践可以确保：

1. **代码质量**: 通过自动化检查保证代码质量
2. **构建一致性**: 跨平台构建的一致性
3. **发布效率**: 自动化发布流程
4. **问题诊断**: 完善的调试和故障排除指南

遵循这些指南，可以高效地开发、测试和发布 OSSViewer 应用。