# 06 · Bảo mật — những gì Go mặc định làm hộ, và những gì không

Go an toàn hơn多数 ngôn ngữ cùng cỡ vì: memory safe, không eval chuỗi thành code,
`crypto/*` trong stdlib được audit, binary tĩnh khó injection. Nhưng nó **không** vô hiệu hoá
các lỗi logic ứng dụng — 90% vụ thực tế là ở đó.

## Bảng "đã an toàn mặc định / phải tự lo"

| Việc | Mặc định | Ghi chú |
| --- | --- | --- |
| Buffer overflow / use-after-free | ✅ | trừ CGO — mỗi `import "C"` là mở cửa C |
| SQL injection | ❌ | phụ thuộc bạn dùng placeholder hay nối chuỗi |
| Path traversal | ❌ | `filepath.Clean` + kiểm tra prefix, hoặc `os.Root` (1.24+) |
| Command injection | ❌ | `exec.Command("sh","-c",userInput)` = RCE tự tặng |
| SSRF | ❌ | tự validate/allowlist destination, tắt redirect |
| Timing attack khi so token | ❌ | phải dùng `crypto/subtle.ConstantTimeCompare` |
| CSRF | ❌ | không có sẵn; cookie `SameSite=Lax` + token |
| Random cho security | ⚠️ | `crypto/rand` đúng; `math/rand` **không** dùng cho token |
| HTTP timeout | ❌ | `http.Client` mặc định **không timeout** — self-DoS |
| TLS cert verify | ✅ | `http.Client` mặc định verify; đừng tắt |
| Logging secret | ❌ | tự kiểm soát |

## Checklist phải qua trước khi merge

- [ ] HTTP server có `ReadHeaderTimeout` (bắt buộc — chậm body attack), `ReadTimeout`, `WriteTimeout`, `IdleTimeout`, `MaxHeaderBytes`.
- [ ] HTTP client dùng instance riêng có `Timeout`, **không** dùng `http.DefaultClient`, **không** `InsecureSkipVerify: true`.
- [ ] Request body giới hạn: `http.MaxBytesReader(w, r.Body, 1<<20)`.
- [ ] SQL: mọi giá trị là placeholder `$1`/`?`; tên bảng/cột từ allowlist, không từ input.
- [ ] Password: `argon2id` hoặc `bcrypt` (cost ≥ 10) hoặc `scrypt`. Không MD5/SHA1/SHA256 thuần.
- [ ] Token/session: `crypto/rand`, ≥ 32 byte, so sánh constant-time, lưu hash nếu DB bị đọc trộm.
- [ ] Cookie: `HttpOnly`, `Secure`, `SameSite`.
- [ ] File path: clean rồi kiểm tra vẫn nằm trong thư mục gốc; tốt nhất `os.Root`.
- [ ] Không `exec.Command` với chuỗi Shell. Nếu buộc: truyền argv riêng rẻ, không qua shell.
- [ ] Error trả ra client là thông điệp chung; chi tiết chỉ log server-side.
- [ ] Header: `X-Content-Type-Options: nosniff`; nếu có UI thì CSP; `Server` header tối giản.
- [ ] `govulncheck ./...` sạch (báo CVE **thực sự được gọi**, không phải có trong go.sum).
- [ ] `gosec` (bật trong golangci-lint) sạch.
- [ ] Không secret trong repo: gitignore `.env`, dùng env var / secret manager; bật push protection trên GitHub.

## Vài mẫu code

### Server có timeout (đủ dùng, không framework)

```go
srv := &http.Server{
    Addr:              ":8080",
    Handler:           wrapped,
    ReadHeaderTimeout: 5 * time.Second,   // chống slowloris
    ReadTimeout:       15 * time.Second,
    WriteTimeout:      30 * time.Second,
    IdleTimeout:       60 * time.Second,
    MaxHeaderBytes:    1 << 20,
}
```

### Client tái sử dụng, có timeout, không redirect mù

```go
var client = &http.Client{
    Timeout: 10 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 20,
        IdleConnTimeout:     90 * time.Second,
    },
    CheckRedirect: func(req *http.Request, via []*http.Request) error {
        return http.ErrUseLastResponse // gọi API bên ngoài: tự quyết định, đừng theo
    },
}
```

Dùng lại một `Client` là bắt buộc — mỗi lần `&http.Client{}` mới là một connection pool mới,
và pool cũ không được đóng → tăng socket/RSS theo thời gian.

### Path nằm trong thư mục cho phép

```go
func readUnder(root, rel string) ([]byte, error) {
    f, err := os.OpenRoot(root)          // Go 1.24+
    if err != nil { return nil, err }
    defer f.Close()
    // os.Root chặn việc escape khỏi root; mở file bằng path tương đối
    return f.ReadFile(filepath.ToSlash(rel))
}
```

Không có `os.Root` (module đang `go 1.23`): `filepath.Clean` rồi kiểm tra
`strings.HasPrefix(cleaned, base+string(os.PathSeparator))` — và nhớ case-sensitivity khác nhau
giữa Windows/Linux, trên Windows phải so bằng `filepath.Equal`.

### So sánh token

```go
if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
    http.Error(w, "sai token", http.StatusForbidden)
    return
}
```

### Log không rò bí mật

```go
// slog HandlerOptions.ReplaceAttr lọc tập trung, không phải từng call site
opts := &slog.HandlerOptions{
    ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
        switch strings.ToLower(a.Key) {
        case "password", "token", "authorization", "secret", "api_key", "cookie":
            return slog.String(a.Key, "[redacted]")
        }
        return a
    },
}
```

