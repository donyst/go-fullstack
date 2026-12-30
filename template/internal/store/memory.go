// Package store chứa hiện thực lưu trữ. Core chỉ nhìn thấy core.Store.
//
// Hai implementation cùng một interface:
//   - memory.go   : in-process, dùng cho test/demo, không cần gì thêm
//   - postgres.go : pgx + sqlc, dùng cho môi trường thật
//
// Đổi implementation chỉ sửa MỘT dòng ở cmd/api/main.go; core và httpapi không đổi.
package store

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/example/go-fullstack-template/internal/core"
)

// Memory là implementation in-process, đủ cho test và demo.
type Memory struct {
	mu    sync.RWMutex
	users map[core.UserID]core.User
	// emails là index đảo, soi với UNIQUE index của Postgres. Không có nó thì Save phải
	// quét cả map (O(n)) để tìm email trùng — vừa khác hành vi DB thật, vừa khiến
	// benchmark POST N bản ghi thành O(n²) nên số liệu đo được vô nghĩa.
	emails map[string]core.UserID
}

// NewMemory tạo store rỗng, cấp sẵn dung lượng nhỏ.
func NewMemory() *Memory {
	return &Memory{
		users:  make(map[core.UserID]core.User, 16),
		emails: make(map[string]core.UserID, 16),
	}
}

// Get trả user theo id, ErrUserNotFound nếu không tồn tại.
func (m *Memory) Get(_ context.Context, id core.UserID) (core.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.users[id]
	if !ok {
		return core.User{}, fmt.Errorf("store.get %s: %w", id, core.ErrUserNotFound)
	}
	return u, nil
}

// Save ghi user. Trả ErrDuplicateEmail nếu email đã thuộc user khác, để hành vi
// giống Postgres (UNIQUE index) thay vì im lặng ghi đè theo id. Tra cứu O(1) qua index.
func (m *Memory) Save(_ context.Context, u core.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if owner, taken := m.emails[u.Email]; taken && owner != u.ID {
		return fmt.Errorf("store.save %s: %w", u.ID, core.ErrDuplicateEmail)
	}
	m.users[u.ID] = u
	m.emails[u.Email] = u.ID
	return nil
}

// List trả một trang user theo thứ tự thời gian giảm dần, giống đơn của Postgres
// (created_at DESC) nên hai implementation hành vi khớp nhau khi test.
func (m *Memory) List(_ context.Context, limit, offset int32) ([]core.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	all := make([]core.User, 0, len(m.users))
	for _, u := range m.users {
		all = append(all, u)
	}
	// Map randomise thứ tự duyệt, nên phải sort tường minh nếu muốn ổn định.
	slices.SortFunc(all, func(a, b core.User) int {
		if d := b.CreatedAt.Compare(a.CreatedAt); d != 0 {
			return d
		}
		return strings.Compare(a.ID.String(), b.ID.String())
	})

	start := int(offset)
	if start > len(all) {
		return []core.User{}, nil
	}
	end := start + int(limit)
	if end > len(all) {
		end = len(all)
	}
	out := make([]core.User, end-start)
	copy(out, all[start:end]) // clone: caller không được ghi vào state nội bộ
	return out, nil
}

var _ core.Store = (*Memory)(nil)
