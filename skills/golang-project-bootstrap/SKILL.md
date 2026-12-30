---
name: golang-project-bootstrap
description: Dựng mới module Go tối thiểu đúng quy ước với cây cmd/internal/migrations, tool directive trong go.mod (Go 1.24+), cấu hình .golangci.yml v2, GitHub Actions CI, Dockerfile distroless và cổng kiểm tra gofmt/vet/test/govulncheck. Kích hoạt khi AI khởi tạo dự án Go mới, thêm CI/Dockerfile, ghim tool hoặc tổ chức lại cây thư mục.
---

# Khởi tạo dự án Go (Project Bootstrap)

Phạm vi: scaffold dự án nhỏ-đến-vừa, ưu tiên stdlib, ghim version tool và tự động hoá cổng xanh ngay từ commit đầu. Tuân thủ điều 4–6, 23 và 25 của `docs/00-luat-bat-di-bat-dich.md`.

## Luật bắt buộc

- [ ] Dùng cây tối thiểu `cmd/<bin>/main.go`, `internal/core`, `internal/httpapi`, `internal/store`, `migrations/` (nếu có DB). Ghi rõ đây là thoả thuận gọn nhẹ; ngay cả `golang-standards/project-layout` cũng không phải chuẩn chính thức của Go team.
- [ ] `cmd/<bin>/main.go` chỉ đọc config, khởi tạo dependency, gắn signal shutdown và gọi server. Cấm viết nghiệp vụ trong `main.go`.
- [ ] Không tạo sẵn thư mục rỗng (`api/`, `scripts/`, `pkg/`, `utils/`). Chỉ thêm khi thật sự có file.
- [ ] Ghim version Go phù hợp toolchain (hiện tại bản stable mới nhất là `go1.27.5`, bản song song `go1.26.12`; `template/` repo này dùng `go 1.26`). Cấm tự nâng `go` trong `go.mod` có sẵn nếu chưa được yêu cầu.
- [ ] Go 1.24+: ghim công cụ CLI dev bằng `tool` directive (`go get -tool ...`), không cài trôi nổi `@latest` ở từng máy.
- [ ] Dùng cấu hình `golangci-lint` v2 (`version: "2"`; bản mới nhất đã kiểm chứng: `v2.16.0`, 2026-12-09).
- [ ] CI chạy đủ cổng bắt buộc: `gofmt -l .`, `go vet ./...`, `golangci-lint run`, `go build ./...`, `go test -race ./...`, `govulncheck ./...`.
- [ ] Dockerfile multi-stage, build tĩnh `CGO_ENABLED=0`, chạy user non-root trên distroless; không ship source code hay shell vào image runtime.

## Ví dụ đúng / sai

### 1. Cây thư mục tối thiểu (đúng vs thổi phồng)

```text
# SAI: dựng sẵn hàng chục thư mục theo blog mà dự án chỉ có 3 file.
pkg/utils/   pkg/common/   internal/models/   internal/helpers/   api/   deployments/

# ĐÚNG: bắt đầu phẳng, ranh giới rõ, trình biên dịch bảo vệ internal/.
myapi/
  go.mod
  .golangci.yml
  Dockerfile
  cmd/api/main.go
  internal/
    core/user.go
    core/user_test.go
    httpapi/server.go
    httpapi/server_test.go
    store/memory.go
  migrations/           # chỉ tạo khi dự án thực sự dùng DB
```

### 2. Lệnh khởi tạo thật và cấu hình nền

```bash
mkdir myapi && cd myapi
go mod init github.com/org/myapi
# Ghim CLI tool trong go.mod (Go 1.24+):
go get -tool golang.org/x/vuln/cmd/govulncheck@latest
# Gỡ/cài golangci-lint v2.16.0 theo bản phát hành chính thức của repo (khuyến nghị binary/CI action).
# Trên máy không dùng Windows+gcc, chạy -race trong CI Linux.
```

`.golangci.yml` tối thiểu (schema v2 — kiểm tra lại bằng `golangci-lint config verify`):

```yaml
version: "2"
linters:
  default: standard
  enable:
    - errcheck
    - govet
    - ineffassign
    - staticcheck
    - unused
    - bodyclose
    - errorlint
formatters:
  enable:
    - gofmt
```

`Dockerfile` multi-stage (pin digest image thực tế khi lên production):

```dockerfile
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
USER nonroot:nonroot
ENTRYPOINT ["/api"]
```

`.github/workflows/ci.yml` rút gọn (ghim SHA action khi dùng production):

```yaml
name: ci
on: [push, pull_request]
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      # Bản mới nhất kiểm chứng 30/12/2026: checkout v7.0.1, setup-go v7.1.0,
      # golangci-lint-action v10.0.0. Ghim SHA khi dùng production.
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with:
          go-version: "1.27.5"   # ghim tường minh; go-version-file đọc `go` chứ KHÔNG đọc `toolchain`
      - run: test -z "$(gofmt -l .)"
      - run: go vet ./...
      - run: go build ./...
      - run: go test -race ./...
      - uses: golangci/golangci-lint-action@v10
        with:
          version: v2.16.0
      - run: go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

> `go-version-file` là cái bẫy: nó đọc directive `go` trong go.mod, bỏ qua dòng `toolchain`.
> Nếu go.mod ghi `go 1.26` + `toolchain go1.27.5`, CI sẽ cài Go 1.26 và golangci-lint từ chối chạy
> ("language version used to build golangci-lint is lower than the targeted Go version").

(Ghi chú: version `actions/checkout`, `actions/setup-go`, `golangci-lint-action` và tag `distroless` ở trên là ví dụ cấu trúc — cần đối chiếu bản mới nhất/SHA thực tế trước khi đưa vào repo thật.)

## Lỗi AI thường gặp

- Tạo file `.golangci.yml` theo schema v1 cũ rồi chạy với `golangci-lint` v2 (`v2.16.0`) → lỗi parse config.
- Dựng sẵn 15 package trống và đặt `models/`, `utils/`, `helpers/` trái `namingcheck`.
- Dùng `FROM golang:latest` làm image runtime (lớn, chứa compiler và shell, tăng bề mặt tấn công).
- Quên `CGO_ENABLED=0` khi copy binary sang image distroless static → crash `not found` do thiếu glibc động.
- Bỏ sót `go.mod` `tool` directive, khiến thành viên khác và CI chạy version `govulncheck` khác nhau.
- Tự thêm framework (Gin, Fiber, Wire, Cobra) khi stdlib `net/http` `ServeMux` (method + wildcard từ Go 1.22+) đã đủ dùng.
- Giả định máy Windows local có sẵn `golangci-lint`, `govulncheck`, `air`, `goose`, `staticcheck`, `gofumpt` (cần kiểm tra trước khi gọi).

## Lệnh kiểm tra

```bash
test -z "$(gofmt -l .)"    # Linux/macOS; PowerShell: if (gofmt -l .) { exit 1 }
go vet ./...
golangci-lint config verify
golangci-lint run
go build ./...
go test ./...              # CI Linux: go test -race ./...
go tool govulncheck ./...  # nếu đã ghim bằng go get -tool; không thì govulncheck ./...
```

Tại repo `go-fullstack`, chạy thêm `go run ./checks/namingcheck .` (hoặc `go run ../checks/namingcheck .` từ thư mục con).
