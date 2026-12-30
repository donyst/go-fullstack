# 08 · AI skills & MCP — làm cho agent viết Go như senior

Phần lớn "AI code Go tệ" không phải do model, mà do agent không biết chuẩn của **bạn** và
không có cách nhìn vào code thật. Hai việc đó giải quyết được bằng: (1) luật dán vào
context, (2) skill nạp theo nhu cầu, (3) gopls MCP để agent tra cứu đúng code của bạn.

## Kiến trúc: ba lớp, không lớp nào thay lớp nào

```mermaid
flowchart TD
  A["AGENTS.md / CLAUDE.md<br/>luât luôn nằm trong context"] --> B
  B["Skill<br/>chuan cho tung loai viec, nap khi duoc trigger"] --> C
  C["gopls MCP<br/> dinh nghia, reference, loi bien dich thuc te"]
```

- **Luật** ngắn, luôn có mặt, không trade-off được → sai là CI đỏ.
- **Skill** dài, nạp theo request → không tốn context khi không dùng.
- **MCP** là dữ liệu thật về dự án → agent khỏi đoán tên hàm hay ký hiệu.

## 1. Luật: dán vào `AGENTS.md`

Bản đầy đủ: [`rules/go-rules.md`](../../rules/go-rules.md). Bản 6 dòng tối thiểu nếu project
đã có luật khác:

```text
- Go 1.27. Ưu tiên stdlib; hỏi trước khi thêm dependency.
- Sửa xong phải chạy: gofmt -l ., go vet ./..., golangci-lint run, go test ./...
- Không bỏ qua error. Mọi I/O nhận ctx và có timeout.
- Mọi goroutine phải có đường thoát. Bên gửi đóng channel.
- Claim hiệu năng phải kèm benchstat trước/sau, không có thì bỏ claim.
- Không sửa file sinh tự động (*.pb.go, sqlc.gen.go, wire_gen.go, mocks).
```

Copy nhanh:

```powershell
Copy-Item ..\rules\go-rules.md .\AGENTS.md
New-Item -ItemType HardLink -Path .\CLAUDE.md -Target .\AGENTS.md -ErrorAction SilentlyContinue
```

(Các agent lớn đều đọc `AGENTS.md`; Claude Code đọc `CLAUDE.md`. Hard link giữ một nguồn duy nhất.)

## 2. Skill công khai nên cài: `samber/cc-skills-golang`

Kiểm chứng 30/12/2026 qua GitHub API: **4.222 sao**, push gần nhất 2026-12-01, **47 skill**.
README ghi rõ "built for Claude Code, Codex, Gemini, Copilot, Antigravity, Cursor".

```bash
# Mọi agent theo chuẩn Agent Skills (skills.sh)
npx skills add https://github.com/samber/cc-skills-golang --all
# hoặc từng cái
npx skills add https://github.com/samber/cc-skills-golang --skill golang-performance

# Claude Code
/plugin marketplace add samber/cc
/plugin install cc-skills-golang@samber

# Gemini CLI
gemini extensions install https://github.com/samber/cc-skills-golang

# Cursor / Copilot / OpenCode / Antigravity: clone vào thư mục skill của nó
git clone https://github.com/samber/cc-skills-golang.git ~/.cursor/skills/cc-skills-golang
git clone https://github.com/samber/cc-skills-golang.git ~/.agents/skills/cc-skills-golang
```

**Đừng bật cả 47.** Mỗi skill chiếm context khi được trigger, và vài skill gắn với lib riêng
của tác giả (`golang-samber-lo`, `-hot`, `-mo`, `-ro`, `-do`, `-oops`, `-slog`) chỉ có ích nếu
bạn thật sự dùng các lib đó. Mười hai cái đáng bật trước:

```
golang-code-style  golang-naming  golang-project-layout  golang-error-handling
golang-concurrency  golang-context  golang-testing  golang-benchmark
golang-performance  golang-security  golang-lint  golang-modernize
```

Còn lại (`golang-database`, `golang-grpc`, `golang-graphql`, `golang-observability`,
`golang-cli`, `golang-continuous-integration`, `golang-dependency-management`, …) bật theo
feature đang làm.

> [!WARNING]
> Skill là **chỉ dẫn mà agent sẽ làm theo**, có thể kèm script. Đọc `SKILL.md` trước khi bật,
> như đọc code của một PR. Một skill vô tình chứa "luôn chạy lệnh X" sẽ chạy lệnh đó trên
> mọi repo bạn mở.

## 3. Skill của repo này

Tám skill viết theo luật ở `docs/00`, không phụ thuộc lib riêng của ai:

| Skill | Khi nào agent nên tự kích hoạt |
| --- | --- |
| `golang-idiomatic-style` | viết/refactor code Go bất kỳ |
| `golang-error-handling` | chạm vào `err`, panic, error mapping |
| `golang-concurrency-safety` | goroutine, channel, sync, context |
| `golang-performance-review` | được yêu cầu "nhanh hơn / giảm RAM" |
| `golang-testing-rigor` | viết test, fuzz, benchmark |
| `golang-security-hardening` | input, auth, SQL, HTTP, secrets |
| `golang-project-bootstrap` | dựng module/dự án mới |
| `golang-ai-code-review` | được yêu cầu review diff Go |

Xem [`skills/README.md`](../../skills/README.md).

## 4. gopls MCP — cho agent nhìn thấy code thật

Gopls có MCP server **thử nghiệm** (hai chế độ attached / detached). Agent dùng được:
định nghĩa, tham chiếu, symbol, diagnostic — tức là bớt đoán.

```bash
claude mcp add gopls -- gopls mcp
```

Agent khác (JSON config):

```json
{
  "mcpServers": {
    "gopls": { "command": "gopls", "args": ["mcp"] }
  }
}
```

Nguồn: <https://go.dev/gopls/features/mcp>. Tính năng đang tiến triển — kiểm tra
`gopls mcp -h` trên bản bạn cài trước khi tin hướng dẫn trên mạng.

## 5. Gate bằng máy, không bằng lời nhắn

Prompt "viết code sạch" không đủ. Ba thứ chạy được:

```bash
golangci-lint run                 # + config trong template/.golangci.yml
go run ../checks/namingcheck .    # luật đặt tên/cấu trúc của chính repo này
go test -race ./...
```

`namingcheck` bắt đúng các lỗi AI hay đẻ: package `utils`, tên package không khớp thư mục,
symbol export không doc, một thư mục hai package. Nó exit code 1 → CI đỏ → không cần ai nhớ.

## 6. Đo xem agent có khá hơn thật không

Không có số thì chỉ là cảm giác. Cách rẻ nhất:

1. Chọn 5 task thật (thêm endpoint, sửa bug, refactor package).
2. Chạy cùng một model: lần 1 không skill/luật, lần 2 có.
3. Ghi: số vòng sửa để CI xanh, số vi phạm lint, số lỗi logic bị reviewer bắt.

Nếu lần 2 không tốt hơn rõ rệt, problem nằm ở luật bạn viết (mơ hồ, mâu thuẫn), không phải ở agent.

## Nguồn đã đối chiếu

- `samber/cc-skills-golang`: GitHub API + README raw (lệnh cài copy nguyên văn), 47 skill đọc từ `contents/skills`
- gopls MCP: `docs/sources/gopls-mcp.txt` (tải từ go.dev)
- Release history các tool: `docs/sources/`, GitHub `releases/latest`
- Máy soạn: `%USERPROFILE%\go\bin` đã có `gopls`, `sqlc`, `dlv`
