// Package store chứa hiện thực lưu trữ. Core chỉ nhìn thấy core.Store.
package store

import (
	"context"
	"fmt"
	"sync"

	"github.com/example/go-fullstack-template/internal/core"
)

// Memory là implementation in-process, đủ cho test và demo.
// Thay bằng sqlc + pgx khi cần DB thật: cùng interface, không sửa core.
type Memory struct {
	mu    sync.RWMutex
	users map[core.UserID]core.User
}

// NewMemory tạo store rỗng, sẵn dung lượng nhỏ.
func NewMemory() *Memory {
	return &Memory{users: make(map[core.UserID]core.User, 16)}
}

func (m *Memory) Get(_ context.Context, id core.UserID) (core.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.users[id]
	if !ok {
		return core.User{}, fmt.Errorf("store.get %s: %w", id, core.ErrUserNotFound)
	}
	return u, nil
}

func (m *Memory) Save(_ context.Context, u core.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.users[u.ID] = u
	return nil
}

var _ core.Store = (*Memory)(nil)
