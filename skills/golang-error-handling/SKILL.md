---
name: golang-error-handling
description: Chuẩn hoá xử lý lỗi trong Go gồm sentinel error, bọc lỗi bằng %w, typed error, errors.Is/As/AsType (Go 1.26+), nguyên tắc log một lần, giới hạn dùng panic và ánh xạ lỗi nghiệp vụ sang HTTP status. Kích hoạt khi AI viết code trả lỗi, thêm tầng handler/service/store, xử lý retry hoặc review lỗi bị nuốt.
---

# Xử lý lỗi trong Go (Error Handling)

Phạm vi: định nghĩa, bọc, kiểm tra, log và chuyển đổi lỗi ở ranh giới HTTP/CLI. Tuân thủ điều 7–9, 11–12 và 23 của `docs/00-luat-bat-di-bat-dich.md`.

## Luật bắt buộc

- [ ] Xử lý mọi `error`; cấm `_ = err` hoặc bỏ qua giá trị trả về lỗi (ngoại trừ trường hợp không phục hồi được ở writer HTTP đã cam kết status, phải chủ ý rõ ràng).
- [ ] Bọc lỗi kèm ngữ cảnh ngắn: `fmt.Errorf("<hành động và định danh>: %w", err)` để đọc xuôi thành một câu (`lưu user 42: connection reset`).
- [ ] Cấm so sánh lỗi bằng chuỗi (`err.Error() == ...`, `strings.Contains(err.Error(), ...)`); trên Go 1.27, lõi `encoding/json` v2 có thể đổi chữ trong thông báo lỗi v1.
- [ ] Dùng `errors.Is` cho sentinel error; dùng `errors.As` (Go < 1.26) hoặc `errors.AsType[T](err)` (Go 1.26+) khi đã biết kiểu lỗi cụ thể.
- [ ] Không import `github.com/pkg/errors`; dùng stdlib `errors` và `fmt.Errorf("%w", ...)`.
- [ ] Chỉ log lỗi **một lần** ở tầng ngoài cùng (HTTP handler, consumer, `main`). Tầng dưới bọc và trả lỗi lên.
- [ ] Cấm `panic` cho lỗi dữ liệu, I/O, mạng hoặc nghiệp vụ; `panic` chỉ cho lỗi chương trình không thể tiếp tục (ví dụ thất bại `crypto/rand.Read` khi không còn đường lui).
- [ ] Dùng `%v` thay `%w` khi cố ý **giấu** chi tiết lỗi nội bộ khỏi caller công khai; mặc định dùng `%w` ở nội bộ để giữ chuỗi unwrap.
- [ ] Tại HTTP handler: phân biệt lỗi miền (400/404/409/422) với lỗi hệ thống (500); trả thông điệp an toàn, không rò stack/SQL/nội bộ ra client.

## Ví dụ đúng / sai

### 1. Bọc lỗi, kiểm tra bằng `errors.AsType` và log một lần

```go
// SAI: log trùng tầng, mất %w, so chuỗi, panic vì lỗi DB.
func (s *Service) Charge(ctx context.Context, id OrderID) error {
	err := s.repo.MarkPaid(ctx, id)
	if err != nil {
		log.Printf("charge failed: %v", err)           // sai: log ở tầng giữa, handler sẽ log thêm lần nữa
		if strings.Contains(err.Error(), "conflict") { // sai: so chuỗi dễ gãy khi đổi message
			return fmt.Errorf("đơn đã thanh toán: %v", err) // sai: %v làm đứt chuỗi unwrap
		}
		panic(err) // sai: DB lỗi là runtime error, không phải bug lập trình
	}
	return nil
}
```

```go
// ĐÚNG: sentinel/typed error, giữ %w, Go 1.26+ dùng errors.AsType.
package billing

import (
	"context"
	"errors"
	"fmt"
)

// ErrAlreadyPaid báo đơn hàng đã được thanh toán.
var ErrAlreadyPaid = errors.New("đơn đã thanh toán")

// GatewayError mang mã lỗi từ cổng thanh toán để caller xử lý có điều kiện.
type GatewayError struct {
	Code      string
	Retryable bool
}

func (e *GatewayError) Error() string {
	return "cổng thanh toán lỗi: " + e.Code
}

// Charge trả lỗi đã bọc; tầng ngoài cùng quyết định log và mã HTTP.
func (s *Service) Charge(ctx context.Context, id OrderID) error {
	err := s.repo.MarkPaid(ctx, id)
	if err != nil {
		if errors.Is(err, ErrAlreadyPaid) {
			return fmt.Errorf("thanh toán đơn %s: %w", id, ErrAlreadyPaid)
		}
		return fmt.Errorf("thanh toán đơn %s: %w", id, err)
	}
	return nil
}

// IsRetryable dùng errors.AsType (Go 1.26+) — an toàn kiểu, không cần biến target.
func IsRetryable(err error) bool {
	if gwErr, ok := errors.AsType[*GatewayError](err); ok {
		return gwErr.Retryable
	}
	return false
}
```

### 2. Ánh xạ lỗi nghiệp vụ ở HTTP handler

```go
// ĐÚNG: một switch duy nhất ở biên HTTP; chỉ lỗi 500 mới log chi tiết nội bộ.
func (h *Handler) handleCharge(w http.ResponseWriter, r *http.Request) {
	id := OrderID(r.PathValue("id"))
	err := h.svc.Charge(r.Context(), id)
	switch {
	case errors.Is(err, ErrAlreadyPaid):
		writeJSONError(w, http.StatusConflict, "đơn đã được thanh toán")
		return
	case err != nil:
		h.log.Error("charge order", "order_id", id, "err", err)
		writeJSONError(w, http.StatusInternalServerError, "lỗi hệ thống")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
```

## Lỗi AI thường gặp

- Log `slog.Error` ngay trong `store`, log lại trong `service`, rồi log lần ba trong `httpapi` → 3 cảnh báo cho 1 sự cố.
- Bọc lỗi với tiền tố `"failed to "` hoặc `"error: "` lặp tầng (`failed to save: failed to exec: ...`) thay vì `<hành động>: %w`.
- Dùng `fmt.Errorf("...: %s", err)` hoặc `%v` khiến `errors.Is`/`errors.AsType` trả `false`.
- Bỏ sót `defer f.Close()` hoặc bỏ qua lỗi trả về của `rows.Err()` sau vòng `for rows.Next()`.
- Khai báo `var err error` rồi kiểm tra sai kiểu khi dùng `errors.As(err, &gwErr)` với `gwErr` là value thay vì pointer tới pointer (`*GatewayError`). `errors.AsType[*GatewayError](err)` (Go 1.26+) chặn lỗi này ngay lúc compile.
- Trả thẳng `err.Error()` của DB/driver ra HTTP response (lộ tên bảng, cột, địa chỉ host).
- Quên rằng trong `go.mod` ghi `go 1.25` trở xuống thì chưa có `errors.AsType`; phải giữ `errors.As` hoặc xin nâng bản `go`.

## Lệnh kiểm tra

```bash
gofmt -l .
go vet ./...
golangci-lint run
go test ./...
```

Khi review diff: rà mọi `return fmt.Errorf` (thiếu `%w`), `log.`/`slog.` trong `internal/store` và `internal/core`, `panic(`, `strings.Contains(.*\.Error\(\)`.
