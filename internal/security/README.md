# 认证与安全系统 (Authentication & Security)

mobot 的认证与安全系统提供了完整的安全管理功能，包括密钥管理、认证配置、执行审批和安全策略。

## 目录结构

```
internal/
├── secrets/           # 密钥管理
│   └── secrets.go     # 密钥管理核心
├── security/          # 安全系统
│   ├── auth.go        # 认证配置管理
│   ├── exec_approval.go # 执行审批管理
│   ├── policy.go      # 安全策略管理
│   └── README.md      # 本文件
```

## 功能模块

### 1. 密钥管理 (Secrets)

密钥管理器用于安全存储和管理敏感信息，如 API 密钥、密码等。

#### 主要功能
- **安全存储**：使用 AES 加密算法加密存储敏感信息
- **密钥管理**：支持添加、获取、删除和列出密钥
- **元数据管理**：为密钥添加自定义元数据
- **线程安全**：使用互斥锁保证并发安全

#### 使用示例

```go
import (
	"github.com/mobot/mobot/internal/secrets"
)

// 创建密钥管理器
encryptionKey := []byte("your-encryption-key") // 生产环境中应使用安全的密钥管理
manager := secrets.NewManager(encryptionKey)

// 存储密钥
err := manager.Set("api_key", "your-api-key", map[string]string{
	"service": "example.com",
	"expires": "2024-12-31",
})

// 获取密钥
value, err := manager.Get("api_key")

// 删除密钥
err := manager.Delete("api_key")

// 列出所有密钥
allSecrets := manager.List()
```

### 2. 认证配置 (Authentication Profiles)

认证配置管理器用于管理不同类型的认证配置文件，支持多种认证方式。

#### 支持的认证类型
- `api_key`：API 密钥认证
- `oauth2`：OAuth 2.0 认证
- `basic`：基本认证（用户名/密码）
- `jwt`：JWT 令牌认证
- `api_key_pair`：API 密钥对认证
- `bearer`：Bearer 令牌认证

#### 主要功能
- **配置管理**：创建、更新、删除和列出认证配置
- **状态管理**：启用/禁用认证配置
- **验证**：验证认证配置的有效性
- **导入/导出**：支持配置的导入和导出

#### 使用示例

```go
import (
	"github.com/mobot/mobot/internal/security"
)

// 创建认证管理器
authManager := security.NewAuthManager()

// 创建 API 密钥认证配置
apiKeyProfile := &security.AuthProfile{
	ID:          "api-key-1",
	Name:        "Example API Key",
	Description: "API key for example service",
	Type:        string(security.AuthTypeAPIKey),
	Config: map[string]interface{}{
		"api_key": "your-api-key",
	},
	Enabled: true,
}

// 添加认证配置
err := authManager.CreateProfile(apiKeyProfile)

// 获取认证配置
profile, err := authManager.GetProfile("api-key-1")

// 启用/禁用认证配置
err := authManager.EnableProfile("api-key-1")
err := authManager.DisableProfile("api-key-1")

// 列出所有认证配置
profiles := authManager.ListProfiles()

// 按类型列出认证配置
oauthProfiles := authManager.ListProfilesByType(string(security.AuthTypeOAuth2))
```

### 3. 执行审批 (Execution Approvals)

执行审批系统用于管理需要审批的执行操作，确保敏感操作得到适当的授权。

#### 审批状态
- `pending`：待审批
- `approved`：已批准
- `rejected`：已拒绝
- `expired`：已过期
- `cancelled`：已取消

#### 主要功能
- **审批管理**：创建、获取、更新和删除审批
- **审批操作**：批准、拒绝、取消审批
- **状态管理**：自动处理过期审批
- **统计**：按状态统计审批数量

#### 使用示例

```go
import (
	"github.com/mobot/mobot/internal/security"
	"time"
)

// 创建执行审批管理器（24小时过期）
execManager := security.NewExecApprovalManager(24 * time.Hour)

// 创建执行审批
approval := &security.ExecApproval{
	ID:      "approval-1",
	Command: "rm",
	Args:    []string("-rf", "/tmp/data"),
	User:    "admin",
	Reason:  "Clean up temporary data",
	Metadata: map[string]interface{}{
		"environment": "production",
	},
}

// 添加审批
err := execManager.CreateApproval(approval)

// 批准审批
err := execManager.Approve("approval-1", "manager", "Approved for maintenance")

// 拒绝审批
err := execManager.Reject("approval-1", "manager", "Risk too high")

// 检查审批状态
isApproved, err := execManager.IsApproved("approval-1")

// 获取待处理的审批
pendingApprovals := execManager.GetPendingApprovals()
```

### 4. 安全策略 (Security Policies)

安全策略系统用于定义和评估安全规则，控制系统的访问和操作权限。

