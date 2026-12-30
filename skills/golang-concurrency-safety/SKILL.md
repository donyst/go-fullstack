---
name: golang-concurrency-safety
description: Thiết kế code đồng thời an toàn trong Go với ownership channel, errgroup.SetLimit, WaitGroup.Go (Go 1.25+), chọn mutex vs channel, context cancellation, kiểm tra data race và profile goroutineleak (Go 1.27+). Kích hoạt khi AI dùng go func, channel, mutex, worker pool, context hoặc debug race/leak/deadlock.
---

# Đồng thời an toàn trong Go (Concurrency Safety)

Phạm vi: vòng đời goroutine, đồng bộ hoá, huỷ theo `context`, giới hạn tải và phát hiện race/leak. Tuân thủ điều 10 và 19–22 của `docs/00-luat-bat-di-bat-dich.md`.

## Luật bắt buộc

- [ ] `ctx context.Context` là tham số đầu tiên, tên `ctx`, không lưu trong struct.
- [ ] Mỗi goroutine có đường thoát rõ ràng (`ctx.Done()` hoặc channel đóng) và nơi tạo goroutine biết ai chờ nó kết thúc.
- [ ] Bên gửi đóng channel; bên nhận **không bao giờ** đóng channel.
- [ ] State chia sẻ dùng `sync.Mutex`/`sync.RWMutex`. Chuyển giao việc/dữ liệu dùng channel. Không trộn hai mục đích.
- [ ] Cấm spawn goroutine không giới hạn theo độ dài input; dùng `errgroup` + `SetLimit(n)` hoặc worker pool cố định.
- [ ] Go 1.25+: dùng `wg.Go(func() { ... })` thay cho `wg.Add(1); go func() { defer wg.Done(); ... }()`. Hàm truyền vào `wg.Go` không được panic.
- [ ] Cấm `time.Sleep` thay cho synchronization. Dùng channel, `WaitGroup`, `ctx`, hoặc `testing/synctest` trong test.
- [ ] Khi tái sử dụng `sync.WaitGroup`: chỉ gọi `wg.Go` cho đợt mới sau khi mọi `wg.Wait()` trước đó đã trả về.
- [ ] Cấm copy struct chứa `sync.Mutex`/`sync.WaitGroup` sau khi đã sử dụng (truyền pointer).
- [ ] Go 1.25+: `GOMAXPROCS` tự theo giới hạn CPU container; không hardcode `runtime.GOMAXPROCS` trừ khi có benchmark chứng minh.

## Ví dụ đúng / sai

### 1. Spawn không giới hạn và đóng channel sai phía

```go
// SAI: spawn N goroutine không trần, không đường huỷ, bên nhận lại đóng channel.
func fetchAll(urls []string) []string {
	ch := make(chan string)
	for _, u := range urls {
		go func(url string) {
			ch <- fetch(url) // sai: nếu caller thoát sớm, goroutine kẹt vĩnh viễn
		}(u)
	}
	var out []string
	for range urls {
		out = append(out, <-ch)
	}
	close(ch) // sai: bên nhận đóng channel; goroutine chậm gửi sẽ panic
	return out
}
```

```go
// ĐÚNG: giới hạn concurrency bằng errgroup + SetLimit, tôn trọng ctx.
// Lưu ý: golang.org/x/sync/errgroup cần có trong go.mod (xin trước khi thêm module).
func fetchAll(ctx context.Context, urls []string, limit int) ([]string, error) {
	out := make([]string, len(urls))
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(limit)

	for i, u := range urls {
		g.Go(func() error {
			res, err := fetch(ctx, u)
			if err != nil {
				return fmt.Errorf("fetch %s: %w", u, err)
			}
			out[i] = res // an toàn: mỗi goroutine ghi đúng chỉ số riêng i
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return out, nil
}
```

### 2. Fan-out nhỏ với `sync.WaitGroup.Go` (Go 1.25+) và producer đóng channel

```go
// ĐÚNG: bên gửi (producer) sở hữu và đóng channel; wg.Go quản lý bộ đếm (Go 1.25+).
func produce(ctx context.Context, items []string) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch)
		for _, it := range items {
			select {
			case <-ctx.Done():
				return
			case ch <- it:
			}
		}
	}()
	return ch
}

func runPair(a, b func()) {
	var wg sync.WaitGroup
	wg.Go(a)
	wg.Go(b)
	wg.Wait()
}
```

## Lỗi AI thường gặp

- Tạo `go func() { for { select { ... } } }()` mà quên nhánh `case <-ctx.Done(): return` → leak goroutine theo từng request.
- Đọc/ghi map hoặc slice chung từ nhiều goroutine mà quên mutex hoặc quên gán riêng theo index (gây race crash hoặc corrupt dữ liệu).
- Gọi `defer wg.Done()` bên trong hàm dùng với `wg.Go(...)` (thừa và gây `negative WaitGroup counter` panic!).
- Dùng unbuffered channel để gửi lỗi từ goroutine con rồi `return` sớm khi gặp lỗi đầu tiên → các goroutine còn lại block vĩnh viễn ở thao tác gửi.
- Giữ `mu.Lock()` khi gọi HTTP/DB (chặn toàn bộ goroutine khác chờ lock); chỉ giữ lock quanh phần đọc/ghi bộ nhớ.
- Dùng `time.Sleep(100 * time.Millisecond)` để "chờ goroutine khởi động" trong production hoặc test.
- Đặt `chan` vào làm mutex (`make(chan struct{}, 1)`) khi một `sync.Mutex` đơn giản, rõ nghĩa và nhanh hơn.
- Hiểu sai `goroutineleak` profile (GA Go 1.27): kỹ thuật dựa trên khả năng tiếp cận của GC nên **có thể bỏ sót** leak do chặn trên biến toàn cục hoặc biến cục bộ của goroutine vẫn đang chạy.

## Lệnh kiểm tra

```bash
gofmt -l .
go vet ./...
go test -race ./...      # Windows cần CGO_ENABLED=1 và MinGW/gcc; nếu thiếu thì nêu rõ chưa chạy
golangci-lint run
```

Trên Go 1.27+ (khi app đã mount `net/http/pprof` ở cổng nội bộ):

```bash
go tool pprof http://127.0.0.1:6060/debug/pprof/goroutineleak
```

Không mở `/debug/pprof/*` ra Internet công khai.
