package canvas

import (
	"fmt"
	"sync"
)

// CanvasType 画布类型
type CanvasType string

const (
	CanvasType2D   CanvasType = "2d"
	CanvasTypeWebGL CanvasType = "webgl"
	CanvasTypeWebGPU CanvasType = "webgpu"
)

// CanvasOptions 画布选项
type CanvasOptions struct {
	Width      int               `json:"width"`
	Height     int               `json:"height"`
	Type       CanvasType        `json:"type"`
	Antialias  bool              `json:"antialias"`
	Alpha      bool              `json:"alpha"`
	Options    map[string]string `json:"options"`
}

// Canvas 画布接口
type Canvas interface {
	ID() string
	Type() CanvasType
	Width() int
	Height() int
	Clear() error
	Save() error
	Restore() error
	Close() error
}

// Canvas2D 2D画布接口
type Canvas2D interface {
	Canvas
	FillStyle(style string) error
	StrokeStyle(style string) error
	LineWidth(width float64) error
	BeginPath() error
	MoveTo(x, y float64) error
	LineTo(x, y float64) error
	Arc(x, y, radius, startAngle, endAngle float64, clockwise bool) error
	Rect(x, y, width, height float64) error
	Fill() error
	Stroke() error
	FillText(text string, x, y float64) error
	StrokeText(text string, x, y float64) error
	DrawImage(image interface{}, x, y, width, height float64) error
}

// Manager 画布管理器
type Manager struct {
	canvases map[string]Canvas
	mu       sync.RWMutex
}

// NewManager 创建画布管理器
func NewManager() *Manager {
	return &Manager{
		canvases: make(map[string]Canvas),
	}
}

// CreateCanvas 创建画布
func (m *Manager) CreateCanvas(options CanvasOptions) (Canvas, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// TODO: 实现画布创建逻辑
	// 这里返回 nil，实际实现中应该创建对应类型的画布

	return nil, fmt.Errorf("canvas type not supported: %s", options.Type)
}

// GetCanvas 获取画布
func (m *Manager) GetCanvas(canvasID string) (Canvas, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	canvas, ok := m.canvases[canvasID]
	if !ok {
		return nil, fmt.Errorf("canvas not found: %s", canvasID)
	}
	return canvas, nil
}

// ListCanvases 列出所有画布
func (m *Manager) ListCanvases() []Canvas {
	m.mu.RLock()
	defer m.mu.RUnlock()

	canvases := make([]Canvas, 0, len(m.canvases))
	for _, canvas := range m.canvases {
		canvases = append(canvases, canvas)
	}
	return canvases
}

// CloseCanvas 关闭画布
func (m *Manager) CloseCanvas(canvasID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	canvas, ok := m.canvases[canvasID]
	if !ok {
		return fmt.Errorf("canvas not found: %s", canvasID)
	}

	if err := canvas.Close(); err != nil {
		return err
	}

	delete(m.canvases, canvasID)
	return nil
}

// CloseAll 关闭所有画布
func (m *Manager) CloseAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for id, canvas := range m.canvases {
		canvas.Close()
		delete(m.canvases, id)
	}
}
