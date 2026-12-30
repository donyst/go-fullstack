# 05 · Test — đủ để không sợ refactor

Mục tiêu không phải "coverage cao". Mục tiêu là: đổi code mà không hỏng hành vi, và khi hỏng
thì thông báo nói đúng chỗ hỏng.

## Cổng tối thiểu mỗi lần sửa

```powershell
go test ./...                      # pass
go test -cover ./...               # nhìn trend, đừng săn số
go test -race ./...                # CI Linux bật bắt buộc
go test -run '^$' -bench=. ./...   # benchmark không được chậm đi mà không ai giải thích
```

Windows: `-race` cần CGO + MinGW-w64. Không có thì để `-race` chạy ở CI Linux, đừng bỏ hẳn.

## Table-driven là mặc định, không phải phong cách

Một slice case, mỗi case `t.Run(tc.name, ...)` + `t.Parallel()`. Thêm case = thêm một dòng,
không phải một hàm copy-paste. Xem bản chạy thật:
[`template/internal/core/user_test.go`](../../template/internal/core/user_test.go).

```go
tests := []struct {
    name    string
    email   string
    wantErr error
}{
    {name: "hop le", email: "a@b.co"},
    {name: "thieu @", email: "ab.co", wantErr: ErrInvalidEmail},
}
for _, tc := range tests {
    t.Run(tc.name, func(t *testing.T) {
        t.Parallel()
        _, err := svc.Create(context.Background(), tc.email, "A")
        if !errors.Is(err, tc.wantErr) {   // errors.Is(nil, nil) == true, gộp được 2 nhánh
            t.Fatalf("err = %v, want %v", err, tc.wantErr)
        }
    })
}
```

`go vet` có analyzer `loopclosure`. Từ **Go 1.22** mỗi vòng lặp có biến riêng nên không cần
`tc := tc` nữa — nhưng nếu module vẫn khai `go 1.21` trở xuống thì phải giữ dòng đó.

## Fake thay mock framework

Go khuyến nghị fake đơn giản thay vì mock sinh code. Lý do: mock gắn test vào *cách gọi*,
 refactor đúng hành vi vẫn đỏ; fake gắn vào *kết quả*.

```go
type fakeStore struct{ saved map[UserID]User; err error }
func (f *fakeStore) Save(_ context.Context, u User) error {
    if f.err != nil { return f.err }
    f.saved[u.ID] = u
    return nil
}
```

Vấn đề thật hay gặp: `internal/store` import `internal/core`, nên test của `core` **không thể**
import `store.Memory` (import cycle). Giải pháp đúng: fake nằm trong package test — và đây cũng
là bằng chứng core độc lập. (Đã gặp thật khi dựng template này.)

Nếu cần spy tương tác HTTP: `httptest.NewServer` rồi trỏ client về `srv.URL`, đừng mock transport.

## HTTP: `httptest`, không mở port

```go
h := NewServer(svc, discardLogger()).Routes()
rec := httptest.NewRecorder()
h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/users", strings.NewReader(body)))
if rec.Code != http.StatusCreated { t.Fatalf("status = %d, body = %s", rec.Code, rec.Body) }
```

Test những thứ hay sai: 405 khi sai method (ServeMux 1.22+ tự trả), 422 cho input nghiệp vụ sai,
404, và **panic phải thành 500** chứ không chết server. Template có cả ba.

## DB: container thật, đừng test trên SQLite rồi tin là Postgres

`testcontainers-go` dựng Postgres thật cho integration test, gắn sau build tag:

```go
//go:build integration

func TestRepoIntegration(t *testing.T) {
    ctx := context.Background()
    pg, err := postgres.Run(ctx, "postgres:17",
        postgres.WithDatabase("app"), postgres.WithUsername("p"), postgres.WithPassword("p"),
        testcontainers.WithWaitStrategy(
            wait.ForLog("database system is ready to accept connections").
                WithOccurrence(2).WithStartupTimeout(60*time.Second)))
    if err != nil { t.Fatal(err) }
    defer func() { _ = pg.Terminate(ctx) }()
    // pool := pgxpool.New(ctx, connStr) ...
}
```

