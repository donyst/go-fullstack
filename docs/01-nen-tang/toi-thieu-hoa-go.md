# Tối ưu hoá máy & thăng cấp Go

Trang này chỉ chứa thứ **đã chạy thật trên máy soạn** hoặc **đọc trực tiếp trong release notes ở
[`docs/sources/`](../sources)**.

## Cài bản nào

| Mục | Giá trị | Nguồn đã đối chiếu |
| --- | --- | --- |
| Bản nên cài | **go1.27.5** | `sources/go-dl-json.txt`: `"version": "go1.27.5"`, `"stable": true` |
| Ngày phát hành | 2026-12-08 | `sources/go-release-history.txt` |
| Bản hỗ trợ song song | go1.26.12 | `sources/go-dl-json.txt` — đúng hai mục có `stable: true` |
| go1.27.0 / go1.26.0 | 2026-08-19 / 2026-02-10 | `sources/go-release-history.txt` |
| **Máy soạn đang cài** | **go1.26.4 windows/amd64** | `go version` |
| …còn trong `template/` | **go1.27.5 windows/amd64** | `go version` chạy tại `template/` — go.mod có `toolchain go1.27.5` |

Lý do chọn 1.27.5 thay vì 1.26.12, đúng những gì release notes nói (không suy diễn):

- **Vá bảo mật có thật trong 1.27.5**: `encoding/json`, `encoding/json/v2`, `mime`, `mime/multipart`,
  `net/http`; kèm fix cho cgo, go command, compiler, runtime, `crypto/fips140`, `crypto/tls`, `net`,
  `net/http`, `time` (`go-release-history.txt`).
- **`encoding/json/v2` + `jsontext` chính thức** (`:578`, v1 chạy trên lõi v2) và **`uuid` vào stdlib**
  (`:646-648`) → bỏ được hai dependency ngoài.
- **Generic methods** (`:393`) — nhưng đọc thêm `:403`: không áp dụng cho method của interface.
- **`goroutineleak` profile GA** (`:528-531`, endpoint `/debug/pprof/goroutineleak`), và
  `GOEXPERIMENT=goroutineleakprofile` **bị xoá** ở 1.27 (`:546`) — script CI nào còn đặt biến đó sẽ
  âm thầm mất tính năng.

Tải từ `go-dl-json.txt` với tên file `go1.27.5.windows-amd64.msi` (hoặc `.zip`); sau khi cài,
`go version` phải in `go version go1.27.5 windows/amd64`. Không cần gỡ 1.26.4 trước — Go tự chọn
toolchain theo go.mod, biến đáng bận tâm nhất là `GOTOOLCHAIN` (mục dưới).

## Nâng cấp dự án cũ bằng `go fix`

`go fix` được **viết lại ở Go 1.26**, giờ là nhà của *modernizers* (`sources/go1.26-notes.txt:489-501`):

> "The venerable go fix command has been completely revamped and is now the home of Go's modernizers.
> It provides a dependable, push-button way to update Go code bases to the latest idioms and core
> library APIs. […] The rewritten go fix command builds atop the exact same Go analysis framework as
> go vet."

Và `go1.26-notes.txt:502` ghi các fixer lịch sử của `go fix`, "all of which were obsolete", **đã bị gỡ
bỏ**. Nghĩa là `go fix` trên 1.26/1.27 không kế thừa tập fixer cũ — đừng mong nó dọn hết mọi thứ code cũ,
và cũng đừng viết script CI giả định hành vi của `go fix` trước 1.26 còn đúng.

### Bước 1 — xem trước, chưa đụng file

Flag `-diff` **có tồn tại** ở 1.26.4. Đây là output của `go help fix` trên máy, lược hai đoạn về
`go help packages` và về build flags:

```text
usage: go fix [build flags] [-fixtool prog] [fix flags] [packages]

Fix runs the Go fix tool (cmd/fix) on the named packages
and applies suggested fixes.

It supports these flags:

  -diff
        instead of applying each fix, print the patch as a unified diff;
        exit with a non-zero status if the diff is not empty

The -fixtool=prog flag selects a different analysis tool with
alternative or additional fixers; see the documentation for go vet's
-vettool flag for details.

The default fix tool is 'go tool fix' or cmd/fix.
For help on its fixers and their flags, run 'go tool fix help'.
For details of a specific fixer such as 'hostport', see 'go tool fix help hostport'.

See also: go fmt, go vet.
```

