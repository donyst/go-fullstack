# Đo đạc trước, sửa sau

Điều duy nhất phân biệt "tối ưu" với "đoán": **có số trước và số sau, cùng máy, cùng workload, do
cùng một lệnh sinh ra.** Không có hai con số đó thì đó là sửa code cho vui — luật 24 trong
[00-luat-bat-di-bat-dich.md](../00-luat-bat-di-bat-dich.md) nói thẳng: `sync.Pool` khi chưa có số liệu
là mê tín. Mọi số liệu dưới đây do máy soạn chạy thật, không trích blog. Máy: `go1.26.4 windows/amd64`,
CPU `11th Gen Intel(R) Core(TM) i7-1195G7 @ 2.90GHz`, `GOMAXPROCS = 8` (số `-8` sau tên benchmark).

## Quy trình 5 bước

| Bước | Làm gì | Dấu hiệu đã xong |
| --- | --- | --- |
| 1. Mục tiêu đo được | "p95 < 15 ms", "sec/op giảm ≥ 5% **và** B/op giảm ≥ 20%" | một con số + một đơn vị |
| 2. Đo | `go test -bench . -benchmem -count 10 > before.txt` | file output thô, nhiều lần lặp |
| 3. Sửa **một** chỗ | một commit, không "tiện tay" sửa thêm | `git diff` đọc xong trong 30 giây |
| 4. Đo lại | y hệt lệnh bước 2, cùng máy, cùng cờ → `after.txt` | `benchstat before.txt after.txt` chạy xong |
| 5. Giữ hoặc revert | không đạt mục tiêu bước 1 → revert, không thương lượng | commit hoặc `git restore` |

Sai phổ biến nhất: sửa ba chỗ rồi đo một lần, thấy nhanh hơn, merge — không ai biết chỗ nào giúp,
chỗ nào hại. Bước 3 là **một** chỗ là vì vậy.

## Bước 2 — benchmark chuẩn

```go
// template/internal/core/user_test.go — code có thật trong repo
func BenchmarkServiceCreate(b *testing.B) {
	svc := NewService(newFakeStore())
	b.ReportAllocs()          // tương đương -benchmem nhưng ở lại trong code
	for b.Loop() {            // Go 1.24+
		if _, err := svc.Create(b.Context(), "bench@example.com", "B"); err != nil {
			b.Fatal(err)
		}
	}
}
```

1. **`b.Loop()`, không `for i := 0; i < b.N; i++`.** Từ Go 1.24, hai lý do có thật: hàm chạy **đúng
   một lần mỗi `-count`** nên setup đắt không bị tính vào số đo, và tham số/kết quả lời gọi trong vòng
   lặp được giữ sống nên compiler **không xoá sạch thân loop**. Ở 1.26 `b.Loop` còn hết chặn inlining
   trong thân loop — trước đó nó gây cấp phát ngoài ý muốn và benchmark chậm giả.
2. **Benchmark phải idempotent qua 10 lần chạy** — đừng sửa state ở setup rồi quên reset.
3. **`b.ReportAllocs()` trong code**, đừng chỉ dựa vào `-benchmem` ở dòng lệnh.

### Output thật, `-count 10`

