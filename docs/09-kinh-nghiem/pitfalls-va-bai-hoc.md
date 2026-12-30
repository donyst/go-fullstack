# 09 · Kinh nghiệm thực chiến — những thứ chỉ trả giá mới biết

Không phải lý thuyết. Mỗi mục là một kiểu sự cố có thật trong code Go, kèm dấu hiệu nhận ra sớm
và cách chặn bằng tool thay vì bằng trí nhớ.

## 1. Resource & I/O

**`http.Response.Body` không đóng -> treo sau vài giờ chạy.**
Dấu hiệu: fd tăng, RSS tăng, số ESTABLISHED bất thường.

```go
resp, err := client.Do(req)
if err != nil { return err }              // chưa có resp, không có gì để đóng
defer func() {
    io.Copy(io.Discard, resp.Body)        // đọc nốt để connection về pool
    resp.Body.Close()
}()
```

Không drain trước khi đóng thì connection không tái sử dụng -> pool cạn -> độ trễ tăng dần đều.

**`sql.Rows`: quên `rows.Err()` sau vòng lặp là bug im lặng.** Loop dừng sớm khi driver lỗi,
kết quả thiếu mà không ai biết. `rowserrcheck` trong golangci-lint bắt đúng cái này.

**`defer` trong loop dài = tích tới cuối hàm.** Download 10k file với `defer f.Close()` trong
loop -> mở 10k fd. Bọc thân loop thành hàm riêng, hoặc đóng tường minh.

**Timeout client ngắn hơn timeout server** -> client bỏ cuộc, server vẫn làm xong, user bấm lại
-> thao tác bị hai lần. Deadline giảm dần theo tầng (edge 30s, service 20s, DB 10s) và dùng
idempotency key cho thao tác ghi.

## 2. Concurrency

**Mọi map ghi từ hơn 1 goroutine đều cần khoá.**
`fatal error: concurrent map writes` giết cả process và `recover` **không** bắt được (đây là
runtime throw, không phải panic thường). Một request lỗi làm sập cả service.

**Goroutine leak tinh vi hơn vẻ ngoài:**

```go
ch := make(chan Result)          // unbuffered
go func() { ch <- compute() }()
select {
case r := <-ch:
    return r, nil
case <-ctx.Done():
    return Result{}, ctx.Err()   // goroutine trên vẫn kẹt ở `ch <-`
}
```

Sửa: `make(chan Result, 1)`, hoặc trong goroutine dùng `select { case ch <- v: case <-ctx.Done(): }`.
`-race` **không** bắt được cái này; `goleak` trong test thì có.

**`wg.Add(n)` phải chạy trước khi `Wait()` có thể xảy ra.** Đặt `Add` bên trong goroutine là race.
Go 1.25+: dùng `wg.Go(fn)` — Add/Done được quản lý hộ.

**Channel đóng từ hai phía** -> `panic: close of closed channel`. Mỗi channel một owner duy nhất
cho việc đóng, và owner đó là bên gửi.

## 3. Slice, map, con trỏ — ba cái bẫy ngữ nghĩa

**`append` không đảm bảo mutate tại chỗ.**

```go
a := s[1:]          // a share backing array với s
s[1] = 9            // a đổi theo — thường là bug
b := append(s, x)   // có thể realloc, b nằm ở array khác
```

Cần độc lập: `slices.Clone`. Chèn/xoá an toàn: `slices.Insert`, `slices.Delete` (Go 1.21+).

**Thứ tự duyệt map không ổn định và cố tình như vậy.** Mọi output phụ thuộc thứ tự duyệt map sẽ
flaky giữa các lần chạy. Muốn ổn định: lấy key ra slice rồi `slices.Sort`.

**Trả slice/map internal cho caller** = cho phép người ngoài ghi vào state của bạn.
Trả `slices.Clone`, hoặc để caller truyền buffer vào.

**`error` giấu trong interface nil**: hàm khai báo trả `error` mà return typed nil pointer thì
`err != nil` vẫn đúng.

```go
type myErr struct{}
func (e *myErr) Error() string { return "x" }

func f() error { var e *myErr; return e }   // err != nil, dù e là nil pointer
```

Quy tắc: khi không có lỗi thì return literal `nil`, đừng return biến con trỏ.

## 4. JSON & dữ liệu ra ngoài

- **Không có tag `json:"-"` thì field export vẫn bị serialize.** Đừng trả thẳng entity DB ra API —
  dùng DTO riêng với whitelist field. Đây là nguồn rò password hash và field nội bộ số 1.
- **`omitempty` không phân biệt "không gửi" và "gửi số 0/false/rỗng".** Muốn phân biệt thì dùng
  con trỏ, hoặc chuyển sang `encoding/json/v2` (Go 1.27) và dùng options của nó.
- **Go 1.27, `encoding/json` v1 chạy trên lõi v2:** hai hành vi chặt hơn có thể vỡ tích hợp —
  từ chối UTF-8 không hợp lệ trong string, từ chối key trùng trong object. Chữ trong error message
  cũng đổi -> test so sánh chuỗi lỗi sẽ đỏ. (Gặp thật khi dựng template của repo này.)
