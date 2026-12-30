---
name: golang-testing-rigor
description: Viết test Go chắc chắn với table-driven test, t.Parallel, httptest, fake tại package test (tránh import cycle), fuzz test, testing/synctest (GA Go 1.25), coverage, -race và kiểm tra goroutine leak. Kích hoạt khi AI thêm test mới, sửa bug (viết test tái hiện trước), test code parse input hoặc test logic thời gian/concurrency.
---

# Kiểm thử nghiêm ngặt trong Go (Testing Rigor)

Phạm vi: unit/integration test bằng stdlib, xử lý concurrency/thời gian xác định và báo cáo trung thực cổng test. Tuân thủ điều 23, 25 của `docs/00-luat-bat-di-bat-dich.md` và mục Test của `rules/go-rules.md`.

## Luật bắt buộc

- [ ] Dùng table-driven test với `t.Run` cho nhiều case; bật `t.Parallel()` cho test và subtest độc lập.
- [ ] Không thêm `testify` khi repo chưa có; dùng `t.Errorf` khi test còn chạy tiếp được, `t.Fatalf` khi không thể tiếp tục.
- [ ] Sửa bug → viết test tái hiện lỗi trước, xác nhận fail, rồi mới sửa code.
- [ ] Khai báo fake/stub ngay trong package test (`package foo_test` hoặc `foo`) để tránh đẻ package mock riêng và tránh **import cycle**.
- [ ] Test HTTP handler dùng `httptest.NewRequest` + `httptest.NewRecorder` (hoặc `httptest.NewServer` kèm `defer srv.Close()`).
- [ ] Hàm parse input từ bên ngoài kèm fuzz target (`func FuzzXxx(f *testing.F)`).
- [ ] Test code phụ thuộc `time.After`/ticker/goroutine trên Go 1.25+ dùng `testing/synctest` (`synctest.Test` + `synctest.Wait`), **không** dùng `time.Sleep`. (API `GOEXPERIMENT=synctest` cũ của 1.24 đã gỡ ở 1.26.)
- [ ] Trong bubble `synctest.Test`, **không** gọi `t.Run`, `t.Parallel`, hay `t.Deadline`.
- [ ] Kiểm tra race bằng `go test -race ./...`; trên Windows thiếu CGO/MinGW-gcc thì ghi rõ *"chưa chạy được -race vì thiếu CGO/gcc"*, cấm báo "pass".
- [ ] Tránh leak goroutine: trên Go 1.27+ có thể kiểm chứng runtime bằng `goroutineleak` profile; nếu muốn dùng `go.uber.org/goleak` trong test thì phải xin thêm dependency trước (theo điều 23).

## Ví dụ đúng / sai

### 1. Table-driven + `httptest` + fake tại package test

```go
// SAI: test dùng testify chưa được phép, không kiểm tra nhánh lỗi, tạo package mock riêng dễ gây import cycle.
// Package mock (internal/mocks) import internal/core; nếu internal/core_test không cẩn thận
// hoặc internal/store test import lẫn nhau sẽ sinh lỗi "import cycle not allowed".
func TestCreateUser(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v1/users", strings.NewReader(`{"email":"a@b.com"}`))
	srv.Routes().ServeHTTP(rec, req)
	assert.Equal(t, 201, rec.Code) // sai: không test JSON lỗi, email sai, hay lỗi store
}
```

```go
// ĐÚNG: stdlib, fake cục bộ trong foo_test (tránh import cycle), đủ nhánh lỗi.
package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeStore struct {
	saveErr error
}

func (f *fakeStore) Save(_ context.Context, _ string) error { return f.saveErr }

func TestParseEmailTable(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		body     string
		wantCode int
	}{
		{name: "hợp lệ", body: `{"email":"a@b.com"}`, wantCode: http.StatusCreated},
		{name: "json hỏng", body: `{bad`, wantCode: http.StatusBadRequest},
		{name: "rỗng", body: ``, wantCode: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodPost, "/v1/users", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			newHandler(&fakeStore{}).ServeHTTP(rec, req)
			if rec.Code != tc.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, tc.wantCode)
			}
		})
	}
}
```

### 2. Fuzz target và `testing/synctest` (Go 1.25+)

```go
func FuzzDecodeToken(f *testing.F) {
	f.Add("abc.def")
	f.Add("")
	f.Fuzz(func(t *testing.T, raw string) {
		_, _ = decodeToken(raw) // đảm bảo không panic với mọi input bất kỳ
	})
}

func TestAfterTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // không gọi t.Parallel/t.Run bên trong bubble
		done := make(chan bool, 1)
		go func() {
			time.Sleep(10 * time.Second) // đồng hồ ảo, nhảy tức thì khi mọi goroutine blocked
			done <- true
		}()
		synctest.Wait()
		select {
		case <-done:
			t.Fatal("hoàn thành quá sớm")
		default:
		}
		time.Sleep(10 * time.Second)
		synctest.Wait()
		if !<-done {
			t.Fatal("kỳ vọng done = true")
		}
	})
}
```

## Lỗi AI thường gặp

- Khai báo `package mock` dùng chung import ngược package đang test → dính lỗi `import cycle not allowed in test`. Cách sửa: đặt fake ngay trong file `*_test.go` của caller (`package httpapi_test`).
- Dùng `t.Parallel()` nhưng vẫn chia sẻ chung biến package hoặc fake map không có mutex → flaky race fail.
- Gọi `t.Run` hoặc `t.Parallel` bên trong `synctest.Test` (panic/fail theo doc của `testing/synctest`).
- Dùng `time.Sleep` thật để chờ goroutine thay vì channel/`synctest`.
- Sửa assertion trong test cho khớp bug thay vì sửa code sản xuất.
- Chạy `go test` không kèm `-count=1` khi kiểm tra tính xác định của test không cache, hoặc báo "tests pass" khi chưa hề chạy lệnh.

## Lệnh kiểm tra

```bash
go test -v ./...
go test -race ./...                        # Linux/macOS hoặc Windows có CGO + gcc
go test -cover -coverprofile=cover.out ./...
go tool cover -func=cover.out
go test -fuzz=FuzzDecodeToken -fuzztime=10s ./internal/...
```

Ghi chú: trên Windows không có MinGW/gcc, `go test -race` sẽ báo lỗi CGO — phải ghi rõ trong báo cáo cuối rằng bước `-race` chưa chạy được.
