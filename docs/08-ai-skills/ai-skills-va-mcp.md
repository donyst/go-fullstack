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

## 6. Đo xem agent có khá hơn thật không — phép thử A/B đã chạy

Không có số thì chỉ là cảm giác. Đã chạy một phép thử trên repo này, và kết quả **không** ủng hộ câu
quảng cáo "cắm skill vào là code giỏi hẳn lên". Nói thẳng ra thì tốt hơn.

### Cách làm

Cùng một model, cùng một task (module `newsletter`: validate email, gửi HTTP fan-out đồng thời,
client dùng lâu dài, có test + benchmark), hai điều kiện:

- **A** — viết từ kiến thức chung, bị cấm đọc repo này.
- **B** — đọc `rules/go-rules.md` + 5 skill trước khi viết.

Đo bằng đúng cổng của repo (cùng `.golangci.yml`), trên cùng một máy.

| Chỉ số | A (không luật) | B (có luật + skill) |
| --- | --- | --- |
| `gofmt -l .` | rỗng | rỗng |
| `go vet ./...` | exit 0 | exit 0 |
| `go test ./...` | ok | ok |
| `golangci-lint run` | **7 issues** | **0 issues** |
| `namingcheck` | OK | OK |
| dependency thêm vào go.mod | 0 (stdlib-only) | 0 (stdlib-only) |
| Dòng Go / số file | 1.449 / 5 | 1.306 / 4 |
| Hàm Test/Benchmark/Fuzz | 26 | 28 |

7 lỗi của A, nguyên văn từ output: 2 `gofumpt` (định dạng), 3 `intrange`
(`for i := 0; i < n` → `for i := range n`), 2 `staticcheck` QF1001 (De Morgan).
**Không có lỗi logic nào.**

### Ba kết luận, xếp theo mức dễ chịu tăng dần

1. **Cả 7 lỗi do `.golangci.yml` bắt, không phải do skill.** Thứ đó bất kỳ CI Go tử tế nào cũng có.
   Nói "skill làm code sạch hơn 7 lỗi" là ăn công của lint — lint làm việc đó mà chẳng cần AI đọc gì.
2. **Baseline cao hơn nhiều so với cách người ta hay kể về AI code Go.** A không đẻ package `utils`,
   không interface một-implementation, không `http.DefaultClient` thiếu timeout, không spawn goroutine
   vô hạn, tự chọn stdlib thay vì thêm module, tự viết fuzz target và barrier thay `time.Sleep`, và tự
   báo 4 bug mà test bắt được. Luật ở đây chủ yếu **chặn lối đi tắt**, không tạo thiết kế tốt từ số không.
3. **Chỗ luật thật sự đổi quyết định** (B tự liệt kê, kèm lý do kiểm chứng được):
   - **Bỏ `errgroup`**, dùng worker pool stdlib — vì luật ghi "thêm dependency phải xin trước" mà task
     này không có quyền xin. Luật đã chặn một dependency không cần thiết.
   - **Không dùng `mail.ParseAddress` trần** — skill bắt validate ở biên; đã đo thật là nó nhận
     **7/11** input rác (`a@b`, `a@[127.0.0.1]`, `a@-b.com`, `root@localhost`, `"a b"@c.com`,
     `a@b.c0m`, `Tris <tris@example.com>`) → phải tự viết validator ~60 dòng.
   - **Hai luật đâm nhau trên một dòng code**: unwrap `%w` (giữ chuỗi lỗi gốc) vs cấm log PII (email nằm
     trong chuỗi lỗi gốc). B chọn sentinel + in độ dài thay email, và viết test asserts cả error lẫn log
     không chứa email. Đây là tín hiệu đáng giá nhất của phép thử: **luật cần phần precedence, không
     phải cứ thêm nhiều luật là tốt hơn.**
   - `errors.AsType[*T]` (1.26+), `wg.Go` (1.25+), `b.Loop()`, `min()` — đến từ skill, nhưng cũng là
     thứ lint nhắc.

### Hạn chế — đọc trước khi trích dẫn mấy con số trên

- **n = 1 mỗi bên.** Một model, một task, một lần chạy. 7 vs 0 **không** nghĩa là "skill giảm 100% lỗi".
- **Thiếu điều kiện C = chỉ có lint, không skill.** Đây là lỗ hổng lớn nhất: nếu C ≈ B thì skill đang
  trùng với lint và không thêm gì.
- **Người soạn đã làm bẩn phép đo.** Khi chẩn đoán, tôi xoá một byte NUL trong `subscriber_test.go` của B
  — byte đó là seed fuzz control-char có chủ ý (Go source không cho phép NUL thô nên file từng không
  compile được); xoá đi biến seed `"\x00"` thành `""`. Số liệu B ở trên là **sau** khi sửa. Tôi cũng copy
  `.golangci.yml` vào B giữa chừng (có chủ ý để hai bên cùng bị đo bằng một cổng, nhưng vẫn là can thiệp).
  Không có cách nào loại trừ việc B được hưởng lợi từ lúc tôi đọc code B để chẩn đoán.

### Cách đo cho đáng tin hơn

1. ≥5 task, mỗi điều kiện ≥3 lần chạy, báo median + khoảng dao động — đừng báo một con số.
2. Thêm **C = lint config, không skill** để tách tác dụng của hai thứ.
3. Đo cái lint **không** bắt được: số vòng hội thoại để CI xanh, lỗi logic reviewer tìm ra, dependency
   thừa, vi phạm kiến trúc không tool nào báo.
4. Ghi rõ model + version tại thời điểm đo; model đổi thì số cũ vô nghĩa.
5. Áp đúng tinh thần docs/03: `-count` cao và so phân phối, không so hai lần chạy tay.

### Bài học cho repo này

Đừng bán bộ luật này như "AI viết Go giỏi hơn". Bán nó như thứ nó thật sự là: **một cổng máy chạy được
khiến code xấu không lọt qua nổi, kèm lý do cho từng quy tắc.** A chứng minh model vốn viết Go không tệ;
giá trị nằm ở chỗ người review không phải ngồi bắt từng `for i := 0; i < n` nữa.

## Nguồn đã đối chiếu

- `samber/cc-skills-golang`: GitHub API + README raw (lệnh cài copy nguyên văn), 47 skill đọc từ `contents/skills`
- gopls MCP: `docs/sources/gopls-mcp.txt` (tải từ go.dev)
- Release history các tool: `docs/sources/`, GitHub `releases/latest`
- Máy soạn: `%USERPROFILE%\go\bin` đã có `gopls`, `sqlc`, `dlv`