Suy ra hai điều cho CI: `-diff` không ghi file, và **exit != 0 khi diff khác rỗng** — đủ biến thành
gate. `go fix -h` cũng tồn tại và trỏ tiếp tới `go tool fix help` (liệt kê fixer) cùng `go tool fix -help`.

### Bước 2 — đọc diff thật

Module tạm (`go.mod` ghi `go 1.26`) + file `old.go` cố tình viết kiểu cũ → `go fix -diff ./...` exit
**1**. Diff thật, đã lược header đường dẫn tuyệt đối và hai dòng context mà `go fix` không đụng tới
(`x := []string{"b","a"}`, `sort.Strings(x)`):

```diff
--- old.go (old)
+++ old.go (new)
@@ -10,21 +10,18 @@
 func OldIdioms() string {
 	var wg sync.WaitGroup
-	wg.Add(1)
-	go func() {
+	wg.Go(func() {
-		defer wg.Done()
-	}()
 	wg.Wait()
-	var sb string
+	var sb strings.Builder
-	for i := 0; i < 3; i++ {
+	for i := range 3 {
-		sb += fmt.Sprintf("v%d", i)
+		sb.WriteString(fmt.Sprintf("v%d", i))
 	}
-	parts := strings.Split(sb, "=")
-	for _, p := range parts {
+	parts := strings.SplitSeq(sb.String(), "=")
+	for p := range parts {
 		_ = p
 	}
-	return sb
+	return sb.String()
 }
```

Bốn modernizer trong phép thử đó, đều có tên trong `go tool fix help`: `waitgroup` (`wg.Go` — tính năng
của **1.25**, package `sync`), `stringsbuilder`, `rangeint`, `stringsseq`.

### Bước 3 — áp dụng, rồi nghiệm thu

```powershell
go fix -diff ./...   # đọc trước
go fix ./...         # áp
gofmt -l .; go vet ./...; go test -race ./...   # phải xanh
go fix -diff ./...   # lần hai phải im lặng, exit 0
```

Chạy thật cả chuỗi trên module tạm: `go fix ./...` exit 0 → `-diff` lần hai im lặng exit 0 →
`go vet ./...` sạch → `go test -race ./...` = `ok demo 1.459s`. Nhưng `gofmt -l .` **vẫn gọi tên** file
test tôi viết tay: fixer không nhân danh gofmt, đừng bỏ bước đó. Release notes cam kết "These fixers
should not change the behavior of your program" (`go1.26-notes.txt:496`) — tin compiler và test, đừng tin
cam kết.

Trên [`template/`](../../template): `go fix -diff ./...` im lặng, **exit 0**, chạy ở cả hai toolchain mà
máy này thật sự dùng (1.26.4 ở gốc repo, 1.27.5 trong `template/` nhờ dòng `toolchain`). Tức template
đang sạch modernizer — giữ baseline đó bằng `-diff` trong CI, code mới viết kiểu cũ fail ngay.

### Danh sách fixer có thật (go1.26.4, `go tool fix help`)

```text
any  buildtag  fmtappendf  forvar  hostport  inline  mapsloop  minmax  newexpr  omitzero
plusbuild  rangeint  reflecttypefor  slicescontains  slicessort  stditerators
stringsbuilder  stringscut  stringscutprefix  stringsseq  testingcontext  waitgroup
```

Đáng chú ý nhất: **`inline`** thi hành directive `//go:fix inline` (`go1.26-notes.txt:493-495`) — tự viết
modernizer cho migration của mình mà không đợi Go release. Chọn một fixer: `go fix -rangeint ./...`;
loại một fixer: `go fix -waitgroup=false ./...`.

