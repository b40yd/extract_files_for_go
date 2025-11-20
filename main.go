package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/extract_files/extractor"
	trash "github.com/hymkor/trash-go"
)

type App struct {
	window        fyne.Window
	fileList      *widget.List
	selectedFiles []string
	destPathEntry *widget.Entry
	progressBar   *widget.ProgressBar
	statusLabel   *widget.Label
	extractBtn    *widget.Button
	mu            sync.Mutex
}

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("文件解压工具")
	myWindow.Resize(fyne.NewSize(800, 600))

	appInstance := &App{
		window:        myWindow,
		selectedFiles: make([]string, 0),
	}

	appInstance.setupUI()
	myWindow.ShowAndRun()
}

func (a *App) setupUI() {
	// 文件列表
	a.fileList = widget.NewList(
		func() int {
			return len(a.selectedFiles)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("文件路径")
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			obj.(*widget.Label).SetText(a.selectedFiles[id])
		},
	)

	// 选择文件按钮
	selectFilesBtn := widget.NewButton("选择文件", func() {
		a.selectFiles()
	})

	// 选择目录按钮
	selectDirBtn := widget.NewButton("选择目录(含子目录)中的压缩文件", func() {
		a.selectDirectory()
	})

	// 清空列表按钮
	clearBtn := widget.NewButton("清空列表", func() {
		a.mu.Lock()
		a.selectedFiles = make([]string, 0)
		a.mu.Unlock()
		a.fileList.Refresh()
		a.statusLabel.SetText("已清空文件列表")
	})

	// 目标路径
	a.destPathEntry = widget.NewEntry()
	a.destPathEntry.SetPlaceHolder("选择解压目标路径...")

	selectDestBtn := widget.NewButton("选择目标路径", func() {
		a.selectDestination()
	})

	destContainer := container.NewBorder(nil, nil, nil, selectDestBtn, a.destPathEntry)

	// 进度条
	a.progressBar = widget.NewProgressBar()
	a.progressBar.Hide()

	// 状态标签
	a.statusLabel = widget.NewLabel("就绪")

	// 解压按钮
	a.extractBtn = widget.NewButton("开始解压", func() {
		a.startExtraction()
	})
	a.extractBtn.Importance = widget.HighImportance

	// 清理目标目录按钮
	cleanBtn := widget.NewButton("清理目标目录", func() {
		a.cleanDestination()
	})
	cleanBtn.Importance = widget.DangerImportance

	// 布局
	buttonRow := container.NewHBox(selectFilesBtn, selectDirBtn, clearBtn)

	content := container.NewBorder(
		container.NewVBox(
			widget.NewLabel("已选择的文件:"),
			buttonRow,
		),
		container.NewVBox(
			widget.NewLabel("目标路径:"),
			destContainer,
			a.progressBar,
			a.statusLabel,
			container.NewHBox(a.extractBtn, cleanBtn),
		),
		nil,
		nil,
		a.fileList,
	)

	a.window.SetContent(content)
}

func (a *App) selectFiles() {
	dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, a.window)
			return
		}
		if reader == nil {
			return
		}
		defer reader.Close()

		filePath := reader.URI().Path()
		if a.isSupportedFile(filePath) {
			a.mu.Lock()
			a.selectedFiles = append(a.selectedFiles, filePath)
			a.mu.Unlock()
			a.fileList.Refresh()
			a.statusLabel.SetText(fmt.Sprintf("已添加: %s", filepath.Base(filePath)))
		} else {
			dialog.ShowInformation("不支持的格式", "仅支持 .zip, .tar, .tar.gz, .gz 格式", a.window)
		}
	}, a.window)
}

func (a *App) selectDirectory() {
	dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil {
			dialog.ShowError(err, a.window)
			return
		}
		if uri == nil {
			return
		}

		dirPath := uri.Path()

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

		if err != nil {
			dialog.ShowError(err, a.window)
			return
		}

		count := len(foundFiles)
		if count > 0 {
			a.mu.Lock()
			a.selectedFiles = append(a.selectedFiles, foundFiles...)
			a.mu.Unlock()
			a.fileList.Refresh()
			a.statusLabel.SetText(fmt.Sprintf("从目录(含子目录)中添加了 %d 个文件", count))
		} else {
			a.statusLabel.SetText("未找到支持的压缩文件")
			dialog.ShowInformation("提示", "在该目录及其子目录中未找到支持的压缩文件", a.window)
		}
	}, a.window)
}

func (a *App) selectDestination() {
	dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil {
			dialog.ShowError(err, a.window)
			return
		}
		if uri == nil {
			return
		}

		a.destPathEntry.SetText(uri.Path())
	}, a.window)
}

