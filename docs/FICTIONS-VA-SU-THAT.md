# Sự thật đã kiểm chứng (nền của mọi tài liệu trong repo này)

Mọi con số và nhận định dưới đây đã được đối chiếu trực tiếp với nguồn chính thống
tải về trong `docs/sources/` ngày 30/12/2026. **Không thêm con số nào khác** vào tài
liệu nếu chưa có ở đây; nếu phải nói điều chưa kiểm chứng thì ghi rõ `(chưa kiểm chứng)`.

## Phiên bản Go

| Mục | Giá trị | Nguồn |
| --- | --- | --- |
| Bản stable mới nhất | **go1.27.5**, phát hành 2026-12-08 | `go-dl-json.txt`, `go-release-history.txt` |
| Bản stable hỗ trợ song song | go1.26.12 | `go-dl-json.txt` |
| go1.27.0 | phát hành 2026-08-19 | `go-release-history.txt` |
| go1.26.0 | phát hành 2026-02-10 | `go-release-history.txt` |
| Vá bảo mật trong 1.27.5 | `encoding/json`, `encoding/json/v2`, `mime`, `mime/multipart`, `net/http`; kèm bug fix cgo, go command, compiler, runtime, `crypto/fips140`, `crypto/tls`, `net`, `net/http`, `time` | `go-release-history.txt` |
| Máy soạn đang cài | go1.26.4 windows/amd64 | `go version` |

## Tính năng — bản nào thực sự mang lại (đã grep release notes)

| Tính năng | Bản | Ghi chú |
| --- | --- | --- |
| `tool` directive trong go.mod | 1.24 | ghim version tool cho cả team |
| `b.Loop()` cho benchmark | 1.24 | đơn giản hơn `for i := 0; i < b.N; i++` |
| `os.Root` | 1.24 | giới hạn thao tác file trong một cây thư mục |
| Map kiểu Swiss Table | 1.24 | chỉ xuất hiện trong notes 1.24 |
| `testing/synctest` GA | 1.25 | 1.24 mới là GOEXPERIMENT; API cũ gỡ ở 1.26 |
| `WaitGroup.Go` | 1.25 | nằm ở package `sync`, **không phải** 1.26 |
| GOMAXPROCS tự theo giới hạn CPU của container | 1.25 | |
| Flight recorder | 1.25 | |
| `encoding/json/v2` thử nghiệm | 1.25 | bắt đầu dưới GOEXPERIMENT |
| Green Tea GC bật mặc định | 1.26 | "previously available as an experiment in Go 1.25" |
| `go fix` viết lại, thành nhà của "modernizers" | 1.26 | chạy trên cùng framework phân tích với `go vet` |
| `errors.AsType` | 1.26 | bản generic của `As`, an toàn kiểu và nhanh hơn |
| `new(expr)` | 1.26 | ví dụ `Age: new(yearsSince(born))` |
| `simd/archsimd` thử nghiệm | 1.26 | `GOEXPERIMENT=simd` |
| Generic methods (method tự khai báo type parameter) | 1.27 | **không** áp dụng cho method của interface |
| `encoding/json/v2` + `encoding/json/jsontext` chính thức | 1.27 | `encoding/json` (v1) giờ chạy trên lõi v2 |
| Package `uuid` trong stdlib | 1.27 | sinh và parse UUID |
| Package `simd` portable thử nghiệm | 1.27 | thêm arm64 Neon + wasm 128-bit |
| `goroutineleak` profile GA | 1.27 | 1.26 mới là experiment; GOEXPERIMENT `goroutineleakprofile` đã bị xoá ở 1.27 |
| ML-DSA (MLDSA44/65/87) trong TLS 1.3 | 1.27 | post-quantum signature |

## Con số hiệu năng được phép dùng

