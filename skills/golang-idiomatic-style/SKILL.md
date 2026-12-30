---
name: golang-idiomatic-style
description: Áp dụng phong cách Go chuẩn mực về đặt tên, cấu trúc package tối thiểu, doc comment, zero value, interface nhỏ và tránh primitive obsession. Kích hoạt khi AI tạo package mới, refactor API/struct/interface, review quy ước Go, hoặc chuẩn hoá code Go 1.26/1.27.
---

# Phong cách Go chuẩn mực (Idiomatic Style)

Phạm vi: cấu trúc package, đặt tên, thiết kế kiểu, interface và doc comment. Tuân thủ điều 1–6 và 13–18 của `docs/00-luat-bat-di-bat-dich.md` cùng `checks/namingcheck`.

## Luật bắt buộc

- [ ] Package là danh từ miền nghiệp vụ (`user`, `billing`, `order`), khớp `^[a-z][a-z0-9]*$` và trùng tên thư mục cha (trừ `cmd/*` và `main`).
- [ ] Cấm tuyệt đối tên package: `utils`, `common`, `helpers`, `misc`, `shared`, `base`, `util`, `model`.
- [ ] Một thư mục một package (ngoại lệ duy nhất: `foo_test`).
- [ ] Tên file chữ thường + gạch dưới (`user_repo.go`), file test kết thúc bằng `_test.go`.
- [ ] Bắt đầu phẳng; code không phải API công khai nằm trong `internal/`. Chỉ đưa ra `pkg/` khi chủ ý công bố cho module ngoài.
- [ ] Symbol export (func cấp package, type, const, var) có doc comment bắt đầu bằng chính tên symbol (miễn file `_test.go`).
- [ ] Nhận interface, trả struct. Khai báo interface ở phía **dùng**, tối đa 1–3 method; chỉ tạo khi có ≥2 implementation thật hoặc cần thay trong test.
- [ ] Bọc ID/tiền/giá trị miền thành kiểu riêng (`type UserID string`, `type Money int64`); cấm `float32`/`float64` cho tiền.
- [ ] Zero value của struct phải dùng được ngay, hoặc cung cấp constructor `NewXxx(...)`.
- [ ] Trả slice/map rỗng khi nghĩa là "không có gì"; phía nhận chấp nhận `nil` (`len(nil) == 0`, `range nil` không lặp).
- [ ] Go 1.26+: dùng `new(expr)` khi cần con trỏ tới giá trị biểu thức (ví dụ `Age: new(yearsSince(born))`). Go 1.27+: generic method dùng được trên struct, nhưng không áp dụng cho method của interface.

## Ví dụ đúng / sai

### 1. Interface ở nơi dùng và kiểu miền

```go
// SAI: package utils gom hàm rời rạc; interface đặt bên cung cấp; tiền dùng float64.
package utils // vi phạm pkg-forbidden

type UserRepository interface { // đặt ở store thay vì caller, 1 implementation
	Get(id string) (any, error) // primitive obsession + trả any
	Save(u any) error
	Delete(id string) error
	Count() int
	Ping() error
}

func CalcTotal(price float64, qty int) float64 { // sai: float64 cho tiền
	return price * float64(qty)
}
```

```go
// ĐÚNG: package theo miền, interface nhỏ ở nơi dùng, kiểu rõ nghĩa.
package order

import "context"

// OrderID định danh đơn hàng, tránh truyền nhầm với UserID.
type OrderID string

// Money lưu số tiền ở đơn vị nhỏ nhất (đồng/cent).
type Money int64

// Reader chỉ khai báo đúng method package order cần.
type Reader interface {
	Get(ctx context.Context, id OrderID) (Order, error)
}

// Order biểu diễn một đơn hàng.
type Order struct {
	ID    OrderID
	Total Money
}

// Total tính tổng tiền chính xác bằng số nguyên.
func Total(unitPrice Money, qty int64) Money {
	return unitPrice * Money(qty)
}
```

### 2. Zero value và doc comment

```go
// SAI: struct chưa init gây panic; doc comment không bắt đầu bằng tên symbol.
package cache

// Kho bộ nhớ tạm dùng map chưa cấp phát. // sai: không bắt đầu bằng "Cache"
type Cache struct {
	items map[string]string
}

func (c *Cache) Set(k, v string) {
	c.items[k] = v // sai: panic assignment to entry in nil map khi dùng var c Cache
}
```

```go
// ĐÚNG: lazy-init giúp zero value dùng được ngay; doc comment chuẩn Go.
package cache

import "sync"

// Cache lưu cặp key-value an toàn trong bộ nhớ; zero value dùng được ngay.
type Cache struct {
	mu    sync.Mutex
	items map[string]string
}

// Set ghi giá trị cho k.
func (c *Cache) Set(k, v string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.items == nil {
		c.items = make(map[string]string)
	}
	c.items[k] = v
}
```

## Lỗi AI thường gặp

- Sinh interface "cho sạch kiến trúc" dù chỉ có đúng một struct implement và không nằm ở ranh giới test.
- Đẻ package `utils`, `common`, `helpers`, hoặc `model` rồi dồn mọi struct vào một chỗ.
- Trả `interface{}` / `any` hoặc trả interface khi caller cần struct cụ thể.
- Dùng `string` trần cho `UserID`, `OrderID`, `TenantID` dẫn đến đảo thứ tự tham số mà compiler không bắt được.
- Viết doc comment kiểu `// Hàm này lấy user...` thay vì `// GetUser trả về...`.
- Tách sớm thành 6–7 package rỗng cho dự án mới có 3 file.
- Viết constructor `NewXxx()` thừa cho struct có zero value đã chạy tốt (như `strings.Builder`, `sync.Mutex`), hoặc ngược lại quên init map.
- Tự ý dùng tính năng Go 1.26/1.27 (`new(expr)`, generic method) khi `go.mod` còn ghim bản thấp hơn mà không xin nâng.

## Lệnh kiểm tra

```bash
gofmt -l .
go vet ./...
go run ./checks/namingcheck .   # chạy tại repo chứa checks/namingcheck
golangci-lint run
go build ./...
```

Lưu ý: `namingcheck` kiểm tra tự động tên package, thư mục trùng tên, 1 package/thư mục, tên file chữ thường và tiền tố doc comment cho symbol export.
