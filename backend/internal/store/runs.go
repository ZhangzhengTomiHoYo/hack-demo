package store

import (
	"crypto/rand"
	"encoding/hex"
	"sync"

	"reversal-card/internal/domain"
)

// RunStore 是内存中的 run 状态表。
//
// 每次 POST /api/reverse 创建一个 RunState，分配 run_id；
// 紧接着 GET /api/stream/:runId 用 run_id 取回上下文，开始 SSE 推送。
type RunStore struct {
	mu   sync.RWMutex
	runs map[string]*domain.RunState
}

func NewRunStore() *RunStore {
	return &RunStore{runs: make(map[string]*domain.RunState)}
}

// Create 注册一个 RunState，自动分配 RunID 并返回。
func (s *RunStore) Create(state *domain.RunState) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	state.RunID = newID()
	s.runs[state.RunID] = state
	return state.RunID
}

// Get 按 run_id 取出状态。
func (s *RunStore) Get(id string) (*domain.RunState, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.runs[id]
	return r, ok
}

// newID 生成 16 个 hex 字符的随机 ID（8 字节熵），足够 Demo 使用。
func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
