package cli

import (
	"fmt"
	"github.com/urfave/cli/v2"
)

// 注意：所有CLI命令函数已在以下文件中实现：
// - commands_impl.go: 核心功能命令（智能体、会话、技能管理）
// - commands_remaining.go: 系统和网关管理命令
// - commands_all.go: 其他所有命令
//
// 本文件保留为兼容性占位符

// ensureImported 确保导入的包被使用
func ensureImported() {
	_ = fmt.Println
	_ = cli.Context{}
}
