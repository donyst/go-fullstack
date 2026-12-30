# 07b · Thư viện theo nhóm — số liệu kiểm chứng 30/12/2026

Lấy từ GitHub API (`stargazers_count`, `pushed_at`, `releases/latest`). Dùng bảng này để trả lời
câu "lib này còn sống không?" thay vì tin bài viết năm 2023. **Sao không phải chất lượng** — nó chỉ
là tín hiệu bảo trì; xem cùng cột "push gần nhất".

## Cột sống còn: repo nào đang được maintain

| Repo | Sao | Push gần nhất | Release mới | Nhận xét |
| --- | --- | --- | --- | --- |
| `gin-gonic/gin` | 89.892 | 2026-12-27 | — | framework lớn nhất, vẫn sôi động |
| `gofiber/fiber` | 41.243 | 2026-12-30 | — | chạy trên `fasthttp`, **không** cùng hệ `net/http` |
| `spf13/cobra` | 45.010 | 2026-12-19 | — | CLI mặc định của hệ Go |
| `spf13/viper` | 30.629 | 2026-12-21 | — | phổ biến nhưng "ăn" nhiều dependency; cân nhắc `caarlos0/env` |
| `labstack/echo` | 32.930 | 2026-12-20 | — | |
| `air-verse/air` | 24.221 | 2026-12-24 | — | reload khi dev |
| `stretchr/testify` | 26.264 | 2026-11-20 | — | push hơi lâu so với các repo khác trong danh sách này |
| `uber-go/zap` | 24.732 | **2026-09-16** | — | chậm lại rõ rệt; `log/slog` đủ cho phần lớn dự án |
| `grpc/grpc-go` | 23.154 | 2026-12-29 | — | |
| `redis/go-redis` | 22.300 | 2026-12-28 | — | |
| `samber/lo` | 21.456 | 2026-12-30 | v1.53.0 (02/03/2026) | release chậm, push vẫn đều |
| `go-playground/validator` | 20.256 | 2026-12-24 | — | |
| `golang-migrate/migrate` | 19.192 | 2026-12-21 | — | lựa chọn migration thay `goose` |
| `sqlc-dev/sqlc` | 18.703 | 2026-12-30 | — | đang rất sôi động |
| `goreleaser/goreleaser` | 16.228 | 2026-12-30 | — | |
| `pressly/goose` | 11.914 | 2026-12-26 | — | |
| `golang-jwt/jwt` | 9.291 | 2026-12-04 | v5.4.0 (30/11/2026) | |
| `open-telemetry/opentelemetry-go` | 6.643 | 2026-12-29 | — | |
| `google/uuid` | 6.170 | **2024-11-14** | — | ít lý do dùng từ Go 1.27 (stdlib có `uuid`) |
| `coder/websocket` | 5.641 | 2026-12-22 | — | ít dependency hơn `gorilla/websocket` |
| `oklog/ulid` | 5.049 | 2026-10-29 | — | |
| `testcontainers/testcontainers-go` | 5.076 | 2026-12-30 | v0.45.0 (05/11/2026) | |
| `danielgtaylor/huma` | 4.648 | 2026-12-22 | — | OpenAPI-first trên `net/http` |
| `uptrace/bun` | 5.026 | 2026-11-27 | — | query-builder-first, ít magic hơn GORM |
| `alexedwards/argon2id` | 733 | **2025-10-28** | — | **đứng yên hơn 1 năm** — xem hộp dưới |
| `go-chi/chi` | chưa lấy được | — | v5.5.0 (14/10/2026) | router nhỏ, sát chuẩn |
| `jackc/pgx` | 14.595 | 2026-12-28 | v5.11.0 (07/09/2026) | driver Postgres chuẩn. **Lưu ý:** v5.11.0 kéo `golang.org/x/text@v0.29.0` transitively, dính GO-2026-6629 + GO-2026-5970 — phải `go get golang.org/x/text@v0.45.0`. Đã gặp thật khi dựng template. |
| `go-gorm/gorm` | chưa lấy được | — | v1.31.2 (25/06/2026) | |
| `ent/ent` | chưa lấy được | — | v0.14.6 (**23/03/2026**) | release chậm nhất nhóm ORM — cân nhắc kỹ |