- Cấp phát nhỏ (**< 80 byte**) rẻ hơn **tới 30%** nhờ size-specialized malloc; cải thiện
  tổng thể dự kiến **~1%** với chương trình cấp phát nhiều; binary **to thêm ~60 KB**.
  Tắt bằng `GOEXPERIMENT=nosizespecializedmalloc` (opt-out dự kiến gỡ ở 1.28). Nguồn: `go1.27-notes.txt`.
- PGO: **~2–14%**, nhưng câu đó ghi "as of Go 1.22" trong `pgo.txt` — **số của 1.22, không phải 1.27**.
- `encoding/json` v1 trên lõi v2: marshal tương đương, **unmarshal nhanh hơn đáng kể**;
  chữ trong thông báo lỗi **có thể khác**; tắt bằng `GOEXPERIMENT=nojsonv2` (sẽ bị gỡ sau). Nguồn: `go1.27-notes.txt`.
- v2 mặc định chặt hơn v1: **từ chối UTF-8 không hợp lệ** trong chuỗi JSON, **từ chối key trùng** trong object.
- `gofmt` 1.27 có thể đổi nhẹ khoảng trắng so với bản cũ.

## Phiên bản công cụ (GitHub API, 30/12/2026)

| Tool | Bản mới | Ghi chú |
| --- | --- | --- |
| golangci-lint | **v2.16.0** (published 2026-12-09) | repo ~19,6k sao; **đã cài và chạy thật** trên máy này, `--version` → `2.16.0 built with go1.27.5` (sau khi cài lại dưới toolchain 1.27.5) |
| Wails | **v3.2.0** (published 2026-12-23) | repo ~37,5k sao |
| samber/cc-skills-golang | push 2026-12-01, 4.222 sao | 47 skill |
| benchstat | đã cài qua `golang.org/x/perf` | module pseudo-version `v0.0.0-20261209194708-331cfee220ce`, binary tại `%USERPROFILE%\go\bin\benchstat.exe` — **đã dùng thật** để sinh bảng A/B trong `docs/03-hieu-nang/` |

> **Lưu ý khi tra Wails:** chuỗi "v3.3.1" trong blog Wails là **version của linter `exhaustruct`**
> ở mục changelog, không phải version Wails. Bản Wails mới nhất kiểm chứng qua GitHub API:
> **v3.2.0**, `published_at` 2026-12-23T20:25Z (= 24/12 giờ VN — PDF ghi đúng ngày).
> "Wails v3.0.0 ra 26/10/2026" và "FluidUI đang thử nghiệm": **chưa kiểm chứng**.

## Đánh giá độ chính xác của PDF gốc (`docs/nguon-goc/`)

Đa số PDF **đúng**. Đã đối chiếu từng claim: Go 1.27.5 (08/12/2026) + bản chất vá bảo mật;
bảng tính năng 1.24/1.25/1.26/1.27 — trong đó `wg.Go()` nằm đúng ở **1.25**,
`errors.AsType`/`new(expr)`/Green Tea/`go fix` nằm đúng ở **1.26**; `golangci-lint` v2.16.0;
số liệu malloc < 80B (~30% / ~1% / +60KB); PGO 2–14% kèm ghi chú "tính đến Go 1.22";
`samber/cc-skills-golang` ~4,2k sao; các đường dẫn `go install` (air, gotestsum, gofumpt,
staticcheck, govulncheck, sqlc, goose, goreleaser) đều là module path thật — đã xác nhận lại bằng
`go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0` (exit 0, binary chạy được)
và `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0` (exit 0, `wails3 version` → v3.2.0).

**Những điểm nên bổ sung/chỉnh nhẹ cho PDF:**

1. Danh sách gói được vá ở 1.27.5 thiếu `mime/multipart` và `encoding/json/v2`.
2. "Cấp phát nhỏ rẻ hơn tới 30%" phải ghi rõ: chỉ cấp phát **< 80 byte**, và tổng thể ~1%.
3. `goroutineleak`: 1.26 mới là **experiment**, 1.27 mới **GA** (GOEXPERIMENT bị xoá ở 1.27).
4. `actions/checkout@v5` / `actions/setup-go@v6`: **cũ**. Bản mới nhất kiểm chứng 30/12/2026:
   `checkout@v7.0.1`, `setup-go@v7.1.0`, `golangci-lint-action@v10.0.0` — xem mục GitHub Actions bên dưới.
