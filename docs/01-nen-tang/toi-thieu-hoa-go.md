# Tối ưu hoá máy & thăng cấp Go

Trang này chỉ chứa thứ **đã chạy thật trên máy soạn** hoặc **đọc trực tiếp trong release notes ở
[`docs/sources/`](../sources)**. Không số nào ước đoán.

## Cài bản nào

| Mục | Giá trị | Nguồn đã đối chiếu |
| --- | --- | --- |
| Bản nên cài | **go1.27.5** | `sources/go-dl-json.txt`: `"version": "go1.27.5"`, `"stable": true` |
| Ngày phát hành | 2026-12-08 | `sources/go-release-history.txt` |
| Bản hỗ trợ song song | go1.26.12 | `sources/go-dl-json.txt` — đúng hai mục có `stable: true` |
| go1.27.0 / go1.26.0 | 2026-08-19 / 2026-02-10 | `sources/go-release-history.txt` |
| **Máy soạn đang cài** | **go1.26.4 windows/amd64** | `go version` |

Lý do chọn 1.27.5 thay vì 1.26.12, đúng những gì release notes nói (không suy diễn):

- **Vá bảo mật có thật trong 1.27.5**: `encoding/json`, `encoding/json/v2`, `mime`, `mime/multipart`,
  `net/http`; kèm fix cho cgo, go command, compiler, runtime, `crypto/fips140`, `crypto/tls`, `net`,
  `net/http`, `time` (`go-release-history.txt`).
- **`uuid` vào stdlib** (`go1.27-notes.txt:646-648`) → bỏ được dependency ngoài.
- **`encoding/json/v2` + `jsontext` chính thức** (`:578`), v1 chạy trên lõi v2.
- **Generic methods** (`:393`) — nhưng đọc thêm `:403`: không áp dụng cho method của interface.
- **`goroutineleak` profile GA** (`:528-531`, endpoint `/debug/pprof/goroutineleak`), và
  `GOEXPERIMENT=goroutineleakprofile` **bị xoá** ở 1.27 (`:546`) — script CI nào còn đặt biến đó sẽ
  âm thầm mất tính năng.

Cài trên Windows — tên file lấy nguyên văn từ `go-dl-json.txt`:

```powershell
# go1.27.5.windows-amd64.msi  |  go1.27.5.windows-amd64.zip  |  go1.27.5.src.tar.gz
go version   # phải in ra: go version go1.27.5 windows/amd64
```

Không cần gỡ 1.26.4 trước: Go tự chọn toolchain theo go.mod, biến duy nhất đáng bận tâm là
`GOTOOLCHAIN` (mục dưới).

## Nâng cấp dự án cũ bằng `go fix`

**Phần này đã chạy thật.** Output dưới đây copy nguyên văn từ máy go1.26.4, không sửa.

`go fix` được **viết lại ở Go 1.26** và giờ là nhà của *modernizers*. Trích nguyên văn từ
`sources/go1.26-notes.txt:489-501`:

> "The venerable go fix command has been completely revamped and is now the home of Go's modernizers.
> It provides a dependable, push-button way to update Go code bases to the latest idioms and core
> library APIs. […] The rewritten go fix command builds atop the exact same Go analysis framework as
> go vet."

Và `go1.26-notes.txt:502` ghi các fixer lịch sử của `go fix`, "all of which were obsolete", **đã bị gỡ
bỏ**. Nghĩa là `go fix` trên 1.26/1.27 không kế thừa tập fixer cũ — đừng mong nó dọn hết mọi thứ code cũ,
và cũng đừng viết script CI giả định hành vi của `go fix` trước 1.26 còn đúng.

### Bước 1 — xem trước, chưa đụng file

Flag `-diff` **có tồn tại** ở 1.26.4. Đây là output của `go help fix` trên máy, lược bỏ hai đoạn cuối
("For more about specifying packages" và "The build flags supported by go fix"):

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

