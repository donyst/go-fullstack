---
name: golang-performance-review
description: Quy trình đo trước khi tối ưu hiệu năng Go với b.Loop(), benchstat, pprof, escape analysis, giảm allocation, streaming I/O, sync.Pool có điều kiện, PGO và chỉnh GC (GOGC/GOMEMLIMIT). Kích hoạt khi AI được yêu cầu tối ưu tốc độ, giảm RAM/GC, viết benchmark, xem escape analysis hoặc review tuyên bố "nhanh hơn X%".
---

# Review và tối ưu hiệu năng Go

Phạm vi: đo đạc chuẩn xác, tối ưu dựa trên số liệu và hiểu đúng tính năng runtime Go 1.24–1.27. Tuân thủ điều 24 của `docs/00-luat-bat-di-bat-dich.md`.

## Luật bắt buộc

- [ ] **Đo → sửa một chỗ → đo lại.** Cấm tuyên bố "nhanh hơn X%" hoặc "giảm Y% RAM" nếu chưa chạy benchmark `-count=10` và so bằng `benchstat`.
- [ ] Viết benchmark dùng `for b.Loop()` (Go 1.24+) thay cho `for i := 0; i < b.N; i++`; setup trước vòng lặp không bị tính thời gian và kết quả được compiler giữ sống tự động.
- [ ] Trước khi dùng `sync.Pool`, phải có profile cho thấy allocation của đúng kiểu đó nằm trên đường nóng; đo lại trước/sau.
- [ ] Biết rõ số đã kiểm chứng (không bịa thêm):
  - Go 1.27 size-specialized malloc: cấp phát nhỏ (**< 80 byte**) rẻ hơn **tới 30%**; cải thiện tổng thể dự kiến **~1%** với chương trình cấp phát nhiều; binary **to thêm ~60 KB** (tắt bằng `GOEXPERIMENT=nosizespecializedmalloc`, dự kiến gỡ ở 1.28).
  - PGO: **~2–14%** — nhưng đây là số ghi *"as of Go 1.22"* trong tài liệu PGO chính thức, **không phải** số đo của Go 1.27.
  - Go 1.27 `encoding/json` v1 chạy trên lõi v2: marshal tương đương, unmarshal nhanh hơn đáng kể (tắt bằng `GOEXPERIMENT=nojsonv2`).
- [ ] Ưu tiên giảm allocation bằng prealloc (`make([]T, 0, n)`), `strings.Builder`, streaming `io.Copy` / `json.NewEncoder(w).Encode` trước khi nghĩ tới unsafe hay pool phức tạp.
- [ ] Đừng tắt Green Tea GC (bật mặc định từ Go 1.26) hoặc đổi `GOGC`/`GOMEMLIMIT` nếu chưa có trace/profile chứng minh.
- [ ] Chỉ áp dụng `GOMEMLIMIT` dựa trên ngân sách RAM thực của container (để dư headroom cho stack/non-heap); giữ `GOGC=100` mặc định cho đến khi có số đo.

## Ví dụ đúng / sai

### 1. Ghép chuỗi và prealloc với benchmark `b.Loop()`

```go
// SAI: nối chuỗi trong vòng lặp tạo O(n^2) allocation; slice không prealloc grow nhiều lần.
func joinIDs(ids []string) string {
	out := ""
	for _, id := range ids {
		out += id + "," // sai: mỗi vòng cấp phát chuỗi mới
	}
	return out
}

func toStrings(xs []int64) []string {
	var out []string // sai khi biết trước len(xs)
	for _, x := range xs {
		out = append(out, strconv.FormatInt(x, 10))
	}
	return out
}
```

```go
// ĐÚNG: strings.Builder + prealloc; benchmark dùng for b.Loop() (Go 1.24+).
func joinIDs(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	var b strings.Builder
	total := len(ids) - 1
	for _, id := range ids {
		total += len(id)
	}
	b.Grow(total)
	for i, id := range ids {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(id)
	}
	return b.String()
}

func toStrings(xs []int64) []string {
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		out = append(out, strconv.FormatInt(x, 10))
	}
	return out
}

func BenchmarkJoinIDs(b *testing.B) {
	ids := []string{"u1", "u2", "u3", "u4", "u5"}
	for b.Loop() {
		_ = joinIDs(ids)
	}
}
```

### 2. Stream I/O thay vì đọc cả payload vào RAM

```go
// SAI: đọc hết body hoặc marshal toàn bộ JSON thành []byte trung gian rồi mới ghi.
data, err := json.Marshal(resp)
if err != nil {
	return err
}
_, err = w.Write(data) // sai: cấp phát buffer lớn khi payload nặng
```

```go
// ĐÚNG: stream thẳng tới io.Writer.
w.Header().Set("Content-Type", "application/json; charset=utf-8")
if err := json.NewEncoder(w).Encode(resp); err != nil {
	return fmt.Errorf("encode response: %w", err)
}
```

## Lỗi AI thường gặp

- Thêm `sync.Pool` bừa bãi cho struct nhỏ hoặc quên `Reset()` trước khi `Put()` → rò rỉ dữ liệu giữa request và đôi khi chậm hơn cấp phát thường.
- Tự bịa số phần trăm cải thiện ("tối ưu này nhanh hơn 45%") mà không có output `benchstat`.
- Trích nhầm số PGO `2–14%` là "benchmark mới nhất của Go 1.27" thay vì ghi rõ đó là số Go 1.22.
- Gọi `b.ResetTimer()` thủ công bên trong hoặc ngay trước `for b.Loop()` không cần thiết, hoặc nhồi setup vào trong vòng `b.Loop()`.
- Dán `unsafe.String`/`unsafe.Slice` cho tiết kiệm vài byte trên cold path (hiếm khi đáng rủi ro an toàn bộ nhớ).
- Tối ưu sớm bằng cache nội bộ không giới hạn TTL/kích thước → OOM thay vì nhanh.
- Bỏ qua escape analysis (`-gcflags="-m"`) nhưng vẫn đoán mò biến nào rơi xuống heap (ví dụ truyền qua interface hoặc trả con trỏ tới biến cục bộ).

## Lệnh kiểm tra

```bash
go test -run=^$ -bench=. -benchmem -count=10 ./... > old.txt
# sau khi sửa đúng một chỗ:
go test -run=^$ -bench=. -benchmem -count=10 ./... > new.txt
benchstat old.txt new.txt

go build -gcflags="-m" ./internal/core/...        # kiểm tra escape analysis
go test -run=^$ -bench=BenchmarkX -cpuprofile=cpu.out -memprofile=mem.out ./...
go tool pprof -top mem.out
```

Nếu dùng PGO: gom CPU profile production, đặt `default.pgo` tại thư mục `main` package và đo lại bằng `benchstat` trên đúng workload của dự án.