5. Wails v3.2.0 ngày 24/12 (giờ VN): **đúng** (`published_at` 23/12 UTC).

**Cảnh báo cho người soạn tài liệu sau (không phải lỗi PDF):**
- Chuỗi "v3.3.1" trên trang blog Wails là version của linter `exhaustruct` trong mục changelog,
  **không phải** Wails. Xác nhận bằng `go list -m -versions github.com/wailsapp/wails/v3`: bản ổn định
  mới nhất là v3.2.0, sau đó chỉ có `v3.3.0-nightly.*`.
- `wails3 version --sysinfo` **không tồn tại** ở v3.2.0 (đã chạy, báo flag không hợp lệ). Dùng
  `wails3 version` hoặc `wails3 doctor`.
- Chưa kiểm chứng được: ngày ra Wails v3.0.0 (PDF ghi 26/10/2026), trạng thái FluidUI.

## 47 skill của samber/cc-skills-golang (đọc từ contents/skills + README)

```
golang-benchmark  golang-cli  golang-code-style  golang-concurrency  golang-context
golang-continuous-integration  golang-data-structures  golang-database
golang-dependency-injection  golang-dependency-management  golang-design-patterns
golang-documentation  golang-error-handling  golang-google-wire  golang-gopls
golang-graphql  golang-grpc  golang-how-to  golang-lint  golang-modernize  golang-naming
golang-observability  golang-performance  golang-pkg-go-dev  golang-popular-libraries
golang-project-layout  golang-refactoring  golang-safety  golang-samber-do
golang-samber-hot  golang-samber-lo  golang-samber-mo  golang-samber-oops  golang-samber-ro
golang-samber-slog  golang-security  golang-spf13-cobra  golang-spf13-viper
golang-stay-updated  golang-stretchr-testify  golang-structs-interfaces  golang-swagger
golang-temporal  golang-testing  golang-troubleshooting  golang-uber-dig  golang-uber-fx
```

Câu lệnh cài **nguyên văn từ README** (đừng bịa thêm):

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

## Repo skill / AI khác (đã xác nhận 200 OK trên github.com)

| Repo | Sao | Ghi chú |
| --- | --- | --- |
| `samber/cc-skills-golang` | 4.222 | bộ Go đầy đủ nhất, còn hoạt động |
| `HoangNguyen0403/agent-skills-standard` | 605 | chuẩn Agent Skills theo ngôn ngữ/framework |
| `cxuu/golang-skills` | 209 | distilled from Google/Uber/Community style guides |
| `existential-birds/beagle` | 93 | framework-aware skills: review, doc, test-plan |
| `AlexsanderHamir/prof` | 63 | CLI profiling Go: CPU/mem, so benchmark, bắt regression |
| `lucas-varjao/golang-skills` | chưa lấy được | tồn tại thật (200 OK) |
| `eduardo-sl/go-agent-skills` | chưa lấy được | tồn tại thật (200 OK) |
| `golang-standards/project-layout` | — | layout `cmd/internal/pkg/api/docs`… **không phải chuẩn chính thức của Go team**, chỉ là thoả thuận cộng đồng |

## GitHub Actions (kiểm chứng qua `releases/latest`, 30/12/2026)

| Action | Bản mới nhất | Published |
| --- | --- | --- |
| `actions/checkout` | **v7.0.1** | 2026-07-20 |
| `actions/setup-go` | **v7.1.0** | 2026-11-17 |
| `golangci/golangci-lint-action` | **v10.0.0** | 2026-12-19 |

→ PDF gốc dùng `actions/checkout@v5` / `actions/setup-go@v6`: **cũ**, không sai nhưng không phải bản mới.
`.github/workflows/ci.yml` của repo này dùng bản mới nhất ở trên.

