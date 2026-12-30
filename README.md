# go-fullstack

Luật, cẩm nang, template và skill cho **Go fullstack** — soạn để làm `AGENTS.md` dùng chung cho
cả người và AI coding agent.

Điểm khác biệt so với các style guide khác: **mỗi quy tắc ở đây hoặc có bằng chứng, hoặc bị máy kiểm
tra**. Không có mục nào kiểu "vì cộng đồng vẫn làm thế", và không có con số nào chưa truy được nguồn.

Tài liệu viết bằng tiếng Việt; code, tên lệnh và API giữ nguyên tiếng Anh.

| | |
| --- | --- |
| Nền tảng | Go **1.27.5** (stable, 2026-12-08) · language directive `go 1.26.0` (Go 1.27 tự chuẩn hoá dạng này) |
| Công cụ | golangci-lint v2.16.0 · sqlc v1.31.1 · pgx v5.11.0 · `x/text` v0.45.0 · goose · Wails v3.2.0 |
| Khối lượng | 28 tài liệu (~5.100 dòng) · template 936 dòng Go + 633 dòng test · 24 test/bench/fuzz · 8 Agent Skills |
| CI | xanh: gofmt · vet · lint · test -race · cover · govulncheck · namingcheck |

## Dùng ngay

```bash
git clone https://github.com/donyst/go-fullstack && cd go-fullstack

# 1. Kiểm tra template có chạy thật không
cd template && go vet ./... && golangci-lint run && go test ./...

# 2. Dựng dự án mới từ template (đổi module path + cắm luật)
cd .. && pwsh -File scripts/new-project.ps1 -Name myapp -Module github.com/me/myapp

# 3. Hoặc chỉ lấy bộ luật cho dự án đang có
pwsh -Command "Copy-Item rules/go-rules.md ../myapp/AGENTS.md"
```

Chưa có `golangci-lint`:

```bash
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
```

## Bốn phần

### [Bộ luật](docs/00-luat-bat-di-bat-dich.md)

25 điều, mỗi điều kèm lý do. [`rules/go-rules.md`](rules/go-rules.md) là bản mệnh lệnh rút gọn để dán
vào `AGENTS.md`/`CLAUDE.md`.

### [Cẩm nang](docs/MUC-LUC.md)

Mười nhóm — nền tảng & nâng version, kiến trúc & cây thư mục, hiệu năng, concurrency, testing, bảo mật,
công cụ & thư viện (kèm sao/trạng thái maintain đo thật), AI skills, kinh nghiệm thực chiến, checklist
một trang. Đọc theo việc đang làm, không cần đọc tuần tự.

### [Template](template/)

Module Go chạy được thật, không phải skeleton: HTTP API graceful shutdown, pprof tách cổng loopback,
`internal/core` chỉ import stdlib, **hai implementation cùng một interface** (in-memory và
pgx + sqlc), migration, table-driven test + fuzz + benchmark, DTO thay vì `map[string]any`, Dockerfile
distroless, Makefile.

```bash
go run ./cmd/api                        # không cần Postgres
go run ./cmd/api -dsn postgres://...    # cùng interface, đổi một dòng ở cmd/
```

### [checks/namingcheck](checks/namingcheck/)

Một chương trình Go thực thi luật cấu trúc: cấm package `utils`/`common`/`model`, tên package phải khớp
thư mục, symbol export phải có doc bắt đầu bằng chính tên, một thư mục một package. Exit khác 0 → CI đỏ.

> Luật không chạy được bằng máy thì chỉ là sở thích.

## Bằng chứng, kể cả chỗ người soạn đoán sai

[`docs/FICTIONS-VA-SU-THAT.md`](docs/FICTIONS-VA-SU-THAT.md) ghi lại **cách** từng claim được kiểm
chứng, và những chỗ chính người soạn đã sai rồi bị công cụ bác bỏ:

- **`toolchain` ≠ language version.** Thêm `toolchain go1.27.5` (giữ nguyên dòng `go`) làm
  `govulncheck` đi từ **16 CVE trong stdlib mà code thực sự gọi tới** xuống **0**, không đổi dòng
  nghiệp vụ nào. Nhưng ngay khi thêm pgx, cổng này **bắt lại 2 CVE mới** (`golang.org/x/text@v0.29.0`,
  pgx kéo transitively) — nâng toolchain không miễn nhiễm việc thêm dependency.
- **Quy tắc lint thật khác quy tắc hay lan truyền.** Không phải "golangci-lint ≥ v2.13 thì lint được
  Go 1.27", mà *binary linter phải được build bằng Go ≥ version module đích*. Cùng bản v2.16.0: build
  bằng go1.26.4 thì từ chối chạy, build bằng go1.27.5 thì `0 issues`.
- **`actions/setup-go` với `go-version-file` bỏ qua dòng `toolchain`** → CI cài Go cũ hơn dự kiến. Bug
  thật đã xảy ra trong chính workflow của repo này.
