# 文件解压工具 - Makefile
# 支持跨平台编译: macOS, Windows, Linux
# 支持 Docker 和 Podman

# 应用程序名称
APP_NAME := extract_files
VERSION := 1.0.0

# 构建目录
BUILD_DIR := build

# Go 编译参数
LDFLAGS := -s -w
WINDOWS_LDFLAGS := -s -w -H=windowsgui

# 自动检测容器运行时 (优先使用 Podman)
CONTAINER_RUNTIME := $(shell which podman 2>/dev/null || which docker 2>/dev/null)

# 颜色输出
GREEN := \033[0;32m
YELLOW := \033[0;33m
BLUE := \033[0;34m
NC := \033[0m # No Color

.PHONY: all clean darwin-amd64 darwin-arm64 windows linux help podman-windows podman-linux podman-all

# 默认目标：构建当前平台
all: clean darwin-amd64
	@echo ""
	@echo "$(GREEN)======================================"
	@echo "  构建完成!"
	@echo "======================================$(NC)"
	@echo ""
	@ls -lh $(BUILD_DIR)/ 2>/dev/null || echo "构建目录为空"
	@echo ""

# 清理构建文件
clean:
	@echo "$(YELLOW)清理旧的构建文件...$(NC)"
	@rm -rf $(BUILD_DIR)
	@rm -rf fyne-cross
	@mkdir -p $(BUILD_DIR)

# 构建 macOS Intel 版本
darwin-amd64:
	@echo ""
	@echo "$(GREEN)正在构建 macOS (Intel x64) 版本...$(NC)"
	@GOOS=darwin GOARCH=amd64 CGO_ENABLED=1 go build -mod=mod -ldflags="$(LDFLAGS)" -o $(BUILD_DIR)/$(APP_NAME)-darwin-amd64
	@echo "$(GREEN)✓ macOS (Intel x64) 构建完成$(NC)"

# 构建 macOS Apple Silicon 版本
darwin-arm64:
	@echo ""
	@echo "$(GREEN)正在构建 macOS (Apple Silicon ARM64) 版本...$(NC)"
	@if [ "$$(uname -m)" = "arm64" ]; then \
		GOOS=darwin GOARCH=arm64 CGO_ENABLED=1 go build -ldflags="$(LDFLAGS)" -o $(BUILD_DIR)/$(APP_NAME)-darwin-arm64; \
		echo "$(GREEN)✓ macOS (Apple Silicon ARM64) 构建完成$(NC)"; \
	else \
		echo "$(YELLOW)⚠ 需要在 ARM64 Mac 上构建,或使用 'make podman-all'$(NC)"; \
	fi

# 使用 Podman/Docker 构建 Windows 版本
podman-windows:
	@echo ""
	@echo "$(BLUE)使用 $(CONTAINER_RUNTIME) 构建 Windows 版本...$(NC)"
	@if [ -z "$(CONTAINER_RUNTIME)" ]; then \
		echo "$(YELLOW)⚠ 未找到 Podman 或 Docker$(NC)"; \
		exit 1; \
	fi
	@mkdir -p $(BUILD_DIR)
	@echo "$(BLUE)容器运行时: $(CONTAINER_RUNTIME)$(NC)"
	@echo "$(YELLOW)准备依赖...$(NC)"
	@go mod download 2>/dev/null || true
	@rm -rf vendor 2>/dev/null || true
	@DOCKER=$(CONTAINER_RUNTIME) fyne-cross windows -arch=amd64 -output $(APP_NAME) -app-id com.github.extract_files -env "GOFLAGS=-mod=mod"
	@echo "$(GREEN)解压并复制 Windows 可执行文件...$(NC)"
	@if [ -f fyne-cross/dist/windows-amd64/$(APP_NAME).zip ]; then \
		cd fyne-cross/dist/windows-amd64/ && unzip -o $(APP_NAME).zip && cd -; \
	fi
	@cp -f fyne-cross/dist/windows-amd64/$(APP_NAME).exe $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe 2>/dev/null || \
		(echo "$(YELLOW)⚠ 未找到构建文件$(NC)" && exit 1)
	@echo "$(GREEN)✓ Windows 版本构建完成: $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe$(NC)"
	@ls -lh $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe

# 使用 Podman/Docker 构建 Linux 版本
podman-linux:
	@echo ""
	@echo "$(BLUE)使用 $(CONTAINER_RUNTIME) 构建 Linux 版本...$(NC)"
	@if [ -z "$(CONTAINER_RUNTIME)" ]; then \
		echo "$(YELLOW)⚠ 未找到 Podman 或 Docker$(NC)"; \
		exit 1; \
	fi
	@mkdir -p $(BUILD_DIR)
	@echo "$(BLUE)容器运行时: $(CONTAINER_RUNTIME)$(NC)"
	@echo "$(YELLOW)准备依赖...$(NC)"
	@go mod download 2>/dev/null || true
	@rm -rf vendor 2>/dev/null || true
	@DOCKER=$(CONTAINER_RUNTIME) fyne-cross linux -arch=amd64 -output $(APP_NAME) -app-id com.github.extract_files -env "GOFLAGS=-mod=mod"
	@echo "$(GREEN)解压并复制 Linux 可执行文件...$(NC)"
	@if [ -f fyne-cross/dist/linux-amd64/$(APP_NAME).tar.xz ]; then \
		cd fyne-cross/dist/linux-amd64/ && tar -xf $(APP_NAME).tar.xz && cd -; \
	fi
	@cp -f fyne-cross/dist/linux-amd64/usr/local/bin/$(APP_NAME) $(BUILD_DIR)/$(APP_NAME)-linux-amd64 2>/dev/null || \
		(echo "$(YELLOW)⚠ 未找到构建文件$(NC)" && exit 1)
	@echo "$(GREEN)✓ Linux 版本构建完成: $(BUILD_DIR)/$(APP_NAME)-linux-amd64$(NC)"
	@ls -lh $(BUILD_DIR)/$(APP_NAME)-linux-amd64

# 使用 Podman/Docker 构建所有平台
podman-all: clean
	@echo ""
	@echo "$(BLUE)======================================"
	@echo "  使用 $(CONTAINER_RUNTIME) 构建所有平台"
	@echo "======================================$(NC)"
	@if [ -z "$(CONTAINER_RUNTIME)" ]; then \
		echo "$(YELLOW)⚠ 未找到 Podman 或 Docker$(NC)"; \
		exit 1; \
	fi
	@echo "$(BLUE)容器运行时: $(CONTAINER_RUNTIME)$(NC)"
	@echo ""
	@$(MAKE) darwin-amd64
	@$(MAKE) podman-windows
	@$(MAKE) podman-linux
	@echo ""
	@echo "$(GREEN)======================================"
	@echo "  所有平台构建完成!"
	@echo "======================================$(NC)"
	@echo ""
	@ls -lh $(BUILD_DIR)/
	@echo ""

# 运行当前平台的程序
run:
	@go run .

# 安装依赖
deps:
	@echo "$(YELLOW)安装依赖...$(NC)"
	@go mod download
	@go mod tidy
	@echo "$(GREEN)✓ 依赖安装完成$(NC)"

# 测试
test:
	@echo "$(YELLOW)运行测试...$(NC)"
	@go test -v ./...

# 格式化代码
fmt:
	@echo "$(YELLOW)格式化代码...$(NC)"
	@go fmt ./...
	@echo "$(GREEN)✓ 代码格式化完成$(NC)"

# 代码检查
vet:
	@echo "$(YELLOW)代码检查...$(NC)"
	@go vet ./...
	@echo "$(GREEN)✓ 代码检查完成$(NC)"

# 显示帮助信息
help:
	@echo "文件解压工具 - Makefile 使用说明"
	@echo ""
	@echo "$(GREEN)使用 Podman/Docker 构建 (推荐):$(NC)"
	@echo "  make podman-all     - 使用 Podman/Docker 构建所有平台"
	@echo "  make podman-windows - 使用 Podman/Docker 构建 Windows 版本"
	@echo "  make podman-linux   - 使用 Podman/Docker 构建 Linux 版本"
	@echo ""
	@echo "$(YELLOW)本地构建:$(NC)"
	@echo "  make              - 构建当前平台 (默认)"
	@echo "  make all          - 构建当前平台"
	@echo "  make clean        - 清理构建文件"
	@echo "  make darwin-amd64 - 构建 macOS Intel 版本"
	@echo "  make darwin-arm64 - 构建 macOS Apple Silicon 版本"
	@echo ""
	@echo "$(GREEN)其他命令:$(NC)"
	@echo "  make run          - 运行程序"
	@echo "  make deps         - 安装依赖"
	@echo "  make test         - 运行测试"
	@echo "  make fmt          - 格式化代码"
	@echo "  make vet          - 代码检查"
	@echo "  make help         - 显示此帮助信息"
	@echo ""
	@echo "示例:"
	@echo "  make podman-windows  # 使用 Podman 构建 Windows 版本"
	@echo "  make podman-all      # 使用 Podman 构建所有平台"
	@echo "  make darwin-amd64    # 本地构建 macOS Intel 版本"
	@echo ""
	@echo "$(BLUE)检测到的容器运行时: $(CONTAINER_RUNTIME)$(NC)"
	@echo ""

