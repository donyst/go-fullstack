---
name: golang-security-hardening
description: Gia cố bảo mật cho dịch vụ Go gồm validate input, chống SQL injection, quản lý secret, chống path traversal (os.Root từ Go 1.24), chống SSRF, timeout HTTP/TLS (ML-DSA ở Go 1.27), không log PII và chạy gosec/govulncheck. Kích hoạt khi AI viết handler, truy vấn SQL, thao tác file, gọi HTTP ra ngoài, xử lý secret hoặc audit bảo mật.
---

# Gia cố bảo mật Go (Security Hardening)

Phạm vi: phòng thủ bề mặt nhập xuất, cơ sở dữ liệu, file, mạng, mật mã và log. Tuân thủ điều 7, 10, 12, 23 và 25 của `docs/00-luat-bat-di-bat-dich.md`.

## Luật bắt buộc

- [ ] Validate mọi input ở biên: độ dài, định dạng, miền giá trị; giới hạn body bằng `http.MaxBytesReader` trước khi decode.
- [ ] Giải mã JSON nghiêm ngặt (từ chối field lạ nếu API yêu cầu). Go 1.27+: `encoding/json/v2` mặc định từ chối UTF-8 không hợp lệ và key trùng trong object.
- [ ] Mọi truy vấn SQL dùng tham số (`$1`, `?`), cấm nối chuỗi input người dùng vào câu SQL.
- [ ] Cấm hardcode secret, API key, JWT secret, DSN trong code hoặc commit vào Git; đọc từ env/secret manager và fail sớm khi thiếu.
- [ ] Chống path traversal: Go 1.24+ dùng `os.OpenRoot(dir)` thay vì `filepath.Join(dir, userPath)` rồi `os.Open`.
- [ ] Chống SSRF khi fetch URL từ bên ngoài: allowlist scheme (`https`/`http`) và host nếu có thể; nếu nhận URL động, chặn IP loopback/private/link-local ngay tại `DialContext` và kiểm soát redirect.
- [ ] Cấm `http.DefaultClient` (không có timeout). Mọi `http.Client` và `http.Server` phải có timeout tường minh (`Timeout`, `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`).
- [ ] TLS tối thiểu `tls.VersionTLS12` (ưu tiên `tls.VersionTLS13` cho kết nối nội bộ mới); Go 1.27 hỗ trợ chữ ký hậu lượng tử ML-DSA (`MLDSA44`/`MLDSA65`/`MLDSA87`) trong TLS 1.3.
- [ ] Cấm log PII và bí mật (mật khẩu, token, cookie, header `Authorization`, email đầy đủ nếu chính sách cấm).
- [ ] Luôn vá lên bản Go có security fix (ví dụ `go1.27.5` vá `encoding/json`, `encoding/json/v2`, `mime`, `mime/multipart`, `net/http`) và chạy `govulncheck ./...` trước khi release.

## Ví dụ đúng / sai

### 1. SQL injection, path traversal và HTTP timeout

```go
// SAI: nối SQL, mở file ghép chuỗi trần, dùng http.DefaultClient, log token.
func bad(w http.ResponseWriter, r *http.Request, db *sql.DB, dir string) {
	q := "SELECT id FROM users WHERE email = '" + r.URL.Query().Get("email") + "'" // sai: SQLi
	_, _ = db.QueryContext(r.Context(), q)                                        // sai: nuốt err + không Close rows

	f, _ := os.Open(filepath.Join(dir, r.URL.Query().Get("file"))) // sai: ../../../etc/passwd
	defer f.Close()                                                // sai: nil panic nếu Open lỗi

	resp, _ := http.Get(r.URL.Query().Get("callback")) // sai: SSRF + không timeout + không Close body
	_ = resp
	slog.Info("auth", "header", r.Header.Get("Authorization")) // sai: lộ token vào log
}
```

```go
// ĐÚNG: parameterized SQL, os.OpenRoot (Go 1.24+), http.Client có timeout + MaxBytesReader.
func findUserID(ctx context.Context, db *sql.DB, email string) (int64, error) {
	var id int64
	if err := db.QueryRowContext(ctx, "SELECT id FROM users WHERE email = $1", email).Scan(&id); err != nil {
		return 0, fmt.Errorf("tìm user: %w", err)
	}
	return id, nil
}

func openAsset(baseDir, name string) (*os.File, error) {
	root, err := os.OpenRoot(baseDir)
	if err != nil {
		return nil, fmt.Errorf("mở root %s: %w", baseDir, err)
	}
	defer root.Close()
	f, err := root.Open(name) // tự chặn thoát khỏi baseDir (.., symlink escape)
	if err != nil {
		return nil, fmt.Errorf("mở file %s: %w", name, err)
	}
	return f, nil
}

func newHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		},
	}
}
```

### 2. Chặn IP nội bộ ở `DialContext` để giảm rủi ro SSRF

```go
func isBlockedIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}

func safeDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("tách addr: %w", err)
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", host, err)
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("không resolve được IP cho %s", host)
	}
	for _, ip := range ips {
		if isBlockedIP(ip.IP) {
			return nil, fmt.Errorf("chặn IP nội bộ %s", ip.IP)
		}
	}
	var d net.Dialer
	d.Timeout = 5 * time.Second
	return d.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
}
```

(Khi dùng `safeDialContext`, kết nối trực tiếp tới IP đã kiểm tra giúp tránh DNS rebinding; cấu hình `CheckRedirect` kiểm tra lại scheme/host mỗi bước redirect.)

## Lỗi AI thường gặp

- Ghép `filepath.Clean` + `strings.HasPrefix(p, dir)` mà thiếu dấu phân cách (`/`): `/srv/app` khớp nhầm `/srv/app-secret`. Dùng `os.OpenRoot` (Go 1.24+) để bỏ hẳn lỗi này.
- Kiểm tra SSRF bằng string host (`host != "localhost"`) → bị lách qua `127.0.0.1`, `::1`, `0.0.0.0`, IPv6-mapped IPv4 hoặc DNS trỏ về IP private.
- Dùng `http.Server{Addr: ":8080", Handler: mux}` thiếu `ReadHeaderTimeout` (dễ dính Slowloris).
- Quên `defer resp.Body.Close()` hoặc đọc hết `resp.Body` bằng `io.ReadAll` không qua `io.LimitReader`.
- So sánh secret/HMAC bằng `==` thay vì `crypto/subtle.ConstantTimeCompare`.
- Dùng `math/rand` sinh token/session/ID bảo mật thay vì `crypto/rand` (hoặc `uuid` stdlib Go 1.27 cho UUID).
- Log nguyên struct request/user chứa password hash, token, số điện thoại.

## Lệnh kiểm tra

```bash
govulncheck ./...
gosec ./...              # nếu chưa cài: báo rõ chưa chạy; xin phép trước khi thêm tool/CI
golangci-lint run
go vet ./...
go test ./...
```

Lưu ý: `govulncheck` quét đúng đường gọi thực tế tới hàm có CVE trong stdlib và module phụ thuộc. Kiểm tra thêm `go version` để đảm bảo đang dùng bản vá mới nhất (`go1.27.5` hoặc `go1.26.12` tại thời điểm tài liệu).