```
$ cd template
$ go test -bench . -benchmem -count 10 .\internal\core .\internal\httpapi

pkg: github.com/example/go-fullstack-template/internal/core
BenchmarkServiceCreate-8    1523846    686.3 ns/op    296 B/op    1 allocs/op
BenchmarkServiceCreate-8    1831970    660.7 ns/op    355 B/op    1 allocs/op
BenchmarkServiceCreate-8    1872925    620.6 ns/op    402 B/op    1 allocs/op
BenchmarkServiceCreate-8    2330313    567.5 ns/op    377 B/op    1 allocs/op
BenchmarkServiceCreate-8    2275767    539.0 ns/op    386 B/op    1 allocs/op
BenchmarkServiceCreate-8    1817835    713.1 ns/op    334 B/op    1 allocs/op
BenchmarkServiceCreate-8    2117480    660.0 ns/op    412 B/op    1 allocs/op
BenchmarkServiceCreate-8    2161032    591.9 ns/op    404 B/op    1 allocs/op
BenchmarkServiceCreate-8    2161480    589.5 ns/op    404 B/op    1 allocs/op
BenchmarkServiceCreate-8    1866313    683.8 ns/op    396 B/op    1 allocs/op

pkg: github.com/example/go-fullstack-template/internal/httpapi
BenchmarkServeHTTP-8          86298   15418 ns/op  15105 B/op  77 allocs/op
BenchmarkServeHTTP-8          47850   21385 ns/op  15079 B/op  77 allocs/op
BenchmarkServeHTTP-8          65884   17177 ns/op  15197 B/op  77 allocs/op
BenchmarkServeHTTP-8          86847   13401 ns/op  15103 B/op  77 allocs/op
BenchmarkServeHTTP-8          63818   17166 ns/op  15209 B/op  77 allocs/op
BenchmarkServeHTTP-8          95330   12582 ns/op  15077 B/op  77 allocs/op
BenchmarkServeHTTP-8          78837   12802 ns/op  15133 B/op  77 allocs/op
BenchmarkServeHTTP-8         108253   12819 ns/op  15058 B/op  77 allocs/op
BenchmarkServeHTTP-8         102637   11600 ns/op  15058 B/op  77 allocs/op
BenchmarkServeHTTP-8         102774   11836 ns/op  15058 B/op  77 allocs/op
```

Nhìn cột `ns/op` của `BenchmarkServeHTTP`: **11 600 → 21 385**, chênh **1.84 lần** giữa các lần chạy
của **cùng một binary**, trong khi `B/op`/`allocs/op` cực ổn định (15 058–15 209 B/op, đúng 77 allocs
mọi lần). Đó là lý do tồn tại của **`-count=10`** (một trung vị không có phương sai thì vô nghĩa) và
**`benchstat`** (median + kiểm định Mann–Whitney U, in `p=` cho bạn kết luận).

> [!NOTE]
> Bảng trên đo ở **toolchain go1.26.4** với `BenchmarkServeHTTP` **bản cũ** — bản đó gộp GET + POST
> trong một vòng nên ra 77 allocs. Sau này benchmark đã tách (POST không idempotent, xem hộp dưới),
> nên chạy lại sẽ ra tên và số khác: `BenchmarkServeHTTP` giờ chỉ đo GET, thêm
> `BenchmarkServeHTTPCreate` đo POST.
>
> Chạy lại trên toolchain go1.27.5 với `-count=3` (cùng máy, i7-1195G7), tỉ lệ max/min giữa các lần:
>
> | Benchmark | max/min |
> | --- | --- |
> | `ServeHTTPCreate` | 1.04 |
> | `ServeHTTP` (GET) | 1.10 |
> | `ServiceCreate` | 1.11 |
> | `MemoryList` | 1.15 |
> | `ListUsers` | **1.21** |
>
> Vẫn là chênh tới 21% cho **cùng một binary** — luận điểm "-count cao + benchstat" không đổi.
> Con số 1.84× ở bảng trên là của phép đo cũ (`-count 10`, Go 1.26.4, benchmark gộp GET+POST).
> Đừng mong chạy lại ra đúng số cũ; mong là nó **cũng dao động**, vì đó mới là điều đang được minh hoạ.

### Bài học thứ hai từ chính benchmark này: vòng lặp có thể tự phá phép đo

`BenchmarkServeHTTP` bản cũ POST **cứng một email**. Thêm dedupe email vào store thế là từ vòng 2 mọi
request trả 409 → benchmark fail (`status = 409`), và nó **chỉ fail khi chạy đủ vòng**: với
`-benchtime 1x` thì vẫn PASS.

Ba quy tắc rút ra:

1. Trước khi tin một benchmark lặp lại, hỏi: *vòng thứ 1000 có đang đo cùng việc với vòng thứ nhất
   không?* Thao tác không idempotent (INSERT, tạo token, ghi log) thì mỗi vòng phải dùng input mới —
   hoặc đừng benchmark nó theo cách này.
