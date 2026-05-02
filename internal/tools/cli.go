package tools

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// CLITool 命令行工具
type CLITool struct {
	workingDir string
	timeout    time.Duration
}

// CLIResult 命令执行结果
type CLIResult struct {
	Output   string
	Error    string
	ExitCode int
}

// NewCLITool 创建命令行工具实例
func NewCLITool(workingDir string, timeout time.Duration) *CLITool {
	if workingDir == "" {
		workingDir = "."
	}
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	return &CLITool{
		workingDir: workingDir,
		timeout:    timeout,
	}
}

// Execute 执行命令
func (ct *CLITool) Execute(command string, args ...string) (*CLIResult, error) {
	cmd := exec.Command(command, args...)
	cmd.Dir = ct.workingDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		exitCode := 0
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
		return &CLIResult{
			Output:   stdout.String(),
			Error:    stderr.String(),
			ExitCode: exitCode,
		}, nil
	}

	return &CLIResult{
		Output:   stdout.String(),
		Error:    stderr.String(),
		ExitCode: 0,
	}, nil
}

// ExecuteShell 执行shell命令
func (ct *CLITool) ExecuteShell(shellCommand string) (*CLIResult, error) {
	cmd := exec.Command("sh", "-c", shellCommand)
	cmd.Dir = ct.workingDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		exitCode := 0
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
		return &CLIResult{
			Output:   stdout.String(),
			Error:    stderr.String(),
			ExitCode: exitCode,
		}, nil
	}

	return &CLIResult{
		Output:   stdout.String(),
		Error:    stderr.String(),
		ExitCode: 0,
	}, nil
}

// ExecuteWithEnv 带环境变量执行命令
func (ct *CLITool) ExecuteWithEnv(env []string, command string, args ...string) (*CLIResult, error) {
	cmd := exec.Command(command, args...)
	cmd.Dir = ct.workingDir
	cmd.Env = append(os.Environ(), env...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		exitCode := 0
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
		return &CLIResult{
			Output:   stdout.String(),
			Error:    stderr.String(),
			ExitCode: exitCode,
		}, nil
	}

	return &CLIResult{
		Output:   stdout.String(),
		Error:    stderr.String(),
		ExitCode: 0,
	}, nil
}

// ExecuteWithInput 带输入执行命令
func (ct *CLITool) ExecuteWithInput(input string, command string, args ...string) (*CLIResult, error) {
	cmd := exec.Command(command, args...)
	cmd.Dir = ct.workingDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.Stdin = strings.NewReader(input)

	if err := cmd.Run(); err != nil {
		exitCode := 0
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
		return &CLIResult{
			Output:   stdout.String(),
			Error:    stderr.String(),
			ExitCode: exitCode,
		}, nil
	}

	return &CLIResult{
		Output:   stdout.String(),
		Error:    stderr.String(),
		ExitCode: 0,
	}, nil
}

// GetEnvironment 获取环境变量
func (ct *CLITool) GetEnvironment() map[string]string {
	env := make(map[string]string)
	for _, e := range os.Environ() {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 {
			env[parts[0]] = parts[1]
		}
	}
	return env
}

// SetEnvironment 设置环境变量
func (ct *CLITool) SetEnvironment(key, value string) error {
	return os.Setenv(key, value)
}

// UnsetEnvironment 取消环境变量
func (ct *CLITool) UnsetEnvironment(key string) error {
	return os.Unsetenv(key)
}

// GetWorkingDir 获取工作目录
func (ct *CLITool) GetWorkingDir() string {
	return ct.workingDir
}

// SetWorkingDir 设置工作目录
func (ct *CLITool) SetWorkingDir(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("directory does not exist: %s", dir)
	}
	ct.workingDir = dir
	return nil
}

// GetTimeout 获取超时
func (ct *CLITool) GetTimeout() time.Duration {
	return ct.timeout
}

// SetTimeout 设置超时
func (ct *CLITool) SetTimeout(timeout time.Duration) {
	ct.timeout = timeout
}

// ListFiles 列出目录文件
func (ct *CLITool) ListFiles(dir string) ([]string, error) {
	result, err := ct.Execute("ls", "-la", dir)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(result.Output, "\n")
	var files []string

	for _, line := range lines {
		if line == "" || strings.HasPrefix(line, "total") || strings.HasPrefix(line, "drwx") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) > 8 {
			files = append(files, parts[8])
		}
	}

	return files, nil
}

// MakeDirectory 创建目录
func (ct *CLITool) MakeDirectory(dir string) error {
	result, err := ct.Execute("mkdir", "-p", dir)
	if err != nil {
		return err
	}
	if result.ExitCode != 0 {
		return fmt.Errorf("failed to create directory: %s", result.Error)
	}
	return nil
}

// RemoveFile 删除文件
func (ct *CLITool) RemoveFile(path string) error {
	result, err := ct.Execute("rm", "-f", path)
	if err != nil {
		return err
	}
	if result.ExitCode != 0 {
		return fmt.Errorf("failed to remove file: %s", result.Error)
	}
	return nil
}

// RemoveDirectory 删除目录
func (ct *CLITool) RemoveDirectory(dir string) error {
	result, err := ct.Execute("rm", "-rf", dir)
	if err != nil {
		return err
	}
	if result.ExitCode != 0 {
		return fmt.Errorf("failed to remove directory: %s", result.Error)
	}
	return nil
}

// CopyFile 复制文件
func (ct *CLITool) CopyFile(src, dst string) error {
	result, err := ct.Execute("cp", src, dst)
	if err != nil {
		return err
	}
	if result.ExitCode != 0 {
		return fmt.Errorf("failed to copy file: %s", result.Error)
	}
	return nil
}

// MoveFile 移动文件
func (ct *CLITool) MoveFile(src, dst string) error {
	result, err := ct.Execute("mv", src, dst)
	if err != nil {
		return err
	}
	if result.ExitCode != 0 {
		return fmt.Errorf("failed to move file: %s", result.Error)
	}
	return nil
}

// ChangePermissions 更改权限
func (ct *CLITool) ChangePermissions(mode, path string) error {
	result, err := ct.Execute("chmod", mode, path)
	if err != nil {
		return err
	}
	if result.ExitCode != 0 {
		return fmt.Errorf("failed to change permissions: %s", result.Error)
	}
	return nil
}

// GetFileSize 获取文件大小
func (ct *CLITool) GetFileSize(path string) (int64, error) {
	result, err := ct.Execute("stat", "-f", "%z", path)
	if err != nil {
		return 0, err
	}
	if result.ExitCode != 0 {
		return 0, fmt.Errorf("failed to get file size: %s", result.Error)
	}

	var size int64
	if _, err := fmt.Sscanf(strings.TrimSpace(result.Output), "%d", &size); err != nil {
		return 0, fmt.Errorf("failed to parse file size: %w", err)
	}

	return size, nil
}

// GetFilePermissions 获取文件权限
func (ct *CLITool) GetFilePermissions(path string) (string, error) {
	result, err := ct.Execute("stat", "-f", "%Mp%Lp", path)
	if err != nil {
		return "", err
	}
	if result.ExitCode != 0 {
		return "", fmt.Errorf("failed to get file permissions: %s", result.Error)
	}

	return strings.TrimSpace(result.Output), nil
}
