# Mục lục & lộ trình đọc

Repo này không để đọc từ đầu đến cuối. Chọn theo việc bạn đang làm.

## Đọc theo tình huống

| Bạn đang | Đọc | Lệnh chạy ngay |
| --- | --- | --- |
| Setup máy / nâng Go | [`01-nen-tang/nang-go-1.27.md`](01-nen-tang/nang-go-1.27.md), [`01-nen-tang/toi-thieu-hoa-go.md`](01-nen-tang/toi-thieu-hoa-go.md) | `go fix -diff ./...` |
| Bắt đầu project mới | [`00-luat`](00-luat-bat-di-bat-dich.md), [`02-kien-truc/cay-thu-muc-va-dat-ten.md`](02-kien-truc/cay-thu-muc-va-dat-ten.md), copy `template/` | `powershell -File scripts/new-project.ps1 -Name myapp -Module github.com/me/myapp` |
| Được giao thiết kế | [`02-kien-truc/ranh-gioi-va-dependency.md`](02-kien-truc/ranh-gioi-va-dependency.md) | — |
| API chậm, RAM tăng | [`03-hieu-nang/do-dac-truoc-sua.md`](03-hieu-nang/do-dac-truoc-sua.md) | `go test -run '^$' -bench . -benchmem -count=10 ./...` |
| GC / memory trong container | [`03-hieu-nang/giam-cap-phat-va-gc.md`](03-hieu-nang/giam-cap-phat-va-gc.md) | đặt `GOMEMLIMIT` |
| Viết code đồng thời | [`04-concurrency/mo-hinh-goroutine-an-toan.md`](04-concurrency/mo-hinh-goroutine-an-toan.md) | `go test -race ./...` |
| Viết test | [`05-testing/test-that-khoi-tu-dau.md`](05-testing/test-that-khoi-tu-dau.md) | `go test -cover ./...` |
| Sắp merge có input user | [`06-bao-mat/checklist-bao-mat.md`](06-bao-mat/checklist-bao-mat.md) | `govulncheck ./...` |
| Chọn thư viện / tool | [`07-cong-cu/danh-muc-tool.md`](07-cong-cu/danh-muc-tool.md), [`07-cong-cu/thu-vien-theo-nhom.md`](07-cong-cu/thu-vien-theo-nhom.md) | `go list -m all` |
| Cần app desktop | [`07-cong-cu/wails-desktop.md`](07-cong-cu/wails-desktop.md) | `wails3 doctor` |
| Làm việc với AI agent | [`08-ai-skills/ai-skills-va-mcp.md`](08-ai-skills/ai-skills-va-mcp.md) | copy `rules/go-rules.md` thành `AGENTS.md` |
| Học từ sai lầm người khác | [`09-kinh-nghiem/pitfalls-va-bai-hoc.md`](09-kinh-nghiem/pitfalls-va-bai-hoc.md) | — |
| Trước khi bấm merge | [`10-checklist/mot-trang.md`](10-checklist/mot-trang.md) | `powershell -File scripts/check.ps1 -Path .\template` |
| Review diff của AI | [`../skills/golang-ai-code-review/SKILL.md`](../skills/golang-ai-code-review/SKILL.md) | `golangci-lint run` |
| Muốn biết cái gì đúng/sai | [`FICTIONS-VA-SU-THAT.md`](FICTIONS-VA-SU-THAT.md) | — |
| Nghi ngờ một con số trong docs này | [`sources/`](sources/) | `powershell -File scripts/fetch-sources.ps1` |

## Thứ tự nếu muốn đọc hết

1. `00-luat-bat-di-bat-dich.md` — 25 điều, ~10 phút.
2. `template/` — chạy `go test ./...` rồi đọc 5 file Go. Đây là bộ luật ở dạng code.
3. `02-kien-truc/` — hai file, phần dễ gây tranh cãi nhất.
4. `03-hieu-nang/` + `04-concurrency/` — hai mảng AI và người mới sai nhiều nhất.
5. `05-testing/` + `06-bao-mat/` — cổng chất lượng.
6. `08-ai-skills/` + `skills/` — nếu mục tiêu là đội AI viết Go.

## Ba nguyên tắc của cả bộ docs

- **Không có claim không nguồn.** Mọi version/số liệu phải khớp `FICTIONS-VA-SU-THAT.md`,
  và file đó khớp `sources/` (go.dev + GitHub API, tải 30/12/2026).
- **Không có luật không chạy được.** Luật nào máy kiểm tra được đã nằm trong
  `.golangci.yml` hoặc `checks/namingcheck`. Luật nào không thì ghi rõ là phán đoán con người.
- **Không có tối ưu chưa đo.** Mọi con số hiệu năng kèm lệnh tái sản xuất.

## Việc còn thiếu

- Template đã có `sqlc` + pgx + migration (`internal/store/postgres.go`), nhưng **chưa có integration
  test chạy Postgres thật** — cần Docker, máy soạn không có nên chưa viết.
- Đã chạy `wails3 init` thật để thay code đoán mò bằng scaffold thật (`frontend/`, `Taskfile.yml`,
  `application.NewService`). Còn **chưa** chạy `wails3 build`/`wails3 mcp` — chưa có bằng chứng chạy được.
- Phép thử A/B mù (skill vs không skill) đã chạy, kết quả và **hạn chế** ở
  [`08-ai-skills/ai-skills-va-mcp.md`](08-ai-skills/ai-skills-va-mcp.md) — thiếu điều kiện C.
- Validator email đã viết lại sau khi đo: `net/mail` nhận **7/11** input rác, hành vi mới
  bị khoá bằng bảng test trong `template/internal/core/user_test.go`.
- Đã chạy `govulncheck` bốn lần: 16 CVE (toolchain cũ) → 0 (nâng toolchain) → **2 CVE khi thêm pgx**
  (`x/text@v0.29.0` transitively) → 0 (nâng `x/text` v0.45.0). Chuỗi đầy đủ ở
  [`FICTIONS-VA-SU-THAT.md`](FICTIONS-VA-SU-THAT.md).
- `docs/sources/` là snapshot ngày 30/12/2026 — chạy lại `scripts/fetch-sources.ps1` mỗi quý.
