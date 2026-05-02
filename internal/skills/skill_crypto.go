package skills

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"time"
)

// Token 令牌结构
type Token struct {
	TokenID       string `json:"token_id"`
	IssuerID      string `json:"issuer_id"`
	UserID        string `json:"user_id"`
	SkillID       string `json:"skill_id"`
	ExpiresAt     string `json:"expires_at"`
	Permissions   []string `json:"permissions"`
	EncryptedData string `json:"encrypted_data"`
	Signature     string `json:"signature"`
}

// EncryptSkill 加密技能
func EncryptSkill(inputPath, outputPath, issuerToken string) error {
	// 验证发行者 Token
	if !validateIssuerToken(issuerToken) {
		return fmt.Errorf("invalid issuer token")
	}

	// 读取技能文件
	content, err := ioutil.ReadFile(inputPath)
	if err != nil {
		return err
	}

	// 生成随机 AES 密钥
	aesKey, err := generateAESKey()
	if err != nil {
		return err
	}

	// 加密技能内容
	encryptedContent, iv, err := encryptAES(content, aesKey)
	if err != nil {
		return err
	}

	// 生成技能 ID
	skillID := generateSkillID()

	// 生成技能元数据
	meta := SkillMeta{
		ID:           skillID,
		Name:         "Encrypted Skill",
		Version:      "1.0.0",
		IssuerID:     getIssuerID(issuerToken),
		EncryptedKey: base64.StdEncoding.EncodeToString(aesKey),
		IV:           base64.StdEncoding.EncodeToString(iv),
		CreatedAt:    time.Now().Format(time.RFC3339),
	}

	// 写入加密文件
	if err := ioutil.WriteFile(outputPath, encryptedContent, 0644); err != nil {
		return err
	}

	// 写入元数据文件
	metaPath := outputPath + ".meta"
	metaData, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	if err := ioutil.WriteFile(metaPath, metaData, 0644); err != nil {
		return err
	}

	return nil
}

// DecryptSkill 解密技能
func DecryptSkill(skillPath, userToken string) ([]byte, error) {
	// 验证用户 Token
	_, err := validateUserToken(userToken)
	if err != nil {
		return nil, err
	}

	// 读取加密技能文件
	encryptedContent, err := ioutil.ReadFile(skillPath)
	if err != nil {
		return nil, err
	}

	// 读取元数据文件
	metaPath := skillPath + ".meta"
	metaData, err := ioutil.ReadFile(metaPath)
	if err != nil {
		return nil, err
	}

	var meta SkillMeta
	if err := json.Unmarshal(metaData, &meta); err != nil {
		return nil, err
	}

	// 从 Token 中获取 AES 密钥
	aesKey, err := getAESKeyFromToken(userToken, meta.EncryptedKey)
	if err != nil {
		return nil, err
	}

	// 解码 IV
	iv, err := base64.StdEncoding.DecodeString(meta.IV)
	if err != nil {
		return nil, err
	}

	// 解密技能内容
	content, err := decryptAES(encryptedContent, aesKey, iv)
	if err != nil {
		return nil, err
	}

	return content, nil
}

// CreateUserToken 创建用户 Token
func CreateUserToken(skillID, userID, issuerToken string) (string, error) {
	// 验证发行者 Token
	if !validateIssuerToken(issuerToken) {
		return "", fmt.Errorf("invalid issuer token")
	}

	// 生成 Token 数据
	tokenData := Token{
		TokenID:     generateTokenID(),
		IssuerID:    getIssuerID(issuerToken),
		UserID:      userID,
		SkillID:     skillID,
		ExpiresAt:   time.Now().Add(365 * 24 * time.Hour).Format(time.RFC3339),
		Permissions: []string{"read", "execute"},
	}

	// 加密数据
	encryptedData, err := encryptTokenData(tokenData, getIssuerPrivateKey(issuerToken))
	if err != nil {
		return "", err
	}
	tokenData.EncryptedData = encryptedData

	// 签名 Token
	signature, err := signToken(tokenData, getIssuerPrivateKey(issuerToken))
	if err != nil {
		return "", err
	}
	tokenData.Signature = signature

	// 序列化 Token
	tokenJSON, err := json.Marshal(tokenData)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(tokenJSON), nil
}

