# Mô hình goroutine an toàn

## Vì sao goroutine rẻ mà vẫn giết được process

Effective-go: *"It is lightweight, costing little more than the allocation of stack space. And the
stacks start small, so they are cheap, and grow by allocating (and freeing) heap storage as required."*
— rẻ thật, nhưng **rẻ không miễn phí**: cái rẻ đến từ stack cấp phát động, không phải từ một giới hạn
tài nguyên nào được dỡ bỏ. Thứ giết process không phải "tạo goroutine" mà **giữ chúng sống**:

| Tài nguyên | Hữu hạn ở đâu | Triệu chứng khi cạn |
| --- | --- | --- |
| Stack + object escape ra heap | RSS của container | OOMKilled, `runtime: out of memory` |
| Việc GC phải quét | mỗi goroutine sống là một root phải scan stack | CPU GC tăng theo **số goroutine**, không theo lượng việc |
| OS thread | cgo, syscall blocking, `GOMAXPROCS` | `runtime: cannot create thread` |
| Connection / FD | mỗi goroutine gọi HTTP hoặc DB mở một kết nối | `too many open files`, DB từ chối kết nối |

Một request spawn N goroutine là một request **tự làm sập chính nó** (luật 22) — không có trần
concurrency thì bạn chỉ đổi "server chậm" thành "server chết". Đo trên máy soạn: `runtime.NumGoroutine()`
ngay đầu `main` = **1**, `GOMAXPROCS` = **8**.

Toàn bộ code dưới đây nằm trong package `patterns` dựng tạm: `go vet` sạch, `go test -race` xanh trên
Go 1.26.4, và `TestMain` gắn `goleak.VerifyTestMain(m)` (`go.uber.org/goleak` v1.3.0) — nghĩa là **cả sáu
pattern đều được kiểm chứng không để lại goroutine**. Dependency: `golang.org/x/sync v0.25.0`,
`golang.org/x/time v0.16.0`.

## Sáu pattern đã chạy thật

### 1. Fan-out / fan-in — `errgroup` + `SetLimit`

```go
type FetchResult struct {
	URL  string
	Code int
}

func FetchAll(ctx context.Context, urls []string) ([]FetchResult, error) {
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(8) // đồng thời tối đa 8, phần còn lại xếp hàng — không spawn thêm

	client := &http.Client{Timeout: 10 * time.Second}
	var (
		mu  sync.Mutex
		out []FetchResult
	)
	for _, u := range urls {
		g.Go(func() error {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
			if err != nil {
				return fmt.Errorf("tạo request %s: %w", u, err)
			}
			resp, err := client.Do(req)
			if err != nil {
				return fmt.Errorf("get %s: %w", u, err)
			}
			defer resp.Body.Close()
			_, _ = io.Copy(io.Discard, resp.Body) // đọc cạn body để conn về idle pool
			mu.Lock()
			out = append(out, FetchResult{URL: u, Code: resp.StatusCode})
			mu.Unlock()
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return out, nil
}
```

An toàn vì: `SetLimit` chặn số goroutine đang chạy; `WithContext` huỷ ctx ngay khi có lỗi đầu tiên nên ai
đang chờ I/O thoát chứ không treo tới timeout; `Wait()` không deadlock vì `g.Go` tự đếm.

### 2. Worker pool cố định — `sync.WaitGroup.Go`

```go
func RunPool(ctx context.Context, jobs []int, workers int) (int64, error) {
	if workers <= 0 {
		workers = 1
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	in := make(chan int)
	var (
		wg        sync.WaitGroup
		mu        sync.Mutex
		processed int64
	)
	for range workers {
		wg.Go(func() { // Go 1.25: không cần wg.Add / wg.Done
			for v := range in {
				mu.Lock()
				processed += int64(v)
				mu.Unlock()
			}
		})
	}

	go func() {
		defer close(in) // BÊN GỬI đóng channel
		for _, v := range jobs {
			select {
			case <-ctx.Done():
				return // vẫn close nhờ defer
			case in <- v:
			}
		}
	}()
	wg.Wait()
	return processed, context.Cause(ctx)
}
```

> **`WaitGroup.Go` là Go 1.25, không phải 1.26.** Nguồn: `go1.25-notes.txt` dòng 905–906 — *"The new
> WaitGroup.Go method makes the common pattern of creating and counting goroutines more convenient."*
> Đã grep `go1.26-notes.txt`: **không có dòng nào nhắc WaitGroup**. Bảng trong
> `docs/FICTIONS-VA-SU-THAT.md` ghi đúng 1.25; bản PDF gốc cũng vậy (`wg.Go()` nằm ở dòng 1.25).

