# Giảm cấp phát và GC

Allocation mua cùng lúc ba chi phí: thời gian trong `runtime.mallocgc`, việc cho GC quét, và áp lực
pacer làm CPU ứng dụng ít đi. Profile CPU của `internal/httpapi` trong template (xem
[do-dac-truoc-sua.md](do-dac-truoc-sua.md)) có `runtime.mallocgc` **16.87% cum** và
`runtime.scanObject` **34.10% cum**, không dòng nghiệp vụ nào lọt top. Sửa allocation trước, sửa
thuật toán sau.

Số liệu đo trên máy soạn: `go1.26.4 windows/amd64`, CPU `11th Gen Intel Core i7-1195G7 @ 2.90GHz`,
`GOMAXPROCS = 8`, workload **500 item**, `go test -bench . -benchmem -count 5`, median do `benchstat`.

## Danh pháp giảm allocation

### 1. Prealloc slice/map khi biết cỡ

```go
func before(data []Item) []string {
	var names []string // grow dần 1, 2, 4, …: mỗi lần grow là một copy
	for _, it := range data {
		names = append(names, it.Name)
	}
	return names
}

func after(data []Item) []string {
	names := make([]string, 0, len(data)) // một cấp phát, không grow
	names = append(names, data[0].Name)
	return names
}

func indexRows(rows []Row) map[string]int { return make(map[string]int, len(rows)) }
```

| | sec/op | B/op | allocs/op |
| --- | --- | --- | --- |
| `AppendNil` | 5.596 µs | 18.38 Ki | 11 |
| `AppendPrealloc` | **3.431 µs** | **8.023 Ki** | **2** |

Go 1.24 đổi map sang Swiss Table (`go1.24-notes.txt`), size hint vẫn ăn — bảng trên là số đo hôm nay.

### 2. `strings.Builder` — và `Grow` mới là phần ăn tiền

```go
var s string                                    // TRƯỚC: mỗi dòng tạo ≥2 string, chuỗi cũ copy lại
for _, it := range data { s += it.Name + ";" }

var sb strings.Builder                          // SAU
sb.Grow(len(data) * 12)                         // ước lượng tổng độ dài
for _, it := range data {
	sb.WriteString(it.Name)
	sb.WriteByte(';')
}
out := sb.String()
```

| | sec/op | B/op | allocs/op |
| --- | --- | --- | --- |
| `ConcatPlus` | 292.1 µs | **1.106 Mi** | 501 |
| `Builder` (không Grow) | 6.740 µs | 17.51 Ki | 14 |
| `Builder` + `Grow` | **4.706 µs** | **6.016 Ki** | **2** |

Không Grow đã nhanh ~43 lần; thêm Grow: ~62 lần, còn 2 allocs. Nhìn cột B/op đủ quyết định:
**1 MiB → 6 KiB**.

### 3. `bytes.Buffer` vs `strings.Builder` — khác biệt nằm ở `.String()`

```go
// bytes/buffer.go (Go 1.26.4, thư viện gốc) — COPY toàn bộ
func (b *Buffer) String() string { return string(b.buf[b.off:]) }
// strings/builder.go (Go 1.26.4) — KHÔNG copy
func (b *Builder) String() string { return unsafe.String(unsafe.SliceData(b.buf), len(b.buf)) }
```

| | `strings.Builder` | `bytes.Buffer` |
| --- | --- | --- |
| Đầu ra | `string`, lấy ra không copy | `[]byte`; `.String()` **copy** |
| Zero value | dùng được ngay | dùng được ngay |
| I/O | có `Write` | đủ `io.Writer` + `ReadFrom`/`WriteTo` |
| Copy biến | **cấm**: "Do not copy a non-zero Builder" | thoải mái |
| Dùng khi | dựng chuỗi để trả về / log | dựng byte để gửi socket / file |

Đích là **string** → `Builder`; đích là **byte** → `Buffer`. Dựng `Buffer` rồi gọi `.String()` là trả
thêm một copy không cần thiết.

### 4. Buffer reuse — và khi nào `sync.Pool` không giúp gì

```go
buf := make([]byte, 0, 8192)
for _, it := range data {
	buf = buf[:0] // Reset tại chỗ, giữ capacity, không cấp phát lại
	buf = strconv.AppendInt(buf, int64(it.ID), 10)
	buf = append(buf, ':')
	buf = append(buf, it.Name...)
}
```

