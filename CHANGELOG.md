# 更新日志

## [1.2.0] - 2025-11-19

### ✨ 新增功能

#### 清理目标目录功能
- **功能**: 一键清理解压目标目录,将文件移到系统垃圾站
- **安全性**: 文件移到垃圾站而非直接删除,可以恢复
- **确认机制**: 操作前显示确认对话框
- **跨平台**: 支持 Windows、Linux、macOS 的垃圾站

### 🔧 技术实现

#### 新增依赖
- `github.com/hymkor/trash-go v0.3.0` - 跨平台垃圾站功能
  - Windows: 使用 Shell32.dll 的 SHFileOperationW API
  - Linux/macOS: 遵循 FreeDesktop.org Trash Specification 1.0

#### 代码变更

**main.go**
- 添加 `trash` 包导入
- 新增 `cleanDestination()` 方法
- 添加"清理目标目录"按钮(红色危险样式)

**go.mod**
- 添加 `github.com/hymkor/trash-go v0.3.0` 依赖

**Makefile**
- 更新编译命令使用 `-mod=mod` 而非 vendor 模式

### 📝 UI 更新

- **新按钮**: "清理目标目录"(红色,DangerImportance 样式)
- **确认对话框**: 显示目标路径和操作说明
- **结果反馈**: 显示移到垃圾站的文件数量

### 🎯 使用场景

1. 解压完成后清理临时文件
2. 重新解压前清空目标目录
3. 批量清理多次解压的文件

### 📦 编译说明

由于新增依赖,编译时需要:
```bash
# 本地编译
go build -mod=mod -o extract_files

# 使用 Makefile
make darwin-amd64  # macOS
make podman-windows  # Windows
make podman-linux  # Linux
```

---

## [1.1.0] - 2025-11-19

### ✨ 新增功能

#### 递归扫描子目录
- **功能**: 选择目录时,现在会自动递归扫描所有子目录中的压缩文件
- **改进前**: 只扫描选定目录的直接子文件
- **改进后**: 递归扫描所有子目录,找到所有层级的压缩文件

### 🔧 技术实现

#### 代码变更

**main.go**
- 添加 `os` 包导入,用于文件信息处理
- 重写 `selectDirectory()` 函数:
  - 使用 `filepath.Walk()` 替代 `filepath.Glob()`
  - 递归遍历目录树
  - 自动跳过无法访问的文件/目录
  - 只处理文件,跳过目录本身

**关键代码片段**:
```go
// 递归扫描目录及其子目录中的所有压缩文件
var foundFiles []string
err = filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
    if err != nil {
        // 跳过无法访问的文件/目录
        return nil
    }
    
    // 跳过目录,只处理文件
    if info.IsDir() {
        return nil
    }
    
    // 检查是否是支持的压缩文件
    if a.isSupportedFile(path) {
        foundFiles = append(foundFiles, path)
    }
    
    return nil
})
```

### 📝 UI 更新

- **按钮文本**: "选择目录中的所有压缩文件" → "选择目录(含子目录)中的压缩文件"
- **状态提示**: 显示 "从目录(含子目录)中添加了 X 个文件"
- **空结果提示**: 当未找到文件时,明确说明已搜索子目录

### 🎯 使用场景

#### 场景 1: 多层级目录结构
```
project/
├── archives/
│   ├── backup1.zip
│   └── old/
│       ├── backup2.tar.gz
│       └── archive/
│           └── backup3.zip
```
**结果**: 选择 `project/archives/` 后,会找到所有3个压缩文件

#### 场景 2: 混合文件类型
```
downloads/
├── document.pdf
├── archive1.zip
├── subfolder/
│   ├── image.jpg
│   └── archive2.tar.gz
```
**结果**: 只会添加 `archive1.zip` 和 `archive2.tar.gz`,忽略其他文件类型

### ⚡ 性能考虑

- **大目录**: 对于包含大量文件的目录,扫描可能需要几秒钟
- **权限问题**: 自动跳过无权限访问的目录,不会中断扫描
- **内存使用**: 所有找到的文件路径会存储在内存中

### 🐛 错误处理

- ✅ 跳过无法访问的文件/目录
- ✅ 处理权限错误
- ✅ 空结果友好提示
- ✅ 线程安全的文件列表更新

### 📦 支持的压缩格式

保持不变:
- `.zip` - ZIP 压缩文件
- `.tar` - TAR 归档文件
- `.tar.gz` - TAR.GZ 压缩归档
- `.gz` - GZIP 压缩文件

### 🧪 测试

创建测试目录结构:
```bash
mkdir -p test_archives/subdir1/subdir2
cd test_archives && echo "test1" | zip test1.zip -
cd subdir1 && echo "test2" | zip test2.zip -
cd subdir2 && echo "test3" | zip test3.zip -
```

**测试结果**: 选择 `test_archives` 目录后,成功找到所有3个zip文件

### 🔄 向后兼容

- ✅ 完全向后兼容
- ✅ 不影响"选择文件"功能
- ✅ 不影响现有的解压逻辑
- ✅ UI 布局保持不变

### 📊 改进对比

| 功能 | 改进前 | 改进后 |
|------|--------|--------|
| 扫描深度 | 仅当前目录 | 递归所有子目录 |
| 找到文件数 | 有限 | 完整 |
| 用户操作 | 需要多次选择 | 一次选择全部 |
| 错误处理 | 基础 | 增强(跳过错误) |

### 🎉 用户体验提升

1. **更便捷**: 不需要逐个进入子目录选择文件
2. **更完整**: 不会遗漏深层目录中的压缩文件
3. **更智能**: 自动过滤非压缩文件
4. **更友好**: 清晰的状态提示和结果反馈

---

## [1.0.0] - 2025-11-19

### 初始版本

- ✅ 支持单个文件选择
- ✅ 支持目录文件选择(仅当前目录)
- ✅ 支持批量解压
- ✅ 支持自定义目标路径
- ✅ 实时进度显示
- ✅ 跨平台支持(macOS, Windows, Linux)

