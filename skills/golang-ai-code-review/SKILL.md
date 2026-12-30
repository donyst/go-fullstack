---
name: golang-ai-code-review
description: Quy trình AI tự review diff Go theo đúng thứ tự 8 mục trong rules/go-rules.md, báo lỗi kèm vị trí cụ thể, từ chối tối ưu chưa đo, bảo vệ file sinh tự động và báo trung thực bước kiểm tra chưa chạy. Kích hoạt khi AI hoàn tất chỉnh sửa code Go, được yêu cầu code review hoặc kiểm tra PR/diff Go.
---

# Tự review code Go cho AI (AI Code Review)

Phạm vi: kiểm tra diff trước khi trả lời "xong" hoặc khi review code Go có sẵn. Bám sát 8 mục thứ tự ưu tiên trong `rules/go-rules.md` và điều 24–25 của `docs/00-luat-bat-di-bat-dich.md`.

## Luật bắt buộc

- [ ] Rà diff **đúng theo thứ tự 8 mục** dưới đây; mỗi lỗi báo **đúng một lần** kèm `<file>:<dòng>`:
  1. Lỗi bị nuốt (`_ = err`, bỏ `rows.Err()`), mất `%w`, log trùng nhiều tầng.
  2. Goroutine không có đường thoát (`ctx.Done()`/channel đóng), channel đóng sai phía, spawn không giới hạn.
  3. Thiếu `ctx context.Context` (hoặc nhét vào struct), I/O không timeout (`http.DefaultClient`, `http.Server` thiếu timeout).
  4. Interface thừa (1 implementation không ở ranh giới), package `utils`/`common`/`helpers`/`misc`/`shared`/`base`/`util`/`model`, nghiệp vụ nằm trong handler.
  5. `panic` thay `error`, so sánh error bằng chuỗi, `float32`/`float64` cho tiền.
  6. Resource không đóng (thiếu `defer` cho `resp.Body`, `rows`, `file`, `tx.Rollback()`).
  7. Thiếu test cho nhánh lỗi; thiếu benchmark `-count=10` + `benchstat` cho claim hiệu năng.
  8. Allocation không cần thiết trên đường nóng — **chỉ báo khi có cơ sở** (vòng lặp nóng, profile, hoặc cấp phát lớn rõ ràng).
- [ ] **Từ chối tối ưu chưa đo:** nếu PR/yêu cầu thêm `sync.Pool`, `unsafe`, cache tự chế hoặc tuyên bố "nhanh hơn X%" mà không có số liệu `benchstat`, nói thẳng chưa có bằng chứng và đề nghị benchmark trước.
- [ ] Diff tối thiểu: không đổi tên, không reformat file ngoài phạm vi, không sửa comment không liên quan.
- [ ] Cấm sửa tay file sinh tự động (`*.pb.go`, `*_gen.go`, `sqlc.gen.go`, `wire_gen.go`, mocks); yêu cầu sửa file nguồn rồi chạy lại generator.
- [ ] Chạy đủ cổng kiểm tra trước khi báo "xong". Nếu công cụ thiếu hoặc môi trường không hỗ trợ (ví dụ thiếu CGO cho `-race` trên Windows), **nêu rõ lệnh nào chưa chạy và lý do**. Cấm nói "tests pass" khi chưa chạy.
- [ ] Cấm sửa assertion trong test chỉ để test xanh mà không giải thích nguyên nhân gốc.

## Ví dụ đúng / sai

### 1. Cách báo lỗi review

```text
# SAI: khen xã giao, không có vị trí, gộp chung cảm tính, bịa số hiệu năng.
Nhìn chung code rất sạch và tối ưu! Tuy nhiên có thể bạn nên kiểm tra lỗi kỹ hơn,
cân nhắc thêm sync.Pool để tăng tốc khoảng 40% và nhớ đóng file nhé.

# ĐÚNG: đúng định dạng, theo thứ tự 8 mục, mỗi lỗi một dòng kèm file:dòng và cách sửa.
internal/store/order.go:42  [mục 1] fmt.Errorf("save: %v", err) làm mất %w -> đổi sang %w để errors.Is còn hoạt động.
internal/httpapi/hook.go:18 [mục 2] go sendWebhook(payload) không nhận ctx, không giới hạn -> dùng errgroup + SetLimit và truyền ctx.
internal/httpapi/hook.go:24 [mục 3] http.DefaultClient không có timeout -> inject *http.Client có Timeout tường minh.
internal/store/order.go:57  [mục 6] thiếu defer rows.Close() và chưa kiểm tra rows.Err() sau vòng lặp.
internal/core/calc.go:91    [mục 7] PR ghi "nhanh hơn 30%" nhưng thiếu output benchmark -count=10 + benchstat -> chưa chấp nhận claim.
```

### 2. Mẫu phát hiện lỗi thường trốn thoát trong diff

```go
// SAI: lọt qua review nhanh vì biên dịch được (gom lỗi mục 1, 3, 5, 6).
func loadPrice(ctx context.Context, db *sql.DB, id string) float64 { // mục 5: float64 cho tiền
	rows, err := db.Query("SELECT price FROM items WHERE id = $1", id) // mục 3: thiếu ctx (phải là QueryContext)
	if err != nil {
		return 0 // mục 1: nuốt lỗi hoàn toàn
	}
	// mục 6: thiếu defer rows.Close() và rows.Err()
	var p float64
	if rows.Next() {
		_ = rows.Scan(&p) // mục 1: _ = err
	}
	return p
}
```

```go
// ĐÚNG: giữ ctx, trả (Money, error), đóng resource, kiểm tra rows.Err().
func loadPrice(ctx context.Context, db *sql.DB, id ItemID) (Money, error) {
	var p Money
	err := db.QueryRowContext(ctx, "SELECT price_cents FROM items WHERE id = $1", id).Scan(&p)
	if err != nil {
		return 0, fmt.Errorf("đọc giá item %s: %w", id, err)
	}
	return p, nil
}
```

## Lỗi AI thường gặp

- Chỉ đọc lướt file sửa mà bỏ qua file caller bị gãy hợp đồng lỗi (`%w` mất, sentinel đổi ý nghĩa).
- Báo lỗi vặt về style cá nhân trước khi báo goroutine leak hoặc SQLi.
- Chê "có thể chậm" ở đoạn code chạy một lần lúc startup → vi phạm mục 8 ("chỉ báo khi có cơ sở").
- Tự "sửa giúp" hàng chục dòng ngoài phạm vi diff khi đang làm nhiệm vụ review.
- Sửa trực tiếp `*.pb.go` hoặc `sqlc.gen.go` thay vì sửa `.proto`/`.sql` và nhắc chạy lại generator.
- Trả lời "đã chạy hết và pass" trong khi thực tế `golangci-lint` hoặc `govulncheck` chưa cài trên máy.

## Lệnh kiểm tra

```bash
git diff --stat
gofmt -l .
go vet ./...
golangci-lint run
go build ./...
go test ./...              # thêm -race nếu môi trường có CGO/gcc
govulncheck ./...
```

Tại repo `go-fullstack`, bổ sung `go run ./checks/namingcheck .` để máy bắt tự động lỗi đặt tên và doc comment.

Đầu ra review luôn kết thúc bằng danh sách lệnh **đã chạy (pass/fail)** và **chưa chạy (lý do)**.