## Xác thực & phiên — mấy quyết định hay sai

- **JWT để làm gì?** Nếu token chỉ dùng gọi lại chính service của bạn, session opaque + store
  thường đơn giản hơn và **thu hồi được ngay**. JWT có nghĩa khi nhiều service độc lập phải tự verify.
- Nếu vẫn JWT: `alg` fix cứng (HS256/ES256/RS256 theo ý bạn), **không** tin header `alg` từ
  client (`none` attack), `iss`/`aud` bắt buộc, expiry ngắn, refresh riêng.
- Password reset: token một lần, hashed khi lưu, TTL 15–30 phút, vô hiệu hoá session cũ sau đổi mật khẩu.
- Rate limit ở cả login **và** endpoint đắt: `golang.org/x/time/rate`; nhiều instance thì Redis, đừng đếm in-memory.

## Supply chain — thứ đang ăn thời gian của team Go nhiều nhất

```bash
go mod tidy
go mod verify
govulncheck ./...                      # call-graph aware
go list -m all                         # bạn đang nợ bao nhiêu module
go mod graph | Select-String 'name@'   # ai kéo nó vào
```

Nguyên tắc thực dụng:

1. Thêm dependency = chấp nhận bảo trì code của người khác. Kiểm tra: sao, commit gần nhất,
   có security policy, có `go.mod` đang maintain không.
2. Ưu tiên `golang.org/x/...` và lib có maintainer công khai hơn "tool 400 sao mới toanh".
3. Pin tool qua `tool` directive (1.24+) để build reproducibility giữa các máy.
4. Trong CI chỉ cần `go mod download` trước, rồi copy nốt source → layer cache tốt và phát hiện
   go.mod đổi sớm.
5. Tự hỏi trước khi import: stdlib đã có chưa? `strings`, `slices`, `maps`, `sort`, `time`,
   `encoding/*` giải quyết được phần lớn việc mà lib nhỏ hay để làm.

### CVE transitif là sao? Bằng chứng từ chính template của repo này

Thêm pgx vào template, `govulncheck` chạy bốn lần, bốn kết quả:

| | Kết quả |
| --- | --- |
| toolchain cũ, chưa có pgx | 16 CVE (stdlib) |
| nâng toolchain | 0 |
| **thêm pgx v5.11.0** | **2 CVE** |
| nâng `golang.org/x/text` lên v0.45.0 | 0 |

Hai CVE ở dòng 3 **không nằm trong code nào tôi viết**, mà trong dependency của dependency:

```text
go mod graph | Select-String 'x/text@'
  github.com/jackc/pgx/v5@v5.11.0  golang.org/x/text@v0.29.0     <- đây là thủ phạm
```

`GO-2026-6629` (panic khi parse input độc trong `x/text/secure/precis`) và `GO-2026-5970` (vòng lặp
vô hạn). Trace mà `govulncheck` đưa ra chỉ rõ đường gọi — không phải báo cáo kiểu "package này có
lỗ hổng":

```text
sqlcgen.Queries.InsertUser calls pgxpool.Pool.QueryRow,
  which eventually calls precis.Profile.String
```

Ba điều rút ra:

1. **Nâng toolchain không miễn nhiễm việc thêm dependency.** Một commit `go get pgx` có thể làm CI
   bảo mật chuyển từ xanh sang đỏ.
2. **Bảng "đã kiểm chứng" nào cũng có hạn dùng.** Ghi kèm ngày và phạm vi, đừng viết như chân lý.
3. **Lỗi ở lib bạn không import trực tiếp vẫn là lỗi của bạn** khi khai thác được qua đường gọi thật.
   Vì vậy `go list -m all` phải là thói quen, không phải tuỳ chọn.

Cách sửa theo thứ tự ưu tiên: nâng dependency trung gian (`go get golang.org/x/text@latest`) →
cHECK xem lib chính đã có bản mới hơn chưa (`go list -m -versions github.com/jackc/pgx/v5`) →
nếu chưa thể nâng, ghi rõ CVE đang chấp nhận + đường gọi cụ thể + lý do, thay vì im lặng tắt cảnh báo.

## Khi bị lộ secret

Không "đợi patch". Quy trình tối thiểu: revoke & rotate trước → kiểm tra audit log truy cập
trong toàn bộ thời kỳ secret sống → xoá khỏi git history bằng `git filter-repo` (và force push,
biết rằng fork/clone vẫn còn) → viết lại history sự cố, không blame cá nhân.

## Nguồn đã đối chiếu

- `os.Root` ở Go 1.24, `errors.AsType` 1.26, `goroutineleak` 1.26/1.27: `docs/sources/go1.24-notes.txt`, `go1.26-notes.txt`, `go1.27-notes.txt`
- Vá bảo mật 1.27.5 đụng `net/http`, `mime/multipart`, `encoding/json`: `docs/sources/go-release-history.txt`
- `govulncheck`: <https://go.dev/vuln/> · gosec: <https://github.com/securego/gosec>
- Mẫu server timeout chạy thật ở `template/cmd/api/main.go`; chuỗi 4 lần `govulncheck` ở
  `docs/FICTIONS-VA-SU-THAT.md` (mục "Chuỗi CVE đầy đủ"), tái hiện được trên `template/`.
