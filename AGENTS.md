# Quy tắc Go — bản machine-readable của repo này

> File này là thứ AI coding agent đọc đầu tiên. Giữ ngắn, mệnh lệnh, không giải thích dài.
> Bản đầy đủ + lý do: [`docs/00-luat-bat-di-bat-dich.md`](docs/00-luat-bat-di-bat-dich.md).
> Bản dành cho agent dự án Go khác: [`rules/go-rules.md`](rules/go-rules.md).

## Project

Repo này là **cẩm nang + bộ luật + template + AI skill cho Go fullstack**, không phải một app.
Khi sửa repo này: tài liệu tiếng Việt, comment code tiếng Việt, không bịa số liệu.

## Sự thật

Mọi version, số liệu, tên tool phải khớp [`docs/FICTIONS-VA-SU-THAT.md`](docs/FICTIONS-VA-SU-THAT.md).
Đó là nguồn đã kiểm chứng (go.dev release notes + GitHub API, 30/12/2026).
Muốn thêm claim mới → tải nguồn về `docs/sources/`, đối chiếu, ghi vào FICTIONS **rồi mới** dùng.
Không kiểm chứng được → ghi `(chưa kiểm chứng)` hoặc bỏ. CẤM đoán.

## Cấu trúc

```text
docs/       cẩm nang theo chủ đề (00..10) + nguon-goc/ (PDF/md gốc) + sources/ (nguồn đã tải)
rules/      luật dán vào AGENTS.md của dự án Go khác
skills/     Agent Skills chuẩn SKILL.md cho AI
template/   module Go mẫu chạy được: cmd/api + internal/{core,store,httpapi}
            gồm sqlc + pgx + migrations (store.Postgres) và in-memory (store.Memory)
checks/     namingcheck — luật đặt tên chạy bằng code (module Go riêng)
scripts/    fetch-sources, new-project, check
```

## Lệnh

```bash
cd template && go vet ./... && golangci-lint run && go test ./...   # cổng chất lượng
cd checks && go run ./namingcheck ../template                       # luật cấu trúc
powershell -File scripts/fetch-sources.ps1                          # nạp lại nguồn để verify claim
```

## Luật khi viết code Go trong repo này (áp dụng cho cả template)

1. Go theo `go.mod` từng module (đang 1.26). Ưu tiên stdlib; thêm dependency phải xin trước.
2. Sửa xong phải chạy hết: `gofmt -l .` (rỗng) → `go vet ./...` → `golangci-lint run` →
   `go test ./...` → `go run ../checks/namingcheck .`. Bước nào chạy được một phần thì **nói rõ**,
   cấm báo "pass" khi chưa chạy.
3. Không bỏ lỗi. Bọc bằng `fmt.Errorf("ngữ cảnh: %w", err)`. So lỗi bằng `errors.Is`/`errors.As`.
4. Symbol export phải có doc comment bắt đầu bằng chính tên nó (`namingcheck` enforce).
5. Tên package: chữ thường, khớp thư mục, là danh từ miền. CẤM `utils`/`common`/`helpers`/
   `misc`/`shared`/`base`/`util`/`model`.
6. Interface khai báo ở nơi dùng, 1–3 method. Nhận interface, trả struct.
7. Mọi goroutine có đường thoát. Bên gửi đóng channel. Giới hạn concurrency bằng `errgroup.SetLimit`.
8. Claim hiệu năng phải kèm output `benchstat` trước/sau chạy trên máy này. Không có số thì bỏ claim.
9. Không sửa file sinh tự động. Không rename/reformat ngoài phạm vi yêu cầu.
10. Tài liệu: ngắn, cụ thể, ví dụ chạy được. Không mở đầu kiểu "Go là ngôn ngữ mạnh mẽ do Google phát triển".

## Hai điểm dễ nhầm, nhắc lại vì AI hay sai

- `golang-standards/project-layout` **không phải** chuẩn của Go team — chỉ là thoả thuận cộng đồng.
  Khuyến nghị chính thức: `cmd/`, `internal/`, một module nhiều binary.
- `internal/store` import `internal/core`, nên test của `core` **không** được import `internal/store`
  (import cycle). Dùng fake khai báo trong package test — xem `template/internal/core/user_test.go`.
- `go test -race` trên Windows cần CGO + MinGW-w64; không có thì để `-race` cho CI Linux và nói rõ.
