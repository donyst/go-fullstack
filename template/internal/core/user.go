// Package core chứa nghiệp vụ thuần Go: không biết gì về HTTP, JSON hay DB.
// Đây là lớp mà cả web API, CLI lẫn app desktop dùng chung.
package core

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Caller so sánh các lỗi này bằng errors.Is, không so sánh chuỗi.
var (
	// ErrUserNotFound báo không tồn tại user với id đã cho.
	ErrUserNotFound = errors.New("user not found")
	// ErrInvalidEmail báo email không đạt định dạng tối thiểu.
	ErrInvalidEmail = errors.New("email không hợp lệ")
)

// UserID là kiểu có nghĩa thay vì string trần (primitive obsession).
type UserID string

func (id UserID) String() string { return string(id) }

// User là thực thể nghiệp vụ chính của miền này.
type User struct {
	ID        UserID
	Email     string
	Name      string
	CreatedAt time.Time
}

// Store khai báo ở phía DÙNG (core), không phải phía cung cấp (store).
// Interface nhỏ, chỉ đúng những gì core cần.
type Store interface {
	Get(ctx context.Context, id UserID) (User, error)
	Save(ctx context.Context, u User) error
}

// Service phối hợp Store để thực hiện nghiệp vụ user.
// Không giữ state chia sẻ, nên an toàn khi dùng đồng thời.
type Service struct {
	store Store
	// nowInjection giúp test deterministic; production không bao giờ chạm vào.
	now func() time.Time
}

// NewService dựng Service với store và đồng hồ mặc định.
func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now}
}

// Create trả về User đã lưu. Mọi lỗi đều được bọc kèm ngữ cảnh bằng %w.
func (s *Service) Create(ctx context.Context, email, name string) (User, error) {
	if err := ctx.Err(); err != nil {
		return User{}, fmt.Errorf("tạo user: %w", err)
	}
	normalized := strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(normalized, "@") || strings.HasPrefix(normalized, "@") {
		return User{}, fmt.Errorf("tạo user %q: %w", email, ErrInvalidEmail)
	}
	u := User{
		ID:        UserID(NewID()),
		Email:     normalized,
		Name:      strings.TrimSpace(name),
		CreatedAt: s.now(),
	}
	if err := s.store.Save(ctx, u); err != nil {
		return User{}, fmt.Errorf("lưu user %s: %w", u.ID, err)
	}
	return u, nil
}

func (s *Service) Get(ctx context.Context, id UserID) (User, error) {
	u, err := s.store.Get(ctx, id)
	if err != nil {
		// Không bọc lại lỗi đã đủ ngữ cảnh ở tầng dưới; giữ nguyên sentinel để errors.Is còn hoạt động.
		if errors.Is(err, ErrUserNotFound) {
			return User{}, fmt.Errorf("user %s: %w", id, ErrUserNotFound)
		}
		return User{}, fmt.Errorf("lấy user %s: %w", id, err)
	}
	return u, nil
}

// NewID sinh 16 byte ngẫu nhiên dưới dạng hex.
// Trên Go 1.27 hãy thay bằng package uuid chuẩn của stdlib.
func NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// Không còn đường nào hợp lý: đây là lỗi không thể phục hồi, panic là đúng.
		panic("core: không sinh được random id: " + err.Error())
	}
	return hex.EncodeToString(b[:])
}