## govulncheck trên template (kết quả thật, 30/12/2026)

`go run golang.org/x/vuln/cmd/govulncheck@latest ./...` trong `template/`, toolchain **go1.26.4**:

```text
Your code is affected by 16 vulnerabilities from the Go standard library.
This scan also found 10 vulnerabilities in packages you import and 4
vulnerabilities in modules you require, but your code doesn't appear to call
these vulnerabilities.
exit status 3
```

V dụ trace nó đưa ra (đây là giá trị thật của tool — nó chỉ đúng hàm bạn gọi):

```text
cmd/api/main.go:45  api.run calls http.Server.ListenAndServe -> tls.Conn.HandshakeContext
Found in: crypto/tls@go1.26.4   Fixed in: crypto/tls@go1.26.5
```

Kết luận rút ra cho tài liệu: **go1.26.4 đã lỗi thời so với go1.26.12 / go1.27.5** — `go 1.26`
trong go.mod là mức ngôn ngữ, còn toolchain nên nâng.

## Chuỗi CVE đầy đủ — bốn lần chạy, bốn kết quả khác nhau

Cùng một lệnh `govulncheck ./...` trên `template/`, chạy bốn lần ở bốn trạng thái:

| Trạng thái module | Kết quả | Nguyên nhân |
| --- | --- | --- |
| toolchain go1.26.4, chỉ stdlib | **16 CVE** | `crypto/tls@go1.26.4` v.v., stdlib cũ |
| + `toolchain go1.27.5` | **0** | vá stdlib |
| + pgx v5.11.0 + sqlcgen | **2 CVE** | `golang.org/x/text@v0.29.0` — pgx kéo transitively |
| + `go get golang.org/x/text@v0.45.0` | **0** | nâng bản vá |

Hai CVE ở bước 3, nguyên văn từ output:

```text
Vulnerability #1: GO-2026-6629
    Panic parsing crafted input in x/text/secure/precis in golang.org/x/text
  Module: golang.org/x/text
    Found in: golang.org/x/text@v0.29.0   Fixed in: v0.41.0
    Trace: sqlcgen.Queries.InsertUser calls pgxpool.Pool.QueryRow,
           which eventually calls precis.Profile.String

Vulnerability #2: GO-2026-5970
    Infinite loop on invalid input in golang.org/x/text
    Found in: golang.org/x/text@v0.29.0   Fixed in: v0.39.0
    Trace: ... -> norm.Form.Properties / Span / Transform

Your code is affected by 2 vulnerabilities from 1 module.
```

`x/text` **không phải** dependency trực tiếp — `go mod graph` chỉ ra:

```text
github.com/jackc/pgx/v5@v5.11.0  golang.org/x/text@v0.29.0
```

Bản mới nhất tại thời điểm kiểm chứng: `go list -m -versions golang.org/x/text` → **v0.45.0**.

Ba bài học rút ra, đã viết vào docs khác:

1. **Nâng toolchain không miễn nhiễm với dependency mới.** Thêm pgx là thêm surface; CI đỏ vì lý do
   thật chứ không phải nhiễu.
2. **Mọi trạng thái "đã kiểm chứng" đều cũ ngay khi go.mod đổi.** Bảng chứng nhận trong README phải
   kèm ngày và phạm vi, không được viết như chân lý vĩnh viễn.
3. **`govulncheck` chứng minh giá trị đúng như docs/07 quảng cáo**: nó chỉ ra hàm bạn *thực sự gọi*
   (`InsertUser → QueryRow → precis.Profile.String`), thay vì liệt kê cả CVE không liên quan.

## `go mod tidy` trên Go 1.27 chuẩn hoá directive

Khai `go 1.26` → sau `go get`/`go mod tidy` thành **`go 1.26.0`** (đã gặp thật). Không đổi ngôn ngữ
hay hành vi, chỉ làm diff nhiễu; sửa tay lại thì lần tidy sau lại đổi về `1.26.0`.

## Hai phát hiện quan trọng nhất của phiên soạn này (đã tái hiện lại được)