| | sec/op | B/op | allocs/op |
| --- | --- | --- | --- |
| `WriterFresh` (mới mỗi vòng) | 69.16 µs | 39.12 Ki | 1916 |
| `WriterPool` (`sync.Pool`) | 55.48 µs | 14.86 Ki | 1901 |
| `WriterReuseDirect` (biến reuse) | 56.05 µs | 14.85 Ki | 1901 |
| `ReuseBuffer` (`buf[:0]` + `AppendInt`) | 7.171 µs | **8 B** | **1** |

Hai bài học từ số thật: (a) **pool chỉ hơn bản cấp mới ~20% sec/op, và gần như ngang bản "reuse một
biến ngoài vòng lặp"** — cái sau không cần pool, không Get/Put, không type assertion; (b) sửa đúng
nguyên nhân (`strconv.Append*` vào buffer sẵn) đưa B/op từ 39 Ki xuống **8 B**.

> **Ba cách dùng sai `sync.Pool`:** (1) bỏ object giữ con trỏ tới object lớn khác — `Put` không giải
> phóng chúng nên pool giữ RAM; (2) quên `Reset()` sau `Get` → dữ liệu lẫn giữa request, bug bảo mật
> thật; (3) pool object quá nhỏ tới nỗi chi phí Get/Put nuốt lợi ích. Chỉ dùng khi `-alloc_objects`
> chỉ đích danh một site nóng, và luôn đo lại bằng `benchstat`.

### 5. Stream thay vì đọc hết vào RAM

```go
// TRƯỚC — payload vào RAM hết, rồi copy tiếp khi parse
body, err := io.ReadAll(resp.Body)
if err != nil {
	return fmt.Errorf("đọc response: %w", err)
}
if err := json.Unmarshal(body, &out); err != nil {
	return err
}

// SAU — constant memory
if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
	return fmt.Errorf("decode response: %w", err)
}
```

```go
// io.CopyBuffer: buf dài 0 => PANIC; buf == nil => tự cấp đúng cỡ này
buf := make([]byte, 32*1024)
n, err := io.CopyBuffer(dst, src, buf)
```

Đã kiểm trong `io/io.go` của 1.26.4: `copyBuffer` dùng `size := 32 * 1024`, và **`buf` bị bỏ qua** nếu
`src` implements `io.WriterTo` hoặc `dst` implements `io.ReaderFrom` — nên `io.Copy(conn, file)` không
đi qua buffer 32 KB nào cả; nhét buffer vào `CopyBuffer` cho những cặp đó là công cốc.

`io.ReadAll` trên 1.26 cũng tự rẻ hơn: *"ReadAll now allocates less intermediate memory and returns a
minimally sized final slice. It is often about two times faster while typically allocating around half
as much total memory"* (`go1.26-notes.txt`, mục `io`). **Nâng Go là một biện pháp giảm allocation** —
và phải đo lại sau khi nâng.

### 6. Tái sử dụng `http.Client`, đóng `resp.Body` luôn

```go
func fetchBad(ctx context.Context, url string) ([]byte, error) {
	resp, err := (&http.Client{}).Do(newReq(url)) // mỗi request một Client: mất keep-alive,
	if err != nil {                               // TLS handshake lại, thiếu Timeout
		return nil, err
	}
	return io.ReadAll(resp.Body) // và không Close: rò rỉ connection
}

var client = &http.Client{ // một Client cho cả đời process
	Timeout:   10 * time.Second,
	Transport: &http.Transport{MaxIdleConnsPerHost: 32},
}

func fetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("tạo request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", url, err)
	}
	defer resp.Body.Close() // đóng, bất kể return đường nào
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}
```

Doc gốc `net/http` (client.go, 1.26.4): *"The `Client.Transport` typically has internal state (cached
TCP connections), so Clients should be reused instead of created as needed. Clients are safe for
concurrent use by multiple goroutines."* Không `Close()` → **rò rỉ connection**; không đọc cạn body →
conn **không về** idle pool. Hai loại bug mà `-race` không bắt được.

### 7. JSON: encode stream, đừng encode `map[string]any`

```go
// TRƯỚC — marshal ra []byte (1 cấp phát lớn) rồi viết; map + any buộc dùng reflection
b, _ := json.Marshal(map[string]any{"id": u.ID.String(), "email": u.Email})
_, _ = w.Write(b)

// SAU — typed struct, stream thẳng ra ResponseWriter
type userJSON struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}
w.Header().Set("Content-Type", "application/json; charset=utf-8")
if err := json.NewEncoder(w).Encode(userJSON{ID: u.ID.String(), Email: u.Email}); err != nil {
	log.Error("encode user", "err", err)
}
```