Chỗ dễ sai nhất: `for v := range in` trong worker **chỉ kết thúc khi bên gửi `close(in)`**. Quên close →
`wg.Wait()` treo vĩnh viễn; close từ bên nhận → panic. Test `TestRunPoolNoLeak` (4 job, 3 worker) →
`PASS (0.00s)`, goleak im lặng.

### 3. Pipeline có cancellation

```go
func Generate(ctx context.Context, n int) <-chan int {
	out := make(chan int, 16)
	go func() {
		defer close(out)
		for i := range n {
			select {
			case <-ctx.Done():
				return
			case out <- i:
			}
		}
	}()
	return out
}

func MapStage(ctx context.Context, in <-chan int, f func(int) int) <-chan int {
	out := make(chan int, 16)
	go func() {
		defer close(out)
		for v := range in {
			select {
			case <-ctx.Done():
				return
			case out <- f(v):
			}
		}
	}()
	return out
}

func Sum(ctx context.Context, in <-chan int) (int, error) {
	total := 0
	for {
		select {
		case <-ctx.Done():
			return total, ctx.Err()
		case v, ok := <-in:
			if !ok {
				return total, nil
			}
			total += v
		}
	}
}
```

Ba quy tắc đã nhúng trong code: hàm trả **`<-chan`** (caller không đóng được), mỗi stage tự
`defer close(out)` của nó, và **mọi** send/receive có `case <-ctx.Done()`. Stage nào chỉ `range in` mà
không chọn ctx thì khi hạ nguồn huỷ, nó kẹt ở receive — lost goroutine. Test `Generate(1_000_000) →
MapStage → Sum` rồi cancel: `PASS (2.50s)`, không leak.

### 4. Singleflight — chống cache stampede

```go
type Loader struct {
	cache *Cache // map[string]string + sync.RWMutex
	group singleflight.Group
}

func (l *Loader) Load(ctx context.Context, key string, fetch func(context.Context, string) (string, error)) (string, error) {
	if v, ok := l.cache.Get(key); ok {
		return v, nil
	}
	v, err, _ := l.group.Do(key, func() (any, error) {
		if v, ok := l.cache.Get(key); ok { // double check: người chạy trước có thể đã ghi xong
			return v, nil
		}
		got, err := fetch(ctx, key)
		if err != nil {
			return "", fmt.Errorf("fetch %s: %w", key, err)
		}
		l.cache.Set(key, got)
		return got, nil
	})
	if err != nil {
		return "", err
	}
	return v.(string), nil
}
```

Stampede: key vừa expire, 500 request đồng thời miss, cả 500 cùng đánh DB. `Do(key, f)` gộp mọi lời gọi
**đang chờ cùng key** thành một lần chạy `f`. Test `TestSingleflightDedup`: 20 goroutine cùng key, fetch
chậm 5 ms → `PASS`, test fail nếu số lần fetch `>= 20`.

Bốn cạm bẫy có thật: (1) **ctx của người thắng cuộc giết cả nhóm** — `f` dùng ctx của goroutine tới trước,
nó huỷ thì mọi waiter nhận cùng lỗi; muốn độc lập thì dựng ctx mới bên trong `f`. (2) `Do` giữ key tới khi
`f` xong, `f` chậm thì hàng đợi dài — kết hợp `rate.Limiter`. (3) cần `Forget` khi TTL ngắn và muốn cho
phép thử lại ngay sau khi ghi. (4) `v.(string)` là assertion trên `any`, sai kiểu là panic.

### 5. Rate limit — `golang.org/x/time/rate`

```go
func Throttle(ctx context.Context, n int, lim *rate.Limiter) error {
	for range n {
		if err := lim.Wait(ctx); err != nil {
			return fmt.Errorf("chờ rate limit: %w", err)
		}
		_ = work()
	}
	return nil
}
```

| Cách | Hành vi | Dùng khi |
| --- | --- | --- |
| `rate.NewLimiter(rate.Every(10*time.Millisecond), 5)` | tốc độ + burst | API ngoài có quota giây |
| `lim.Allow()` | lấy ngay, fail nhanh | bảo vệ downstream → trả 429 |
| `lim.Wait(ctx)` | chờ tới lượt, tôn trọng ctx | batch, ingest |
| `lim.WaitN(ctx, n)` | chờ n token một lúc | gộp upload |