**Đổi toolchain là đổi luôn danh sách fixer.** `go tool fix help` chạy trong [`template/`](../../template)
(go.mod có `toolchain go1.27.5`, nên `go version` ở đó báo **go1.27.5** dù máy cài 1.26.4) in ra **26**
fixer: **mất** `fmtappendf`, **đổi tên** `waitgroup` → `waitgroupgo`, **thêm** `atomictypes`, `embedlit`,
`errorsastype`, `slicesbackward`, `unsafefuncs`. Hệ quả thật: script CI gọi `go fix -waitgroup ./...` sẽ
chết trên toolchain 1.27 vì flag đó không còn. Ghim toolchain tường minh trong CI, và hỏi `go tool fix help`
của chính bản đang chạy trước khi diễn cờ.

Đừng nhầm với hàng xóm: `gofmt` chỉ sửa khoảng trắng; `go vet ./...` báo bug nhưng không sửa code;
`golangci-lint run` (v2.16.0 trên máy này) soi style/naming/unused; nâng dependency thì `go get -u` rồi
đọc `go mod tidy -diff`. `go fix` **im lặng hoàn toàn với lỗi logic**.

## Bảng tính năng theo bản (copy từ FICTIONS, đã dò lại release notes)

| Tính năng | Bản thật | Ghi chú / bẫy |
| --- | --- | --- |
| `tool` directive trong go.mod | **1.24** | ghim version tool cho cả team (`go1.24-notes.txt:453-459`) |
| `b.Loop()` cho benchmark | **1.24** | ngắn hơn `for i := 0; i < b.N; i++` |
| `os.Root` | **1.24** | giới hạn thao tác file trong một cây thư mục |
| Map kiểu Swiss Table | **1.24** | chỉ xuất hiện trong notes 1.24 |
| `testing/synctest` GA | **1.25** | 1.24 mới là `GOEXPERIMENT=synctest`; API cũ gỡ ở 1.26 (`go1.25-notes.txt:635-647`) |
| `WaitGroup.Go` | **1.25** | package `sync` — **không phải 1.26** (`go1.25-notes.txt:905`) |
| GOMAXPROCS theo giới hạn CPU của container | **1.25** | |
| Flight recorder | **1.25** | |
| `encoding/json/v2` thử nghiệm | **1.25** | bắt đầu dưới GOEXPERIMENT |
| Green Tea GC bật mặc định | **1.26** | "previously available as an experiment in Go 1.25" (`go1.26-notes.txt:528`) |
| `go fix` viết lại = nhà của modernizers | **1.26** | chạy trên cùng framework phân tích với `go vet` |
| `errors.AsType` | **1.26** | bản generic của `As`, an toàn kiểu và nhanh hơn (`go1.26-notes.txt:819`) |
| `new(expr)` | **1.26** | ví dụ `Age: new(yearsSince(born))` |
| `simd/archsimd` thử nghiệm | **1.26** | `GOEXPERIMENT=simd` (`go1.26-notes.txt:677-680`) |
| Generic methods | **1.27** | **không** áp dụng cho method của interface (`go1.27-notes.txt:393-403`) |
| `encoding/json/v2` + `jsontext` chính thức | **1.27** | v1 chạy trên lõi v2 (`go1.27-notes.txt:578`) |
| Package `uuid` stdlib | **1.27** | (`go1.27-notes.txt:646-648`) |
| Package `simd` portable thử nghiệm | **1.27** | thêm arm64 Neon + wasm 128-bit (`go1.27-notes.txt:649-656`) |
| `goroutineleak` profile GA | **1.27** | 1.26 mới là experiment; GOEXPERIMENT cũ **bị xoá** ở 1.27 |
| ML-DSA (44/65/87) trong TLS 1.3 | **1.27** | `crypto/mldsa`, post-quantum (`go1.27-notes.txt:640-643`) |

### Đối chiếu từng mục của PDF gốc (đa số ĐÚNG)

PDF gốc là [`docs/nguon-goc/cam-nang-go-2026-2027.extracted.txt`](../nguon-goc/cam-nang-go-2026-2027.extracted.txt), bảng ở dòng 16–21:

