// Package core chứa nghiệp vụ thuần Go: không biết gì về HTTP, JSON hay DB.
// Đây là lớp mà web API, CLI lẫn app desktop dùng chung.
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
	// ErrDuplicateEmail báo email đã có user khác dùng. Cả hai implementation
	// của Store (memory + Postgres) đều trả lỗi này, nên core không cần biết
	// tới pgx hay mã lỗi 23505 của Postgres.
	ErrDuplicateEmail = errors.New("email đã được sử dụng")
	// ErrInvalidPaging báo limit/offset ngoài phạm vi cho phép.
	ErrInvalidPaging = errors.New("tham số phân trang không hợp lệ")
)

// maxPage chặn một request xin trọn bảng. Tầng biên đọc MaxPage để báo lỗi sớm,
// nhưng core vẫn tự kiểm tra - không tin caller.
const maxPage = 200

// UserID là kiểu có nghĩa thay vì string trần (primitive obsession).
type UserID string

// String trả biểu diễn dạng text của id.
func (id UserID) String() string { return string(id) }

// User là thực thể nghiệp vụ của miền người dùng.
type User struct {
	ID        UserID
	Email     string
	Name      string
	CreatedAt time.Time
}

// Store khai báo ở phía DÙNG (core), không phải phía cung cấp (store).
// Interface nhỏ, đúng những gì core cần. List nằm đây vì có call site thật
// (GET /v1/users) - nếu không ai gọi thì phải bỏ, đừng giữ "cho đủ".
type Store interface {
	Get(ctx context.Context, id UserID) (User, error)
	Save(ctx context.Context, u User) error
	List(ctx context.Context, limit, offset int32) ([]User, error)
}

// Service phối hợp Store để thực hiện nghiệp vụ user.
// Không giữ state chia sẻ nên an toàn khi dùng đồng thời.
type Service struct {
	store Store
	// now cho phép test thay đồng hồ để có kết quả deterministic;
	// production không bao giờ chạm vào.
	now func() time.Time
}

// NewService dựng Service với store và đồng hồ mặc định.
func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now}
}

// Create chuẩn hoá email, sinh id rồi lưu. Lỗi được bọc kèm ngữ cảnh bằng %w.
func (s *Service) Create(ctx context.Context, email, name string) (User, error) {
	if err := ctx.Err(); err != nil {
		return User{}, fmt.Errorf("tạo user: %w", err)
	}
	normalized := strings.ToLower(strings.TrimSpace(email))
	if !validEmail(normalized) {
		return User{}, fmt.Errorf("tạo user %q: %w", email, ErrInvalidEmail)
	}
	u := User{
		ID:        UserID(NewID()),
		Email:     normalized,
		Name:      strings.TrimSpace(name),
		CreatedAt: s.now(),
	}
	if err := s.store.Save(ctx, u); err != nil {
		if errors.Is(err, ErrDuplicateEmail) {
			return User{}, fmt.Errorf("tạo user %q: %w", normalized, ErrDuplicateEmail)
		}
		return User{}, fmt.Errorf("lưu user %s: %w", u.ID, err)
	}
	return u, nil
}

// Get trả một user theo id.
func (s *Service) Get(ctx context.Context, id UserID) (User, error) {
	if err := ctx.Err(); err != nil {
		return User{}, fmt.Errorf("lấy user %s: %w", id, err)
	}
	u, err := s.store.Get(ctx, id)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return User{}, fmt.Errorf("user %s: %w", id, ErrUserNotFound)
		}
		return User{}, fmt.Errorf("lấy user %s: %w", id, err)
	}
	return u, nil
}

// List trả một trang user. Guard đặt ở đây để tầng biên không tự bày giới hạn riêng.
func (s *Service) List(ctx context.Context, limit, offset int32) ([]User, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("danh sách user: %w", err)
	}
	if limit <= 0 || limit > maxPage {
		return nil, fmt.Errorf("danh sách user: limit=%d phải trong 1..%d, %w", limit, maxPage, ErrInvalidPaging)
	}
	if offset < 0 {
		return nil, fmt.Errorf("danh sách user: offset=%d: %w", offset, ErrInvalidPaging)
	}
	users, err := s.store.List(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("danh sách user limit=%d offset=%d: %w", limit, offset, err)
	}
	return users, nil
}

// MaxPage trả giới hạn trên của một trang, để tầng biên báo lỗi bằng lời của mình.
func MaxPage() int32 { return maxPage }

func validEmail(s string) bool {
	if s == "" || !strings.Contains(s, "@") {
		return false
	}
	at := strings.LastIndex(s, "@")
	if at == 0 || at == len(s)-1 {
		return false
	}
	domain := s[at+1:]
	// Đủ cho template. Cần đúng RFC 5322 thì dùng net/mail:
	//   _, err := mail.ParseAddress(s)
	return strings.Contains(domain, ".") && !strings.HasSuffix(domain, ".")
}

// NewID sinh 16 byte ngẫu nhiên dạng hex (32 ký tự).
// Trên Go 1.27 có thể thay bằng package uuid trong stdlib.
func NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// Không còn đường nào hợp lý: lỗi không thể phục hồi, panic là đúng.
		panic("core: không sinh được random id: " + err.Error())
	}
	return hex.EncodeToString(b[:])
}