```bash
go test -tags=integration ./internal/store/...
```

Cái giá: cần Docker trên máy dev và CI. Cái được: `RETURNING`, collation, constraint, JSONB,
timestamp — những thứ SQLite nói khác Postgres.

## Fuzz cho mọi chỗ parse input ngoài

```go
func FuzzParse(f *testing.F) {
    f.Add(`{"email":"a@b.co"}`)
    f.Fuzz(func(t *testing.T, raw string) {
        var in createUserRequest
        _ = json.Unmarshal([]byte(raw), &in)   // panic = fail
    })
}
```

```bash
go test -fuzz=FuzzParse -fuzztime=30s ./internal/httpapi
go test ./...          # corpus finding trong testdata/fuzz/ chạy lại như unit test bình thường
```

Seed corpus commit vào repo. Fuzz CI nên giới hạn `-fuzztime` vài giây; đêm dài chạy ở job riêng.

## Code thời gian & concurrency: `testing/synctest` (GA từ Go 1.25)

Timeout, retry backoff, debounce — đừng sleep thật.

```go
func TestTimeout(t *testing.T) {
    synctest.Test(t, func(t *testing.T) {
        ctx, cancel := context.WithTimeout(context.Background(), time.Second)
        defer cancel()
        err := slowOp(ctx)
        if !errors.Is(err, context.DeadlineExceeded) { t.Fatalf("err = %v", err) }
    })
}
```

Trong bubble, thời gian chỉ tiến khi mọi goroutine đang block → test nhanh và **không flaky**.
API 1.24 (experimental) khác 1.25; bản GA dùng `synctest.Test(t, func(t *testing.T){...})`. `synctest.Wait` chờ mọi goroutine trong bubble block. Bubble bắt đầu tại nửa đêm UTC 2000-01-01.

## Goroutine leak

```go
func TestMain(m *testing.M) {
    goleak.VerifyTestMain(m)   // go.uber.org/goleak
}
```

CI bật. Đây là cách rẻ nhất bắt lỗi "goroutine không đường ra" mà `-race` không bắt được.
Go 1.27 có `/debug/pprof/goroutineleak` cho production (1.26 mới là experiment).

## Coverage: đọc đúng, đừng tin mù

```bash
go test -coverprofile=cover.out ./...
go tool cover -html=cover.out -o cover.html
go tool cover -func=cover.out | Select-String 'total:'
```

- Coverage **statement**, không phải branch, không phải "code đúng".
- 100% core + 60% httpapi tốt hơn 85% đều đều.
- Không ép coverage cho `cmd/*/main.go` (wire code) — trừ nó khỏi report nếu muốn số có nghĩa.

## Checklist "test đủ chưa" khi AI báo xong

- [ ] Có test cho **nhánh lỗi**, không chỉ happy path.
- [ ] Test fail **vì đúng lý do** đang sửa (thử đổi code xem test có đỏ không — test không bao giờ đỏ là test trang trí).
- [ ] Không có `t.Skip` mới thêm, không có assertion bị comment đi.
- [ ] Không sleep để chờ; dùng ctx/channel/synctest.
- [ ] `-race` sạch.
- [ ] Fuzz target cho input bên ngoài.
- [ ] Không sửa test cũ để test pass, trừ khi hành vi đổi có chủ đích và bạn nói rõ.

## Nguồn đã đối chiếu

- `testing/synctest` GA ở 1.25, `go fix`/`loopclosure`, `goroutineleak`: `docs/sources/go1.25-notes.txt`, `go1.26-notes.txt`, `go1.27-notes.txt`
- Cú pháp test chạy thật: `template/internal/core/user_test.go`, `template/internal/httpapi/server_test.go`
  (output máy soạn, Go 1.26.4: `ok ... internal/core coverage: 90.5%`, `ok ... internal/httpapi coverage: 75.0%`)
- goleak: <https://github.com/uber-go/goleak> · testcontainers-go: <https://github.com/testcontainers/testcontainers-go>
