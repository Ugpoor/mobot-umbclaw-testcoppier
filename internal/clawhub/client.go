package clawhub

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	DefaultClawHubURL = "https://clawhub.ai"
	DefaultTimeout    = 30 * time.Second
)

type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

type ClawHubSkillSearchResult struct {
	Score       float64 `json:"score"`
	Slug        string  `json:"slug"`
	DisplayName string  `json:"displayName"`
	Summary     string  `json:"summary,omitempty"`
	Version     string  `json:"version,omitempty"`
	UpdatedAt   int64   `json:"updatedAt,omitempty"`
}

type ClawHubSkillDetail struct {
	Skill        *Skill         `json:"skill"`
	LatestVersion *Version       `json:"latestVersion,omitempty"`
	Metadata      *Metadata      `json:"metadata,omitempty"`
	Owner         *Owner         `json:"owner,omitempty"`
}

type Skill struct {
	Slug        string            `json:"slug"`
	DisplayName string            `json:"displayName"`
	Summary     string            `json:"summary,omitempty"`
	Tags        map[string]string `json:"tags,omitempty"`
	CreatedAt   int64             `json:"createdAt"`
	UpdatedAt   int64             `json:"updatedAt"`
}

type Version struct {
	Version    string `json:"version"`
	CreatedAt  int64  `json:"createdAt"`
	Changelog  string `json:"changelog,omitempty"`
}

type Metadata struct {
	OS      []string `json:"os,omitempty"`
	Systems []string `json:"systems,omitempty"`
}

type Owner struct {
	Handle      string `json:"handle,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	Image       string `json:"image,omitempty"`
}

type ClawHubDownloadResult struct {
	ArchivePath string
	Cleanup     func() error
}

func NewClient(token string, baseURL string) *Client {
	if baseURL == "" {
		baseURL = DefaultClawHubURL
	}

	return &Client{
		BaseURL: baseURL,
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: DefaultTimeout,
		},
	}
}

func (c *Client) SearchSkills(query string, limit int) ([]ClawHubSkillSearchResult, error) {
	url := fmt.Sprintf("%s/api/v1/search", c.BaseURL)
	params := map[string]string{
		"q":     query,
		"limit": fmt.Sprintf("%d", limit),
	}

	var result struct {
		Results []ClawHubSkillSearchResult `json:"results"`
	}

	if err := c.get(url, params, &result); err != nil {
		return nil, err
	}

	return result.Results, nil
}

func (c *Client) GetSkillDetail(slug string) (*ClawHubSkillDetail, error) {
	url := fmt.Sprintf("%s/api/v1/skills/%s", c.BaseURL, slug)

	var result ClawHubSkillDetail
	if err := c.get(url, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) DownloadSkill(slug, version string) (*ClawHubDownloadResult, error) {
	// TODO: 实现技能下载逻辑
	// 1. 构建下载URL
	// 2. 发送HTTP请求
	// 3. 处理响应
	// 4. 保存到临时文件
	return nil, fmt.Errorf("download skill not implemented yet")
}

func (c *Client) UploadSkill(slug string, skillDir string) error {
	// TODO: 实现技能上传逻辑
	// 1. 打包技能目录
	// 2. 上传到 ClawHub API
	// 3. 处理响应
	return fmt.Errorf("upload skill not implemented yet")
}

// Unzip 解压 zip 文件到目标目录
func Unzip(zipPath, destDir string) error {
	// 打开 zip 文件
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("failed to open zip file: %w", err)
	}
	defer r.Close()

	// 确保目标目录存在
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	// 解压文件
	for _, f := range r.File {
		// 构建目标文件路径
		destPath := filepath.Join(destDir, f.Name)

		// 确保目标目录存在
		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}

		// 打开源文件
		src, err := f.Open()
		if err != nil {
			return fmt.Errorf("failed to open file in zip: %w", err)
		}

		// 创建目标文件
		dst, err := os.Create(destPath)
		if err != nil {
			src.Close()
			return fmt.Errorf("failed to create destination file: %w", err)
		}

		// 复制文件内容
		if _, err := io.Copy(dst, src); err != nil {
			src.Close()
			dst.Close()
			return fmt.Errorf("failed to copy file content: %w", err)
		}

		// 关闭文件
		src.Close()
		dst.Close()

		// 设置文件权限
		if err := os.Chmod(destPath, f.Mode()); err != nil {
			return fmt.Errorf("failed to set file permissions: %w", err)
		}
	}

	return nil
}

func (c *Client) get(url string, params map[string]string, result interface{}) error {
	return c.request("GET", url, params, result)
}

func (c *Client) post(url string, data interface{}, result interface{}) error {
	return c.request("POST", url, nil, result, data)
}

func (c *Client) request(method, url string, params map[string]string, result interface{}, data ...interface{}) error {
	// 构建 URL
	fullURL := url
	if params != nil && len(params) > 0 {
		fullURL += "?"
		for k, v := range params {
			fullURL += fmt.Sprintf("%s=%s&", k, v)
		}
		fullURL = fullURL[:len(fullURL)-1]
	}

	// 创建请求
	var body io.Reader
	if len(data) > 0 {
		jsonData, err := json.Marshal(data[0])
		if err != nil {
			return fmt.Errorf("failed to marshal data: %w", err)
		}
		body = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, fullURL, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// 添加 headers
	req.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.Token))
	}

	// 发送请求
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	// 检查状态码
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	// 解析响应
	if result != nil {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}