Chạy trên một file cố tình viết kiểu cũ (module tạm, go 1.26) → exit code **1**, diff như sau (rút gọn
header đường dẫn):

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
gofmt -l .           # rỗng
go vet ./...         # sạch
go test -race ./...  # phải xanh — fixer "should not change the behavior of your program", nhưng tin compiler+test chứ đừng tin quảng cáo
go fix -diff ./...   # lần này phải im lặng, exit 0
```

Chạy thật cả chuỗi trên trên module tạm, số liệu ghi lại: `go fix ./...` exit 0 → `go fix -diff ./...`
lần hai im lặng exit 0 → `go vet ./...` sạch → `go test -race ./...` = `ok demo 1.459s`. Riêng
`gofmt -l .` **vẫn gọi tên** file test tôi viết tay trước đó — fixer không nhân danh gofmt, bước
`gofmt -l .` không được bỏ.

Và trên [`template/`](../../template) của repo này:

```powershell
cd template
go fix -diff ./...   # → không output, EXIT=0
```

Tức template **đã sạch modernizer** ở 1.26.4. Giữ baseline đó trong CI bằng `-diff`: code mới viết
kiểu cũ fail ngay thay vì âm thầm tích nợ.

### Danh sách fixer có thật (go1.26.4, `go tool fix help`)

```text
any  buildtag  fmtappendf  forvar  hostport  inline  mapsloop  minmax  newexpr  omitzero
plusbuild  rangeint  reflecttypefor  slicescontains  slicessort  stditerators
stringsbuilder  stringscut  stringscutprefix  stringsseq  testingcontext  waitgroup
```

Đáng chú ý nhất cho đội có API riêng: **`inline`** thi hành directive `//go:fix inline`
(`go1.26-notes.txt:493-495`) — tự viết modernizer cho migration của mình mà không đợi Go release.
Chạy một fixer: `go fix -rangeint ./...`; loại một fixer: `go fix -waitgroup=false ./...`.

### Đừng nhầm `go fix` với thứ khác

| Muốn gì | Dùng | Không phải |
| --- | --- | --- |
| Đổi idiom cũ → mới, tự động | `go fix` | `gofmt` (chỉ khoảng trắng) |
| Phát hiện bug thật, không sửa code | `go vet ./...` | `go fix` (im lặng với lỗi logic) |
| Style / naming / unused | `golangci-lint run` (v2.16.0 trên máy này) | `go fix` |
| Nâng dependency | `go get -u` + đọc `go mod tidy -diff` | `go fix` |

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

PDF gốc là [`docs/nguon-goc/cam-nang-go-2026-2027.extracted.txt`](../nguon-goc/cam-nang-go-2026-2027.extracted.txt)
(bảng dòng 16–21). Đối chiếu từng ô vào release notes:

| Ô trong PDF | Kết luận |
| --- | --- |
| `wg.Go()` ở 1.25 | **Đúng** — `go1.25-notes.txt:905` "The new WaitGroup.Go method". Gán nó cho 1.26 là sai. |
| "SIMD thử nghiệm" ở 1.27 | **Thiếu chính xác** — hai chuyện khác nhau: `simd/archsimd` ở **1.26**, package `simd` portable ở **1.27**. Gộp một ô khiến người đọc tưởng `archsimd` chờ tới 1.27. |
| "profile goroutineleak (1.27)" | **Đúng cho GA**, nhưng PDF bỏ mất: 1.26 mới chỉ là experiment và `GOEXPERIMENT=goroutineleakprofile` đã bị **xoá** ở 1.27 — thứ làm hỏng script CI. |
| `testing/synctest` ở 1.25 | **Đúng cho GA**, nhưng 1.24 đã có dưới GOEXPERIMENT và API cũ bị gỡ ở 1.26. |
| "Go 1.27.5 phát hành 08/12/2026" | **Đúng** — `go-dl-json.txt` + `go-release-history.txt`. |
| "golangci-lint ≥ v2.13 mới lint được module go 1.27" | **Đúng** — `golangci-changelog.txt`: v2.13.0 (2026-08-19) có "🎉 go1.27 support". |
| Lưu ý ngoài PDF: "Wails v3.3.1" | PDF **không** viết sai — PDF dùng `@v3.2.0` đúng. Ghi lại ở đây vì đây là cái bẫy khi tra nguồn: chuỗi "v3.3.1" trên trang blog Wails là version của linter `exhaustruct` trong mục changelog. Kiểm chứng bằng `go list -m -versions github.com/wailsapp/wails/v3`: bản ổn định mới nhất **v3.2.0**, sau đó chỉ có `v3.3.0-nightly.*`. |

## `go.mod` và môi trường

### Đặt `go 1.xx` thế nào

[`template/go.mod`](../../template/go.mod) ghi `go 1.26`. Con số đó **không phải** "bản bạn đang chạy"
mà là **sân dưới**: toolchain cũ hơn nó sẽ từ chối build. Đặt quá cao = tự loại người dùng toolchain cũ;
quá thấp = `go fix`/lint không dám dùng idiom mới.

- Dự án nội bộ, đội kiểm soát toolchain: `go 1.26` (hoặc `go 1.27` khi cả team đã lên).
- Từ **1.26**, `go mod init` mặc định ghi version **thấp hơn một bậc**: toolchain `1.N.X` tạo
  `go 1.(N-1).0` (`go1.26-notes.txt:508-515`) để module mới tương thích bản còn được hỗ trợ. Siết lên:
  `go get go@latest` (có trong `go help get`), và notes ghi rõ `go mod init` "can be followed up with
  `go get go@version`".
- Không nâng `go` một mình một diff — [`rules/go-rules.md`](../../rules/go-rules.md): "KHÔNG nâng `go`
  trong go.mod nếu chưa được yêu cầu".