2. Luôn chạy ở benchtime mặc định ít nhất một lần. `-benchtime 1x` để cho nhanh chỉ dùng khi debug.
3. Số liệu đo được còn phải **đo đúng thứ bạn tưởng**. 15.418 ns/op ở bảng trên không phải "một request
   HTTP" — nó là một GET **cộng** một POST, gộp trong cùng vòng lặp. Muốn tách chi phí từng endpoint
   thì phải tách benchmark.

Số mới trên toolchain go1.27.5, **máy nghỉ**, sau khi tách benchmark:

```text
BenchmarkServeHTTP-8         157869-277672   5648-7190 ns/op   6357 B/op   21 allocs/op   (GET)
BenchmarkServeHTTPCreate-8   137397-160092   7290-7880 ns/op   7478-7552 B/op   33 allocs/op   (POST)
```

> [!WARNING]
> Lần đo trước (cùng code, `-count=3`) ra 3258 và 5484 ns/op — **lệch tới 1.8× mà code không đổi**.
> Bảng nào trong repo cũng chỉ đáng tin ở **điều kiện đo** của nó. Muốn so hai phiên bản: chạy
> `-count=6` liên tiếp trong một phiên, rồi `benchstat`, không so số lấy từ hai phiên khác nhau.

### Vì sao "chạy tay hai lần rồi so" luôn sai

| Cách sai | Chuyện gì xảy ra thật trên máy này |
| --- | --- |
| `-count=1` trước, sửa, `-count=1` sau | 11 600 vs 21 385 ns/op cùng code → "nhanh hơn 45%" hoàn toàn là nhiễu |
| Mở hai terminal, so mắt | không p-value, không khoảng tin cậy |
| So B/op của hai phiên bản Go | phải `benchstat` trên file có `-count` ≥ 6, cùng pkg |
| Laptop pin / cắm sạc, nóng / mát | scheduler + tần số boost đổi; median vẫn nhảy như trên |

```
$ go install golang.org/x/perf/cmd/benchstat@latest   # tải golang.org/x/perf v0.0.0-20261209194708-331cfee220ce
$ benchstat before.txt after.txt
```

Mặc định `p < 0.05` mới có ý nghĩa (`-alpha`), khoảng tin cậy 95% (`-confidence`); in `~` khi
chênh lệch nhiều khả năng là nhiễu.

## Bước 3–4 — ví dụ A/B chạy thật

Bốn hàm xấu dựng tạm, rồi bản sửa; mỗi bên 10 lần chạy.

```go
// TRƯỚC
func BenchmarkRender(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		out := ""
		for _, l := range lines {
			out += fmt.Sprintf("%d\t%s\t%d\n", l.ID, l.Name, l.Cents) // concat + Sprintf mỗi dòng
		}
		sink = out
	}
}
func BenchmarkCollect(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		var names []string // nil: append phải grow dần
		for _, l := range lines {
			names = append(names, l.Name)
		}
		sink = names
	}
}
// BenchmarkKey  = fmt.Sprintf("user:%d:active", l.ID) | BenchmarkIndexMap = make(map[string]int)

// SAU
func BenchmarkRender(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		var sb strings.Builder
		sb.Grow(len(lines) * 32)
		for _, l := range lines {
			sb.WriteString(strconv.Itoa(l.ID))
			sb.WriteByte('\t')
			sb.WriteString(l.Name)
			sb.WriteByte('\t')
			sb.WriteString(strconv.FormatInt(l.Cents, 10))
			sb.WriteByte('\n')
		}
		sink = sb.String()
	}
}
func BenchmarkCollect(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		names := make([]string, 0, len(lines))
		for _, l := range lines {
			names = append(names, l.Name)
		}
		sink = names
	}
}
// BenchmarkKey  = "user:" + strconv.Itoa(l.ID) + ":active" | BenchmarkIndexMap = make(map[string]int, len(lines))
```