| Ô trong PDF | Kết luận |
| --- | --- |
| `wg.Go()` ở 1.25 · "Go 1.27.5 phát hành 08/12/2026" · "golangci-lint ≥ v2.13 mới lint được go 1.27" | **Đúng cả ba** — `go1.25-notes.txt:905` "The new WaitGroup.Go method"; `go-dl-json.txt` + `go-release-history.txt`; `golangci-changelog.txt` v2.13.0 (2026-08-19) có "🎉 go1.27 support". Gán `wg.Go` cho 1.26 là sai. |
| "SIMD thử nghiệm" ở 1.27 | **Thiếu chính xác** — hai chuyện khác nhau: `simd/archsimd` ở **1.26**, package `simd` portable ở **1.27**. Gộp một ô khiến người đọc tưởng `archsimd` chờ tới 1.27. |
| "profile goroutineleak (1.27)" | **Đúng cho GA**, nhưng PDF bỏ mất: 1.26 mới chỉ là experiment và `GOEXPERIMENT=goroutineleakprofile` đã bị **xoá** ở 1.27 — thứ làm hỏng script CI. |
| `testing/synctest` ở 1.25 | **Đúng cho GA**, nhưng 1.24 đã có dưới GOEXPERIMENT và API cũ bị gỡ ở 1.26. |
| Bẫy ngoài PDF: "Wails v3.3.1" | PDF dùng `@v3.2.0` là **đúng**; nhưng khi tra nguồn dễ đọc nhầm — chuỗi "v3.3.1" trên blog Wails là version của linter `exhaustruct`. Đã chạy `wails3 version` trên máy này → `v3.2.0`. |

## `go.mod` và môi trường

### Đặt `go 1.xx` thế nào

[`template/go.mod`](../../template/go.mod) ghi `go 1.26` **và** `toolchain go1.27.5` — đó chính xác là
cặp bạn nên dùng: `go` line là **sân dưới ngôn ngữ** (toolchain cũ hơn sẽ từ chối build, và tính năng
ngôn ngữ mới vẫn bị chặn), `toolchain` line là bản **muốn chạy** (nhận vá bảo mật + cải thiện runtime mà
không mở gate ngôn ngữ). Đặt `go` quá cao = tự loại người dùng toolchain cũ; quá thấp = `go fix`/lint
không dám dùng idiom mới.

- Dự án nội bộ, đội kiểm soát toolchain: `go 1.26` (hoặc `go 1.27` khi cả team đã lên).
- Từ **1.26**, `go mod init` mặc định ghi version **thấp hơn một bậc**: toolchain `1.N.X` tạo
  `go 1.(N-1).0` (`go1.26-notes.txt:508-515`) để module mới tương thích bản còn được hỗ trợ. Siết lên:
  `go get go@latest` (có trong `go help get`), và notes ghi rõ `go mod init` "can be followed up with
  `go get go@version`".
- Không nâng `go` một mình một diff — [`rules/go-rules.md`](../../rules/go-rules.md): "KHÔNG nâng `go`
  trong go.mod nếu chưa được yêu cầu". Muốn đội build bằng một bản cụ thể mà không đổi yêu cầu tương
  thích thì thêm dòng `toolchain`: theo <https://go.dev/doc/toolchain>, `toolchain` = *preferred*, thắng
  `go` line khi `go` command chọn bản chạy; `GOTOOLCHAIN=auto` (= `local+auto`) tự tìm `go1.27.5` trên
  PATH rồi download nếu thiếu; tắt switching thì `go` **từ chối chạy** ở module có `go` line mới hơn bản
  bundled.

### Workspaces (`go work`)

Sửa **hai module cùng lúc** mà không muốn `replace` tạm trong go.mod (loại replace dễ quên xóa, lọt lên
production):

```powershell
go work init .\shop .\shared-lib   # tạo go.work với hai directive use
go work use ./extra                # thêm module (usage: go work use [-r] [moddirs])
go work sync
go env GOWORK                      # rỗng = không ở workspace mode; có giá trị = đường dẫn go.work đang dùng
```

Xác nhận từ `go help work` trên 1.26.4: `go.work` là file dòng-lĩnh với `use`, `go`, `replace`; lệnh con
`edit`, `init`, `sync`, `use`, `vendor`. `replace` trong go.work **ưu tiên hơn** replace trong go.mod;
version `go` trong go.work hiện "has no effect". **Đừng commit `go.work`** — CI dựng theo go.mod và sẽ
build khác bạn (multi-module monorepo thì khác: commit và ghi rõ trong README).

