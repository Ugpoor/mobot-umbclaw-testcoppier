package tools

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// FileTool 文件工具
type FileTool struct {
	basePath string
}

// NewFileTool 创建文件工具实例
func NewFileTool(basePath string) *FileTool {
	if basePath == "" {
		basePath = "."
	}
	return &FileTool{basePath: basePath}
}

// ReadFile 读取文件
func (ft *FileTool) ReadFile(path string) (string, error) {
	fullPath, err := ft.resolvePath(path)
	if err != nil {
		return "", err
	}

	content, err := os.ReadFile(fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	return string(content), nil
}

// WriteFile 写入文件
func (ft *FileTool) WriteFile(path string, content string) error {
	fullPath, err := ft.resolvePath(path)
	if err != nil {
		return err
	}

	// 确保目录存在
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// AppendFile 追加文件
func (ft *FileTool) AppendFile(path string, content string) error {
	fullPath, err := ft.resolvePath(path)
	if err != nil {
		return err
	}

	file, err := os.OpenFile(fullPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	if _, err := file.WriteString(content); err != nil {
		return fmt.Errorf("failed to append to file: %w", err)
	}

	return nil
}

// EditFile 编辑文件（替换内容）
func (ft *FileTool) EditFile(path string, oldContent string, newContent string) error {
	fullPath, err := ft.resolvePath(path)
	if err != nil {
		return err
	}

	content, err := os.ReadFile(fullPath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	updatedContent := strings.Replace(string(content), oldContent, newContent, -1)

	if err := os.WriteFile(fullPath, []byte(updatedContent), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// DeleteFile 删除文件
func (ft *FileTool) DeleteFile(path string) error {
	fullPath, err := ft.resolvePath(path)
	if err != nil {
		return err
	}

	if err := os.Remove(fullPath); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

// ListFiles 列出文件
func (ft *FileTool) ListFiles(path string, pattern string) ([]string, error) {
	fullPath, err := ft.resolvePath(path)
	if err != nil {
		return nil, err
	}

	if pattern == "" {
		pattern = "*"
	}

	files, err := filepath.Glob(filepath.Join(fullPath, pattern))
	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}

	// 转换为相对路径
	relativeFiles := make([]string, len(files))
	for i, file := range files {
		relPath, err := filepath.Rel(ft.basePath, file)
		if err != nil {
			relativeFiles[i] = file
		} else {
			relativeFiles[i] = relPath
		}
	}

	return relativeFiles, nil
}

// ReadLines 读取文件行
func (ft *FileTool) ReadLines(path string) ([]string, error) {
	fullPath, err := ft.resolvePath(path)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []string

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read lines: %w", err)
	}

	return lines, nil
}

// WriteLines 写入文件行
func (ft *FileTool) WriteLines(path string, lines []string) error {
	fullPath, err := ft.resolvePath(path)
	if err != nil {
		return err
	}

	file, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	for _, line := range lines {
		if _, err := writer.WriteString(line + "\n"); err != nil {
			return fmt.Errorf("failed to write line: %w", err)
		}
	}

	if err := writer.Flush(); err != nil {
		return fmt.Errorf("failed to flush writer: %w", err)
	}

	return nil
}

// CopyFile 复制文件
func (ft *FileTool) CopyFile(srcPath string, dstPath string) error {
	srcFullPath, err := ft.resolvePath(srcPath)
	if err != nil {
		return err
	}

	dstFullPath, err := ft.resolvePath(dstPath)
	if err != nil {
		return err
	}

	srcFile, err := os.Open(srcFullPath)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer srcFile.Close()

	// 确保目标目录存在
	dstDir := filepath.Dir(dstFullPath)
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	dstFile, err := os.Create(dstFullPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	return nil
}

// MoveFile 移动文件
func (ft *FileTool) MoveFile(srcPath string, dstPath string) error {
	srcFullPath, err := ft.resolvePath(srcPath)
	if err != nil {
		return err
	}

	dstFullPath, err := ft.resolvePath(dstPath)
	if err != nil {
		return err
	}

	// 确保目标目录存在
	dstDir := filepath.Dir(dstFullPath)
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.Rename(srcFullPath, dstFullPath); err != nil {
		return fmt.Errorf("failed to move file: %w", err)
	}

	return nil
}

// FileExists 检查文件是否存在
func (ft *FileTool) FileExists(path string) (bool, error) {
	fullPath, err := ft.resolvePath(path)
	if err != nil {
		return false, err
	}

	_, err = os.Stat(fullPath)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to check file existence: %w", err)
	}

	return true, nil
}

// GetFileInfo 获取文件信息
func (ft *FileTool) GetFileInfo(path string) (os.FileInfo, error) {
	fullPath, err := ft.resolvePath(path)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	return info, nil
}

// CreateDirectory 创建目录
func (ft *FileTool) CreateDirectory(path string) error {
	fullPath, err := ft.resolvePath(path)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(fullPath, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	return nil
}

// DeleteDirectory 删除目录
func (ft *FileTool) DeleteDirectory(path string) error {
	fullPath, err := ft.resolvePath(path)
	if err != nil {
		return err
	}

	if err := os.RemoveAll(fullPath); err != nil {
		return fmt.Errorf("failed to delete directory: %w", err)
	}

	return nil
}

// resolvePath 解析路径
func (ft *FileTool) resolvePath(path string) (string, error) {
	// 处理绝对路径
	if filepath.IsAbs(path) {
		return path, nil
	}

	// 处理相对路径
	fullPath := filepath.Join(ft.basePath, path)
	return filepath.Clean(fullPath), nil
}
