# Template — module Go fullstack chạy được

HTTP API + Postgres/sqlc + app desktop dùng chung một lõi nghiệp vụ. Copy cả thư mục này rồi
đổi module path là có điểm khởi đầu thật, không phải skeleton rỗng.

```bash
go test ./...                      # 3 package, all ok
go run ./cmd/api                   # http://localhost:8080/healthz, pprof ở localhost:6060
go run ./cmd/api -dsn postgres://user:pass@localhost:5432/app?sslmode=disable
```

Không có Postgres vẫn chạy được: thiếu `-dsn` thì tự rơi về in-memory store.

## Cây thư mục

```text
template/
  cmd/api/main.go                  # wire + chạy server. Không có nghiệp vụ ở đây.
  internal/
    core/                          # NGHIỆP VỤ THUẦN — chỉ import stdlib
      user.go                      #   User, UserID, Service, interface Store (khai báo ở nơi dùng)
      user_test.go                 #   table-driven + fuzz + benchmark; fake khai báo tại chỗ
    store/                         # hiện thực lưu trữ. Import core, không chiều ngược lại.
      memory.go                    #   in-process, cho test/demo
      memory_test.go               #   dedupe email, thứ tự List, trả bản clone
      postgres.go                  #   pgx + sqlcgen — cùng interface, đổi 1 dòng ở cmd/
      queries/users.sql            #   SQL nguồn để sqlc sinh code
      sqlcgen/                     #   CODE SINH TỰ ĐỘNG — không sửa tay
    httpapi/                       # tầng vận chuyển: decode -> gọi core -> encode
      server.go                    #   ServeMux method pattern, recover, MaxBytesReader, DTO
      server_test.go
      list_test.go
  migrations/0001_init_users.sql   # goose, có UNIQUE index + khối Down
  sqlc.yaml                        # config sqlc v1.31.1
  go.mod                           # go 1.26.0 (language) + toolchain go1.27.5 (compiler)
  .golangci.yml                    # cổng lint duy nhất cho người lẫn AI
  Dockerfile                       # multi-stage, CGO_ENABLED=0, distroless nonroot
  Makefile                         # make check = cả cổng
```

## Luật dependency — thứ quan trọng nhất ở đây

```text
cmd      -> httpapi, store, core
httpapi  -> core
store    -> core, sqlcgen
sqlcgen  -> core
core     -> CHỈ stdlib
```

`core` không import ai trong ba package kia. Hệ quả thực tế, không phải lý thuyết: test của `core`
**không thể** dùng `store.Memory`, vì `internal/store` đã import `internal/core` (import cycle). Nên
`user_test.go` khai báo `fakeStore` ~25 dòng ngay trong package test — chính cái bất tiện đó là bằng
chứng `core` độc lập.

## Đổi backend: một dòng

```go
// cmd/api/main.go — openStore chọn theo flag -dsn
st, closeStore, err := openStore(log, dsn)   // "" => Memory; có DSN => Postgres
defer closeStore()
```

`store.Memory` và `store.Postgres` cùng implement `core.Store`. Không sửa `core`, không sửa
`httpapi`, không sửa test handler.