**1. `toolchain` ≠ language version, và đó là cách nâng cấp rẻ nhất.**
`go.mod` giữ `go 1.26` nhưng thêm `toolchain go1.27.5`: `go version` → **go1.27.5** (tự tải qua
`GOTOOLCHAIN=auto`, không phải cài lại Go), test vẫn xanh, nhưng tính năng ngôn ngữ mới vẫn bị chặn.
Kết quả `govulncheck` trên `template/`:

```text
toolchain go1.26.4  → "Your code is affected by 16 vulnerabilities from the Go standard library"
                      trace: cmd/api/main.go:45 → http.Server.ListenAndServe
                             → tls.Conn.HandshakeContext ; crypto/tls@go1.26.4, fixed @go1.26.5
toolchain go1.27.5  → "No vulnerabilities found."   (CHỈ đúng khi module chưa có dependency ngoài)
```

Không sửa một dòng code nghiệp vụ nào — chỉ đổi toolchain.

> [!WARNING]
> **Bổ sung quan trọng (cùng ngày, sau khi thêm pgx + sqlc).** Claim "→ 0 CVE" chỉ đúng ở trạng
> thái template chưa có dependency ngoài. Vừa thêm `pgx` vào, `govulncheck` lại **fail với 2 CVE
> thật** (`golang.org/x/text@v0.29.0` — GO-2026-6629, GO-2026-5970), pgx kéo vào transitively, sửa
> bằng `go get golang.org/x/text@v0.45.0`. Bài học ghi ở mục "Chuỗi CVE đầy đủ" bên dưới: **nâng
> toolchain không miễn nhiễm với việc thêm dependency**, và mọi trạng thái "đã kiểm chứng" đều cũ
> ngay khi `go.mod` đổi.

**2. Quy tắc golangci-lint thật khác với quy tắc vẫn lan truyền.**
Không phải "golangci-lint >= v2.13 là lint được Go 1.27". Quy tắc đúng: **binary golangci-lint phải
được build bằng Go >= version module đích**. Cùng một bản v2.16.0 (mod sum `h1:Er6YTUy...` giống hệt):

```text
built with go1.26.4 + module nhắm 1.27.5 → Error: can't load config: the Go language version
  (go1.26) used to build golangci-lint is lower than the targeted Go version (1.27.5)
built with go1.27.5 + module nhắm 1.27.5 → 0 issues.
```

Hệ quả cho CI: `actions/setup-go` với **`go-version-file` đọc directive `go` (1.26), KHÔNG đọc dòng
`toolchain`** → CI sẽ cài Go 1.26 và dính đúng lỗi trên. Phải ghim `go-version: "1.27.5"` tường minh
hoặc nâng cả `go` directive. Đây là bug thật em đã gặp và sửa trong `.github/workflows/ci.yml`.
Thứ tự an toàn: **nâng toolchain trước, cài lại linter sau.**

## Đã kiểm chứng bằng code chạy thật trên máy soạn (go1.26.4 → 1.27.5, windows/amd64)