Profile `alloc_objects` của template đã chỉ mặt đặt tên: **`reflect.unsafe_New` đứng đầu, 18.83%** số
object cấp phát — chỉ vì handler encode `map[string]any`. `Encoder` tự stream nên bỏ được lần marshal
trung gian (nó viết thêm newline cuối output — vô hại với HTTP body).

Nâng **Go 1.27**: `encoding/json` v1 chạy trên lõi v2 — *"Marshal performance is broadly at parity with
the previous implementation, while unmarshal performance is significantly faster"*. Cái giá phải biết:
**text message lỗi có thể khác**, v2 mặc định **từ chối UTF-8 không hợp lệ** và **từ chối key trùng** —
test so sánh chuỗi lỗi JSON sẽ vỡ. Tắt bằng `GOEXPERIMENT=nojsonv2` (sẽ bị gỡ sau).

### 8. `fmt.Sprintf` trên đường nóng → `strconv` / concat

```go
key := fmt.Sprintf("k:%d:%s", it.ID, it.Name)    // TRƯỚC: reflection, không inline được
key := "k:" + strconv.Itoa(it.ID) + ":" + it.Name // SAU
```

| | sec/op | B/op | allocs/op |
| --- | --- | --- | --- |
| `KeyFmt` | 30.27 µs | 9.378 Ki | 600 |
| `KeyConcat` | **14.49 µs** | **6.562 Ki** | **500** |

Họ `strconv.Format*`/`Append*` là thứ nên dùng; `Append*` tốt hơn nữa vì ghi thẳng vào buffer sẵn
(mục 4). Trên 1.26, `fmt.Errorf("x")` không format đã *"allocates less and generally matches the
allocations for `errors.New("x")`"* — nhưng `fmt.Errorf` **có** format vẫn đắt: dựng chuỗi lỗi trong
vòng lặp là bug.

## GOGC — mặc định 100

`go doc runtime/debug.SetGCPercent` (1.26.4) nguyên văn: *"The initial setting is the value of the GOGC
environment variable at startup, or **100** if the variable is not set."*

```
Target heap memory = Live heap + (Live heap + GC roots) * GOGC / 100        (gc-guide.txt)
```

Ví dụ của guide: live heap 8 MiB + 1 MiB goroutine stack + 1 MiB pointer global → work 10 MiB.
`GOGC=100` → cấp thêm 10 MiB nữa mới GC, footprint 18 MiB; `GOGC=50` → 5 MiB; `GOGC=200` → 20 MiB.
Takeaway nguyên văn: **"doubling GOGC will double heap memory overheads and roughly halve GC CPU cost,
and vice versa."** Hai chi tiết hay bị quên: heap có **sàn 4 MiB** (target nhỏ hơn được làm tròn lên),
và `GOGC` tính cả root set **từ Go 1.18**.

## GOMEMLIMIT — trần mềm, có từ 1.19

```
GOMEMLIMIT=900MiB          # suffix IEC: B, KiB, MiB, GiB, TiB — 2^10-based, không phải 1000
debug.SetMemoryLimit(n)    # đổi được lúc runtime; mặc định math.MaxInt64 (tắt)
```

Giới hạn `Sys - HeapReleased` (≡ `/memory/classes/total:bytes - /memory/classes/heap/released:bytes`),
**không** tính bộ nhớ C cấp, `syscall.Mmap`, kernel giữ hộ. Ba tính năng quyết định cách dùng:

- **Vẫn được tôn trọng kể cả khi `GOGC=off`** (`go doc debug.SetMemoryLimit`).
- Là **soft**: runtime có GC CPU limiter — nó chấp nhận cho vượt limit thay vì thrashing.
  Con số cụ thể (~50% CPU trên cửa sổ `2 * GOMAXPROCS`, tức chậm tối đa ~2×) đến từ design doc
  *soft memory limit (Go 1.19)*, **không có trong `docs/sources/gc-guide.txt`** đã tải → coi là
  `(chưa kiểm chứng ở đây)`; đừng dựa vào nó nếu chưa tự đọc design doc.
  Điều gc-guide nói thẳng: đặt limit quá thấp không gây OOM mà làm app chậm đi.

```yaml
resources: { limits: { memory: "1Gi" } }
env:
  - { name: GOMEMLIMIT, value: "923Mi" }  # 1 GiB − ~9% headroom
  - { name: GOGC, value: "100" }          # giữ mặc định; chỉ hạ khi RSS là vấn đề, không phải latency
```

`GOMEMLIMIT ≈ memory_limit × (1 − 0.05…0.10)` — **5–10%** là nguyên văn gc-guide: *"a good rule of thumb
is to leave an additional 5-10% of headroom to account for memory sources the Go runtime is unaware
of."* (Brief nội bộ ghi "10–20%" — **không có trong nguồn**, nên trang này dùng 5–10%.) Headroom trả
cho page table, OS thread stack, allocator của cgo, file mmap.

