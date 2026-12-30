# Module Go chuẩn cho fullstack: API + worker + app desktop dùng chung core

Demo chạy được ngay: HTTP API với graceful shutdown, pprof riêng trên localhost,
layered `internal/`, test + benchmark + fuzz, lint, Dockerfile, Makefile.

```bash
cd template
go test ./...
go test -run '^$' -bench=. -benchmem ./internal/core
go run ./cmd/api -addr :8080
curl.exe http://localhost:8080/healthz
```

## Cây thư mục

```text
template/
  cmd/
    api/main.go            # binary HTTP API. Chỉ wire + chạy, không nghiệp vụ.
  internal/
    core/                  # NGHIỆP VỤ THUẦN. Không biết HTTP, JSON, DB.
      user.go              #   entity, Service, interface Store (khai báo ở nơi dùng)
      user_test.go         #   table-driven + fuzz + benchmark, fake tự khai báo ở đây
    store/                 # hiện thực lưu trữ. Import core, không chiều ngược lại.
      memory.go            #   in-process map, thay bằng sqlc+pgx mà core không đổi
    httpapi/               # tầng vận chuyển: decode -> gọi core -> encode.
      server.go            #   ServeMux + method pattern, recover middleware, MaxBytesReader
      server_test.go       #   httptest, test 405/404/422/panic
  go.mod                   # `go 1.26` (language) + `toolchain go1.27.5` (compiler/runtime mới nhất)
  .golangci.yml            # cổng lint duy nhất, dùng chung cho người và AI
  Dockerfile               # multi-stage, CGO_ENABLED=0, distroless nonroot
  Makefile                 # một lệnh nhớ cho tất cả
```

## Luật dependency — điều quan trọng nhất của cây này

```text
cmd      -> httpapi, store, core
httpapi  -> core
store    -> core
core     -> chỉ stdlib
```

`core` không import ai trong ba package kia. Vì vậy test của `core` không thể dùng
`store.Memory` (sẽ thành import cycle) — và đó chính là bằng chứng `core` độc lập: nó chỉ
cần interface `Store` của nó, fake ~15 dòng trong file test là đủ.

## Đổi sang DB thật

`store/memory.go` implement `core.Store`. Thêm `store/users_sqlc.go` cùng interface, sửa
một dòng ở `cmd/api/main.go`. Không sửa `core`, không sửa `httpapi`.

## Việc còn lại khi lấy đây làm điểm khởi đầu

- Thay `store.NewMemory()` bằng Postgres + sqlc; thêm `migrations/` với `goose`.
- Thêm middleware request-id quanh `slog` (hiện mới có recover).
- Thêm validation đầy đủ cho input (hiện chỉ check email tối thiểu để giữ demo nhỏ).
- Nâng `go 1.27` trong go.mod và ghim tool bằng `tool` directive khi đội đã lên 1.27.