## sqlc: sửa SQL rồi generate, đừng sửa code sinh

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
sqlc generate                                        # -> internal/store/sqlcgen/
goose -dir migrations postgres "$DSN" up
```

Ba cái bẫy đã gặp thật khi dựng phần này (chi tiết ở
[`docs/FICTIONS-VA-SU-THAT.md`](../docs/FICTIONS-VA-SU-THAT.md)):

1. `overrides` theo `db_type: "text"` biến **mọi** cột text thành `UserID` — ra `GetUserByEmail(email
   core.UserID)`. Phải override theo `column: "users.id"`.
2. sqlc dán comment đầu file vào doc của query đầu tiên, **kể cả khi có dòng trống** — ghi chú cấp
   file phải đặt ở cuối file.
3. `namingcheck` từng bắt sửa `sqlcgen/*.go`. Đã sửa tool: miễn file mang
   `// Code generated ... DO NOT EDIT.` theo đặc tả go.dev/s/generatedcode.

`emit_methods_with_db_argument: true` khiến method nhận `db DBTX` — test truyền mock DBTX được mà
không cần Postgres sống.

## Vì sao `toolchain go1.27.5` mà `go 1.26.0`

Tách language version khỏi compiler: nhận bản vá bảo mật và cải thiện runtime/GC của 1.27 mà chưa mở
tính năng ngôn ngữ mới (generic method, `uuid`, `encoding/json/v2` vẫn bị chặn tới khi sửa dòng `go`).

`govulncheck ./...` đã chạy **bốn lần** trên module này, bốn kết quả khác nhau — và đó là lý do
`go.mod` phải có `golang.org/x/text v0.45.0`:

| Trạng thái | Kết quả |
| --- | --- |
| toolchain go1.26.4, chưa có pgx | **16 CVE** — `crypto/tls@go1.26.4`, trace chỉ thẳng `run → http.Server.ListenAndServe → tls.Conn.HandshakeContext` |
| + `toolchain go1.27.5` | **0** |
| + pgx v5.11.0 + sqlcgen | **2 CVE** — `golang.org/x/text@v0.29.0` (GO-2026-6629, GO-2026-5970) |
| + `go get golang.org/x/text@v0.45.0` | **0** |

Bài học: nâng toolchain **không** miễn nhiễm việc thêm dependency. `x/text` không phải dependency
trực tiếp — tìm thủ phạm bằng `go mod graph | Select-String 'x/text@'`, nó chỉ ra
`github.com/jackc/pgx/v5@v5.11.0 → golang.org/x/text@v0.29.0`.

Hai lưu ý thực dụng:

- **CI**: `actions/setup-go` với `go-version-file` đọc directive `go`, **bỏ qua** dòng `toolchain` → CI
  cài Go cũ hơn dự kiến và golangci-lint từ chối chạy. Đã ghim `go-version: "1.27.5"` trong workflow.
- `go mod tidy` trên Go 1.27 chuẩn hoá `go 1.26` thành **`go 1.26.0`** (đã gặp thật). Không đổi hành vi,
  chỉ làm diff nhiễu; sửa tay lại thì lần tidy sau đổi lại.

## Cổng kiểm tra

```bash
gofmt -l .                       # rỗng
go vet ./...                     # sạch
golangci-lint run                # 0 issues
go test ./...                    # pass
go run ../checks/namingcheck .   # namingcheck: OK
```

Đo trên máy soạn (toolchain go1.27.5, windows/amd64): cả 5 lệnh xanh; coverage `core` 79.3% ·
`httpapi` 79.7% · `store` 56.6%.

> Coverage `core` **giảm** so với bản trước (90.5%) vì validator email mới thêm ~60 dòng, và
> `go test -cover ./internal/core` chỉ tính test **trong** package đó — `Service.List`/`MaxPage`
> hiện 0% ở đây dù có test qua `httpapi`. Đó là giới hạn thật của con số, không phải bug.

## Cái template này KHÔNG có (cố ý)

- Không framework. `net/http` + `ServeMux` stdlib; thêm `chi` khi thật sự cần group/middleware sâu.
- Không DI framework (`fx`, `wire`) — constructor tay 4 dependency rõ hơn magic.
- Không package `utils`/`common`/`helpers`. Không interface nào chỉ để "sau này cần".
- Không ORM. SQL thật, struct có kiểu, không N+1 ẩn.
- Chưa có middleware request-id (mới có recover), chưa có integration test với DB thật.
- Validation email chặn đúng các hình dạng rác đã đo (khoảng trắng, display name, IP literal,
  label bắt đầu bằng `-`, TLD có số/một ký tự). Nó **không** phải bộ tuân thủ RFC 5322 và cố ý
  không dùng `net/mail`: đo thật trên go1.27.5, `mail.ParseAddress` nhận **7/11** input rác
  (bảng trong `internal/core/user_test.go`). `net/mail` parse cú pháp header, không trả lời câu
  "gửi tới đây được không".

## Việc nên làm tiếp khi biến nó thành dự án thật

1. Integration test bằng `testcontainers-go` (cần Docker — máy soạn không có nên chưa viết).
2. `/readyz` phân biệt liveness/readiness nếu chạy Kubernetes.
3. Chuyển `NewID()` sang package `uuid` trong stdlib sau khi nâng `go` directive lên 1.27.
4. Thay domain `user` bằng domain của anh; giữ nguyên hình dạng lớp.
