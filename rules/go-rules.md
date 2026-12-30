# Go — luật cho AI coding agent

Bản này để dán nguyên văn vào `AGENTS.md` / `CLAUDE.md` / `.cursor/rules` của dự án Go.
Viết ở dạng mệnh lệnh, không giải thích dài — giải thích nằm ở
[`docs/00-luat-bat-di-bat-dich.md`](../docs/00-luat-bat-di-bat-dich.md).

## Phiên bản nền

- Go **1.27** (bản stable mới nhất: 1.27.5, 2026-12-08). Ưu tiên stdlib trước khi đề xuất dependency.
- KHÔNG nâng `go` trong go.mod nếu chưa được yêu cầu. KHÔNG đổi version tool đã ghim.
- Khi dùng tính năng mới hơn bản ghi trong go.mod: nói rõ và xin nâng.

## Bắt buộc trước khi báo "xong"

```bash
gofmt -l .                 # phải ra kết quả rỗng
go vet ./...               # phải sạch
golangci-lint run          # phải sạch
go build ./...             # phải chạy
go test ./...              # phải pass; thêm -race nếu môi trường cho phép
govulncheck ./...          # phải sạch
```

Nếu một bước không chạy được (thiếu tool, thiếu CGO trên Windows), **nói rõ bước nào chưa chạy**
và vì sao. CẤM báo "tests pass" khi chưa chạy. CẤM sửa test để test pass mà không giải thích.

## Cấu trúc & đặt tên

- Code không phải API công khai → `internal/`. `cmd/<binary>/main.go` chỉ đọc config + wire dependency.
- Tên package: chữ thường liền mạch, khớp tên thư mục cha, là danh từ miền nghiệp vụ.
  CẤM: `utils`, `common`, `helpers`, `misc`, `shared`, `base`, `util`, `model`.
- Một thư mục một package. File test kết thúc `_test.go`, tên file Go chữ thường + gạch dưới.
- Bắt đầu phẳng. Chỉ tách package khi có ranh giới thật, không dựng cây thư mục trước khi cần.
- Symbol export phải có doc comment bắt đầu bằng chính tên nó. Không giải thích trong implementation.

## Lỗi

- Không bỏ lỗi: `if err != nil { return fmt.Errorf("<ngữ cảnh ngắn>: %w", err) }`.
- CẤM `errors.Is(err, ...)` bằng so sánh chuỗi; CẤM `strings.Contains(err.Error(), ...)`.
- CẤM `panic` cho lỗi dữ liệu / I/O / nghiệp vụ. `panic` chỉ cho trạng thái không thể tiếp tục.
- Chỉ log MỘT lần ở tầng ngoài cùng. Tầng dưới trả lỗi lên.
- Go 1.26+: dùng `errors.AsType[T](err)` thay `errors.As` khi kiểu đã biết.

## Context & I/O

- `ctx context.Context` là tham số đầu tiên, tên `ctx`, không nhét vào struct.
- Mọi HTTP client/server có timeout tường minh. `http.DefaultClient` bị cấm vì không timeout.
- Mọi query DB nhận ctx. Mọi gọi ra ngoài hệ thống nhận deadline qua ctx.

## Interface & kiểu

- Khai báo interface ở **nơi dùng**, 1–3 method. CẤM interface có đúng một implementation không nằm ở ranh giới.
- Nhận interface, trả struct. CẤM trả `interface{}`/`any` khi kiểu cụ thể đã biết.
- Tiền: `int64` ở đơn vị nhỏ nhất (cent/xu). CẤM `float32`/`float64` cho tiền.
- Bọc id và giá trị có nghĩa thành kiểu riêng (`type UserID string`, `type Money int64`).
- Zero value của struct phải dùng được ngay; nếu không thì có `NewXxx()`.

## Concurrency

- Mỗi goroutine phải có đường thoát (`ctx.Done()` hoặc channel đóng) và người tạo ra nó biết điều đó.
- CẤM spawn goroutine theo số lượng input mà không giới hạn; dùng `errgroup` + `SetLimit`.
- Bên gửi đóng channel. CẤM đóng ở bên nhận.
- State chia sẻ → `sync.Mutex`/`RWMutex`. Việc truyền đi → channel. Không trộn hai mục đích.
- CẤM `time.Sleep` thay cho synchronization. Dùng ctx, channel, hoặc `testing/synctest` trong test.
- Go 1.25+: `wg.Go(func(){...})` thay cho `wg.Add(1); go func(){ defer wg.Done(); ... }()`.

## Test

- Test table-driven, `t.Parallel()` cho test độc lập. Không dùng testify khi chưa có trong project.
- assertion: `t.Errorf` khi còn chạy tiếp được, `t.Fatalf` khi không.
- Fake khai báo trong package test; không tạo package mock riêng nếu tránh được.
- Code parse input từ bên ngoài → kèm fuzz target.
- Sửa bug → thêm test tái hiện trước, rồi mới sửa.
- Tối ưu hiệu năng → kèm benchmark `-count=10` + `benchstat` trước/sau. CẤM tuyên bố "nhanh hơn X%" khi chưa đo.

## Dependency

- Thêm module mới phải được nêu lý do và xin trước (trừ khi user đã đồng ý).
- Ưu tiên: stdlib → tool đã có trong project → lib nhỏ có kiểm soát.
- Không import `pkg/errors`, không dùng `interface{}` escape hatch cho lỗi.
- Không tự upgrade dependency khi đang sửa logic. Ghim tool trong go.mod bằng `tool` directive (Go 1.24+).

## Code sinh tự động

- CẤM sửa tay file sinh tự động: `*.pb.go`, `*_gen.go`, `sqlc.gen.go`, `wire_gen.go`, mocks.
- Muốn đổi output → sửa nguồn (`.proto`, `.sql`, provider set) và chạy lại generator.

## Phong cách trả lời của agent

- Nói thẳng khi yêu cầu gây ra thiết kế xấu, rồi vẫn làm nếu user khẳng định.
- Không mô tả lại code vừa dán. Không cảm thán. Không xin lỗi lặp lại.
- Khi đoán ý: nêu giả định trong MỘT dòng rồi tiếp tục, đừng hỏi lại điều đã suy ra được.
- Diff tối thiểu: không rename, không reformat file ngoài phạm vi, không đổi comment không liên quan.

## Khi được yêu cầu review code Go

Tìm theo thứ tự, mỗi lỗi chỉ báo một lần kèm vị trí:

1. Lỗi bị nuốt / mất `%w` / log trùng tầng.
2. Goroutine không đường thoát, channel đóng sai phía, spawn không giới hạn.
3. Thiếu ctx hoặc I/O không timeout.
4. Interface thừa, package `utils`, ranh giới lệch (nghiệp vụ nằm trong handler).
5. Panic thay error, so sánh error bằng chuỗi, float cho tiền.
6. Resource không đóng (`defer` thiếu: `resp.Body`, `rows`, `file`, `tx`).
7. Không có test cho nhánh lỗi; benchmark thiếu cho claim hiệu năng.
8. Allocation không cần thiết trên đường nóng (nhưng chỉ báo khi có cơ sở).
