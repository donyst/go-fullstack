# Cẩm nang Go 2026: tối ưu, công cụ, AI skills

Soạn bởi Claude · cập nhật 30/12/2026

## Làm ngay trong 10 phút

- Nâng lên **Go 1.27.5** (phát hành 08/12/2026, có vá bảo mật `net/http`, `encoding/json`, `mime`).
- Cài `gopls`, `golangci-lint` v2.16.0, `govulncheck`, `dlv`.
- Cho AI coding agent: cài bộ skill `samber/cc-skills-golang` và `gopls mcp`.
- Với dự án cũ: chạy `go fix -diff ./...` để xem trước phần hiện đại hoá code, ưng thì bỏ `-diff`.

```bash
go install golang.org/x/tools/gopls@latest
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
go install golang.org/x/vuln/cmd/govulncheck@latest
go install github.com/go-delve/delve/cmd/dlv@latest
```

## Go mới có gì đáng dùng

| Bản | Điểm đáng chú ý |
| --- | --- |
| 1.24 | `tool` trong go.mod, `b.Loop()` cho benchmark, `os.Root`, map kiểu Swiss Table |
| 1.25 | `testing/synctest`, `wg.Go()`, GOMAXPROCS tự theo giới hạn CPU của container, flight recorder |
| 1.26 | Green Tea GC bật mặc định, `go fix` viết lại, `new(expr)`, `errors.AsType` |
| 1.27 | Generic method, `encoding/json/v2`, package `uuid`, profile `goroutineleak`, SIMD thử nghiệm |

Lưu ý khi lên 1.27:

- `encoding/json` (v1) giờ chạy trên lõi v2: hành vi giữ nguyên nhưng chữ trong thông báo lỗi có thể khác. Test nào so chuỗi lỗi cần sửa.
- `gofmt` có thể đổi nhẹ khoảng trắng so với bản cũ.
- `golangci-lint` phải từ v2.13 trở lên mới lint được module `go 1.27`.
- Cấp phát nhỏ (< 80 byte) rẻ hơn tới 30%, chương trình thực tế nhanh thêm khoảng 1%.

## Stack đề xuất: web API + app desktop quản trị

| Lớp | Chọn | Lý do |
| --- | --- | --- |
| Lõi nghiệp vụ | package Go thuần trong `internal/` | web và desktop dùng chung |
| HTTP API | `net/http` + `chi` | sát chuẩn, middleware nào cũng gắn được |
| Desktop | Wails v3 | dùng webview hệ điều hành, không phải Electron |
| Frontend | Vite + React + TypeScript | dùng được cho cả web và Wails |
| DB server | PostgreSQL + `pgx` + `sqlc` | viết SQL thật, sinh code có kiểu |
| DB cục bộ | `modernc.org/sqlite` | thuần Go, không cần CGO trên Windows |
| Migration | `goose` | đơn giản |
| Log | `log/slog` | có sẵn |

Wails v3.0.0 ra ngày 26/10/2026, bản v3.2.0 ra ngày 24/12/2026. Bản mới còn rất nóng nên hãy ghim version cụ thể. FluidUI đi kèm 3.2 đang là thử nghiệm.

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
wails3 doctor
```

## Cấu trúc dự án

```text
myapp/
  cmd/api/main.go        # web API
  cmd/admin/main.go      # app desktop
  internal/core/         # nghiệp vụ, không biết HTTP hay UI
  internal/store/        # sqlc, repository
  internal/httpapi/      # handler, middleware
  web/                   # Vite + React
  migrations/
  go.mod
  .golangci.yml