```
$ go test -bench . -benchmem -count 10 ./ab/before | Out-File ab_before.txt
$ go test -bench . -benchmem -count 10 ./ab/after  | Out-File ab_after.txt
$ benchstat ab_before.txt ab_after.txt

           │ ab_before_n.txt │            ab_after_n.txt             │
           │     sec/op      │    sec/op      vs base                │
Render-8     1013.55µ ±  80%   11.36µ ±   6%  -98.88% (p=0.000 n=10)
Collect-8     11.565µ ± 255%   1.061µ ± 109%  -90.82% (p=0.000 n=10)
Key-8          28.70µ ±  23%   16.66µ ±  12%  -41.96% (p=0.000 n=10)
IndexMap-8    14.093µ ±  19%   4.205µ ±  17%  -70.16% (p=0.000 n=10)
geomean        46.66µ          5.392µ         -88.45%

           │     B/op      │     B/op      vs base                │
Render-8     355.634Ki ± 0%   7.594Ki ± 0%  -97.86% (p=0.000 n=10)
Collect-8      9.133Ki ± 0%   3.398Ki ± 0%  -62.79% (p=0.000 n=10)
Key-8          6.252Ki ± 0%   6.562Ki ± 0%   +4.97% (p=0.000 n=10)
IndexMap-8    13.195Ki ± 0%   6.461Ki ± 0%  -51.04% (p=0.000 n=10)

           │  allocs/op    │ allocs/op   vs base                │
Render-8          798.0 ± 0%   301.0 ± 0%  -62.28% (p=0.000 n=10)
Collect-8        10.000 ± 0%   2.000 ± 0%  -80.00% (p=0.000 n=10)
Key-8           400.0 ± 0%   500.0 ± 0%  +25.00% (p=0.000 n=10)
IndexMap-8      13.000 ± 0%   4.000 ± 0%  -69.23% (p=0.000 n=10)
```

**Bài học nằm ở dòng `Key-8`.** `strconv` thay `fmt.Sprintf` làm sec/op giảm 42% (p=0.000) nhưng
**allocs/op tăng 25%**, B/op tăng ~5%. Nhìn mỗi cột allocation mà không nhìn thời gian thì bạn
revert sai hướng. Phải quyết theo mục tiêu bước 1, trên cả ba cột.

## Profiling — benchmark nói "chậm", profile nói "chậm ở đâu"

### Bật pprof trên localhost riêng

```go
// Chỉ listen 127.0.0.1, và chỉ khi được bật tường minh — không bao giờ mở public.
if os.Getenv("PPROF") == "on" {
	go func() {
		log.Error("pprof", "err", http.ListenAndServe("127.0.0.1:6060", nil))
	}()
}
```

Server riêng, không gắn vào router nghiệp vụ: port khác thì ingress/firewall chặn được, và
profiling không rơi vào đường nóng của API.

### Bảng triệu chứng → profile → lệnh

| Triệu chứng | Profile | Lệnh |
| --- | --- | --- |
| CPU cao liên tục, throughput bão hoà | cpu | `go tool pprof -http=:8080 http://127.0.0.1:6060/debug/pprof/profile?seconds=30` |
| RSS tăng, thỉnh thoảng bị OOMKill | heap | `go tool pprof -http=:8080 -inuse_space http://127.0.0.1:6060/debug/pprof/heap` |
| GC chạy liên tục, RSS dao động mạnh | allocs | `go tool pprof -http=:8080 -alloc_objects http://127.0.0.1:6060/debug/pprof/allocs` |
| Latency cao nhưng CPU thấp | block | `go tool pprof -http=:8080 http://127.0.0.1:6060/debug/pprof/block` |
| Chờ mutex, critical section dài | mutex | `go tool pprof -http=:8080 http://127.0.0.1:6060/debug/pprof/mutex` |
| Không biết goroutine nào đang làm gì | goroutine | `go tool pprof -http=:8080 http://127.0.0.1:6060/debug/pprof/goroutine` |
| Goroutine tăng đều, không bao giờ giảm | goroutineleak | `go tool pprof -http=:8080 http://127.0.0.1:6060/debug/pprof/goroutineleak` |
| Nghi scheduling / STW / assist | trace | `curl -o trace.out "http://127.0.0.1:6060/debug/pprof/trace?seconds=5"` rồi `go tool trace trace.out` |