Ba "don't" nguyên văn từ guide: **đừng đặt limit khi không kiểm soát môi trường chạy** (CLI, desktop
app, bộ nhớ tỉ lệ với input) — *"can lead to confusing crashes and poor performance"*; **đừng
`GOGC=off` + limit khi Go phải chia RAM với process khác** — giữ limit, đặt GOGC về *"some smaller,
reasonable value"*; **đừng đặt limit để né OOM khi program đã sát trần môi trường** — đổi rủi ro OOM
lấy rủi ro slowdown nghiêm trọng, đúng hơn là tăng limit của môi trường hoặc **hạ GOGC**.

## Vì sao KHÔNG tắt GC ở service long-running

`GOGC=off` ≡ GOGC = ∞: lượng memory cấp trước kỳ GC kế tiếp không bị chặn. Heap chỉ tăng tới khi kernel
gửi OOM kill — mà OOM kill **chậm hơn GC rất nhiều**. Guide cảnh báo đúng cái bẫy người tắt GC định
trốn: *"a large enough transient heap spike can cause a program to stall indefinitely"*, và *"an
indefinite stall is worse than an out-of-memory condition, which tends to result in a much faster
failure."* `GOGC=off` / `debug.SetGCPercent(-1)` chỉ hợp lý với **batch job chạy rồi thoát**, program
one-shot, hoặc giai đoạn parse ngắn mà bạn chắc trần heap và có GOMEMLIMIT đỡ:

```go
old := debug.SetGCPercent(-1)
process(hugeInput)
debug.SetGCPercent(old) // bật lại ngay — quên dòng này là OOM
```

## Green Tea GC — mặc định từ 1.26, vô hiệu tuning cũ

Nguyên văn `go1.26-notes.txt` (mục *Runtime / New garbage collector*):

- *"The Green Tea garbage collector, previously available as an experiment in Go 1.25, is now enabled by
  default after incorporating feedback."*
- *"we expect somewhere between a **10–40% reduction in garbage collection overhead** in real-world
  programs that heavily use the garbage collector."*
- Thêm *"on the order of **10%**"* trên amd64 mới (**Intel Ice Lake hoặc AMD Zen 4 trở lên**), vì GC dùng
  vector instruction quét object nhỏ.
- Tắt bằng `GOEXPERIMENT=nogreenteagc`, và **opt-out này dự kiến bị gỡ ở 1.27** — sau 1.27 không còn
  đường lùi, phải file issue nếu thấy regression.

Hệ quả: **mọi số GC/RSS đo trên 1.25 đều lỗi thời khi nhảy lên 1.26.** Chạy lại `benchstat`, lấy lại
profile heap, đặt lại `GOGC`/`GOMEMLIMIT` theo số mới — đừng giữ tuning cũ chỉ vì "nó từng đúng".

## Bảng cải thiện kỳ vọng — chỉ số đã kiểm chứng

| Việc | Cải thiện | Điều kiện / nguồn |
| --- | --- | --- |
| Allocation **< 80 byte** | **tới 30%** rẻ hơn | size-specialized malloc, **Go 1.27**; tổng thể **~1%** với chương trình cấp phát nhiều; binary **+~60 KB**; tắt `GOEXPERIMENT=nosizespecializedmalloc` (dự kiến gỡ **1.28**) — `go1.27-notes.txt` |
| Green Tea GC (mặc định 1.26) | **10–40%** GC overhead | `go1.26-notes.txt`; **+~10%** nữa trên Ice Lake / Zen 4+ |
| PGO (`default.pgo`) | **~2–14%** | nguyên văn *"As of Go 1.22"* trong `pgo.txt` — **số của 1.22**, phải tự đo |
| `io.ReadAll` | **~2×** nhanh, **~½** memory | Go **1.26**, mục `io` |
| cgo call | overhead **−~30%** | Go 1.26 |
| `json` unmarshal trên lõi v2 | "significantly faster"; marshal parity | Go **1.27**; message lỗi có thể đổi text |
| `fmt.Errorf("x")` không format | allocation khớp `errors.New` | Go 1.26 |
| `+=` → `Builder` + `Grow` | 292.1 µs → **4.706 µs** | **đo trên máy này**, 500 item — không phải số chung |
| `make([]T, 0, n)` | 5.596 → **3.431 µs**, 11 → **2** allocs | **đo trên máy này**, 500 phần tử |