```

Bắt đầu phẳng, chỉ tách package khi có ranh giới rõ. Tránh package tên `utils`, `common`, `helpers`.

## Thư viện theo nhóm

| Nhu cầu | Gợi ý |
| --- | --- |
| Router / framework | `net/http`, `chi`, Gin, Echo v5, Fiber v3 |
| OpenAPI | `huma`, `swaggo/swag` |
| Validate | `go-playground/validator` |
| CLI / config | `cobra`, `viper`, `caarlos0/env` |
| Đồng thời | `golang.org/x/sync/errgroup`, `singleflight` |
| Rate limit | `golang.org/x/time/rate` |
| WebSocket | `github.com/coder/websocket` |
| Redis | `redis/go-redis` |
| ORM (nếu thích) | GORM, `ent` |
| Test | `testify`, `testcontainers-go`, `go.uber.org/goleak` |
| Quan sát | Prometheus client, OpenTelemetry |
| gRPC | `grpc-go`, `buf` |

Chọn framework: `net/http` cho service nhỏ, thêm `chi` khi cần nhóm route và middleware, Gin hoặc Echo khi muốn sẵn binding. Fiber chạy trên `fasthttp`, không cùng hệ `net/http`, chỉ chọn khi đã đo thấy HTTP là nút thắt.

## Code chuẩn và an toàn

- Luôn xử lý lỗi, bọc bằng `fmt.Errorf("tạo đơn: %w", err)`, so sánh bằng `errors.Is` và `errors.As`. Log một lần ở tầng ngoài cùng.
- `context.Context` là tham số đầu tiên, không cất trong struct.
- Interface khai báo ở phía dùng, càng nhỏ càng tốt. Nhận interface, trả struct.
- Không dùng `panic` cho lỗi bình thường.
- Tiền dùng số nguyên, không dùng `float`.
- HTTP client và server đều phải có timeout.

```go
func main() {
    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()

    mux := http.NewServeMux()
    mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, r.PathValue("id"))
    })

    srv := &http.Server{
        Addr:              ":8080",
        Handler:           mux,
        ReadHeaderTimeout: 5 * time.Second,
        ReadTimeout:       15 * time.Second,
        WriteTimeout:      30 * time.Second,
        IdleTimeout:       60 * time.Second,
    }

    go func() {
        if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
            slog.Error("server", "err", err)
            stop()
        }
    }()

    <-ctx.Done()
    shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    if err := srv.Shutdown(shutdownCtx); err != nil {
        slog.Error("shutdown", "err", err)
    }
}
```

## Đồng thời

- Mỗi goroutine phải biết rõ khi nào nó dừng.
- Giới hạn số goroutine, đừng `go` vô hạn theo input.
- Bên gửi đóng channel, không phải bên nhận.
- Trạng thái chia sẻ đơn giản thì dùng `sync.Mutex`, truyền việc thì dùng channel.

```go
g, ctx := errgroup.WithContext(ctx)
g.SetLimit(8)
for _, job := range jobs {
    g.Go(func() error { return handle(ctx, job) })
}
if err := g.Wait(); err != nil {
    return err
}
```

## Tối ưu hiệu năng

Thứ tự làm: đặt mục tiêu → đo → sửa một chỗ → đo lại. Thường lợi nhất là sửa thuật toán, truy vấn DB và I/O, sau đó mới tới cấp phát bộ nhớ.

### Benchmark

```go
func BenchmarkEncode(b *testing.B) {
    u := newUser()
    b.ReportAllocs()
    for b.Loop() {
        if _, err := json.Marshal(u); err != nil {
            b.Fatal(err)
        }
    }
}
```

```bash
go install golang.org/x/perf/cmd/benchstat@latest
go test -run='^$' -bench=. -benchmem -count=10 ./... > old.txt
# sửa code
go test -run='^$' -bench=. -benchmem -count=10 ./... > new.txt
benchstat old.txt new.txt
```

### Profiling

Mở pprof trên cổng riêng, chỉ nghe localhost. Không bao giờ để lộ ra internet.

```go
import _ "net/http/pprof"

// server API phải dùng mux riêng như ví dụ ở trên
go func() { log.Println(http.ListenAndServe("localhost:6060", nil)) }()
```

| Triệu chứng | Công cụ |
| --- | --- |
| CPU cao | `go tool pprof -http=:8081 http://localhost:6060/debug/pprof/profile?seconds=30` |
| RAM tăng dần | heap profile, so hai lần chụp bằng `-base` |
| GC chạy nhiều | heap với `-sample_index=alloc_objects` |
| Chậm mà CPU thấp | block, mutex profile (phải bật trong code), `go tool trace` |
| Goroutine rò rỉ | `/debug/pprof/goroutineleak` (1.27) |
| Xem biến nào lên heap | `go build -gcflags=-m ./...` |

### Giảm cấp phát

- Cấp sẵn dung lượng: `make([]T, 0, n)`, `make(map[K]V, n)`.
- Nối chuỗi trong vòng lặp bằng `strings.Builder`.
- Stream bằng `io.Reader`/`io.Writer` thay vì đọc hết vào RAM.
- Dùng lại `http.Client`, đóng `resp.Body`.
- `sync.Pool` chỉ khi profile cho thấy cần.
- Tránh reflection và `fmt.Sprintf` trên đường nóng.

### GC

- `GOGC` mặc định 100. Tăng lên thì GC ít hơn, tốn RAM hơn.
- Trong container, đặt `GOMEMLIMIT` thấp hơn giới hạn RAM, chừa khoảng 10–20%. Giữ `GOGC`, đừng tắt.
- Sau khi nâng Go, đo lại trước khi giữ các tham số cũ.

### PGO

Lấy CPU profile từ tải thật, lưu thành `default.pgo` trong thư mục `main`, build như bình thường. Số chính thức (tính đến Go 1.22) là nhanh hơn khoảng 2–14%.

```bash
curl -o cmd/api/default.pgo "http://localhost:6060/debug/pprof/profile?seconds=30"
go build -trimpath -ldflags="-s -w" ./cmd/api
```

Trên PowerShell, dùng `curl.exe`.

## Testing

```go
func TestAbs(t *testing.T) {
    tests := []struct {
        name     string
        in, want int
    }{
        {"dương", 2, 2},
        {"âm", -2, 2},
    }
    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            if got := Abs(tc.in); got != tc.want {
                t.Errorf("Abs(%d) = %d, want %d", tc.in, got, tc.want)
            }
        })
    }
}
```