> **`mutex` và `block` mặc định TẮT.** Không bật trong code thì endpoint trả profile rỗng và bạn
> kết luận sai "không có contention". Bật:
> ```go
> runtime.SetMutexProfileFraction(5) // trung bình 1/5 sự kiện contention được ghi; TRẢ VỀ rate cũ
> runtime.SetBlockProfileRate(1)     // ghi mọi sự kiện blocking; KHÔNG trả giá trị nào
> ```
> Đã kiểm chứng bằng cách compile trên 1.26.4: `SetBlockProfileRate` khai báo `func(int)`,
> `SetMutexProfileFraction` khai báo `func(int) int`.

> **`goroutineleak`: 1.26 là experiment, 1.27 mới GA.** Đo trực tiếp: trên Go 1.26.4
> `pprof.Lookup("goroutineleak")` trả về **nil**; chạy với `GOEXPERIMENT=goroutineleakprofile`
> thì tồn tại và `runtime.Version()` in ra `go1.26.4-X:goroutineleakprofile`. Trên 1.27 profile
> này mặc định còn GOEXPERIMENT đó **đã bị xoá** — để lại trong build flags sẽ lỗi.
> `Lookup("trace")` cũng nil: trace không phải một `Profile`, lấy qua endpoint
> `/debug/pprof/trace`.

### Đọc profile — số thật từ template

```
$ go test -run "xxx" -bench BenchmarkServeHTTP -benchtime 3s -count 3 `
    -cpuprofile cpu2.prof -memprofile mem2.prof .\internal\httpapi
$ go tool pprof -top -nodecount 12 cpu2.prof

Type: cpu
Duration: 11.08s, Total samples = 19440ms (175.49%)
      flat  flat%   sum%        cum   cum%
    3010ms 15.48% 15.48%     5030ms 25.87%  runtime.tryDeferToSpanScan
    1750ms  9.00% 24.49%     1750ms  9.00%  runtime.spanClass.sizeclass
    1320ms  6.79% 31.28%     6630ms 34.10%  runtime.scanObject
     400ms  2.06% 33.33%      400ms  2.06%  runtime.nextFreeFast
     380ms  1.95% 35.29%      380ms  1.95%  runtime.memclrNoHeapPointers
     320ms  1.65% 36.93%     2020ms 10.39%  runtime.mallocgcSmallScanNoHeader
     310ms  1.59% 38.53%      350ms  1.80%  runtime.(*mspan).writeHeapBitsSmall
     310ms  1.59% 40.12%      530ms  2.73%  runtime.lock2
     280ms  1.44% 41.56%      280ms  1.44%  runtime.preemptM
     270ms  1.39% 42.95%      290ms  1.49%  runtime.unlock2
     250ms  1.29% 44.24%      250ms  1.29%  runtime.typePointers.nextFast
     210ms  1.08% 45.32%     3280ms 16.87%  runtime.mallocgc
```

**Không một dòng nào là code nghiệp vụ.** Đỉnh bảng là mark/sweep (`scanObject`,
`tryDeferToSpanScan`) và allocator (`mallocgc` **16.87% cum**). gc-guide cho ngưỡng cụ thể:
`runtime.mallocgc` **>15% cum** = "chương trình allocating quá nhiều". Kết luận đúng từ profile
này không phải "viết handler nhanh hơn" mà là "bỏ allocation khỏi handler" →
[giam-cap-phat-va-gc.md](giam-cap-phat-va-gc.md). Vì các symbol đó không phải leaf, dùng
`-top` với `top -cum` hoặc `list <symbol>`. Trên 1.26, `pprof -http` mở thẳng **flame graph**
(graph view cũ: menu *View → Graph* hoặc `/ui/graph`).

Cùng binary, phía allocation:

```
$ go tool pprof -top -nodecount 10 -alloc_objects mem2.prof

