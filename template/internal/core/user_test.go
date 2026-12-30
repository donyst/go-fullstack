package core

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// fakeStore là stub khai báo NGAY trong test.
// Lý do: internal/store import internal/core, nên test của core không được import
// internal/store (sẽ thành import cycle). Core chỉ phụ thuộc interface Store của
// chính nó, nên test cũng chỉ cần một implementation tối giản.
type fakeStore struct {
	saved map[UserID]User
	err   error
}

func newFakeStore() *fakeStore { return &fakeStore{saved: make(map[UserID]User, 8)} }

func (f *fakeStore) Get(_ context.Context, id UserID) (User, error) {
	if f.err != nil {
		return User{}, f.err
	}
	u, ok := f.saved[id]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return u, nil
}

func (f *fakeStore) Save(_ context.Context, u User) error {
	if f.err != nil {
		return f.err
	}
	f.saved[u.ID] = u
	return nil
}

// List triển khai tối giản đủ để test guard của Service.List; không cần thứ tự
// vì các test ở đây chỉ kiểm tra số lượng và lỗi.
func (f *fakeStore) List(_ context.Context, limit, offset int32) ([]User, error) {
	if f.err != nil {
		return nil, f.err
	}
	all := make([]User, 0, len(f.saved))
	for _, u := range f.saved {
		all = append(all, u)
	}
	start := int(offset)
	if start > len(all) {
		return []User{}, nil
	}
	end := start + int(limit)
	if end > len(all) {
		end = len(all)
	}
	return all[start:end], nil
}

// Test table-driven: một slice case, mỗi case một t.Run. Đây là dạng mặc định cho Go.
func TestServiceCreate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		email   string
		wantErr error
	}{
		{name: "email hợp lệ", email: " Alice@Example.COM "},
		{name: "thiếu dấu @", email: "alice.example.com", wantErr: ErrInvalidEmail},
		{name: "rỗng", email: "", wantErr: ErrInvalidEmail},
		{name: "bắt đầu bằng @", email: "@example.com", wantErr: ErrInvalidEmail},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			svc := NewService(newFakeStore())
			u, err := svc.Create(context.Background(), tc.email, "Alice")

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("Create(%q) err = %v, want %v", tc.email, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Create(%q) err = %v, want nil", tc.email, err)
			}
			if got, want := u.Email, strings.ToLower(strings.TrimSpace(tc.email)); got != want {
				t.Errorf("Email = %q, want %q", got, want)
			}
			if u.ID == "" {
				t.Error("ID rỗng, phải được sinh tự động")
			}
			if u.CreatedAt.IsZero() {
				t.Error("CreatedAt bằng 0")
			}
			// Đọc lại phải thấy đúng bản đã lưu.
			got, err := svc.Get(context.Background(), u.ID)
			if err != nil {
				t.Fatalf("Get(%s) err = %v", u.ID, err)
			}
			if got != u {
				t.Errorf("Get() = %+v, want %+v", got, u)
			}
		})
	}
}

func TestServiceGetNotFound(t *testing.T) {
	t.Parallel()

	svc := NewService(newFakeStore())
	_, err := svc.Get(context.Background(), "khong-ton-tai")
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("err = %v, want ErrUserNotFound", err)
	}
}

// Lỗi của store phải được bọc kèm ngữ cảnh, và sentinel gốc vẫn truy vết được.
func TestServiceWrapsStoreError(t *testing.T) {
	t.Parallel()

	root := errors.New("connection reset")
	st := newFakeStore()
	st.err = root

	svc := NewService(st)
	_, err := svc.Create(context.Background(), "a@b.co", "A")
	if err == nil {
		t.Fatal("err = nil, muốn có lỗi")
	}
	if !errors.Is(err, root) {
		t.Errorf("err = %v, phải truy vết tới lỗi gốc của store", err)
	}
	if !strings.Contains(err.Error(), "lưu user") {
		t.Errorf("err = %q, thiếu ngữ cảnh 'lưu user'", err)
	}
}

func TestServiceCreateContextCancelled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	svc := NewService(newFakeStore())
	if _, err := svc.Create(ctx, "a@b.co", "A"); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestNewIDUnique(t *testing.T) {
	t.Parallel()

	seen := make(map[string]struct{}, 1000)
	for i := range 1000 {
		id := NewID()
		if len(id) != 32 {
			t.Fatalf("NewID() len = %d, want 32", len(id))
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("NewID() trùng ở lần %d: %s", i, id)
		}
		seen[id] = struct{}{}
	}
}

// Benchmark đo cả thời gian và mức cấp phát. b.Loop() là dạng chuẩn từ Go 1.24.
func BenchmarkServiceCreate(b *testing.B) {
	svc := NewService(newFakeStore())
	b.ReportAllocs()
	for b.Loop() {
		if _, err := svc.Create(b.Context(), "bench@example.com", "B"); err != nil {
			b.Fatal(err)
		}
	}
}

// Fuzz cho code nhận dữ liệu từ bên ngoài.
func FuzzCreateEmail(f *testing.F) {
	f.Add("a@b.co", "Alice")
	f.Add("", "")
	f.Add("@@@@@", "x")
	f.Add("a@b@c.co", "y")

	svc := NewService(newFakeStore())
	f.Fuzz(func(t *testing.T, email, name string) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		// Không panic là điều kiện tiên quyết; trả về error thì mặc kệ.
		_, _ = svc.Create(ctx, email, name)
	})
}