| Kiểm chứng | Kết quả | Hệ quả ghi vào docs |
| --- | --- | --- |
| `go doc testing/synctest` trên 1.26.4 | chỉ có `func Test(t *testing.T, f func(*testing.T))` và `func Wait()` | **`synctest.Run` không tồn tại ở 1.26** — đó là API experiment của 1.24, đã bị gỡ. AI sinh code rất hay gọi `synctest.Run` → không compile được |
| `pprof.Lookup("goroutineleak")` mặc định 1.26.4 | `false` | đúng như notes: 1.26 chỉ là experiment |
| …với `GOEXPERIMENT=goroutineleakprofile` | `true`, `runtime.Version()` → `go1.26.4-X:goroutineleakprofile` | script CI cũ đặt GOEXPERIMENT này sẽ **chết ở 1.27** vì cờ đã bị xoá |
| …trên toolchain 1.27.5 | `true`, không cần GOEXPERIMENT | GA thật |
| `pprof.Lookup("trace")` | `false` ở mọi bản | `go tool trace` dùng file, **không** phải `pprof.Profile` → docs nào bảo "fetch /debug/pprof/trace như profile thường để Lookup" là sai |
| `go doc runtime.SetBlockProfileRate` | `func SetBlockProfileRate(rate int)` — **không trả gì** | khác `SetMutexProfileFraction(rate int) int` (trả giá trị cũ). AI hay `old := runtime.SetBlockProfileRate(...)` → compile fail |
| `go install .../wails3@v3.2.0` | exit 0, `wails3 version` → `v3.2.0` | lệnh trong PDF đúng |
| `wails3 version --sysinfo` | `ERROR flag provided but not defined` | **đừng dùng cờ này**, dùng `wails3 doctor` |
| `go list -m -versions github.com/wailsapp/wails/v3` | ổn định mới nhất `v3.2.0`; sau đó chỉ `v3.3.0-nightly.*` | **không có v3.3.1** |
| `go help fix` / `go tool fix help` trên 1.26.4 | **có** cờ `-diff`; analyzer còn `fmtappendf` + `waitgroup` | 1.27 bỏ `fmtappendf`, đổi `waitgroup` → `waitgroupgo` |
| Grep `waitgroup` trong release notes | 1.25 = 3 lượt, **1.26 = 0 lượt**, 1.27 = 2 lượt | `WaitGroup.Go` chắc chắn là **1.25**; ai gán cho 1.26 là sai |
| `toolchain go1.27.5` trong go.mod (go directive vẫn 1.26) | `go version` → **go1.27.5**, auto-download qua `GOTOOLCHAIN=auto` | xem hộp dưới |
| `go doc crypto/argon2` | `cannot find package` | **argon2 không có trong stdlib** → dùng `golang.org/x/crypto/argon2` |
| `go test -race` trên Windows máy này | chạy được (có gcc từ WinGet `BrechtSanders.WinLibs.POSIX.UCRT`) | không phải mọi máy Windows đều thế — CI cần kiểm tra |
| `mail.ParseAddress` trên 11 input rác (chạy thật, scratch `vcheck2`) | **nhận 7/11**: `a@b`, `a@[127.0.0.1]`, `a@-b.com`, `root@localhost`, `"a b"@c.com` (→ `Address = "a b@c.com"`), `a@b.c0m`, `Tris <tris@example.com>`; từ chối `a@b..com`, `a b@c.com`, `.lead@…`, `trail.@…` | `net/mail` **không phải** bộ validate email — nó parse cú pháp header. Validator trong `internal/core` từ chối **11/11**; hành vi đó bị khoá bằng bảng test trong `user_test.go` |

> [!IMPORTANT]
> **Tách language version khỏi toolchain.** `go.mod` để `go 1.26` + `toolchain go1.27.5` cho phép
> nhận bản vá bảo mật và cải thiện runtime/compiler của 1.27 **mà không** bật tính năng ngôn ngữ mới
> (generic method, `uuid`, `encoding/json/v2` vẫn bị chặn cho tới khi sửa `go` directive).
> Đây là đường nâng cấp an toàn nhất cho dự án đang chạy, và là cách xử lý trực tiếp kết quả
> `govulncheck` bên dưới (16 CVE stdlib do toolchain 1.26.4, không phải do dependency).

## sqlc v1.31.1 — ba cái bẫy đã gặp thật khi dựng template này

Tất cả đều reproduce được, không phải suy đoán:

1. **`overrides` theo `db_type` là bẫy.** Đặt `db_type: "text"` → go_type áp cho **mọi** cột
   `text`, biến `email` và `name` thành `UserID`:
   ```go
   GetUserByEmail(ctx, db, email core.UserID)   // vo nghia
   InsertUserParams{ Email core.UserID, Name core.UserID }
   ```
   Đúng: override theo **tên cột** — `column: "users.id"`. Kiểm chứng bằng cách đọc
   `sqlcgen/models.go` sau khi generate.

