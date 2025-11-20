# 文件解压工具

一个功能强大的图形界面文件解压工具,使用 Go 语言和 Fyne GUI 框架开发。

## 功能特性

✅ **支持多种压缩格式**
- ZIP (.zip)
- TAR (.tar)
- TAR.GZ (.tar.gz)
- GZIP (.gz)

✅ **批量解压**
- 支持一次选择多个文件进行批量解压
- 支持选择目录中的所有压缩文件
- **🆕 递归扫描子目录**: 自动扫描所有子目录中的压缩文件

✅ **友好的图形界面**
- 直观的文件列表显示
- 实时进度条显示
- 状态信息提示
- 完成后弹窗通知

✅ **灵活的目标路径**
- 可自定义解压目标路径
- 自动为每个压缩文件创建独立的子目录

✅ **🆕 清理功能**
- 一键清理解压目标目录
- 文件移到系统垃圾站(可恢复)
- 安全确认机制

## 安装

### 前置要求

- Go 1.22.3 或更高版本
- 根据操作系统安装 Fyne 的依赖项

#### macOS
```bash
# 无需额外依赖
```

#### Linux
```bash
# Debian/Ubuntu
sudo apt-get install gcc libgl1-mesa-dev xorg-dev

# Fedora
sudo dnf install gcc libXcursor-devel libXrandr-devel mesa-libGL-devel libXi-devel libXinerama-devel libXxf86vm-devel

# Arch
sudo pacman -S xorg-server-devel libxcursor libxrandr libxinerama libxi
```

#### Windows
```bash
# 需要安装 MinGW-w64
```

### 构建

#### 方法一:使用 Makefile (推荐)

```bash
# 查看所有可用命令
make help

# 构建当前平台
make darwin-amd64  # macOS Intel
make darwin-arm64  # macOS Apple Silicon (需要在 ARM Mac 上)
make windows       # Windows (需要在 Windows 上)
make linux         # Linux (需要在 Linux 上)

# 使用 Docker 构建所有平台 (需要 Docker 运行)
make cross-all
```

#### 方法二:使用平台特定的构建脚本

**macOS / Linux:**
```bash
# 安装依赖
go mod tidy

# 构建当前平台
./build-local.sh

# 或者使用 Makefile
make
```

**Windows:**
```cmd
REM 安装依赖
go mod tidy

REM 构建 Windows 版本
build-windows.bat
```

**Linux:**
```bash
# 安装依赖
go mod tidy

# 构建 Linux 版本
./build-linux.sh
```

#### 方法三:直接使用 go build

```bash
# 安装依赖
go mod tidy

# 构建
go build -ldflags="-s -w" -o extract_files

# 运行
./extract_files
```

### 跨平台编译说明

由于 Fyne 使用 CGO,跨平台编译需要对应平台的工具链:

1. **推荐方式**: 在目标平台上直接编译
   - 在 macOS 上构建 macOS 版本
   - 在 Windows 上构建 Windows 版本
   - 在 Linux 上构建 Linux 版本

2. **使用 Docker**: 使用 `fyne-cross` 工具
   ```bash
   # 安装 fyne-cross
   go install github.com/fyne-io/fyne-cross@latest

   # 构建所有平台 (需要 Docker)
   make cross-all
   ```

3. **预编译版本**: 查看 Releases 页面下载预编译的二进制文件

## 使用方法

### 1. 选择文件

有两种方式添加要解压的文件:

- **选择文件**: 点击"选择文件"按钮,逐个选择压缩文件
- **选择目录**: 点击"选择目录中的所有压缩文件"按钮,自动添加目录中所有支持的压缩文件

### 2. 选择目标路径

点击"选择目标路径"按钮,选择解压后文件的存放位置。

### 3. 开始解压

点击"开始解压"按钮,程序将:
- 为每个压缩文件创建独立的子目录
- 显示实时解压进度
- 完成后显示统计信息(成功/失败数量)

### 4. 管理文件列表

- 可以随时点击"清空列表"按钮清除已选择的文件
- 可以继续添加更多文件到列表中

### 5. 🆕 清理目标目录

点击"清理目标目录"按钮(红色),可以一键清理解压目标目录:
- 将目录中的所有文件和文件夹移到系统垃圾站
- 操作前会显示确认对话框
- 文件可以从系统垃圾站恢复
- 安全可靠,不会直接删除文件

## 项目结构

```
extract_files/
├── main.go              # 主程序和 GUI 界面
├── extractor/
│   └── extractor.go     # 解压核心功能
├── go.mod               # Go 模块定义
├── go.sum               # 依赖校验和
└── README.md            # 本文件
```

## 技术栈

- **语言**: Go 1.22.3
- **GUI 框架**: Fyne v2.7.1
- **第三方库**:
  - `github.com/hymkor/trash-go` - 跨平台垃圾站功能
- **标准库**:
  - `archive/zip` - ZIP 格式支持
  - `archive/tar` - TAR 格式支持
  - `compress/gzip` - GZIP 格式支持

## 特性说明

### 安全性

- 路径遍历保护:检查解压路径,防止恶意压缩文件访问系统其他位置
- 错误处理:完善的错误处理机制,解压失败不影响其他文件

### 性能

- 并发处理:使用 goroutine 在后台执行解压,不阻塞 UI
- 进度反馈:实时显示解压进度

### 用户体验

- 中文界面:完全中文化的用户界面
- 清晰的状态提示:每一步操作都有明确的状态反馈
- 批量操作:支持一次性处理多个文件

## 开发

### 添加新的压缩格式支持

在 `extractor/extractor.go` 中:

1. 在 `ExtractFile` 函数中添加新的文件扩展名判断
2. 实现对应的解压函数
3. 在 `main.go` 的 `isSupportedFile` 函数中添加扩展名支持

### 自定义界面

修改 `main.go` 中的 `setupUI` 函数来调整界面布局和样式。

## 许可证

本项目采用 MIT 许可证。

## 贡献

欢迎提交 Issue 和 Pull Request!

