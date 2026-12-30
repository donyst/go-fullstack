# 10 · Checklist một trang

In ra dán cạnh màn hình, hoặc dán vào PR template. AI agent phải trả lời từng dòng.

## Trước khi bấm "xong"

```bash
gofmt -l .            # phải rỗng
go vet ./...          # phải sạch
golangci-lint run     # 0 issues
go test ./...         # pass
go run ./checks/namingcheck ./<module>   # namingcheck: OK
go build ./...        # chạy
```

Thêm nếu CI Linux: `go test -race ./...`. Thêm khi đụng dependency/toolchain: `govulncheck ./...`.

## Lỗi & tài nguyên

- [ ] Không có `err` nào bị bỏ (`_ =` hoặc ignore im lặng).
- [ ] Mọi lỗi trả lên được bọc `fmt.Errorf("ngữ cảnh: %w", err)`.
- [ ] So lỗi bằng `errors.Is` / `errors.As` / `errors.AsType` — không so chuỗi.
- [ ] Mỗi lỗi chỉ log **một** lần.
- [ ] `defer` đóng: `resp.Body` (kèm drain), `rows`, `tx`, `file`. Không `defer` trong loop dài.
- [ ] Không `panic` cho lỗi dữ liệu / I/O.

## Context & I/O

- [ ] `ctx` là tham số đầu tiên, không nằm trong struct.
- [ ] HTTP server có `ReadHeaderTimeout` + `ReadTimeout` + `WriteTimeout` + `IdleTimeout`.
- [ ] HTTP client có `Timeout`, tái sử dụng; không dùng `http.DefaultClient` ở hot path.
- [ ] Body giới hạn bằng `http.MaxBytesReader`.
- [ ] Mọi gọi ra ngoài hệ thống có deadline.

## Concurrency

- [ ] Mỗi goroutine có đường thoát; người tạo biết ai chờ nó.
- [ ] Có giới hạn số goroutine (`errgroup.SetLimit` hoặc worker pool).
- [ ] Bên gửi đóng channel. Không đóng hai phía.
- [ ] Map ghi từ nhiều goroutine có khoá.
- [ ] Không `time.Sleep` để đồng bộ.
- [ ] Test có `goleak`; CI có `-race`.

## Thiết kế

- [ ] Không có package `utils` / `common` / `helpers` / `model`.
- [ ] Không có interface một implementation nằm ngoài ranh giới package.
- [ ] Nghiệp vụ không nằm trong HTTP handler.
- [ ] Dependency đúng chiều: `core` không biết HTTP/DB/UI.
- [ ] Không import vòng (test dùng fake khai báo trong package test).

## Dữ liệu & bảo mật

- [ ] SQL dùng placeholder, không nối chuỗi.
- [ ] Không trả entity DB thẳng ra API (có DTO).
- [ ] Không secret trong log / response / repo. Password hash bằng bcrypt hoặc
  `golang.org/x/crypto/argon2`.
- [ ] So token bằng `subtle.ConstantTimeCompare`.
- [ ] Path từ người dùng bị giới hạn (`os.Root`, hoặc clean + `filepath.Equal`).
- [ ] Không `exec.Command("sh", "-c", input)`.

## Test

- [ ] Có test cho **nhánh lỗi**, không chỉ happy path.
- [ ] Bug được sửa có test tái hiện (đỏ trước, xanh sau).
- [ ] Không sleep chờ; dùng `synctest` / channel.
- [ ] Có fuzz target cho code parse input bên ngoài.
- [ ] Không sửa test cũ để test pass.

## Hiệu năng (chỉ khi được yêu cầu tối ưu)

- [ ] Có số trước: `-count=10 -benchmem` + `benchstat`.
- [ ] Chỉ sửa một chỗ giữa hai lần đo.
- [ ] Số sau dán vào PR/commit message.
- [ ] Không còn claim "nhanh hơn X%" nào thiếu số.

## AI agent: câu trả lời phải có

1. Output thật của các lệnh ở trên, dán nguyên văn — kể cả khi fail.
2. Danh sách file đã sửa + lý do từng file.
3. Những bước **không** chạy được + vì sao (thiếu tool, thiếu CGO, cần Docker…).
4. Claim nào bạn đoán chứ chưa kiểm chứng — khai ra, đừng để reviewer tìm thấy.
