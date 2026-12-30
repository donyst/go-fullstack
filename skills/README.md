# Bộ Agent Skills cho Go (`go-fullstack`)

8 skill chuẩn `SKILL.md` (YAML frontmatter + nội dung cô đọng, có thể kiểm tra bằng máy),
đồng bộ với 25 điều trong [`docs/00-luat-bat-di-bat-dich.md`](../docs/00-luat-bat-di-bat-dich.md),
[`rules/go-rules.md`](../rules/go-rules.md) và [`docs/FICTIONS-VA-SU-THAT.md`](../docs/FICTIONS-VA-SU-THAT.md).

## Danh sách 8 skill

| Tên skill | Khi nào kích hoạt | File |
| --- | --- | --- |
| `golang-idiomatic-style` | Tạo package mới, refactor struct/interface, chuẩn hoá tên, doc comment, zero value, tránh primitive obsession | [`golang-idiomatic-style/SKILL.md`](golang-idiomatic-style/SKILL.md) |
| `golang-error-handling` | Viết hàm trả lỗi, bọc `%w`, `errors.Is`/`As`/`AsType`, mapping lỗi HTTP, log một tầng, giới hạn `panic` | [`golang-error-handling/SKILL.md`](golang-error-handling/SKILL.md) |
| `golang-concurrency-safety` | Dùng goroutine, channel, mutex, `errgroup.SetLimit`, `wg.Go`, `context` cancellation, `-race`, `goroutineleak` | [`golang-concurrency-safety/SKILL.md`](golang-concurrency-safety/SKILL.md) |
| `golang-performance-review` | Benchmark `b.Loop()`, `benchstat`, pprof, escape analysis, prealloc, streaming I/O, `sync.Pool`, PGO, GC | [`golang-performance-review/SKILL.md`](golang-performance-review/SKILL.md) |
| `golang-testing-rigor` | Table-driven, `t.Parallel`, `httptest`, fake trong package test, fuzz, `testing/synctest`, coverage, `-race` | [`golang-testing-rigor/SKILL.md`](golang-testing-rigor/SKILL.md) |
| `golang-security-hardening` | Validate input, SQLi, secret, path traversal (`os.Root`), SSRF, HTTP timeout, TLS, `gosec`, `govulncheck`, PII | [`golang-security-hardening/SKILL.md`](golang-security-hardening/SKILL.md) |
| `golang-project-bootstrap` | Dựng module mới (`cmd`/`internal`/`migrations`), `tool` directive, `.golangci.yml` v2, CI, Dockerfile distroless | [`golang-project-bootstrap/SKILL.md`](golang-project-bootstrap/SKILL.md) |
| `golang-ai-code-review` | Tự review diff/PR Go theo 8 mục trong `rules/go-rules.md`, từ chối tối ưu chưa đo, báo trung thực cổng test | [`golang-ai-code-review/SKILL.md`](golang-ai-code-review/SKILL.md) |

## Cách cài đặt cho từng agent

Copy (hoặc symlink) các thư mục `skills/golang-*` vào thư mục skill tương ứng của agent.

| Agent | Đường dẫn toàn cục / dự án |
| --- | --- |
| Claude Code | `~/.claude/skills/` (hoặc `.claude/skills/` trong repo) |
| Cursor | `~/.cursor/skills/` (hoặc `.cursor/skills/` trong repo) |
| Codex | `~/.agents/skills/` hoặc `.agents/skills/` (cấp repo) |
| Gemini CLI | Extension/skill dir theo hướng dẫn Gemini CLI (xem cài repo ngoài bên dưới) |
| Antigravity | `.agents/skills/` (cấp repo) hoặc thư mục skill toàn cục của Antigravity |

Ví dụ trên **Linux / macOS**:

```bash
# Cài toàn bộ 8 skill cho Claude Code
mkdir -p ~/.claude/skills && cp -r skills/golang-* ~/.claude/skills/

# Cài cho Cursor
mkdir -p ~/.cursor/skills && cp -r skills/golang-* ~/.cursor/skills/

# Cài cấp dự án cho Antigravity / Codex
mkdir -p .agents/skills && cp -r skills/golang-* .agents/skills/
```

Ví dụ trên **Windows (PowerShell)**:

```powershell
# Claude Code (đổi đích thành $HOME\.cursor\skills hoặc .agents\skills tuỳ agent)
$dest = "$HOME\.claude\skills"
New-Item -ItemType Directory -Force -Path $dest | Out-Null
Copy-Item -Recurse -Force "skills\golang-*" $dest
```

## Chỉ bật một phần skill

Không cần nạp cả 8 skill nếu repo chỉ cần vài quy tắc — copy đúng thư mục muốn dùng để giữ context gọn:

```bash
# Ví dụ chỉ bật style, error và review
mkdir -p ~/.claude/skills
cp -r skills/golang-idiomatic-style skills/golang-error-handling skills/golang-ai-code-review ~/.claude/skills/
```

Mỗi skill độc lập và tự đủ thông tin; bỏ bớt một thư mục không làm gãy các skill còn lại.
Với CLI `skills` (`npx skills add`), truyền `--skill <tên>` để cài lẻ.

## Bộ skill Go công khai nên cài thêm

Bộ Go công khai đầy đủ và đang hoạt động mạnh nhất đã kiểm chứng (30/12/2026):
**`samber/cc-skills-golang`** — **47 skill**, **4.222 sao** trên GitHub (push gần nhất 2026-12-01).

Câu lệnh cài nguyên văn từ README của repo:

```bash
npx skills add https://github.com/samber/cc-skills-golang --all
npx skills add https://github.com/samber/cc-skills-golang --skill golang-performance
# Claude Code
/plugin marketplace add samber/cc
/plugin install cc-skills-golang@samber
# Gemini CLI
gemini extensions install https://github.com/samber/cc-skills-golang
# Cursor / Copilot / OpenCode: git clone vào ~/.cursor/skills, ~/.copilot/skills, ~/.agents/skills
```

### 12 skill đáng bật trước (từ 47 skill của `samber/cc-skills-golang`)

| Nhóm | Skill đề xuất |
| --- | --- |
| Phong cách & đặt tên | `golang-code-style`, `golang-naming`, `golang-project-layout`, `golang-modernize` |
| Lỗi & đồng thời | `golang-error-handling`, `golang-concurrency`, `golang-context` |
| Kiểm thử & bảo mật | `golang-testing`, `golang-security`, `golang-lint` |
| Hiệu năng | `golang-performance`, `golang-benchmark` |

> **Cảnh báo bảo mật:** hãy **ĐỌC NỘI DUNG từng file `SKILL.md` trước khi cài** (cả của repo này lẫn nguồn cộng đồng). Skill là chỉ dẫn mà agent sẽ làm theo — một skill lạ có thể chèn lệnh shell nguy hiểm, ép thêm dependency không mong muốn, hoặc làm lệch quy ước của dự án.

## Lưu ý công cụ trên máy soạn

Theo [`docs/FICTIONS-VA-SU-THAT.md`](../docs/FICTIONS-VA-SU-THAT.md), môi trường soạn (`go1.26.4 windows/amd64`) hiện đã có `gopls`, `sqlc`, `dlv`; chưa cài `golangci-lint`, `govulncheck`, `air`, `goose`, `staticcheck`, `gofumpt`. Khi agent chạy cổng kiểm tra và thiếu tool nào, phải nêu rõ bước chưa chạy thay vì bỏ qua âm thầm.