Lỗi thật mà test bắt được trên máy này, nguyên văn từ `rate`:
`chờ rate limit: rate: Wait(n=1) would exceed context deadline` — `Wait` không bao giờ chờ lâu hơn ctx,
và đó là lý do `Throttle` bọc `%w`: tầng log phải phân biệt lỗi quota với lỗi DB.

### 6. Debounce — timer + select

```go
func Debounce(ctx context.Context, window time.Duration, events <-chan struct{}, flush func()) {
	var timer *time.Timer
	stop := func() {
		if timer != nil && !timer.Stop() {
			select {
			case <-timer.C: // timer đã nổ trước khi Stop kịp: drain để flush không chạy 2 lần
			default:
			}
		}
	}
	defer stop()

	for {
		select {
		case <-ctx.Done():
			flush() // sự kiện cuối không được mất lúc shutdown
			return
		case <-events:
			stop()
			timer = time.AfterFunc(window, flush)
		}
	}
}
```

Ba lỗi kinh điển bản trên đã tránh: (1) `Reset` trên timer cũ mà chưa drain → flush chạy sớm vì mẫu
deadline cũ còn trong `C` (`time.AfterFunc` né hẳn); (2) `if !timer.Stop() { <-timer.C }` không có
`default` → block vô hạn khi timer đã nổ và có người đọc mất; (3) quên `case <-ctx.Done(): flush()` →
mất sự kiện nằm trong window lúc deploy. **Debounce mà rơi dữ liệu thì không phải debounce, là drop.**
Muốn không bao giờ chờ quá `maxDelay` thì thêm `case <-maxTimer.C:` — đó là throttle. Debounce = "chờ
im lặng", throttle = "phát đều"; đừng dùng lẫn tên.

## Luật bất biến

| Luật | Vi phạm trông như gì |
| --- | --- |
| **Bên gửi đóng channel, bên nhận không bao giờ** | `panic: send on closed channel` — gần như mọi vụ đến từ đây (luật 21) |
| **Mỗi goroutine có đường ra, người tạo ra nó biết điều đó** | `go func(){ for{} }()` không ctx; `range` channel không ai close (luật 19) |
| **Mọi goroutine nhận `ctx` và chọn `<-ctx.Done()` ở mọi block** | hạ nguồn huỷ, stage giữa pipeline nằm chờ vĩnh viễn |
| **Không để lost goroutine** | kết quả gửi vào channel không ai đọc, buffer đầy, sender kẹt |
| **Timeout ở MỌI I/O** | `http.DefaultClient` không timeout; DB call không mang ctx |
| **Concurrency phải có trần** | `for _, u := range urls { go fetch(u) }` (luật 22) |

```go
client := &http.Client{Timeout: 10 * time.Second} // trần cho CẢ request, không chỉ connect
row := db.QueryRowContext(ctx, `SELECT id FROM users WHERE email = $1`, email)
// ctx của request HTTP là nguồn thời hạn duy nhất — đừng tự chế deadline rời rạc
```

## Tìm leak, xếp theo chi phí tăng dần

**1. `runtime.NumGoroutine()` trong test** — rẻ nhất, không dependency:

```go
before := runtime.NumGoroutine()
runWorkload(t.Context())
time.Sleep(100 * time.Millisecond) // cho goroutine kịp thoát
if after := runtime.NumGoroutine(); after-before > 10 {
	t.Errorf("goroutine %d -> %d, nghi leak", before, after)
}
```

**2. `go.uber.org/goleak`** — mặc định nên có trong mọi package có concurrency:

```go
func TestMain(m *testing.M) { goleak.VerifyTestMain(m) }
```

Package `patterns` ở trên chạy xanh với đúng một dòng này; nó không làm test giòn, chỉ fail khi thật sự
còn goroutine sống.

**3. `/debug/pprof/goroutine` trên production:**

```bash
curl -s "http://127.0.0.1:6060/debug/pprof/goroutine?debug=1" | Select-String '^\d+ goroutine '
```

Vài dòng đầu là histogram theo trạng thái (`chan receive`, `select`, `semacquire`). Hàng nghìn goroutine
kẹt cùng một `chan receive` tại cùng một dòng code = chẩn đoán xong.

**4. `/debug/pprof/goroutineleak` — experiment ở 1.26, GA ở 1.27.** Runtime phát hiện bằng GC: G chặn trên
primitive P, P không tới được từ goroutine runnable nào → P không thể được đánh thức. Giới hạn có thật trong
docs: **bỏ sót** leak gây bởi primitive tới được qua biến global hoặc biến local của goroutine runnable.
Trên 1.26 phải `GOEXPERIMENT=goroutineleakprofile`; trên 1.27 mặc định và **GOEXPERIMENT đó đã bị xoá**.