- Muốn cả đội build bằng một bản cụ thể mà không đổi yêu cầu tương thích: dùng dòng `toolchain` riêng.
  Theo <https://go.dev/doc/toolchain>: `go` line = **minimum** version, `toolchain` line = **preferred**
  và nó thắng khi `go` command quyết định bản chạy; `GOTOOLCHAIN=auto` (mặc định) sẽ tự tìm
  `go1.21.9` trên PATH rồi download nếu thiếu, còn tắt switching thì `go` **từ chối chạy** trong module
  có `go` line mới hơn bản bundled.

### Workspaces (`go work`)

Dùng khi bạn sửa **hai module cùng lúc** mà không muốn `replace` tạm trong go.mod (loại replace dễ quên
xóa và lọt lên production).

```powershell
go work init .\shop .\shared-lib   # tạo go.work với hai directive use
go work use ./extra                # thêm module (usage: go work use [-r] [moddirs])
go work sync
go env GOWORK                      # kiểm tra đang ở workspace mode — bản này in ra đường dẫn go.work
```

Xác nhận từ `go help work` trên 1.26.4: `go.work` là file dòng-lĩnh với `use`, `go`, `replace`; lệnh con
là `edit`, `init`, `sync`, `use`, `vendor`. `replace` trong go.work **ưu tiên hơn** replace trong go.mod;
version `go` trong go.work hiện "has no effect". **Đừng commit `go.work`** cho repo production: nó là
tiện ích của một cá nhân, CI dựng theo go.mod và sẽ build khác bạn (multi-module monorepo thì khác — khi
đó commit và ghi rõ trong README).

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

- `PATH` trên Windows ngăn bằng **`;`**, không phải `:`. Thêm GOBIN:
  `$env:PATH += ";$env:USERPROFILE\go\bin"`.
- Go luôn nhận `/` trong import path và tham số CLI — **dùng `/` trong script** để nó chạy cả trên Linux
  CI. Backslash trong PowerShell là ký tự escape trong chuỗi double-quote; không chắc thì single-quote.
- `filepath.ToSlash` / `FromSlash` khi ghép path bằng tay — dùng thật trong
  [`checks/namingcheck/main.go`](../../checks/namingcheck/main.go).

### PowerShell: `curl` là alias bẫy

Đã kiểm tra trên máy: `Get-Alias curl` → `Invoke-WebRequest`, trong khi `curl.exe` =
`C:\WINDOWS\system32\curl.exe`, version `curl 8.23.0 (Windows)`. Kết quả là `curl -sSL ...` fail với
lỗi tham số rất khó hiểu.

```powershell
curl.exe -sSL https://go.dev/dl/go1.27.5.windows-amd64.zip -o go.zip   # ĐÚNG
curl   -sSL https://go.dev/dl/...                                      # SAI — thành Invoke-WebRequest
```

Tương tự `wget` cũng là alias. Script phải chạy cả PowerShell lẫn bash thì gọi tường minh `.exe`.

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

Cài tool còn thiếu — **nguyên văn** từ PDF gốc (dòng 10-13, 47, 356 của
[`cam-nang-go-2026-2027.extracted.txt`](../nguon-goc/cam-nang-go-2026-2027.extracted.txt)). Tôi **không**
chạy các lệnh này; những gì đã kiểm chứng là trạng thái `%USERPROFILE%\go\bin` hiện tại (có
`gopls.exe`, `sqlc.exe`, `dlv.exe`, `golangci-lint.exe`, `wails3.exe`, `benchstat.exe`; **không** có
`govulncheck.exe`, `air.exe`, `goose.exe`, `staticcheck.exe`, `gofumpt.exe`) và
`wails3 version` → `v3.2.0`:

```powershell
go install golang.org/x/tools/gopls@latest
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
go install golang.org/x/vuln/cmd/govulncheck@latest
go install github.com/go-delve/delve/cmd/dlv@latest
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0     # đã chạy thật: exit 0, wails3 version -> v3.2.0
```

---

## Nguồn đã đối chiếu

**Chạy trực tiếp trên máy (go1.26.4 windows/amd64, 30/12/2026):** `go version` · `go help fix` ·
`go fix -h` · `go tool fix help` (22 analyser) · `go fix -diff ./...` (module tạm + `template/`) ·
`go test -race ./...` (`ok demo 2.098s`, và fail với `CGO_ENABLED=0`) · `go help mod tidy` ·
`go help work` · `go help environment` · `go help get` · `go help build` / `go help testflag` ·
`go env` · `go version -m golangci-lint.exe` · `Get-Alias curl` · `curl.exe --version` ·
`golangci-lint --version` · `sqlc version` · `dlv version` · `gopls version` ·
`go list -deps ./internal/core` · `go build` trong `checks/` · `wails3 version` → `v3.2.0`.
**Không chạy:** các lệnh `go install` và `benchstat`.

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