- **`crypto/argon2` không có trong stdlib** (kiểm chứng bằng `go doc`), dù nhiều tài liệu nói có.
- **`synctest.Run` không compile được trên Go 1.26** — API GA là `synctest.Test`/`synctest.Wait`.
- **Wails không có bản v3.3.1**; `wails3 version --sysinfo` là cờ không tồn tại.
- **`namingcheck` ban đầu bắt sửa code sinh tự động**, vi phạm điều 9 của chính repo. Đã sửa thành miễn
  file mang `// Code generated ... DO NOT EDIT.`, kèm control test chứng minh nó vẫn bắt file thường
  thiếu doc.
- **Một benchmark tự phá ở vòng lặp thứ hai**: sau khi thêm dedupe email, POST cùng payload trả 409 từ
  vòng 2 — chạy lọt với `-benchtime 1x` nhưng fail ở mặc định. Bài học đã viết thẳng vào template.

## Dùng cho AI coding agent

1. **Luật luôn trong context** — copy `rules/go-rules.md` thành `AGENTS.md`/`CLAUDE.md`.
2. **Skill nạp theo việc** — 8 skill theo chuẩn Agent Skills trong [`skills/`](skills/), hoặc bộ
   [`samber/cc-skills-golang`](https://github.com/samber/cc-skills-golang) (4.222 sao, 47 skill; nên
   bật 12 cái trước).
3. **Agent nhìn được code thật** — `gopls mcp` cho định nghĩa/tham chiếu/diagnostic thay vì đoán.
4. **Máy chặn, không phải lời nhắn** — CI chạy lint + `namingcheck`; vi phạm là đỏ, không cần reviewer
   nhớ danh sách.

Hướng dẫn cài theo từng agent và cách đo hiệu quả:
[`docs/08-ai-skills/ai-skills-va-mcp.md`](docs/08-ai-skills/ai-skills-va-mcp.md).

## Trạng thái kiểm chứng

| Đã chạy trên máy soạn | Chưa chạy — đừng tin nếu tôi nói nó ổn |
| --- | --- |
| `gofmt` · `go vet` · `go build` · `go test` · `golangci-lint` (`0 issues`) · `namingcheck` (OK) | integration test Postgres (máy không có Docker) |
| coverage: `core` 79.3% · `httpapi` 79.7% · `store` 56.6% · A/B mù đã chạy (docs/08 §6) | `wails3 build` / `wails3 mcp` (mới xem `--help`) |
| `govulncheck` 4 lần chạy: 16 CVE → 0 (toolchain) → 2 CVE (pgx kéo `x/text`) → 0 (nâng v0.45.0) | điều kiện C của phép A/B (chỉ lint, không skill) — lỗ hổng lớn nhất |
| `go test -race` (CI Linux) · benchmark `-count=6` | |
| `sqlc generate` · `wails3 init` ra scaffold thật · `new-project.ps1` chạy hết cổng | |

Benchmark đo trên toolchain go1.27.5, i7-1195G7, `-count=6`, máy nghỉ:

```text
ServiceCreate        708-794 ns/op          1 alloc/op
ServeHTTP (GET)     5648-7190 ns/op        21 allocs/op
ServeHTTPCreate     7290-7880 ns/op        33 allocs/op
ListUsers (50)     45679-47739 ns/op       67 allocs/op
```

Dao động trong một phiên ~15%, và **giữa hai phiên** tới 1.8× với cùng một code — chính là lý do
docs/03 bắt buộc `-count` cao cộng `benchstat` thay vì so hai lần chạy tay. Cột đáng tin nhất là
`allocs/op`: nó mới bắt được một `strings.Split` thừa trong validator email.

Số liệu **kiểm chứng ngày 30/12/2026**. Version đổi liên tục; xem [CONTRIBUTING.md](CONTRIBUTING.md)
về cách cập nhật `docs/sources/` và xác minh lại.

## Repo này dành cho ai

- Lập trình viên Go muốn bộ quy ước giải thích được *tại sao*, không chỉ *làm gì*.
- Đội dùng AI coding agent, muốn agent viết Go nhất quán mà không phải dạy lại từ đầu mỗi prompt.
- Người review code cần tiêu chí khách quan thay vì tranh cãi phong cách.

## Cấu trúc

```text
docs/        cẩm nang 00→10 + FICTIONS-VA-SU-THAT.md
             nguon-goc/  tài liệu gốc dùng làm điểm xuất phát
             sources/    release notes & metadata đã tải về để tự verify
rules/       go-rules.md — bản mệnh lệnh cho AGENTS.md
skills/      8 Agent Skills chuẩn SKILL.md
template/    module Go mẫu: cmd/api + internal/{core,store,httpapi} + sqlc + migrations
checks/      namingcheck — luật viết bằng Go (module riêng)
scripts/     new-project.ps1 · check.ps1 · fetch-sources.ps1
.github/     workflow CI
```

## License

MIT — xem [LICENSE](LICENSE). PR có bằng chứng được chào đón: [CONTRIBUTING.md](CONTRIBUTING.md).