**5. `go tool trace`** — khi nghi scheduling / STW / GC assist:

```bash
curl -o trace.out "http://127.0.0.1:6060/debug/pprof/trace?seconds=5" && go tool trace trace.out
```

## `testing/synctest` — test code timer/concurrency, GA từ Go 1.25

Trong "bubble" đồng hồ là **ảo**: nó chỉ nhích khi mọi goroutine trong bubble đều block. Test debounce
"chờ 2 giây" chạy xong trong ~0 giây thật và **không flaky**.

```go
func TestDebounceVirtualClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		events := make(chan struct{})
		fired := make(chan struct{}, 8)

		go func() { Debounce(ctx, time.Second, events, func() { fired <- struct{}{} }) }()

		synctest.Wait() // chờ mọi goroutine khác trong bubble block
		events <- struct{}{}
		synctest.Wait()
		if len(fired) != 0 {
			t.Fatalf("fired = %d, muốn 0 trước hạn gate 1s", len(fired))
		}

		time.Sleep(2 * time.Second) // nhảy 2s ĐỒNG HỒ ẢO
		synctest.Wait()
		if len(fired) != 1 {
			t.Fatalf("fired = %d, muốn 1", len(fired))
		}
		cancel()
	})
}
```

Output thật: `--- PASS: TestDebounceVirtualClock (0.00s)`; cả package `ok conc 0.700s` khi chạy `-race`.
API cần biết, vậy là đủ:

- Hàm tên **`synctest.Test(t, func(t *testing.T))`** và **`synctest.Wait()`** — `go doc testing/synctest`
  trên 1.26.4 chỉ có đúng hai symbol đó. **`synctest.Run` là API cũ của bản experiment Go 1.24**
  (`GOEXPERIMENT=synctest`), bị gỡ ở 1.26 — code AI sinh ra gọi `synctest.Run` **không compile được**.
- Đồng hồ bubble bắt đầu tại midnight UTC 2000-01-01; `time.Sleep`, `time.After`, `time.Ticker` chạy trên
  clock ảo.
- Không dùng được với I/O mạng thật, syscall, `sync.Mutex.Lock` (không phải "durably blocked"). Test mạng
  thì dựng fake conn bằng `net.Pipe()`.

## Checklist trước khi merge code concurrency

- [ ] Mỗi `go func` có ctx và một dòng chỉ ra nó thoát bằng cách nào; channel: ai close, close ở đâu.
- [ ] Fan-out có trần (`SetLimit` / worker pool), không `go` trong vòng lặp mở.
- [ ] HTTP client dùng lại được và có `Timeout`; DB call nhận ctx.
- [ ] Có `-race`; package có `goleak.VerifyTestMain`.
- [ ] Code timer/concurrency có `synctest.Test`, không có `time.Sleep` để "đợi cho chắc".

## Nguồn đã đối chiếu

- `docs/FICTIONS-VA-SU-THAT.md` — `WaitGroup.Go` = 1.25, `testing/synctest` GA = 1.25, `goroutineleak`
  experiment 1.26 / GA 1.27, máy soạn 1.26.4.
- `docs/sources/go1.25-notes.txt` 635–647 (synctest GA, API cũ gỡ ở 1.26), 905–906 (`WaitGroup.Go`),
  502–523 (GOMAXPROCS theo giới hạn CPU của container). Đã grep `go1.26-notes.txt`: không có WaitGroup.
- `docs/sources/go1.26-notes.txt` 556–610 — `goroutineleak` experiment, định nghĩa leak, giới hạn
  reachability. `go1.27-notes.txt` 523–546 — GA + GOEXPERIMENT bị xoá; 490–495 — `go tool trace -http`
  restrict localhost.
- `docs/sources/effective-go.txt`, mục *Goroutines* — "costing little more than the allocation of stack
  space… stacks start small… grow by allocating (and freeing) heap storage".
- `go doc sync.WaitGroup`, `go doc testing/synctest`, `go doc runtime/pprof.Profile` trên 1.26.4.
- Code + test: chạy thật 30/12/2026, Go 1.26.4 windows/amd64, `golang.org/x/sync v0.25.0`,
  `golang.org/x/time v0.16.0`, `go.uber.org/goleak v1.3.0`; `go vet` sạch, `go test -race` xanh.
