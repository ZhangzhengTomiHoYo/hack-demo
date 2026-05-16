// Package store 负责加载与暴露所有静态/动态数据。
package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"reversal-card/internal/domain"
)

// DataStore 把磁盘上的 JSON 一次性加载进内存，
// 之后所有读取都是无 IO 的内存访问。
type DataStore struct {
	mu        sync.RWMutex
	rootPath  string
	feed      *domain.Feed
	dramas    map[string]*domain.Drama
}

// NewDataStore 读取根目录下的 feed.json 与 dramas/*.json 并完成预加载。
//
// 预生成结果（precomputed/.../*.json）按需懒加载，详见 LoadPrecomputed。
func NewDataStore(rootPath string) (*DataStore, error) {
	ds := &DataStore{
		rootPath: rootPath,
		dramas:   make(map[string]*domain.Drama),
	}
	if err := ds.loadFeed(); err != nil {
		return nil, err
	}
	if err := ds.loadDramas(); err != nil {
		return nil, err
	}
	return ds, nil
}

func (s *DataStore) loadFeed() error {
	path := filepath.Join(s.rootPath, "feed.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取 feed.json 失败: %w", err)
	}
	var feed domain.Feed
	if err := json.Unmarshal(data, &feed); err != nil {
		return fmt.Errorf("解析 feed.json 失败: %w", err)
	}
	s.feed = &feed
	return nil
}

func (s *DataStore) loadDramas() error {
	dramaDir := filepath.Join(s.rootPath, "dramas")
	entries, err := os.ReadDir(dramaDir)
	if err != nil {
		return fmt.Errorf("读取 dramas 目录失败: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		path := filepath.Join(dramaDir, e.Name())
		raw, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("读取 %s 失败: %w", e.Name(), err)
		}
		var d domain.Drama
		if err := json.Unmarshal(raw, &d); err != nil {
			return fmt.Errorf("解析 %s 失败: %w", e.Name(), err)
		}
		s.dramas[d.ID] = &d
	}
	return nil
}

// GetFeed 返回信息流。
func (s *DataStore) GetFeed() *domain.Feed {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.feed
}

// GetDrama 按 ID 取剧情。
func (s *DataStore) GetDrama(id string) (*domain.Drama, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.dramas[id]
	return d, ok
}

// DramaCount 仅用于启动日志。
func (s *DataStore) DramaCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.dramas)
}

// LoadPrecomputed 按 mode 懒加载某个剧情某个 preset 的预生成结果。
//
// 路径约定：{rootPath}/precomputed/{dramaID}/{mode}/{presetID}.json
// mode 应为 "image" 或 "video"，空值时默认 "image" 以兼容旧调用。
func (s *DataStore) LoadPrecomputed(dramaID, presetID, mode string) (*domain.LLMOutput, error) {
	if mode == "" {
		mode = "image"
	}
	path := filepath.Join(s.rootPath, "precomputed", dramaID, mode, presetID+".json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取预生成数据失败 %s: %w", path, err)
	}
	var out domain.LLMOutput
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("解析预生成数据失败 %s: %w", path, err)
	}
	return &out, nil
}