### Biến môi trường nên đặt

| Biến | Dùng để | Giá trị trên máy soạn (`go env`, `go help environment`) |
| --- | --- | --- |
| `GOFLAGS` | "A space-separated list of -flag=value settings to apply to go commands by default" | **rỗng**. Cờ trên command line thắng GOFLAGS; giá trị flag **không được chứa khoảng trắng** |
| `GOPRIVATE` (kèm `GONOPROXY`, `GONOSUMDB`) | module nội bộ: fetch trực tiếp, không qua proxy, không soi checksum DB | **rỗng**. Comma-separated glob of module path prefixes, ví dụ `git.acme.internal/*` |
| `GOWORK` | `auto` (mặc định: tìm `go.work` từ cwd ngược lên) / `off` / đường dẫn file | **rỗng** = auto |
| `GOTOOLCHAIN` | chọn toolchain, chi tiết ở <https://go.dev/doc/toolchain> | **`auto`** = shorthand của `local+auto`; `local` = không bao giờ tự tải |
| `CGO_ENABLED` | bắt buộc `1` cho `-race` | **`1`** |
| `GOEXPERIMENT` | bật tính năng thử nghiệm (`simd`; từng có `synctest`, `goroutineleakprofile`) | **rỗng** |

Ghim tool cho cả đội bằng `tool` directive (Go 1.24+), khỏi dặn "ai cũng cài đúng bản":

```text
module github.com/acme/shop

go 1.26

tool (
	github.com/golangci/golangci-lint/v2/cmd/golangci-lint
	github.com/sqlc-dev/sqlc/cmd/sqlc
)
```

Lệnh thật theo `go1.24-notes.txt:453-465`: `go get -tool <pkg>` thêm dòng tool; `go tool <pkg>` chạy nó;
`go get tool` nâng tất cả; `go install tool` cài hết vào `GOBIN`. Notes gọi `tools.go` là "the previous
workaround" — cái này thay đúng nó.

## Windows, cụ thể

### `-race` cần gcc

Race detector build bằng cgo; Windows thiếu gcc thì `go test -race ./...` fail nguyên văn:

```text
go: -race requires cgo; enable cgo by setting CGO_ENABLED=1
```

**Trên máy này `-race` chạy được thật**: module tạm trả `ok  	demo	2.098s`, và `gcc` có mặt tại
`%LOCALAPPDATA%\Microsoft\WinGet\Packages\BrechtSanders.WinLibs.POSIX.UCRT_<version>_\mingw64\bin\gcc.exe`
— tức MinGW-w64 (qua WinGet) + `CGO_ENABLED=1` (`go env` = 1). CI Windows thiếu gcc thì `-race` fail,
và đó là lúc phải nói rõ bước nào chưa chạy, theo [`rules/go-rules.md`](../../rules/go-rules.md):
"CẤM báo 'tests pass' khi chưa chạy".

### Dấu phân cách path

- `PATH` trên Windows ngăn bằng **`;`**, không phải `:`. Thêm GOBIN: `$env:PATH += ";$env:USERPROFILE\go\bin"`.
- Go luôn nhận `/` trong import path và tham số CLI — **dùng `/` trong script** để nó chạy cả trên Linux CI.
  Backslash trong PowerShell là ký tự escape trong chuỗi double-quote; không chắc thì single-quote.
- `filepath.ToSlash` / `FromSlash` khi ghép path bằng tay — dùng thật trong
  [`checks/namingcheck/main.go`](../../checks/namingcheck/main.go).

### PowerShell: `curl` là alias bẫy

Đã kiểm tra trên máy: `Get-Alias curl` → `Invoke-WebRequest`, còn `curl.exe` =
`C:\WINDOWS\system32\curl.exe` (`curl 8.23.0 (Windows)`). Vì vậy `curl -sSL ...` chết ngay với:

```text
Invoke-WebRequest : A parameter cannot be found that matches parameter name 'sSL'.
```

```powershell
curl.exe -sSL https://go.dev/dl/go1.27.5.windows-amd64.zip -o go.zip   # ĐÚNG
curl   -sSL https://go.dev/dl/...                                      # SAI — thành Invoke-WebRequest
```