- `go test -race -cover ./...` (trên Windows, `-race` cần CGO và trình biên dịch C như MinGW-w64).
- Fuzz cho code parse dữ liệu ngoài: `go test -fuzz=FuzzParse ./internal/core`.
- Code có timer và goroutine: dùng `testing/synctest`.
- Test DB trên Postgres thật bằng `testcontainers-go`.

## Công cụ hỗ trợ

| Công cụ | Việc | Cài bằng `go install` |
| --- | --- | --- |
| gopls | language server | `golang.org/x/tools/gopls@latest` |
| golangci-lint | gộp nhiều linter | xem mục đầu |
| staticcheck | phân tích tĩnh | `honnef.co/go/tools/cmd/staticcheck@latest` |
| govulncheck | tìm lỗ hổng có thật sự được gọi | `golang.org/x/vuln/cmd/govulncheck@latest` |
| dlv | debugger | `github.com/go-delve/delve/cmd/dlv@latest` |
| air | tự reload khi sửa code | `github.com/air-verse/air@latest` |
| sqlc | sinh code từ SQL | `github.com/sqlc-dev/sqlc/cmd/sqlc@latest` |
| goose | migration | `github.com/pressly/goose/v3/cmd/goose@latest` |
| gofumpt | format chặt hơn | `mvdan.cc/gofumpt@latest` |
| gotestsum | output test dễ đọc | `gotest.tools/gotestsum@latest` |
| goreleaser | đóng gói phát hành | `github.com/goreleaser/goreleaser/v2@latest` |

Để cả team dùng cùng version, ghim tool vào go.mod:

```bash
go get -tool golang.org/x/vuln/cmd/govulncheck@latest
go tool govulncheck ./...
```

IDE: VS Code với extension Go (miễn phí) hoặc GoLand.

## Lint và CI

`.golangci.yml`:

```yaml
version: "2"
linters:
  default: standard
  enable:
    - bodyclose
    - errorlint
    - gosec
    - noctx
    - revive
    - rowserrcheck
    - sqlclosecheck
formatters:
  enable:
    - gofumpt
    - goimports
```

`.github/workflows/ci.yml`:

```yaml
name: ci
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v5
      - uses: actions/setup-go@v6
        with:
          go-version: "1.27.5"
      - run: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
      - run: golangci-lint run
      - run: go test -race -cover ./...
      - run: go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

`Dockerfile`:

```dockerfile
FROM golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /api /api
ENTRYPOINT ["/api"]
```

## Skill cho AI coding agent

### Bộ skill Go

- [samber/cc-skills-golang](https://github.com/samber/cc-skills-golang): bộ đầy đủ nhất em tìm thấy, chừng 4,2k sao, gồm code style, concurrency, testing, performance, security, database, gopls... Nên chọn trước.
- [lucas-varjao/golang-skills](https://github.com/lucas-varjao/golang-skills): bản chọn lọc lại từ bộ trên cho Claude Code và Codex.
- [eduardo-sl/go-agent-skills](https://github.com/eduardo-sl/go-agent-skills): có skill review hiệu năng khá gọn.

```bash
# mọi agent hỗ trợ chuẩn Agent Skills
npx skills add https://github.com/samber/cc-skills-golang --all

# Claude Code
/plugin marketplace add samber/cc
/plugin install cc-skills-golang@samber
```

Nên đọc qua nội dung skill trước khi cài: đó là chỉ dẫn mà agent sẽ làm theo, có thể kèm script. Nếu tốn context, chỉ cài `golang-performance`, `golang-concurrency`, `golang-testing`, `golang-security`, `golang-error-handling`, `golang-gopls`.

### gopls MCP

Giúp agent tra định nghĩa, tham chiếu, lỗi biên dịch đúng theo code của bạn. Tính năng còn thử nghiệm.

```bash
claude mcp add gopls -- gopls mcp
gopls mcp -instructions > GOPLS.md
```

Agent khác hỗ trợ MCP: cấu hình command `gopls`, args `mcp`.

### Luật dán vào AGENTS.md hoặc CLAUDE.md

```text
- Go 1.27. Ưu tiên standard library, hỏi trước khi thêm dependency.
- Sửa xong phải chạy: gofmt, go vet, golangci-lint run, go test ./...
- Không bỏ qua error. Mọi I/O nhận context.Context và có timeout.
- Mọi goroutine phải có đường thoát.
- Tối ưu hiệu năng phải kèm benchmark trước và sau.
- Không sửa file sinh tự động.
```

## Nguồn để học và theo dõi

- [Go 1.27 release notes](https://go.dev/doc/go1.27) và [lịch sử phát hành](https://go.dev/doc/devel/release)
- [Hướng dẫn GC](https://go.dev/doc/gc-guide) và [PGO](https://go.dev/doc/pgo)
- [gopls MCP](https://go.dev/gopls/features/mcp)
- [golangci-lint changelog](https://golangci-lint.run/docs/product/changelog/)
- [Wails v3](https://wails.io/blog/wails-v3-released/)
- [Effective Go](https://go.dev/doc/effective_go), [Go blog](https://go.dev/blog), [Golang Weekly](https://golangweekly.com/)