- **Thời gian:** luôn gửi RFC3339 UTC (`.UTC().Format(time.RFC3339)`), parse bằng `RFC3339Nano`.
  Lưu timezone local vào DB là bug chỉ lộ khi có user ở múi giờ khác.
- **Template HTML:** dùng `html/template`, không dùng `text/template` cho trang có dữ liệu user.
  `text/template` không escape -> XSS.

## 5. Database

- **`IN (?)` với slice:** phải sinh placeholder `$1,$2,...` động từ số phần tử, đừng nối chuỗi.
- **Migration chạy khi nhiều instance cùng khởi động** -> cần advisory lock (Postgres
  `pg_advisory_lock`) hoặc chạy migration ở job riêng, không ở `main()`.
- **Tổng `pool_max_conns` của mọi instance vượt giới hạn Postgres** -> sập DB đúng lúc tải cao.
  Cộng hết số kết nối của tất cả pod/service trước khi đặt.
- **N+1 không lộ ở dev (10 bản ghi), lộ ở prod (10k).** Bật query log trong integration test,
  hoặc dùng `sqlc` để số query nhìn thấy được ngay trong code.

## 6. Build, deploy, container

- **`CGO_ENABLED=1` rồi copy binary sang distroless** -> `libc not found`. Build static:
  `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`.
- **`FROM golang:latest`** -> hôm nay build được, tuần sau fail vì patch release mới. Ghim patch
  version (`golang:1.27.5`). Và **coi chừng `go-version-file` trong CI**: nó đọc directive `go` chứ
  **không** đọc dòng `toolchain`, nên nếu go.mod ghi `go 1.26` + `toolchain go1.27.5` thì CI sẽ cài
  Go 1.26 và golangci-lint từ chối chạy ("language version used to build golangci-lint is lower than
  the targeted Go version"). Ghim `go-version: "1.27.5"` tường minh, hoặc nâng cả `go` directive.
- **Không đặt `GOMEMLIMIT` trong container** -> Go không tự giới hạn theo cách bạn muốn, GC lười,
  bị OOMKill. Từ 1.25 `GOMAXPROCS` tự theo cgroup; `GOMEMLIMIT` thì **không** tự ra.
- **Binary không mang version**: nhúng `-ldflags "-X main.version=$(git describe --tags)"` từ ngày 1.
  Lúc sự cố, câu "bản nào đang chạy?" tốn 20 phút nếu thiếu nó.
- **Không phân biệt liveness/readiness** -> orchestrator restart container đang phục vụ, mất request.
  `/healthz` (sống) và `/readyz` (DB OK chưa) là hai endpoint khác nhau.

## 7. Observability — thứ cứu bạn lúc 2h sáng

- Mở `net/http/pprof` trên **cổng localhost riêng** ngay từ đầu. Chưa bao giờ muốn pprof nằm sau
  load balancer.
- Log có cấu trúc (`slog`) với `request_id` xuyên suốt. Log text lẫn lộn = không grep được khi khẩn.
- Metric tối thiểu có ích: request rate, **latency histogram** (không phải average),
  goroutine count (`runtime.NumGoroutine`), GC pause, DB pool usage.
- Cảnh báo trên **trend**, không trên một điểm. RSS tăng 5%/ngày là sự cố; RSS cao mà đứng yên
  có thể là bình thường.
- Go 1.27 có `/debug/pprof/goroutineleak` — thêm vào runbook ngay; 1.26 mới chỉ là experiment.

## 8. Thứ AI hay sinh ra và reviewer phải chặn

| Sinh ra | Vì sao sai | Chặn bằng |
| --- | --- | --- |
| `if err != nil { return nil }` | nuốt lỗi | `errcheck` |
| Interface một implementation trong cùng package | chữ ký thừa, không có giá trị test | luật 3 + review |
| Package `utils` chứa 30 hàm không liên quan | không tìm được gì, không test nổi | `checks/namingcheck` |
| Spawn goroutine theo số phần tử input | hàng nghìn goroutine, không giới hạn | luật 22 + review |
| `err.Error() == "not found"` | vỡ khi message đổi | `errorlint` |
| `http.Get(url)` trong hot path | client mặc định không timeout | `noctx` + review |
| Benchmark 1 lần rồi kết luận "nhanh hơn 20%" | đó là noise của CPU | luật 24 + benchstat trong CI |
| `panic(err)` trong handler | sập cả worker | recover middleware + review |
| Test chỉ happy path | refactor không an toàn | bắt buộc test nhánh lỗi |
| `mail.ParseAddress` dùng làm bộ validate email | nó parse cú pháp header RFC 5322, không hỏi "gửi tới đây được không" — đo thật nhận **7/11** input rác (`a@b`, `a@[127.0.0.1]`, `a@-b.com`, `"a b"@c.com`, `Tris <tris@x.com>`) | validator hình dạng riêng + bảng test khoá hành vi (xem `template/internal/core/user_test.go`) |

## 9. Ba câu tự vấn trước mỗi merge

1. Nếu chỗ này hỏng lúc 3h sáng, log và metric có chỉ đúng chỗ không?
2. Nếu tải gấp 10 lần, cái gì gập trước — và tôi đã giới hạn nó chưa?
3. Người đọc hàm này hai năm sau có phải đoán điều gì không?