## 6 anti-pattern hiệu năng trong code Go do AI sinh

**1. Nối chuỗi trong vòng lặp**
```go
q := "SELECT id FROM t WHERE 1=1" // TRƯỚC: O(n²) byte, n cấp phát
for _, f := range filters {
	q += " AND " + f.sql
}

var sb strings.Builder // SAU
sb.WriteString("SELECT id FROM t WHERE 1=1")
for _, f := range filters {
	sb.WriteString(" AND ")
	sb.WriteString(f.sql)
}
q = sb.String()
```

**2. Không prealloc khi đã biết số phần tử** — `before`/`after` ở mục 1, chênh 11 → 2 allocs.

**3. `http.Client` mới mỗi lần, thiếu `Timeout`, quên `Close`** — `fetchBad`/`fetch` ở mục 6.

**4. Trả `map[string]any` cho JSON API** — mục 7. Ngoài `reflect.unsafe_New` 18.83%, còn lý do thứ hai:
`map[string]any` không kiểm tra được kiểu lúc compile.

**5. `sync.Pool` phản xạ**
```go
var p = sync.Pool{New: func() any { return new(bytes.Buffer) }} // TRƯỚC: "tối ưu" chưa từng đo

buf := make([]byte, 0, 1024) // SAU: buffer ở tầng gọi, hoặc chưa làm gì cả
```
Bảng mục 4: pool **thua** cả cách reuse biến thường về mọi mặt, mà thêm Get/Put, thêm assertion, thêm
một cách để quên `Reset()` và rò dữ liệu giữa request.

**6. Đọc hết payload rồi mới parse; dựng chuỗi log vô điều kiện**
```go
body, _ := io.ReadAll(resp.Body) // TRƯỚC: 3 cấp phát lớn, dựng chuỗi dù log tắt
log.Debug("payload", "raw", fmt.Sprintf("%q", strings.ToUpper(string(body))))

if log.Enabled(ctx, slog.LevelDebug) { // SAU: stream + guard theo level
	var sb strings.Builder
	_, _ = io.Copy(&sb, io.LimitReader(resp.Body, 4096))
	log.Debug("payload", "preview", sb.String())
}
```

## Quy trình ra quyết định

1. Benchmark trước/sau bằng `benchstat`, `-count 10` — [do-dac-truoc-sua.md](do-dac-truoc-sua.md).
2. `go build -gcflags=-m` cho hàm nghi vấn: object nào escape mà không cần escape.
3. `-alloc_objects` tìm **site** cấp phát; `-inuse_space` tìm cái **GC phải quét**.
4. Sửa theo thứ tự rẻ → đắt: prealloc → Builder+Grow → stream → bỏ reflection → struct hoá → mới tới
   `sync.Pool`.
5. Vẫn kẹt memory: hạ `GOGC`, đặt `GOMEMLIMIT` — **sau** khi đã hết allocation để cắt.
6. Ghi con số vào commit message. Không có con số thì không merge.

## Nguồn đã đối chiếu

- `docs/FICTIONS-VA-SU-THAT.md` — <80 B / 30% / ~1% / ~60 KB / opt-out 1.28; PGO 2–14% "as of Go 1.22";
  json v1-on-v2; v2 chặt hơn UTF-8 + key trùng; Green Tea mặc định 1.26; Swiss Table map 1.24.
- `docs/sources/gc-guide.txt` — công thức target heap, ví dụ 10 MiB work, "doubling GOGC…", sàn 4 MiB,
  `Sys − HeapReleased`, GC CPU ~50% / cửa sổ `2*GOMAXPROCS`, stall tệ hơn OOM, headroom 5–10%, ba "don't".
- `docs/sources/go1.26-notes.txt` — Green Tea 10–40% / ~10% Ice Lake–Zen 4 / `nogreenteagc` gỡ 1.27;
  cgo −30%; `io.ReadAll` ~2×; `fmt.Errorf` ít allocate. `go1.27-notes.txt` — size-specialized malloc, json lõi v2.
- `go doc runtime/debug.SetGCPercent` / `SetMemoryLimit` trên 1.26.4 — GOGC mặc định 100, GOMEMLIMIT mặc
  định `math.MaxInt64`, suffix IEC, limit vẫn áp dụng khi `GOGC=off`.
- Thư viện gốc 1.26.4: `bytes/buffer.go`, `strings/builder.go`, `io/io.go` (`size := 32*1024`,
  `WriterTo`/`ReaderFrom` bỏ qua buf), `net/http/client.go`.
- Bảng số liệu: chạy thật 30/12/2026, package `demo/alloc`, `go test -bench . -benchmem -count 5`.
