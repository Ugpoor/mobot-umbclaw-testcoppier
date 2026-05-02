package security

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// AuthProfile 认证配置文件
type AuthProfile struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Type        string            `json:"type"`
	Config      map[string]interface{} `json:"config"`
	Enabled     bool              `json:"enabled"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// AuthType 认证类型
type AuthType string

const (
	AuthTypeAPIKey      AuthType = "api_key"
	AuthTypeOAuth2      AuthType = "oauth2"
	AuthTypeBasic       AuthType = "basic"
	AuthTypeJWT         AuthType = "jwt"
	AuthTypeAPIKeyPair  AuthType = "api_key_pair"
	AuthTypeBearer      AuthType = "bearer"
)

// AuthManager 认证管理器
type AuthManager struct {
	profiles map[string]*AuthProfile
	mu       sync.RWMutex
}

// NewAuthManager 创建认证管理器实例
func NewAuthManager() *AuthManager {
	return &AuthManager{
		profiles: make(map[string]*AuthProfile),
	}
}

// CreateProfile 创建认证配置文件
func (am *AuthManager) CreateProfile(profile *AuthProfile) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	if profile.ID == "" {
		return fmt.Errorf("profile ID is required")
	}

	if _, exists := am.profiles[profile.ID]; exists {
		return fmt.Errorf("profile with ID %s already exists", profile.ID)
	}

	now := time.Now()
	profile.CreatedAt = now
	profile.UpdatedAt = now

	am.profiles[profile.ID] = profile
	return nil
}

// UpdateProfile 更新认证配置文件
func (am *AuthManager) UpdateProfile(profile *AuthProfile) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	if profile.ID == "" {
		return fmt.Errorf("profile ID is required")
	}

	existing, exists := am.profiles[profile.ID]
	if !exists {
		return fmt.Errorf("profile with ID %s not found", profile.ID)
	}

	profile.CreatedAt = existing.CreatedAt
	profile.UpdatedAt = time.Now()

	am.profiles[profile.ID] = profile
	return nil
}

// GetProfile 获取认证配置文件
func (am *AuthManager) GetProfile(id string) (*AuthProfile, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	profile, exists := am.profiles[id]
	if !exists {
		return nil, fmt.Errorf("profile with ID %s not found", id)
	}

	return profile, nil
}

// DeleteProfile 删除认证配置文件
func (am *AuthManager) DeleteProfile(id string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	if _, exists := am.profiles[id]; !exists {
		return fmt.Errorf("profile with ID %s not found", id)
	}

	delete(am.profiles, id)
	return nil
}

// ListProfiles 列出所有认证配置文件
func (am *AuthManager) ListProfiles() []*AuthProfile {
	am.mu.RLock()
	defer am.mu.RUnlock()

	profiles := make([]*AuthProfile, 0, len(am.profiles))
	for _, profile := range am.profiles {
		profiles = append(profiles, profile)
	}

	return profiles
}

// ListProfilesByType 按类型列出认证配置文件
func (am *AuthManager) ListProfilesByType(authType string) []*AuthProfile {
	am.mu.RLock()
	defer am.mu.RUnlock()

	var profiles []*AuthProfile
	for _, profile := range am.profiles {
		if profile.Type == authType {
			profiles = append(profiles, profile)
		}
	}

	return profiles
}

// EnableProfile 启用认证配置文件
func (am *AuthManager) EnableProfile(id string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	profile, exists := am.profiles[id]
	if !exists {
		return fmt.Errorf("profile with ID %s not found", id)
	}

	profile.Enabled = true
	profile.UpdatedAt = time.Now()

	return nil
}

// DisableProfile 禁用认证配置文件
func (am *AuthManager) DisableProfile(id string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	profile, exists := am.profiles[id]
	if !exists {
		return fmt.Errorf("profile with ID %s not found", id)
	}

	profile.Enabled = false
	profile.UpdatedAt = time.Now()

	return nil
}

// ValidateProfile 验证认证配置文件
func (am *AuthManager) ValidateProfile(profile *AuthProfile) error {
	if profile.ID == "" {
		return fmt.Errorf("profile ID is required")
	}

	if profile.Name == "" {
		return fmt.Errorf("profile name is required")
	}

	if profile.Type == "" {
		return fmt.Errorf("profile type is required")
	}

	// 验证配置
	if err := am.validateConfig(profile.Type, profile.Config); err != nil {
		return err
	}

	return nil
}

// validateConfig 验证配置
func (am *AuthManager) validateConfig(authType string, config map[string]interface{}) error {
	switch authType {
	case string(AuthTypeAPIKey):
		if _, ok := config["api_key"]; !ok {
			return fmt.Errorf("api_key is required for API key authentication")
		}
	case string(AuthTypeOAuth2):
		if _, ok := config["client_id"]; !ok {
			return fmt.Errorf("client_id is required for OAuth2 authentication")
		}
		if _, ok := config["client_secret"]; !ok {
			return fmt.Errorf("client_secret is required for OAuth2 authentication")
		}
		if _, ok := config["token_url"]; !ok {
			return fmt.Errorf("token_url is required for OAuth2 authentication")
		}
	case string(AuthTypeBasic):
		if _, ok := config["username"]; !ok {
			return fmt.Errorf("username is required for basic authentication")
		}
		if _, ok := config["password"]; !ok {
			return fmt.Errorf("password is required for basic authentication")
		}
	case string(AuthTypeJWT):
		if _, ok := config["secret"]; !ok {
			return fmt.Errorf("secret is required for JWT authentication")
		}
	case string(AuthTypeAPIKeyPair):
		if _, ok := config["api_key"]; !ok {
			return fmt.Errorf("api_key is required for API key pair authentication")
		}
		if _, ok := config["api_secret"]; !ok {
			return fmt.Errorf("api_secret is required for API key pair authentication")
		}
	case string(AuthTypeBearer):
		if _, ok := config["token"]; !ok {
			return fmt.Errorf("token is required for bearer authentication")
		}
	default:
		return fmt.Errorf("unsupported authentication type: %s", authType)
	}

	return nil
}

// ExportProfiles 导出认证配置文件
func (am *AuthManager) ExportProfiles() (string, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	profiles := make([]*AuthProfile, 0, len(am.profiles))
	for _, profile := range am.profiles {
		profiles = append(profiles, profile)
	}

	data, err := json.MarshalIndent(profiles, "", "  ")
	if err != nil {
		return "", err
	}

	return string(data), nil
}

// ImportProfiles 导入认证配置文件
func (am *AuthManager) ImportProfiles(data string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	var profiles []*AuthProfile
	if err := json.Unmarshal([]byte(data), &profiles); err != nil {
		return err
	}

	for _, profile := range profiles {
		if err := am.ValidateProfile(profile); err != nil {
			return fmt.Errorf("invalid profile %s: %w", profile.ID, err)
		}

		am.profiles[profile.ID] = profile
	}

	return nil
}

// GetAuthType 获取认证类型
func (am *AuthManager) GetAuthType(id string) (string, error) {
	profile, err := am.GetProfile(id)
	if err != nil {
		return "", err
	}

	return profile.Type, nil
}

// IsProfileEnabled 检查认证配置文件是否启用
func (am *AuthManager) IsProfileEnabled(id string) (bool, error) {
	profile, err := am.GetProfile(id)
	if err != nil {
		return false, err
	}

	return profile.Enabled, nil
}
