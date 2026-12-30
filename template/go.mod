module github.com/example/go-fullstack-template

go 1.26

// toolchain tách rời language version: nhận bản vá bảo mật + cải thiện runtime/compiler của 1.27
// mà KHÔNG bật tính năng ngôn ngữ mới (generic method, uuid, encoding/json/v2 vẫn bị chặn cho tới
// khi sửa dòng `go` ở trên). govulncheck trên go1.26.4 báo 16 CVE stdlib mà code gọi tới —
// dòng này là cách sửa rẻ nhất. Xem docs/FICTIONS-VA-SU-THAT.md.
toolchain go1.27.5
