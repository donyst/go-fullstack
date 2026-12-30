# Contributing

Repo này là **bộ luật**, không phải danh sách link. Tiêu chuẩn vì thế khác repo tài liệu thường.

## Muốn sửa luật (`docs/00`, `rules/`)

Phải có ít nhất một trong ba:

1. **Nguồn chính thống**: release notes go.dev, Effective Go, proposal, pkg.go.dev — thêm file tải về
   vào `docs/sources/`, trích dòng cụ thể.
2. **Bằng chứng chạy thật**: output lệnh trên máy bạn (benchmark, `go fix -diff`, `govulncheck`…).
   Dán nguyên văn kèm Go version + OS + CPU.
3. **Lý do thiết kế** rõ ràng cho quy tắc mềm (vd. "interface một implementation là chữ ký thừa, vì…")
   — và không mâu thuẫn điều đang có. Nếu mâu thuẫn, nói rõ đang thay điều nào và vì sao tốt hơn.

PR thêm luật mà chỉ có "theo best practice" hoặc "AI bảo thế" sẽ bị đóng.

## Muốn thêm tài liệu mới

- Một chủ đề một file, đặt trong thư mục đánh số sẵn (`01-nen-tang` … `10-checklist`).
- Mở đầu bằng **vấn đề**, không bằng lịch sử ngôn ngữ.
- Mỗi claim phải kiểm chứng được; cái chưa chắc ghi `(chưa kiểm chứng)`. Cách viết này đã cứu repo
  khỏi vài sai lệch thật — xem `docs/FICTIONS-VA-SU-THAT.md`.
- Ví dụ code phải compile được; nếu chưa chạy thì nói rõ là chưa chạy.
- Cập nhật `docs/MUC-LUC.md` và bảng trong `README.md`.

## Muốn sửa `template/`

Chạy đủ cổng trước khi mở PR:

```bash
cd template
gofmt -l . ; go vet ./... ; golangci-lint run ; go test ./...
cd ../checks && go run ./namingcheck ../template
```

Template phải giữ tính "đọc xong trong 10 phút": không thêm framework, không thêm dependency khi
stdlib làm được, không thêm tầng abstraction "để mở rộng sau".

## Muốn thêm skill AI

- Đúng format Agent Skills: frontmatter `name` + `description`; description nói **khi nào kích hoạt**,
  viết ngôi thứ ba.
- 60–160 dòng, dense. Đủ bốn mục: luật bắt buộc / ví dụ đúng-sai / lỗi AI thường gặp / lệnh kiểm tra.
- Không nhúng script tự chạy. Skill là chỉ dẫn, không phải thực thi.
- Đọc kỹ nội dung skill bạn đề xuất từ repo khác trước khi khuyên cài: đó là chỉ dẫn agent sẽ làm theo.

## Về số liệu

Số liệu cũ hơn ~3 tháng nên kiểm tra lại: chạy `scripts/fetch-sources.ps1` rồi diff `docs/sources/`.
Version (Go, golangci-lint, Wails, GitHub Actions) đổi liên tục — tài liệu không ghi ngày kiểm chứng
là tài liệu đang nói dối dần theo thời gian.

## Ba câu hỏi trước khi mở PR

1. Người đọc áp dụng được ngay, hay chỉ "hiểu thêm"?
2. Nếu AI đọc dòng này, hành vi của nó có khác đi không?
3. Có gì trong PR tôi chỉ đoán chứ chưa kiểm chứng? Khai ra ở mô tả PR.
