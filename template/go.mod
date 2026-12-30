module github.com/example/go-fullstack-template

go 1.26.0

// toolchain tách rời language version: nhận bản vá bảo mật + cải thiện runtime/compiler của 1.27
// mà KHÔNG bật tính năng ngôn ngữ mới (generic method, uuid, encoding/json/v2 vẫn bị chặn cho tới
// khi sửa dòng `go` ở trên). govulncheck trên go1.26.4 báo 16 CVE stdlib mà code gọi tới —
// dòng này là cách sửa rẻ nhất. Xem docs/FICTIONS-VA-SU-THAT.md.
toolchain go1.27.5

require github.com/jackc/pgx/v5 v5.11.0

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)
