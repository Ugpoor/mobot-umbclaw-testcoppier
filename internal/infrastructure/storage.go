package infrastructure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// StorageBackend 存储后端类型
type StorageBackend string

const (
	StorageBackendFile   StorageBackend = "file"
	StorageBackendMemory StorageBackend = "memory"
	StorageBackendRedis  StorageBackend = "redis"
	StorageBackendS3     StorageBackend = "s3"
)

// StorageConfig 存储配置
type StorageConfig struct {
	Backend      StorageBackend `json:"backend"`
	BasePath     string         `json:"base_path"`
	RedisURL     string         `json:"redis_url"`
	BucketName   string         `json:"bucket_name"`
	AccessKey    string         `json:"access_key"`
	SecretKey    string         `json:"secret_key"`
	Endpoint     string         `json:"endpoint"`
	Region       string         `json:"region"`
	CacheEnabled bool           `json:"cache_enabled"`
	CacheSize    int            `json:"cache_size"`
}

// Storage 存储管理结构
type Storage struct {
	config    StorageConfig
	logger    *Logger
	backend   StorageBackend
	basePath  string
	cache     map[string][]byte
	cacheMu   sync.RWMutex
	cacheSize int
}

// NewStorageFromConfig 从配置创建存储管理实例
func NewStorageFromConfig(config *Config, logger *Logger) *Storage {
	storageConfig := loadStorageConfig(config)
	return NewStorage(storageConfig, logger)
}

// loadStorageConfig 加载存储配置
func loadStorageConfig(config *Config) StorageConfig {
	return StorageConfig{
		Backend:      StorageBackend(config.GetString("storage.type")),
		BasePath:     config.GetString("storage.path"),
		RedisURL:     config.GetString("storage.redisUrl"),
		CacheEnabled: true,
		CacheSize:    100,
	}
}

// NewStorage 创建存储管理实例
func NewStorage(config StorageConfig, logger *Logger) *Storage {
	if config.Backend == "" {
		config.Backend = StorageBackendFile
	}

	if config.BasePath == "" && config.Backend == StorageBackendFile {
		config.BasePath = "./data"
	}

	if config.CacheSize <= 0 {
		config.CacheSize = 100
	}

	if config.Backend == StorageBackendFile {
		if err := os.MkdirAll(config.BasePath, 0755); err != nil {
			logger.Error("Failed to create storage directory: %v", err)
		}
	}

	return &Storage{
		config:    config,
		logger:    logger,
		backend:   config.Backend,
		basePath:  config.BasePath,
		cache:     make(map[string][]byte),
		cacheSize: config.CacheSize,
	}
}

// SaveFile 保存文件到指定路径
func (s *Storage) SaveFile(path string, data interface{}) error {
	// 序列化数据
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	// 保存到存储后端
	err = s.saveToBackend(path, jsonData)
	if err != nil {
		return fmt.Errorf("failed to save file: %w", err)
	}

	// 更新缓存
	s.updateCache(path, jsonData)

	s.logger.Info("File saved: %s", path)
	return nil
}

// LoadFile 从指定路径加载文件
func (s *Storage) LoadFile(path string, data interface{}) error {
	// 尝试从缓存加载
	if s.config.CacheEnabled {
		if cachedData, found := s.getFromCache(path); found {
			s.logger.Debug("Loading file from cache: %s", path)
			if err := json.Unmarshal(cachedData, data); err != nil {
				return fmt.Errorf("failed to unmarshal cached data: %w", err)
			}
			return nil
		}
	}

	// 从存储后端加载
	dataBytes, err := s.loadFromBackend(path)
	if err != nil {
		return fmt.Errorf("failed to load file: %w", err)
	}

	// 反序列化数据
	if err := json.Unmarshal(dataBytes, data); err != nil {
		return fmt.Errorf("failed to unmarshal data: %w", err)
	}

	// 更新缓存
	s.updateCache(path, dataBytes)

	s.logger.Info("File loaded: %s", path)
	return nil
}