2. **sqlc dán comment đầu file vào doc của query đầu tiên**, kể cả khi đã chèn dòng trống giữa
   comment và `-- name:`. Nghĩa là không có cách nào viết "header giải thích" ở đầu file.
   Phải đặt ghi chú cấp file ở **cuối** file, sau query cuối cùng.

3. **`emit_methods_with_db_argument: true`** sinh `func (q *Queries) X(ctx, db DBTX, ...)` —
   pool truyền vào từng method. Nhờ vậy `store.NewPostgres(pool)` nhận `DBTX` (interface),
   test truyền mock được mà không cần Postgres sống. Mặc định (false) sẽ gắn DB vào struct,
   khó test hơn.

`checks/namingcheck` ban đầu **bắt sửa file sinh tự động** (7 lỗi `export-doc` trên
`sqlcgen/*.go`) — vi phạm chính điều 9 của repo. Đã sửa: miễn file khớp đặc tả
`^// Code generated .* DO NOT EDIT\.$` (go.dev/s/generatedcode).

Hai chi tiết kỹ thuật khi viết hàm đó, cả hai đều sai ở lần thử đầu:
- `ast.CommentGroup.Text()` **đã strip dấu `//`**, nên regex `^// Code generated` không bao giờ
  khớp. Phải đọc `Comment.Text` nguyên văn.
- sqlc để marker ở dòng đầu, **có dòng trống trước `package`** → comment không phải package doc
  (`f.Doc == nil`) mà nằm trong `f.Comments`. Chỉ quét `f.Doc` sẽ bỏ sót mọi file sqlc sinh.

Control test đã chạy: file **có** marker → được miễn; file **không** có marker nhưng thiếu doc →
vẫn bị bắt (`[export-doc]`). Nên đây là miễn có điều kiện, không phải miễn tràn lan.

## Benchmark tự phá ở vòng lặp thứ 2 — lỗi do chính phiên soạn này tạo ra

Khi thêm dedupe email vào `Memory.Save` (để khớp UNIQUE index của Postgres),
`BenchmarkServeHTTP` cũ chuyển từ **xanh sang FAIL**:

```text
server_test.go:142: status = 409
--- FAIL: BenchmarkServeHTTP
```

Nguyên nhân: benchmark POST cứng một email `n@x.com` mỗi vòng. Vòng 1 trả 201,
vòng 2 trả 409 → assertion chết. Nó chỉ lộ ra khi chạy `-benchtime` mặc định; với
`-benchtime 1x` thì **PASS**, nên trông như lỗi ngẫu nhiên của công cụ.

Bài học đã viết vào template, không chỉ ở đây:

1. **POST tạo bản ghi không idempotent** thì không được lặp lại cùng payload trong benchmark.
   Trước khi tin một benchmark, hỏi: *vòng thứ 1000 có đang đo cùng việc với vòng thứ nhất không?*
2. Benchmark nào cũng phải chạy ở benchtime mặc định, không chỉ `-benchtime 1x` để cho nhanh.
3. Đã tách thành hai benchmark: `BenchmarkServeHTTP` (GET, idempotent) và
   `BenchmarkServeHTTPCreate` (POST, sinh email mới mỗi vòng qua biến đếm).

Lỗi thứ hai tìm ra cùng lúc: `Memory.Save` kiểm tra trùng bằng **vòng lặp quét cả map** (O(n)),
trái với tuyên bố "hành vi giống Postgres" (Postgres dùng index, O(log n)). Hệ quả kép: benchmark
POST N vòng thành O(n²). Đã thêm map index đảo `emails map[string]UserID` → tra cứu O(1).

## Benchmark thật sau khi sửa (toolchain go1.27.5, i7-1195G7, `-count=6`, máy nghỉ)

Lệnh tái sản xuất: `go test -run '^$' -bench . -benchmem -count=6 ./...` trong `template/`.