func (a *App) isSupportedFile(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext == ".zip" || ext == ".tar" || ext == ".gz" {
		return true
	}
	return false
}

func (a *App) startExtraction() {
	a.mu.Lock()
	files := make([]string, len(a.selectedFiles))
	copy(files, a.selectedFiles)
	a.mu.Unlock()

	if len(files) == 0 {
		dialog.ShowInformation("提示", "请先选择要解压的文件", a.window)
		return
	}

	destPath := a.destPathEntry.Text
	if destPath == "" {
		dialog.ShowInformation("提示", "请选择目标路径", a.window)
		return
	}

	// 禁用按钮
	a.extractBtn.Disable()
	a.progressBar.Show()
	a.progressBar.SetValue(0)

	// 在后台执行解压
	go func() {
		totalFiles := len(files)
		successCount := 0
		failCount := 0

		for i, file := range files {
			a.statusLabel.SetText(fmt.Sprintf("正在解压 (%d/%d): %s", i+1, totalFiles, filepath.Base(file)))

			// 为每个文件创建子目录（使用文件名）
			baseName := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
			if strings.HasSuffix(strings.ToLower(file), ".tar.gz") {
				baseName = strings.TrimSuffix(baseName, ".tar")
			}
			targetPath := filepath.Join(destPath, baseName)

			err := extractor.ExtractFile(file, targetPath, func(current, total int64) {
				// 更新进度
				if total > 0 {
					fileProgress := float64(i) / float64(totalFiles)
					currentFileProgress := float64(current) / float64(total) / float64(totalFiles)
					a.progressBar.SetValue(fileProgress + currentFileProgress)
				}
			})

			if err != nil {
				failCount++
				fmt.Printf("解压失败 %s: %v\n", file, err)
			} else {
				successCount++
			}

			// 更新总进度
			a.progressBar.SetValue(float64(i+1) / float64(totalFiles))
		}

		// 完成
		a.progressBar.SetValue(1.0)
		a.statusLabel.SetText(fmt.Sprintf("解压完成! 成功: %d, 失败: %d", successCount, failCount))
		a.extractBtn.Enable()

		if failCount > 0 {
			dialog.ShowInformation("解压完成",
				fmt.Sprintf("解压完成!\n成功: %d 个文件\n失败: %d 个文件", successCount, failCount),
				a.window)
		} else {
			dialog.ShowInformation("解压完成",
				fmt.Sprintf("所有文件解压成功! 共 %d 个文件", successCount),
				a.window)
		}
	}()
}

func (a *App) cleanDestination() {
	destPath := a.destPathEntry.Text
	if destPath == "" {
		dialog.ShowError(fmt.Errorf("请先选择目标路径"), a.window)
		return
	}

	// 检查目录是否存在
	if _, err := os.Stat(destPath); os.IsNotExist(err) {
		dialog.ShowError(fmt.Errorf("目标路径不存在"), a.window)
		return
	}

	// 确认对话框
	dialog.ShowConfirm("确认清理",
		fmt.Sprintf("确定要将目录 '%s' 中的所有文件移到垃圾站吗?\n\n此操作可以从垃圾站恢复。", destPath),
		func(confirmed bool) {
			if !confirmed {
				return
			}

			// 开始清理
			a.statusLabel.SetText("正在清理目录...")

			go func() {
				// 读取目录中的所有文件和子目录
				entries, err := os.ReadDir(destPath)
				if err != nil {
					dialog.ShowError(fmt.Errorf("读取目录失败: %v", err), a.window)
					a.statusLabel.SetText("清理失败")
					return
				}

				if len(entries) == 0 {
					dialog.ShowInformation("提示", "目标目录为空,无需清理", a.window)
					a.statusLabel.SetText("目录为空")
					return
				}

				// 收集所有要删除的路径
				var pathsToDelete []string
				for _, entry := range entries {
					fullPath := filepath.Join(destPath, entry.Name())
					pathsToDelete = append(pathsToDelete, fullPath)
				}

				// 使用 trash-go 移到垃圾站
				err = trash.Throw(pathsToDelete...)
				if err != nil {
					dialog.ShowError(fmt.Errorf("移到垃圾站失败: %v", err), a.window)
					a.statusLabel.SetText("清理失败")
					return
				}

				// 成功
				a.statusLabel.SetText(fmt.Sprintf("已将 %d 个项目移到垃圾站", len(pathsToDelete)))
				dialog.ShowInformation("清理完成",
					fmt.Sprintf("成功将 %d 个文件/文件夹移到垃圾站\n\n可以从系统垃圾站恢复这些文件。", len(pathsToDelete)),
					a.window)
			}()
		},
		a.window)
}
