# 00 · Luật bất di bất dịch (bản rút gọn)

> Đọc trang này nếu chỉ đọc được một trang. Mỗi điều có lý do. Bản máy đọc:
> [`rules/go-rules.md`](../rules/go-rules.md). Bản máy thực thi: [`checks/namingcheck`](../checks/namingcheck)
> + [`template/.golangci.yml`](../template/.golangci.yml).

## A. Ngôn ngữ & cấu trúc

1. **Code cho người đọc trước, cho máy chạy sau.** Go assume thời gian đọc nhiều hơn thời gian viết. Hai bên mâu thuẫn → chọn phía người đọc.
2. **Đơn giản = ít khái niệm, không phải ít dòng.** Hàm 40 dòng với ba biến địa phương thắng hàm 12 dòng có hai interface, một generic và closure truyền tay.
3. **Không trừu tượng trước khi có bằng chứng cần trừu tượng.** Chỉ thêm interface khi có ≥2 implementation thật hoặc cần thay nó trong test.
4. **Tên package là danh từ miền nghiệp vụ, không phải tính chất kỹ thuật.** `user`, `billing` — được. `utils`, `common`, `helpers`, `misc`, `shared`, `model` — không, vì tên kỹ thuật không tả được nội dung nên thư mục đó chỉ phình tới khi thành bãi rác.
5. **Bắt đầu phẳng.** Ba file trong một package vẫn là một package. Chỉ tách khi xuất hiện ranh giới thật.
6. **`internal/` là mặc định.** Bộ compile từ hộ việc import sai — mạnh hơn mọi comment "đừng dùng cái này". Đưa ra `pkg/` chỉ khi chủ ý mở cho người ngoài.

## B. Lỗi & context

7. **Xử lý mọi lỗi, tại nơi có nhiều thông tin nhất.** `_ = err` là bug có chủ ý.
8. **Bọc lỗi: `fmt.Errorf("mô-tả-ngắn: %w", err)`.** Đọc xuôi phải thành một câu: `lưu user 42: connection reset`.
9. **So lỗi bằng `errors.Is` / `errors.As`, không bao giờ so chuỗi.** Go 1.26+: `errors.AsType[T]` khi đã biết kiểu — an toàn kiểu, nhanh hơn.
10. **`ctx` là tham số đầu tiên, không nằm trong struct.** Kể cả với method. Không tự chế kiểu Context riêng.
11. **Một chỗ log một lỗi.** Tầng dưới trả lên, tầng ngoài cùng log. Log hai tầng là nhân đôi cảnh báo.
12. **`panic` cho lỗi chương trình, không cho lỗi dữ liệu.** Hết file, nhập sai, DB 500 → đều là `return err`.

## C. Kiểu & API

13. **Nhận interface, trả struct.** Khai báo interface ở **nơi dùng**, 1–3 method.
14. **Không trả interface khi caller cần kiểu cụ thể.** Giấu implementation bằng `internal/`, không bằng interface.
15. **Kiểu có nghĩa thay vì primitive obsession.** `type UserID string`, `type Money int64` — compiler bắt lỗi mà test không bắt được.
16. **Tiền không bao giờ là `float64`.** Số nguyên ở đơn vị nhỏ nhất, vì floating point không biểu diễn chính xác 0,1.
17. **Zero value phải dùng được ngay.** `var b strings.Builder` chạy được, `var mu sync.Mutex` khoá được. Không thì cung cấp `NewXxx()`.
18. **Trả slice/map rỗng khi nghĩa là "không có gì"**; nhưng nhận nil ở đâu được thì nhận — `len(nil) == 0`, `range nil` không lặp.

## D. Đồng thời

19. **Mỗi goroutine có đường ra**, và người tạo ra nó biết điều đó. `go func(){ for{} }()` không ctx là bug.
20. **State chia sẻ → mutex. Việc truyền đi → channel.** Đừng dùng channel làm mutex, đừng dùng mutex làm hàng đợi.
21. **Bên gửi đóng channel, bên nhận không bao giờ.** Không có ngoại lệ; gần như mọi `panic: send on closed channel` đến từ đây.
22. **Giới hạn concurrency theo tải.** `errgroup` + `SetLimit(n)` hoặc worker pool cố định. Một request spawn 10k goroutine là một request tự làm sập mình.

## E. Phụ thuộc & kiểm chứng

23. **Ưu tiên stdlib.** Dependency phải mua được bằng chức năng. Độ sâu transitif là thứ bạn bảo trì suốt đời.
24. **Không tin nhận định hiệu năng chưa được đo trên code của mình.** Đo → sửa một chỗ → đo lại với `benchstat`. `sync.Pool` khi chưa có số liệu là mê tín.
25. **Xong = xanh:** `gofmt` → `go vet` → `golangci-lint run` → `go test ./...` → `govulncheck ./...`. Không có ngoại lệ "sửa tạm". AI cũng chạy đúng cổng này.

## Vì sao danh sách này dùng được cho cả người lẫn AI

AI phạm đúng lỗi của người mới, với tốc độ lớn hơn nhiều: sinh interface một-implementation,
đẻ package `utils`, bọc lỗi mất `%w`, spawn goroutine không đường ra, tuyên bố "nhanh hơn 30%"
chưa từng đo. Nên luật ở đây viết theo hướng **máy kiểm tra được** ở wherever có thể (lint +
`namingcheck`), phần còn lại dán nguyên văn vào `AGENTS.md` để nằm trong ngữ cảnh mỗi lần agent sửa code.

> Quy tắc không chạy được bằng máy thì chỉ là sở thích.
