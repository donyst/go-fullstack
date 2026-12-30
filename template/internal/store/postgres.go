package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/example/go-fullstack-template/internal/core"
	"github.com/example/go-fullstack-template/internal/store/sqlcgen"
)

// Postgres là implementation thật của core.Store: một pgx pool + code do sqlc sinh.
// Type này không thêm method nào ngoài interface. Muốn năng lực mới thì sửa
// queries/users.sql rồi chạy `sqlc generate`, tuyệt đối không sửa tay sqlcgen.
type Postgres struct {
	q  *sqlcgen.Queries
	db sqlcgen.DBTX
}

// NewPostgres dựng store từ DBTX (thường là *pgxpool.Pool) đã cấu hình xong.
// Pool được tạo ở cmd/, không ở đây: store không sở hữu vòng đời kết nối, nên
// test có thể truyền vào một mock DBTX mà không cần Postgres thật.
func NewPostgres(db sqlcgen.DBTX) *Postgres {
	return &Postgres{q: sqlcgen.New(), db: db}
}

// Get trả về user theo id. pgx.ErrNoRows được dịch thành core.ErrUserNotFound
// để tầng trên không bao giờ phải biết tới pgx.
func (p *Postgres) Get(ctx context.Context, id core.UserID) (core.User, error) {
	row, err := p.q.GetUser(ctx, p.db, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return core.User{}, fmt.Errorf("store.get %s: %w", id, core.ErrUserNotFound)
		}
		return core.User{}, fmt.Errorf("store.get %s: %w", id, err)
	}
	return toCore(row), nil
}

// Save chèn user mới theo duy nhất một đường: INSERT ... ON CONFLICT DO NOTHING RETURNING.
// Không có SELECT trước nên không tồn tại race TOCTOU giữa "kiểm tra trùng" và "ghi".
func (p *Postgres) Save(ctx context.Context, u core.User) error {
	_, err := p.q.InsertUser(ctx, p.db, sqlcgen.InsertUserParams{
		ID:        u.ID,
		Email:     u.Email,
		Name:      u.Name,
		CreatedAt: pgtype.Timestamptz{Time: u.CreatedAt.UTC(), Valid: true},
	})
	if err != nil {
		// DO NOTHING nghĩa là conflict không ném lỗi, chỉ không trả dòng nào,
		// nên dấu hiệu trùng email chính là ErrNoRows.
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("store.save %s: %w", u.ID, core.ErrDuplicateEmail)
		}
		return fmt.Errorf("store.save %s: %w", u.ID, err)
	}
	return nil
}

// List lấy một trang user. Guard limit/offset nằm ở core.Service; ở đây chỉ chuyển xuống.
func (p *Postgres) List(ctx context.Context, limit, offset int32) ([]core.User, error) {
	rows, err := p.q.ListUsers(ctx, p.db, sqlcgen.ListUsersParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, fmt.Errorf("store.list limit=%d offset=%d: %w", limit, offset, err)
	}
	// sqlc đã defer rows.Close() và kiểm tra rows.Err() bên trong vòng lặp.
	out := make([]core.User, 0, len(rows))
	for _, r := range rows {
		out = append(out, toCore(r))
	}
	return out, nil
}

func toCore(u sqlcgen.User) core.User {
	return core.User{ID: u.ID, Email: u.Email, Name: u.Name, CreatedAt: u.CreatedAt.Time}
}

var _ core.Store = (*Postgres)(nil)