// DeleteFile 删除指定路径的文件
func (s *Storage) DeleteFile(path string) error {
	// 从存储后端删除
	err := s.deleteFromBackend(path)
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	// 从缓存删除
	s.removeFromCache(path)

	s.logger.Info("File deleted: %s", path)
	return nil
}

// ListFiles 列出指定目录下的所有文件
func (s *Storage) ListFiles(dir string) ([]string, error) {
	files, err := s.listFromBackend(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}

	return files, nil
}

// Exists 检查文件是否存在
func (s *Storage) Exists(path string) bool {
	exists, err := s.existsInBackend(path)
	if err != nil {
		s.logger.Error("Error checking file existence: %v", err)
		return false
	}

	return exists
}

// ReadFile 读取文件内容
func (s *Storage) ReadFile(path string) ([]byte, error) {
	// 尝试从缓存读取
	if s.config.CacheEnabled {
		if cachedData, found := s.getFromCache(path); found {
			s.logger.Debug("Reading file from cache: %s", path)
			return cachedData, nil
		}
	}

	// 从存储后端读取
	data, err := s.loadFromBackend(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// 更新缓存
	s.updateCache(path, data)

	return data, nil
}

// WriteFile 写入文件内容
func (s *Storage) WriteFile(path string, data []byte) error {
	// 保存到存储后端
	err := s.saveToBackend(path, data)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	// 更新缓存
	s.updateCache(path, data)

	s.logger.Info("File written: %s", path)
	return nil
}

// CopyFile 复制文件
func (s *Storage) CopyFile(srcPath, dstPath string) error {
	// 读取源文件
	data, err := s.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("failed to read source file: %w", err)
	}

	// 写入目标文件
	err = s.WriteFile(dstPath, data)
	if err != nil {
		return fmt.Errorf("failed to write destination file: %w", err)
	}

	s.logger.Info("File copied: %s -> %s", srcPath, dstPath)
	return nil
}

// MoveFile 移动文件
func (s *Storage) MoveFile(srcPath, dstPath string) error {
	// 复制文件
	err := s.CopyFile(srcPath, dstPath)
	if err != nil {
		return err
	}

	// 删除源文件
	err = s.DeleteFile(srcPath)
	if err != nil {
		return fmt.Errorf("failed to delete source file: %w", err)
	}

	s.logger.Info("File moved: %s -> %s", srcPath, dstPath)
	return nil
}

// CreateDirectory 创建目录
func (s *Storage) CreateDirectory(dir string) error {
	err := s.createDirectoryInBackend(dir)
	if err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	s.logger.Info("Directory created: %s", dir)
	return nil
}

// DeleteDirectory 删除目录
func (s *Storage) DeleteDirectory(dir string) error {
	// 列出目录下的所有文件
	files, err := s.ListFiles(dir)
	if err != nil {
		return fmt.Errorf("failed to list files in directory: %w", err)
	}

	// 删除所有文件
	for _, file := range files {
		if err := s.DeleteFile(file); err != nil {
			s.logger.Error("Failed to delete file %s: %v", file, err)
		}
	}

	// 删除目录
	err = s.deleteDirectoryInBackend(dir)
	if err != nil {
		return fmt.Errorf("failed to delete directory: %w", err)
	}

	s.logger.Info("Directory deleted: %s", dir)
	return nil
}