#### 策略类型
- `execution`：执行策略
- `file`：文件操作策略
- `network`：网络操作策略
- `resource`：资源使用策略
- `authentication`：认证策略
- `approval`：审批策略

#### 策略动作
- `allow`：允许操作
- `deny`：拒绝操作
- `audit`：记录操作
- `approval`：需要审批

#### 主要功能
- **策略管理**：创建、更新、删除和列出策略
- **策略评估**：根据上下文评估策略
- **优先级管理**：支持策略优先级
- **统计**：获取策略统计信息

#### 使用示例

```go
import (
	"github.com/mobot/mobot/internal/security"
)

// 创建策略管理器
policyManager := security.NewPolicyManager()

// 创建安全策略
policy := &security.Policy{
	ID:          "policy-1",
	Name:        "Deny Root Commands",
	Description: "Prevent running commands as root",
	Type:        string(security.PolicyTypeExecution),
	Action:      string(security.PolicyActionDeny),
	Conditions: map[string]interface{}{
		"user": "root",
	},
	Priority: 100,
	Enabled:  true,
}

// 添加策略
err := policyManager.CreatePolicy(policy)

// 评估策略
context := map[string]interface{}{
	"user":    "root",
	"command": "rm",
}
	action, matchingPolicy, err := policyManager.Evaluate(context)

// 启用/禁用策略
err := policyManager.EnablePolicy("policy-1")
err := policyManager.DisablePolicy("policy-1")

// 按优先级获取策略
policiesByPriority := policyManager.GetPolicyByPriority()

// 获取策略统计信息
stats := policyManager.GetPolicyStatistics()
```

## 安全最佳实践

1. **密钥管理**
   - 使用环境变量或专用密钥管理服务存储加密密钥
   - 定期轮换密钥
   - 限制密钥访问权限

2. **认证配置**
   - 使用强密码和密钥
   - 定期更新认证信息
   - 为不同服务使用不同的认证配置

3. **执行审批**
   - 对敏感操作启用审批流程
   - 设置合理的审批过期时间
   - 记录所有审批操作

4. **安全策略**
   - 实施最小权限原则
   - 定期审查和更新策略
   - 对高风险操作设置更高的优先级策略

## 性能优化

- **缓存**：对频繁访问的认证配置和策略使用缓存
- **批量操作**：支持批量创建和更新配置
- **异步处理**：对审批过期检查等操作使用异步处理
- **索引**：对策略条件使用索引以提高评估速度

## 错误处理

- **详细的错误信息**：提供清晰的错误消息
- **错误日志**：记录安全相关的错误
- **重试机制**：对临时错误实现重试逻辑
- **告警**：对安全事件设置告警机制

## 集成示例

### 与工具系统集成

```go
import (
	"github.com/mobot/mobot/internal/security"
	"github.com/mobot/mobot/internal/tools"
)

// 检查命令执行权限
func checkCommandPermission(user string, command string) (bool, error) {
	context := map[string]interface{}{
		"user":    user,
		"command": command,
	}
	
	action, _, err := policyManager.Evaluate(context)
	if err != nil {
		return false, err
	}
	
	return action == security.PolicyActionAllow, nil
}

// 执行需要审批的命令
func executeWithApproval(user string, command string, args []string) error {
	// 创建审批
	approval := &security.ExecApproval{
		ID:      generateID(),
		Command: command,
		Args:    args,
		User:    user,
		Reason:  "Command execution",
	}
	
	err := execManager.CreateApproval(approval)
	if err != nil {
		return err
	}
	
	// 等待审批（实际应用中可能需要异步处理）
	// ...
	
	// 检查审批状态
	isApproved, err := execManager.IsApproved(approval.ID)
	if err != nil {
		return err
	}
	
	if !isApproved {
		return fmt.Errorf("command execution not approved")
	}
	
	// 执行命令
	return tools.CLITool.Execute(command, args...)
}
```

### 与智能体系统集成

```go
import (
	"github.com/mobot/mobot/internal/security"
	"github.com/mobot/mobot/internal/agent"
)

// 检查智能体权限
func checkAgentPermission(agentID string, action string, resource string) (bool, error) {
	context := map[string]interface{}{
		"agent_id": agentID,
		"action":   action,
		"resource": resource,
	}
	
	action, _, err := policyManager.Evaluate(context)
	if err != nil {
		return false, err
	}
	
	return action == security.PolicyActionAllow, nil
}
```

## 总结

mobot 的认证与安全系统提供了全面的安全管理功能，包括：

- **密钥管理**：安全存储敏感信息
- **认证配置**：支持多种认证方式
- **执行审批**：控制敏感操作的执行
- **安全策略**：定义和评估安全规则

这些功能共同构成了一个完整的安全体系，确保系统的安全性和可靠性。
