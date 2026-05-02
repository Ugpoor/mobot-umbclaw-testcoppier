package browser

import (
	"fmt"
	"sync"
)

// BrowserType 浏览器类型
type BrowserType string

const (
	BrowserTypeChrome  BrowserType = "chrome"
	BrowserTypeFirefox BrowserType = "firefox"
	BrowserTypeEdge    BrowserType = "edge"
	BrowserTypeSafari  BrowserType = "safari"
)

// BrowserOptions 浏览器选项
type BrowserOptions struct {
	Headless    bool              `json:"headless"`
	Width       int               `json:"width"`
	Height      int               `json:"height"`
	UserAgent   string            `json:"user_agent"`
	Proxy       string            `json:"proxy"`
	Extensions  []string          `json:"extensions"`
	Preferences map[string]string `json:"preferences"`
}

// PageOptions 页面选项
type PageOptions struct {
	Timeout     int               `json:"timeout"`
	WaitUntil   string            `json:"wait_until"`
	ExtraHeaders map[string]string `json:"extra_headers"`
}

// Element 元素
type Element struct {
	ID        string            `json:"id"`
	Tag       string            `json:"tag"`
	Text      string            `json:"text"`
	Attributes map[string]string `json:"attributes"`
	XPath     string            `json:"xpath"`
	Selector  string            `json:"selector"`
}

// Browser 浏览器接口
type Browser interface {
	ID() string
	Type() BrowserType
	Open() error
	Close() error
	NewPage(url string, options PageOptions) (Page, error)
	Pages() []Page
	IsOpen() bool
}

// Page 页面接口
type Page interface {
	ID() string
	URL() string
	Navigate(url string) error
	Back() error
	Forward() error
	Reload() error
	WaitForSelector(selector string, timeout int) error
	WaitForXPath(xpath string, timeout int) error
	Click(selector string) error
	Type(selector string, text string) error
	GetText(selector string) (string, error)
	GetAttribute(selector string, attribute string) (string, error)
	Screenshot(path string) error
	Evaluate(script string) (interface{}, error)
	Close() error
}

// Manager 浏览器管理器
type Manager struct {
	browsers map[string]Browser
	mu       sync.RWMutex
}

// NewManager 创建浏览器管理器
func NewManager() *Manager {
	return &Manager{
		browsers: make(map[string]Browser),
	}
}

// CreateBrowser 创建浏览器
func (m *Manager) CreateBrowser(browserType BrowserType, options BrowserOptions) (Browser, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// TODO: 实现浏览器创建逻辑
	// 这里返回 nil，实际实现中应该创建对应类型的浏览器

	return nil, fmt.Errorf("browser type not supported: %s", browserType)
}

// GetBrowser 获取浏览器
func (m *Manager) GetBrowser(browserID string) (Browser, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	browser, ok := m.browsers[browserID]
	if !ok {
		return nil, fmt.Errorf("browser not found: %s", browserID)
	}
	return browser, nil
}

// ListBrowsers 列出所有浏览器
func (m *Manager) ListBrowsers() []Browser {
	m.mu.RLock()
	defer m.mu.RUnlock()

	browsers := make([]Browser, 0, len(m.browsers))
	for _, browser := range m.browsers {
		browsers = append(browsers, browser)
	}
	return browsers
}

// CloseBrowser 关闭浏览器
func (m *Manager) CloseBrowser(browserID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	browser, ok := m.browsers[browserID]
	if !ok {
		return fmt.Errorf("browser not found: %s", browserID)
	}

	if err := browser.Close(); err != nil {
		return err
	}

	delete(m.browsers, browserID)
	return nil
}

// CloseAll 关闭所有浏览器
func (m *Manager) CloseAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for id, browser := range m.browsers {
		browser.Close()
		delete(m.browsers, id)
	}
}