`wget` cũng vậy (`Get-Alias wget` → `Invoke-WebRequest`, đã kiểm tra). Script phải chạy cả PowerShell
lẫn bash thì gọi tường minh `.exe`.

## Checklist cho máy mới

```powershell
go version                 # muốn >= go1.27.5
gcc --version              # bắt buộc nếu dùng -race trên Windows
go env CGO_ENABLED         # = 1
go env GOTOOLCHAIN         # auto (mặc định) — hoặc local nếu cấm tự tải
Get-Command gopls, sqlc, dlv, golangci-lint
# máy soạn: gopls v0.23.0, sqlc v1.31.1, dlv 1.27.1, golangci-lint v2.16.0 (built with go1.26.4).
# CHƯA cài: govulncheck, air, goose, staticcheck, gofumpt.
```

Cài tool còn thiếu — lệnh **nguyên văn** từ PDF gốc (dòng 10-13 và 47 của
[`cam-nang-go-2026-2027.extracted.txt`](../nguon-goc/cam-nang-go-2026-2027.extracted.txt)). Tôi không chạy
các lệnh `go install` này; cái đã kiểm chứng là `%USERPROFILE%\go\bin` hiện có `gopls`, `sqlc`, `dlv`,
`golangci-lint`, `wails3` (`wails3 version` → `v3.2.0`), `benchstat`, và **không** có `govulncheck`,
`air`, `goose`, `staticcheck`, `gofumpt`:

```powershell
go install golang.org/x/tools/gopls@latest
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
go install golang.org/x/vuln/cmd/govulncheck@latest
go install github.com/go-delve/delve/cmd/dlv@latest
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0   # PDF ghi đúng v3.2.0, không phải v3.3.1
```

## Nguồn đã đối chiếu

**Chạy trực tiếp trên máy (30/12/2026):** `go version` (1.26.4 ở gốc repo, 1.27.5 trong `template/`) ·
`go help fix` · `go fix -h` · `go tool fix help` (22 fixer trên 1.26.4, 26 trên 1.27.5) ·
`go fix -diff ./...` và `go fix ./...` (module tạm + `template/`) · `go test -race ./...`
(`ok demo 2.098s` / `1.459s`, fail với `CGO_ENABLED=0`) · `go help mod tidy` / `work` / `environment` /
`get` / `build` / `testflag` · `go env` · `go version -m golangci-lint.exe` · `Get-Alias curl`, `Get-Alias wget` ·
`curl.exe --version` · `golangci-lint --version` · `sqlc version` · `dlv version` · `gopls version` ·
`wails3 version` · `go list -deps ./internal/core` · `go build` trong `checks/`.
**Không chạy:** các lệnh `go install`, `benchstat`.

**File trong repo:** [`FICTIONS-VA-SU-THAT.md`](../FICTIONS-VA-SU-THAT.md) ·
[`go1.24-notes.txt`](../sources/go1.24-notes.txt) · [`go1.25-notes.txt`](../sources/go1.25-notes.txt)
(dòng 905 `WaitGroup.Go`, 635-647 `synctest`) · [`go1.26-notes.txt`](../sources/go1.26-notes.txt)
(486-521, 528, 677-690, 819) ·
[`go1.27-notes.txt`](../sources/go1.27-notes.txt) (393-403, 470-483, 512-546, 578-656) ·
[`golangci-changelog.txt`](../sources/golangci-changelog.txt) · [`go-dl-json.txt`](../sources/go-dl-json.txt) ·
[`go-release-history.txt`](../sources/go-release-history.txt) ·
[`rules/go-rules.md`](../../rules/go-rules.md) · [`template/go.mod`](../../template/go.mod).

**URL đã xác nhận 200 từ máy này:** <https://go.dev/doc/toolchain> ·
<https://go.dev/doc/modules/layout> · <https://go.dev/doc/modules/gomod-ref> ·
<https://go.dev/doc/effective_go> · <https://go.dev/blog/package-names> ·
<https://go.dev/blog/race-detector> · <https://go.dev/doc/devel/release>.