Type: alloc_objects
  11141288 18.83%  18.83%  11141288 18.83%  reflect.unsafe_New
   5261390  8.89%  27.73%  24648129 41.66%  .../internal/httpapi.(*Server).handleCreateUser
   4808946  8.13%  35.86%   4808946  8.13%  net/http/httptest.NewRecorder
   4364221  7.38%  43.23%   4364221  7.38%  net/http.Header.Clone
   3635700  6.15%  49.38%  13134905 22.20%  .../internal/httpapi.(*Server).handleGetUser
   3323909  5.62%  55.00%   3323909  5.62%  bufio.NewReaderSize
   3116479  5.27%  60.26%   3116479  5.27%  net/textproto.MIMEHeader.Set
   2162754  3.66%  63.92%   2162754  3.66%  strings.NewReader
   1559899  2.64%  69.25%   1559899  2.64%  bytes.growSlice
```

`reflect.unsafe_New` đứng đầu **vì handler encode `map[string]any`** — map + `any` buộc encoding/json
đi qua reflection. Sửa được trong một dòng.

> Profiling làm chậm chương trình, nên con số đo khi đang profile phải bị nghi ngờ. Thêm
> `-memprofilerate 1` trên máy này ra **265 064 ns/op** so với **12 792 ns/op** của lần không đặt cờ:
> ~20 lần. `runtime.MemProfileRate` mặc định `512*1024` (lấy mẫu 1 event/512 KB); đặt = 1 nghĩa là ghi
> **mọi** allocation.

### So hai snapshot: `-base`

Dùng khi muốn biết "phần bộ nhớ **tăng thêm** nằm ở đâu" thay vì nhìn lại cả biểu đồ quen:

```
$ go test -bench BenchmarkServeHTTP -benchtime 20000x -memprofile m1.prof .\internal\httpapi
$ go test -bench BenchmarkServeHTTP -benchtime 60000x -memprofile m2.prof .\internal\httpapi
$ go tool pprof -base m1.prof -top -nodecount 5 m2.prof

Type: alloc_space
Showing nodes accounting for 404.67MB, 34.53% of 1172.09MB total
  298.63MB 25.48%  25.48%  298.63MB 25.48%  bufio.NewReaderSize
   29.01MB  2.47%  27.95%   29.01MB  2.47%  net/http.Header.Clone
   27.51MB  2.35%  30.30%   27.51MB  2.35%  net/textproto.MIMEHeader.Set
   25.51MB  2.18%  32.48%   36.51MB  3.11%  net/http.readRequest
   24.01MB  2.05%  34.53%   24.01MB  2.05%  net/http.(*Request).WithContext
```

Hai snapshot phải **cùng loại** (mặc định `-inuse_space`) và lý tưởng là cùng binary. Muốn xem đồ
thị khác biệt trong trình duyệt: `go tool pprof -base m1.prof -http=:8080 m2.prof`.

### Escape analysis — "escape to heap" là chi phí thật

```
$ go build -gcflags=-m ./hot
hot/hot.go:11:13: moved to heap: line            // func Render(l Line) *Line { return &l }
hot/hot.go:17:17: "user:" + ~r0 escapes to heap  // return ra ngoài
hot/hot.go:22:15: "user:" + ~r0 does not escape  // chuỗi chỉ dùng để lấy len(), ở lại stack

