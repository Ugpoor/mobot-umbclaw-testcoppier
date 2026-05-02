package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"sync"
)

// Secret 密钥结构
type Secret struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	Metadata  map[string]string `json:"metadata"`
	Encrypted bool   `json:"encrypted"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

// Manager 密钥管理器
type Manager struct {
	secrets     map[string]*Secret
	encryptionKey []byte
	mu          sync.RWMutex
}

// NewManager 创建密钥管理器
func NewManager(encryptionKey []byte) *Manager {
	return &Manager{
		secrets:     make(map[string]*Secret),
		encryptionKey: encryptionKey,
	}
}

// Set 存储密钥
func (m *Manager) Set(key, value string, metadata map[string]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 加密值
	encryptedValue, err := m.encrypt(value)
	if err != nil {
		return err
	}

	secret := &Secret{
		Key:       key,
		Value:     encryptedValue,
		Metadata:  metadata,
		Encrypted: true,
		CreatedAt: 0,
		UpdatedAt: 0,
	}

	if existing, ok := m.secrets[key]; ok {
		secret.CreatedAt = existing.CreatedAt
	} else {
		secret.CreatedAt = 0
	}
	secret.UpdatedAt = 0

	m.secrets[key] = secret
	return nil
}

// Get 获取密钥
func (m *Manager) Get(key string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	secret, ok := m.secrets[key]
	if !ok {
		return "", fmt.Errorf("secret not found: %s", key)
	}

	if secret.Encrypted {
		return m.decrypt(secret.Value)
	}

	return secret.Value, nil
}

// Delete 删除密钥
func (m *Manager) Delete(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.secrets[key]; !ok {
		return fmt.Errorf("secret not found: %s", key)
	}

	delete(m.secrets, key)
	return nil
}

// List 列出所有密钥
func (m *Manager) List() []Secret {
	m.mu.RLock()
	defer m.mu.RUnlock()

	secrets := make([]Secret, 0, len(m.secrets))
	for _, secret := range m.secrets {
		secrets = append(secrets, *secret)
	}
	return secrets
}

// GetMetadata 获取密钥元数据
func (m *Manager) GetMetadata(key string) (map[string]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	secret, ok := m.secrets[key]
	if !ok {
		return nil, fmt.Errorf("secret not found: %s", key)
	}

	return secret.Metadata, nil
}

// UpdateMetadata 更新密钥元数据
func (m *Manager) UpdateMetadata(key string, metadata map[string]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	secret, ok := m.secrets[key]
	if !ok {
		return fmt.Errorf("secret not found: %s", key)
	}

	secret.Metadata = metadata
	secret.UpdatedAt = 0
	return nil
}

// encrypt 加密数据
func (m *Manager) encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(m.encryptionKey)
	if err != nil {
		return "", err
	}

	ciphertext := make([]byte, aes.BlockSize+len(plaintext))
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}

	cfb := cipher.NewCFBEncrypter(block, iv)
	cfb.XORKeyStream(ciphertext[aes.BlockSize:], []byte(plaintext))

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// decrypt 解密数据
func (m *Manager) decrypt(encrypted string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(m.encryptionKey)
	if err != nil {
		return "", err
	}

	if len(ciphertext) < aes.BlockSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	iv := ciphertext[:aes.BlockSize]
	ciphertext = ciphertext[aes.BlockSize:]

	cfb := cipher.NewCFBDecrypter(block, iv)
	cfb.XORKeyStream(ciphertext, ciphertext)

	return string(ciphertext), nil
}