| Benchmark | ns/op | B/op | allocs/op |
| --- | --- | --- | --- |
| `ServiceCreate` | 708–794 | 294–326 | **1** |
| `ServeHTTP` (GET) | 5648–7190 | 6357 | 21 |
| `ServeHTTPCreate` (POST) | 7290–7880 | 7478–7552 | 33 |
| `ListUsers` (50/100 bản ghi) | 45679–47739 | 24649–24663 | 67 |
| `MemoryList` (500 bản ghi, sort+clone) | 95901–102987 | 45056–45057 | 2 |

> [!IMPORTANT]
> **Cột ổn định là `allocs/op`, không phải `ns/op`.** Lần đo trước (cùng code gốc, `-count=3`)
> cho `ServiceCreate` 581–646 ns/op và `ServeHTTP` 3258–3571 — **cùng một code**, chỉ khác phiên
> làm việc. ns/op giữa hai phiên lệch 1.4–1.8×. Đây chính là lý do docs/03 bắt buộc `-count` cao
> + `benchstat` và cấm kết luận từ hai lần chạy tay.

### Ca thực: allocs/op bắt được thứ ns/op giấu

Khi viết lại validator email, tôi đổi vòng kiểm domain sang `strings.Split(domain, ".")`.
`BenchmarkServiceCreate` lập tức nhảy **1 → 2 allocs/op** (351–386 B/op) — nhìn rõ ở lần chạy
đang bị phiên khác dùng CPU song song, nơi ns/op đã loạn và không ai kết luận được gì.
Đổi sang quét domain từng byte (không cấp phát) → về lại **1 alloc**, và số liệu bảng trên
là sau khi đổi. Bài học: so `allocs/op` trước, `ns/op` sau; allocation là tính tất định của code,
còn ns/op là tính chất của cái laptop lúc đó.

## gopls MCP

Gopls có built-in MCP server **thử nghiệm**, hai chế độ *attached* (nối vào session `gopls`
đang chạy) và *detached*. Nguồn: `gopls-mcp.txt`.

Kiểm tra lại bằng `Get-Command` trên máy soạn, cuối phiên 30/12/2026 (`%USERPROFILE%\go\bin`):

- **Đã có:** `gopls`, `sqlc`, `dlv`, `golangci-lint` (v2.16.0, built with go1.27.5),
  `benchstat`, `wails3` (v3.2.0). Bốn cái sau được cài trong chính phiên soạn tài liệu này.
- **Chưa cài dạng binary:** `govulncheck` (phiên này chạy bằng `go run golang.org/x/vuln/cmd/govulncheck@latest`,
  không install), `air`, `goose`, `staticcheck`, `gofumpt`, `goreleaser`, `gotestsum`.

> Các dòng "đã cài / chưa cài" là trạng thái **một cái máy tại một thời điểm**, không phải chân lý.
> Trước khi bảo ai cài gì, hãy để họ tự chạy `Get-Command` (PowerShell) hoặc `command -v` (bash).

## Luật mà `checks/namingcheck` thực thi bằng code

- package khớp `^[a-z][a-z0-9]*$`; tên package nên trùng tên thư mục cha.
- Cấm tên package: `utils`, `common`, `helpers`, `misc`, `shared`, `base`, `util`, `model`.
- Một thư mục một package (ngoại lệ `foo_test`).
- Tên file Go chữ thường + gạch dưới; file test kết thúc `_test.go`.
- Symbol export phải có doc comment **bắt đầu bằng chính tên** (miễn file `_test.go`).
- Bỏ qua thư mục: `.git`, `node_modules`, `testdata`, thư mục bắt đầu bằng `.`.
- Bỏ qua file: `.pb.go`, path chứa `go_generated`, và **mọi file sinh tự động** theo đặc tả
  go.dev/s/generatedcode — dòng `^// Code generated ... DO NOT EDIT\.$`. Thêm từ 30/12/2026 sau
  khi chính tool này bắt sửa `sqlcgen/*.go` (7 lỗi `export-doc` vô nghĩa).
