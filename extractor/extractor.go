package extractor

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Extractor 解压器接口
type Extractor interface {
	Extract(srcPath, destPath string, progress func(current, total int64)) error
}

// ExtractFile 解压单个文件到指定目录
func ExtractFile(srcPath, destPath string, progress func(current, total int64)) error {
	ext := strings.ToLower(filepath.Ext(srcPath))

	switch ext {
	case ".zip":
		return extractZip(srcPath, destPath, progress)
	case ".gz":
		if strings.HasSuffix(strings.ToLower(srcPath), ".tar.gz") {
			return extractTarGz(srcPath, destPath, progress)
		}
		return extractGzip(srcPath, destPath, progress)
	case ".tar":
		return extractTar(srcPath, destPath, progress)
	default:
		return fmt.Errorf("不支持的文件格式: %s", ext)
	}
}

// extractZip 解压ZIP文件
func extractZip(srcPath, destPath string, progress func(current, total int64)) error {
	reader, err := zip.OpenReader(srcPath)
	if err != nil {
		return fmt.Errorf("打开ZIP文件失败: %w", err)
	}
	defer reader.Close()

	// 计算总大小
	var totalSize int64
	for _, file := range reader.File {
		totalSize += int64(file.UncompressedSize64)
	}

	var processedSize int64
	for _, file := range reader.File {
		if err := extractZipFile(file, destPath, &processedSize, totalSize, progress); err != nil {
			return err
		}
	}

	return nil
}

// extractZipFile 解压ZIP中的单个文件
func extractZipFile(file *zip.File, destPath string, processedSize *int64, totalSize int64, progress func(current, total int64)) error {
	filePath := filepath.Join(destPath, file.Name)

	// 检查路径安全性
	if !strings.HasPrefix(filePath, filepath.Clean(destPath)+string(os.PathSeparator)) {
		return fmt.Errorf("非法的文件路径: %s", file.Name)
	}

	if file.FileInfo().IsDir() {
		return os.MkdirAll(filePath, os.ModePerm)
	}

	// 创建目录
	if err := os.MkdirAll(filepath.Dir(filePath), os.ModePerm); err != nil {
		return err
	}

	// 创建文件
	destFile, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
	if err != nil {
		return err
	}
	defer destFile.Close()

	// 打开源文件
	srcFile, err := file.Open()
	if err != nil {
		return err
	}
	defer srcFile.Close()

	// 复制内容
	written, err := io.Copy(destFile, srcFile)
	if err != nil {
		return err
	}

	*processedSize += written
	if progress != nil {
		progress(*processedSize, totalSize)
	}

	return nil
}

// extractTar 解压TAR文件
func extractTar(srcPath, destPath string, progress func(current, total int64)) error {
	file, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("打开TAR文件失败: %w", err)
	}
	defer file.Close()

	return extractTarReader(tar.NewReader(file), destPath, progress)
}

// extractTarGz 解压TAR.GZ文件
func extractTarGz(srcPath, destPath string, progress func(current, total int64)) error {
	file, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("打开TAR.GZ文件失败: %w", err)
	}
	defer file.Close()

	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("创建GZIP读取器失败: %w", err)
	}
	defer gzReader.Close()

	return extractTarReader(tar.NewReader(gzReader), destPath, progress)
}

// extractTarReader 从TAR读取器解压
func extractTarReader(tarReader *tar.Reader, destPath string, progress func(current, total int64)) error {
	var processedSize int64

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("读取TAR头失败: %w", err)
		}

		filePath := filepath.Join(destPath, header.Name)

		// 检查路径安全性
		if !strings.HasPrefix(filePath, filepath.Clean(destPath)+string(os.PathSeparator)) {
			return fmt.Errorf("非法的文件路径: %s", header.Name)
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(filePath, os.FileMode(header.Mode)); err != nil {
				return err
			}
		case tar.TypeReg:
			// 创建目录
			if err := os.MkdirAll(filepath.Dir(filePath), os.ModePerm); err != nil {
				return err
			}

			// 创建文件
			outFile, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, os.FileMode(header.Mode))
			if err != nil {
				return err
			}

			written, err := io.Copy(outFile, tarReader)
			outFile.Close()
			if err != nil {
				return err
			}

			processedSize += written
			if progress != nil {
				progress(processedSize, processedSize)
			}
		}
	}

	return nil
}

// extractGzip 解压单个GZIP文件
func extractGzip(srcPath, destPath string, progress func(current, total int64)) error {
	file, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("打开GZIP文件失败: %w", err)
	}
	defer file.Close()

	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("创建GZIP读取器失败: %w", err)
	}
	defer gzReader.Close()

	// 确定输出文件名
	outFileName := strings.TrimSuffix(filepath.Base(srcPath), ".gz")
	outPath := filepath.Join(destPath, outFileName)

	// 创建目录
	if err := os.MkdirAll(destPath, os.ModePerm); err != nil {
		return err
	}

	// 创建输出文件
	outFile, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %w", err)
	}
	defer outFile.Close()

	// 复制内容
	written, err := io.Copy(outFile, gzReader)
	if err != nil {
		return err
	}

	if progress != nil {
		progress(written, written)
	}

	return nil
}