> [!IMPORTANT]
> **`crypto/argon2` không có trong stdlib.** Đã kiểm chứng bằng `go doc crypto/argon2` trên
> go1.26.4 → "cannot find package". Docs nào gợi ý "argon2 của stdlib" là sai.
> Hệ quả: `alexedwards/argon2id` (733 sao, commit cuối 28/10/2025) chỉ là wrapper mỏng quanh
> `golang.org/x/crypto/argon2`. **Dùng thẳng `golang.org/x/crypto/argon2`** — `x/` là repo của
> dự án Go, được maintain, và bạn bỏ được một dependency trung gian đang đứng yên.
> Với mật khẩu người dùng, `golang.org/x/crypto/bcrypt` vẫn là lựa chọn mặc định ít suy nghĩ nhất.

## Chọn theo nhu cầu — kèm điều kiện dừng

| Nhu cầu | Mặc định | Khi nào cân nhắc khác |
| --- | --- | --- |
| HTTP router | `net/http` (ServeMux có method pattern từ 1.22) | cần middleware/group nhiều → `chi`; cần binding sẵn → Gin/Echo |
| HTTP hiệu năng cực cao | ở lại `net/http` + PGO | chỉ đổi Fiber khi đã **đo** và chấp nhận mất hệ `net/http` (middleware, `httptest`, OTel instrumentation) |
| API có schema | `huma` (OpenAPI sinh từ struct) | team quen annotation → `swaggo/swag` |
| Postgres | `pgx` + `sqlc` | cần query động → `bun`; cần active-record → GORM, đổi lấy magic |
| Migration | `goose` | team đã dùng `golang-migrate` thì giữ, đừng đổi vì sở thích |
| SQLite không CGO | `modernc.org/sqlite` | cần hiệu năng tối đa → `mattn/go-sqlite3` (cần CGO) — *chưa kiểm chứng sao/pushed* |
| Log | `log/slog` | handler đặc thù (fan-out, sampling) → `samber/slog-multi`; về sau → zap |
| Đồng thời có tổ chức | `golang.org/x/sync/errgroup` | chống stampede → `singleflight` (cùng module `x/sync`) |
| Rate limit | `golang.org/x/time/rate` | nhiều instance → Redis, đừng đếm in-memory |
| Config | env + struct tự parse, hoặc `caarlos0/env` | cần file + remote + hot reload → viper (đổi lại: nhiều dependency) |
| CLI | `cobra` | command đơn lẻ → `flag` stdlib đủ rồi |
| Test assertion | `testing` thuần | team đã quen → testify. Đừng thêm testify chỉ để viết `assert.Equal` |
| DB test | `testcontainers-go` | CI không có Docker → tách integration test, đừng giả Postgres bằng SQLite |
| gRPC | `grpc-go` + `buf` | code sinh phải commit và **cấm sửa tay** |
| Observability | OTel SDK + Prometheus client | dự án nhỏ → slog + một `/metrics` đơn giản trước |
| UUID | Go 1.27: `uuid` trong stdlib | module còn `go 1.26` → `google/uuid` (nhớ repo đó push cuối 2024) |

## Đọc số sao cho đúng

1. **Sao + `pushed_at` + `releases/latest` phải xem cùng nhau.** 89k sao mà 3 năm không release khác
   hẳn 5k sao release tuần trước.
2. Repo `google/*` lâu push (vd. `google/uuid`) không nhất thiết tệ — có thể đã ổn định. Nhưng khi
   Go 1.27 có `uuid` trong stdlib thì lý do tồn tại của nó giảm đi thật.
3. Repo release chậm trong nhóm ORM (`ent` — 23/03/2026) là tín hiệu hỏi lại trước khi cam kết.
4. Chi phí thật là dependency transitif: `go mod graph` trước và sau khi thêm lib.

## Lệnh tự kiểm tra cho danh sách của riêng bạn

```bash
go list -m all | Measure-Object -Line            # bạn đang nợ bao nhiêu module
go mod graph | Select-String 'ten-module@'       # ai kéo nó vào
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
go list -deps ./... | Measure-Object -Line       # bao nhiêu package sẽ được compile
```

## Nguồn đã đối chiếu

- GitHub API `repos/{owner}/{repo}` + `releases/latest`, chạy 30/12/2026; output lưu ở
  [`sources/gh-libs.json`](../sources/gh-libs.json).
- `crypto/argon2` không có trong stdlib: `go doc crypto/argon2` trên go1.26.4 windows/amd64.
- `uuid` trong stdlib từ Go 1.27: `docs/sources/go1.27-notes.txt`.
- Version tool và bản Go: [`FICTIONS-VA-SU-THAT.md`](../FICTIONS-VA-SU-THAT.md).