// GetFileInfo 获取文件信息
func (s *Storage) GetFileInfo(path string) (os.FileInfo, error) {
	info, err := s.getFileInfoInBackend(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	return info, nil
}

// GetFileSize 获取文件大小
func (s *Storage) GetFileSize(path string) (int64, error) {
	info, err := s.GetFileInfo(path)
	if err != nil {
		return 0, err
	}

	return info.Size(), nil
}

// GetFileModTime 获取文件修改时间
func (s *Storage) GetFileModTime(path string) (time.Time, error) {
	info, err := s.GetFileInfo(path)
	if err != nil {
		return time.Time{}, err
	}

	return info.ModTime(), nil
}

// saveToBackend 保存到存储后端
func (s *Storage) saveToBackend(path string, data []byte) error {
	switch s.backend {
	case StorageBackendFile:
		return s.saveToFileBackend(path, data)
	case StorageBackendMemory:
		return s.saveToMemoryBackend(path, data)
	case StorageBackendS3:
		return s.saveToS3Backend(path, data)
	default:
		return fmt.Errorf("unsupported storage backend: %s", s.backend)
	}
}

// loadFromBackend 从存储后端加载
func (s *Storage) loadFromBackend(path string) ([]byte, error) {
	switch s.backend {
	case StorageBackendFile:
		return s.loadFromFileBackend(path)
	case StorageBackendMemory:
		return s.loadFromMemoryBackend(path)
	case StorageBackendS3:
		return s.loadFromS3Backend(path)
	default:
		return nil, fmt.Errorf("unsupported storage backend: %s", s.backend)
	}
}

// deleteFromBackend 从存储后端删除
func (s *Storage) deleteFromBackend(path string) error {
	switch s.backend {
	case StorageBackendFile:
		return s.deleteFromFileBackend(path)
	case StorageBackendMemory:
		return s.deleteFromMemoryBackend(path)
	case StorageBackendS3:
		return s.deleteFromS3Backend(path)
	default:
		return fmt.Errorf("unsupported storage backend: %s", s.backend)
	}
}

// listFromBackend 从存储后端列出文件
func (s *Storage) listFromBackend(dir string) ([]string, error) {
	switch s.backend {
	case StorageBackendFile:
		return s.listFromFileBackend(dir)
	case StorageBackendMemory:
		return s.listFromMemoryBackend(dir)
	case StorageBackendS3:
		return s.listFromS3Backend(dir)
	default:
		return nil, fmt.Errorf("unsupported storage backend: %s", s.backend)
	}
}

// existsInBackend 检查存储后端中文件是否存在
func (s *Storage) existsInBackend(path string) (bool, error) {
	switch s.backend {
	case StorageBackendFile:
		return s.existsInFileBackend(path), nil
	case StorageBackendMemory:
		return s.existsInMemoryBackend(path), nil
	case StorageBackendS3:
		return s.existsInS3Backend(path)
	default:
		return false, fmt.Errorf("unsupported storage backend: %s", s.backend)
	}
}

// createDirectoryInBackend 在存储后端创建目录
func (s *Storage) createDirectoryInBackend(dir string) error {
	switch s.backend {
	case StorageBackendFile:
		return s.createDirectoryInFileBackend(dir)
	case StorageBackendMemory:
		return s.createDirectoryInMemoryBackend(dir)
	case StorageBackendS3:
		return s.createDirectoryInS3Backend(dir)
	default:
		return fmt.Errorf("unsupported storage backend: %s", s.backend)
	}
}

// deleteDirectoryInBackend 在存储后端删除目录
func (s *Storage) deleteDirectoryInBackend(dir string) error {
	switch s.backend {
	case StorageBackendFile:
		return s.deleteDirectoryInFileBackend(dir)
	case StorageBackendMemory:
		return s.deleteDirectoryInMemoryBackend(dir)
	case StorageBackendS3:
		return s.deleteDirectoryInS3Backend(dir)
	default:
		return fmt.Errorf("unsupported storage backend: %s", s.backend)
	}
}

// getFileInfoInBackend 在存储后端获取文件信息
func (s *Storage) getFileInfoInBackend(path string) (os.FileInfo, error) {
	switch s.backend {
	case StorageBackendFile:
		return s.getFileInfoInFileBackend(path)
	case StorageBackendMemory:
		return s.getFileInfoInMemoryBackend(path)
	case StorageBackendS3:
		return s.getFileInfoInS3Backend(path)
	default:
		return nil, fmt.Errorf("unsupported storage backend: %s", s.backend)
	}
}

// 文件后端实现

// saveToFileBackend 保存到文件后端
func (s *Storage) saveToFileBackend(path string, data []byte) error {
	// 构建完整路径
	fullPath := filepath.Join(s.basePath, path)

	// 确保目录存在
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// 写入文件
	if err := os.WriteFile(fullPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// loadFromFileBackend 从文件后端加载
func (s *Storage) loadFromFileBackend(path string) ([]byte, error) {
	// 构建完整路径
	fullPath := filepath.Join(s.basePath, path)

	// 读取文件
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return data, nil
}

// deleteFromFileBackend 从文件后端删除
func (s *Storage) deleteFromFileBackend(path string) error {
	// 构建完整路径
	fullPath := filepath.Join(s.basePath, path)

	// 删除文件
	if err := os.Remove(fullPath); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

// listFromFileBackend 从文件后端列出文件
func (s *Storage) listFromFileBackend(dir string) ([]string, error) {
	// 构建完整路径
	fullDir := filepath.Join(s.basePath, dir)

	var files []string

	err := filepath.Walk(fullDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			// 相对路径
			relPath, err := filepath.Rel(s.basePath, path)
			if err != nil {
				return err
			}
			files = append(files, relPath)
		}
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk directory: %w", err)
	}

	return files, nil
}

// existsInFileBackend 检查文件后端中文件是否存在
func (s *Storage) existsInFileBackend(path string) bool {
	// 构建完整路径
	fullPath := filepath.Join(s.basePath, path)

	_, err := os.Stat(fullPath)
	return !os.IsNotExist(err)
}

// createDirectoryInFileBackend 在文件后端创建目录
func (s *Storage) createDirectoryInFileBackend(dir string) error {
	// 构建完整路径
	fullDir := filepath.Join(s.basePath, dir)

	// 创建目录
	if err := os.MkdirAll(fullDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	return nil
}

// deleteDirectoryInFileBackend 在文件后端删除目录
func (s *Storage) deleteDirectoryInFileBackend(dir string) error {
	// 构建完整路径
	fullDir := filepath.Join(s.basePath, dir)

	// 删除目录
	if err := os.RemoveAll(fullDir); err != nil {
		return fmt.Errorf("failed to delete directory: %w", err)
	}

	return nil
}

// getFileInfoInFileBackend 在文件后端获取文件信息
func (s *Storage) getFileInfoInFileBackend(path string) (os.FileInfo, error) {
	// 构建完整路径
	fullPath := filepath.Join(s.basePath, path)

	// 获取文件信息
	info, err := os.Stat(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	return info, nil
}

// 内存后端实现

// saveToMemoryBackend 保存到内存后端
func (s *Storage) saveToMemoryBackend(path string, data []byte) error {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()

	s.cache[path] = data
	return nil
}

// loadFromMemoryBackend 从内存后端加载
func (s *Storage) loadFromMemoryBackend(path string) ([]byte, error) {
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()

	data, exists := s.cache[path]
	if !exists {
		return nil, fmt.Errorf("file not found: %s", path)
	}

	return data, nil
}

// deleteFromMemoryBackend 从内存后端删除
func (s *Storage) deleteFromMemoryBackend(path string) error {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()

	delete(s.cache, path)
	return nil
}

// listFromMemoryBackend 从内存后端列出文件
func (s *Storage) listFromMemoryBackend(dir string) ([]string, error) {
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()

	var files []string
	for path := range s.cache {
		if filepath.Dir(path) == dir {
			files = append(files, path)
		}
	}

	return files, nil
}

// existsInMemoryBackend 检查内存后端中文件是否存在
func (s *Storage) existsInMemoryBackend(path string) bool {
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()

	_, exists := s.cache[path]
	return exists
}

// createDirectoryInMemoryBackend 在内存后端创建目录
func (s *Storage) createDirectoryInMemoryBackend(dir string) error {
	// 内存后端不需要实际创建目录
	return nil
}

// deleteDirectoryInMemoryBackend 在内存后端删除目录
func (s *Storage) deleteDirectoryInMemoryBackend(dir string) error {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()

	for path := range s.cache {
		if filepath.Dir(path) == dir {
			delete(s.cache, path)
		}
	}

	return nil
}

// getFileInfoInMemoryBackend 在内存后端获取文件信息
func (s *Storage) getFileInfoInMemoryBackend(path string) (os.FileInfo, error) {
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()

	data, exists := s.cache[path]
	if !exists {
		return nil, fmt.Errorf("file not found: %s", path)
	}

	// 创建内存文件信息
	return &memoryFileInfo{
		name:    filepath.Base(path),
		size:    int64(len(data)),
		mode:    0644,
		modTime: time.Now(),
		isDir:   false,
	}, nil
}

// S3 后端实现（占位）

// saveToS3Backend 保存到 S3 后端
func (s *Storage) saveToS3Backend(path string, data []byte) error {
	// TODO: 实现 S3 存储后端
	return fmt.Errorf("S3 backend not implemented")
}

// loadFromS3Backend 从 S3 后端加载
func (s *Storage) loadFromS3Backend(path string) ([]byte, error) {
	// TODO: 实现 S3 存储后端
	return nil, fmt.Errorf("S3 backend not implemented")
}

// deleteFromS3Backend 从 S3 后端删除
func (s *Storage) deleteFromS3Backend(path string) error {
	// TODO: 实现 S3 存储后端
	return fmt.Errorf("S3 backend not implemented")
}

// listFromS3Backend 从 S3 后端列出文件
func (s *Storage) listFromS3Backend(dir string) ([]string, error) {
	// TODO: 实现 S3 存储后端
	return nil, fmt.Errorf("S3 backend not implemented")
}

// existsInS3Backend 检查 S3 后端中文件是否存在
func (s *Storage) existsInS3Backend(path string) (bool, error) {
	// TODO: 实现 S3 存储后端
	return false, fmt.Errorf("S3 backend not implemented")
}

// createDirectoryInS3Backend 在 S3 后端创建目录
func (s *Storage) createDirectoryInS3Backend(dir string) error {
	// TODO: 实现 S3 存储后端
	return fmt.Errorf("S3 backend not implemented")
}

// deleteDirectoryInS3Backend 在 S3 后端删除目录
func (s *Storage) deleteDirectoryInS3Backend(dir string) error {
	// TODO: 实现 S3 存储后端
	return fmt.Errorf("S3 backend not implemented")
}

// getFileInfoInS3Backend 在 S3 后端获取文件信息
func (s *Storage) getFileInfoInS3Backend(path string) (os.FileInfo, error) {
	// TODO: 实现 S3 存储后端
	return nil, fmt.Errorf("S3 backend not implemented")
}

// 缓存管理

// updateCache 更新缓存
func (s *Storage) updateCache(path string, data []byte) {
	if !s.config.CacheEnabled {
		return
	}

	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()

	// 检查缓存大小
	if len(s.cache) >= s.cacheSize {
		// 简单的缓存淘汰策略：删除第一个
		for k := range s.cache {
			delete(s.cache, k)
			break
		}
	}

	s.cache[path] = data
}

// getFromCache 从缓存获取
func (s *Storage) getFromCache(path string) ([]byte, bool) {
	if !s.config.CacheEnabled {
		return nil, false
	}

	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()

	data, found := s.cache[path]
	return data, found
}

// removeFromCache 从缓存删除
func (s *Storage) removeFromCache(path string) {
	if !s.config.CacheEnabled {
		return
	}

	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()

	delete(s.cache, path)
}

// memoryFileInfo 内存文件信息

type memoryFileInfo struct {
	name    string
	size    int64
	mode    os.FileMode
	modTime time.Time
	isDir   bool
}

func (m *memoryFileInfo) Name() string {
	return m.name
}

func (m *memoryFileInfo) Size() int64 {
	return m.size
}

func (m *memoryFileInfo) Mode() os.FileMode {
	return m.mode
}

func (m *memoryFileInfo) ModTime() time.Time {
	return m.modTime
}

func (m *memoryFileInfo) IsDir() bool {
	return m.isDir
}

func (m *memoryFileInfo) Sys() interface{} {
	return nil
}