// 生成 AES 密钥
func generateAESKey() ([]byte, error) {
	key := make([]byte, 32) // 256 bits
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	return key, nil
}

// AES 加密
func encryptAES(data, key []byte) ([]byte, []byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, err
	}

	// 生成 IV
	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, nil, err
	}

	// 加密
	ciphertext := make([]byte, len(data))
	stream := cipher.NewCTR(block, iv)
	stream.XORKeyStream(ciphertext, data)

	return ciphertext, iv, nil
}

// AES 解密
func decryptAES(data, key, iv []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	// 解密
	plaintext := make([]byte, len(data))
	stream := cipher.NewCTR(block, iv)
	stream.XORKeyStream(plaintext, data)

	return plaintext, nil
}

// 生成技能 ID
func generateSkillID() string {
	return fmt.Sprintf("skill-%d", time.Now().UnixNano())
}

// 生成 Token ID
func generateTokenID() string {
	return fmt.Sprintf("token-%d", time.Now().UnixNano())
}

// 验证发行者 Token
func validateIssuerToken(token string) bool {
	// 解码 Token
	decoded, err := base64.StdEncoding.DecodeString(token)
	if err != nil {
		return false
	}

	var tokenData Token
	if err := json.Unmarshal(decoded, &tokenData); err != nil {
		return false
	}

	// 验证 Token 是否过期
	expiresAt, err := time.Parse(time.RFC3339, tokenData.ExpiresAt)
	if err != nil {
		return false
	}

	if time.Now().After(expiresAt) {
		return false
	}

	// 验证签名
	// TODO: 实现签名验证

	return true
}

// 验证用户 Token
func validateUserToken(token string) (*Token, error) {
	// 解码 Token
	decoded, err := base64.StdEncoding.DecodeString(token)
	if err != nil {
		return nil, err
	}

	var tokenData Token
	if err := json.Unmarshal(decoded, &tokenData); err != nil {
		return nil, err
	}

	// 验证 Token 是否过期
	expiresAt, err := time.Parse(time.RFC3339, tokenData.ExpiresAt)
	if err != nil {
		return nil, err
	}

	if time.Now().After(expiresAt) {
		return nil, fmt.Errorf("token expired")
	}

	// 验证签名
	// TODO: 实现签名验证

	return &tokenData, nil
}

// 获取发行者 ID
func getIssuerID(token string) string {
	// 解码 Token
	decoded, err := base64.StdEncoding.DecodeString(token)
	if err != nil {
		return "issuer-1"
	}

	var tokenData Token
	if err := json.Unmarshal(decoded, &tokenData); err != nil {
		return "issuer-1"
	}

	return tokenData.IssuerID
}

// 获取发行者私钥
func getIssuerPrivateKey(token string) *rsa.PrivateKey {
	// TODO: 实现获取发行者私钥
	// 这里返回 nil，实际实现中应该从安全存储中获取
	return nil
}

// 加密 Token 数据
func encryptTokenData(token Token, privateKey *rsa.PrivateKey) (string, error) {
	// 序列化 Token 数据
	data, err := json.Marshal(token)
	if err != nil {
		return "", err
	}

	// 生成随机密钥
	key, err := generateAESKey()
	if err != nil {
		return "", err
	}

	// 加密数据
	encrypted, _, err := encryptAES(data, key)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(encrypted), nil
}

// 签名 Token
func signToken(token Token, privateKey *rsa.PrivateKey) (string, error) {
	// 序列化 Token 数据
	data, err := json.Marshal(token)
	if err != nil {
		return "", err
	}

	// 计算哈希
	hash := sha256.Sum256(data)

	// 签名
	// TODO: 实现 RSA 签名
	// 这里返回空字符串，实际实现中应该使用私钥签名

	return base64.StdEncoding.EncodeToString(hash[:]), nil
}

// 从 Token 中获取 AES 密钥
func getAESKeyFromToken(token, encryptedKey string) ([]byte, error) {
	// 解码加密的密钥
	decodedKey, err := base64.StdEncoding.DecodeString(encryptedKey)
	if err != nil {
		return nil, err
	}

	// 这里简化实现，实际应该使用 Token 中的信息解密密钥
	// TODO: 实现密钥解密

	return decodedKey, nil
}
