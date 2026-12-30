# go-fullstack

Cẩm nang + bộ luật + template + AI skill cho **Go fullstack**, viết để dùng làm `AGENTS.md`
bất di bất dịch cho cả người và AI coding agent. Mọi claim trong repo đã đối chiếu nguồn
chính thống ngày 30/12/2026.

Go 1.27.5 là bản stable mới nhất · golangci-lint v2.16.0 · Wails v3.2.0 · 47 skill Go của
`samber/cc-skills-golang` · template chạy thật, test pass, lint 0 issues.

## Bắt đầu 60 giây

```bash
git clone https://github.com/<you>/go-fullstack && cd go-fullstack

# 1. Xem template có thật sự chạy không
cd template && go vet ./... && go test ./... && golangci-lint run

# 2. Cắm luật vào dự án của bạn
Copy-Item rules\go-rules.md ..\myapp\AGENTS.md
```

Không có `golangci-lint`?

```bash
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
```

## Repo này có gì

| Đường dẫn | Là gì | Đọc khi |
| --- | --- | --- |
| [`docs/00-luat-bat-di-bat-dich.md`](docs/00-luat-bat-di-bat-dich.md) | 25 điều, mỗi điều có lý do | **đọc trước tiên** |
| [`rules/go-rules.md`](rules/go-rules.md) | bản mệnh lệnh, dán vào AGENTS.md / CLAUDE.md | dựng project mới |
| [`template/`](template/) | module Go mẫu: API + internal layered, test/fuzz/bench, Dockerfile, Makefile | copy làm điểm khởi đầu |
| [`checks/namingcheck/`](checks/namingcheck/) | **luật đặt tên chạy bằng code** — CI đỏ khi vi phạm | muốn luật không chỉ là khẩu hiệu |
| [`skills/`](skills/) | 8 Agent Skills chuẩn `SKILL.md` | cho AI agent của bạn |
| [`docs/FICTIONS-VA-SU-THAT.md`](docs/FICTIONS-VA-SU-THAT.md) | cái gì đã kiểm chứng, cái gì cần kiểm chứng lại, PDF gốc thiếu gì | trước khi tin bất kỳ số nào |
| [`docs/01-nen-tang/`](docs/01-nen-tang/) | nâng version, `go fix`, Windows/CGO | setup máy |
| [`docs/02-kien-truc/`](docs/02-kien-truc/) | cây thư mục, quy tắc đặt tên, ranh giới dependency | thiết kế project |
| [`docs/03-hieu-nang/`](docs/03-hieu-nang/) | benchmark, pprof, PGO, giảm allocation, GC | khi có số hoặc khi nghi ngờ |
| [`docs/04-concurrency/`](docs/04-concurrency/) | 6 pattern goroutine an toàn, leak | viết code đồng thời |
| [`docs/05-testing/`](docs/05-testing/) | table-driven, fake, fuzz, synctest, testcontainers | viết test |
| [`docs/06-bao-mat/`](docs/06-bao-mat/) | checklist go trước merge | feature có input/user |
| [`docs/07-cong-cu/`](docs/07-cong-cu/) | tool nào để làm gì · [thư viện theo nhóm](docs/07-cong-cu/thu-vien-theo-nhom.md) (sao/push thật) · [Wails desktop](docs/07-cong-cu/wails-desktop.md) | đủ tool, chọn lib |
| [`docs/08-ai-skills/`](docs/08-ai-skills/) | skill + gopls MCP + gate bằng máy | làm việc với AI |
| [`docs/09-kinh-nghiem/`](docs/09-kinh-nghiem/) | sự cố thật, anti-pattern, cách chặn bằng tool | trước khi publish |
| [`docs/nguon-goc/`](docs/nguon-goc/) | PDF + md gốc dùng làm điểm xuất phát | muốn xem nguồn |
| [`docs/sources/`](docs/sources/) | release notes / tool metadata đã tải về | tự verify claim |

## Cổng chất lượng — không phải lời khuyên

```bash
gofmt -l .            # rỗng
go vet ./...          # sạch
golangci-lint run     # 0 issues
go test ./...         # pass
go run ./checks/namingcheck ./template   # namingcheck: OK
govulncheck ./...     # xem ghi chú dưới
```

Năm lệnh đầu đã chạy và **xanh** trên máy soạn (go1.26.4, windows/amd64).
`govulncheck` cũng đã chạy: nó **báo 16 lỗ hổng thư viện chuẩn mà code thực sự gọi tới**, trace chỉ
thẳng `crypto/tls@go1.26.4` →fixed ở `go1.26.5`. Nghĩa là cổng này có răng, và máy dev nên nâng
toolchain (xem [`docs/FICTIONS-VA-SU-THAT.md`](docs/FICTIONS-VA-SU-THAT.md)).

Benchmark thật từ máy đó:

```text
BenchmarkServiceCreate-8    1895264    680.8 ns/op    421 B/op    1 allocs/op
BenchmarkServeHTTP-8         103524  11422.0 ns/op  15056 B/op   77 allocs/op
```

## AI agent dùng repo này thế nào

1. `AGENTS.md` / `CLAUDE.md` của dự án bạn = nội dung `rules/go-rules.md` (agent luôn thấy).
2. Skill nạp theo việc: `skills/golang-*`, hoặc cài `samber/cc-skills-golang` (47 skill, bật 12 cái trước).
3. `gopls mcp` để agent tra định nghĩa/tham chiếu đúng code của bạn, khỏi đoán.
4. CI chạy `checks/namingcheck` → agent không thể "khoe" code vi phạm luật mà không bị đỏ.

Chi tiết: [`docs/08-ai-skills/ai-skills-va-mcp.md`](docs/08-ai-skills/ai-skills-va-mcp.md).

## Public hay private

**Private** nếu repo chứa tên dự án nội bộ, script/mẹo mang dấu vết công việc riêng, hoặc
`docs/nguon-goc/` có tài liệu nhạy cảm. **Public** nếu muốn nó là thứ bạn tự hào và để cộng đồng
sửa hộ luật — phần lớn giá trị (docs, template, namingcheck, skills) không đụng bí mật nào.

Khuyến nghị: **public**, nhưng kiểm tra `docs/nguon-goc/` và `docs/sources/` trước khi push;
nếu có gì nhạy cảm thì giữ chúng ở repo private hoặc xoá khỏi commit đầu tiên.

## Đóng góp

Sửa luật phải kèm bằng chứng: nguồn trong `docs/sources/` hoặc output lệnh. Không bằng chứng
thì không vào `docs/00`. PR làm `template` đỏ vet/lint/test sẽ bị từ chối.

## License

MIT nếu muốn người khác dùng tự do. CC-BY-4.0 cho phần tài liệu nếu quan tâm ghi nguồn.
Xem [`LICENSE`](LICENSE).