$ go build -gcflags="-m -m" ./hot                // nói thêm Vì SAO
hot/hot.go:11:13: line escapes to heap in Render:
```

Ba chi phí cộng dồn, khớp chính xác những gì profile ở trên hiện ra: (1) **`mallocgc`** thay vì dịch
con trỏ stack — 16.87% cum; (2) **GC phải quét nó** — object trên stack không thuộc heap scan, object có
con trỏ trên heap thì có; (3) **áp lực pacer** — allocation rate cao → GC dày hơn → CPU ứng dụng ít đi.
Vậy `func Render(l Line) *Line` là bug hiệu năng còn `func Render(l Line) Line` thì không: struct vài
chục byte copy trên stack rẻ hơn cấp phát trên heap. Trả value, đừng trả con trỏ "cho tiết kiệm copy".

## PGO — tối ưu không đổi một dòng code

Hỗ trợ từ **Go 1.20**; `go build` tự phát hiện `default.pgo` (`-pgo=auto` là mặc định, `-pgo=off`
tắt hẳn; trước 1.21 mặc định là off).

```
cmd/api/
├── main.go
└── default.pgo     ← cạnh package MAIN, commit vào repo (profile là input của build)
```

Lấy profile từ tải thật: khởi đầu đơn giản nhất là thêm `net/http/pprof` rồi fetch
`/debug/pprof/profile?seconds=30` từ một instance đang chạy. Chắc ăn hơn: lấy nhiều profile từ nhiều
instance ở các thời điểm khác nhau rồi gộp:

```bash
go tool pprof -proto a.pprof b.pprof > default.pgo
```

Bốn điều dễ sai:

- **Profile phải đại diện production.** Microbenchmark là ứng viên tồi — nó chỉ chạy một phần nhỏ
  của chương trình, lợi ích trên toàn binary gần bằng 0.
- **Gộp phải cùng duration.** Merge cộng mẫu bất kể thời gian thực; profile 60 s lấn profile 30 s.
- **Mỗi binary một profile.** `go build -pgo=/tmp/foo.pprof ./cmd/foo ./cmd/bar` áp foo.pprof cho
  **cả hai** — gần như chắc chắn không phải điều bạn muốn.
- **"~2–14%" là số của Go 1.22.** Nguyên văn: *"As of Go 1.22, benchmarks for a representative set
  of Go programs show that building with PGO improves performance by around 2-14%."* Đừng chép vào
  slide năm nay rồi gán cho 1.27. Muốn số cho code của bạn: bật PGO, chạy lại `benchstat`.

## Checklist mỗi lần "tôi muốn tối ưu"

- [ ] Mục tiêu bước 1 là một con số có đơn vị; `before.txt` có ≥ 5 lần chạy (`-count`), cùng máy, cùng cờ.
- [ ] Một diff, một thay đổi logic; `after.txt` đo bằng lệnh y hệt.
- [ ] `benchstat` ra `p=` từng dòng; đọc cả sec/op, B/op, allocs/op.
- [ ] Không đạt mục tiêu → revert thật, không "để đó vì trông hợp lý hơn".
- [ ] `bench_test.go` ở lại trong repo để lần sau có baseline.

## Nguồn đã đối chiếu

- `docs/FICTIONS-VA-SU-THAT.md` — bản mang `b.Loop`, `goroutineleak` (experiment 1.26 / GA 1.27),
  con số PGO, version máy soạn.
- `docs/sources/go1.24-notes.txt` 593–597 — hai lợi ích của `testing.B.Loop`.
- `docs/sources/go1.26-notes.txt` 522–524, 946–954 — flame graph mặc định ở `-http`; `B.Loop` hết
  chặn inlining.
- `docs/sources/go1.27-notes.txt` 490–495, 523–546 — `go tool trace -http` restrict localhost;
  `goroutineleak` GA và GOEXPERIMENT tương ứng bị xoá.
- `docs/sources/gc-guide.txt` — ngưỡng `runtime.mallocgc` >15% cum; `runtime.MemProfileRate`.
- `docs/sources/pgo.txt` 394–486 — `default.pgo`, `-pgo=auto|off`, gộp profile, "as of Go 1.22
  2-14%", microbenchmark là ứng viên tồi, một path áp cho mọi main package.
- Benchmark/profiling: chạy thật 30/12/2026 trên `template/` (module của repo này) và package
  A/B `demo/ab`, Go 1.26.4 windows/amd64, CPU 11th Gen Intel i7-1195G7.
- `go doc runtime/pprof`, `go doc runtime/pprof.Profile` trên 1.26.4 — `SetBlockProfileRate` vs
  `SetMutexProfileFraction`, danh sách profile dựng sẵn.
