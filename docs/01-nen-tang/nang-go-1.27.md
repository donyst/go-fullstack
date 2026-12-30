# 01 · Nâng lên Go 1.27 an toàn (mốc kiểm chứng 30/12/2026)

> Mọi phiên bản, ngày phát hành và con số dưới đây đối chiếu từ [`FICTIONS-VA-SU-THAT.md`](../FICTIONS-VA-SU-THAT.md)
> và các file trong `docs/sources/`. Điều chưa có trong nguồn được ghi rõ `(chưa kiểm chứng)`.

## 1. Bao giờ nâng?

Nguyên tắc mặc định cho dự án sản xuất: **đi sau 1 bản hoặc đợi 1–2 patch release** trước khi
nâng minor version, trừ khi có CVE ảnh hưởng trực tiếp tới đường chạy của bạn. Lý do không nằm ở
"tính năng thiếu", mà ở việc lỗi edge-case của runtime/compiler/toolchain thường lộ ra ở `.0`–`.1`
và được vá gọn ở các bản patch sau.

Thực tế ngày 30/12/2026 (theo `go-dl-json.txt`, `go-release-history.txt`):

| Dòng | Bản hiện hành | Phát hành | Trạng thái & vá chính |
| --- | --- | --- | --- |
| 1.27 | **go1.27.5** | 2026-12-08 (`1.27.0`: 2026-08-19) | Stable mới nhất; vá bảo mật `encoding/json`, `encoding/json/v2`, `mime`, `mime/multipart`, `net/http` + bug fix cgo, go command, compiler, runtime, `crypto/fips140`, `crypto/tls`, `encoding/json`, `net`, `net/http`, `time` |
| 1.26 | **go1.26.12** | 2026-12-08 (`1.26.0`: 2026-02-10) | Hỗ trợ song song; vá bảo mật `mime`, `mime/multipart`, `net/http` + bug fix cgo, go command, compiler, runtime, `crypto/aes`, `crypto/fips140`, `crypto/tls`, `net`, `net/http`, `testing`, `time` |
| Local | **go1.26.4** | windows/amd64 | Máy soạn tài liệu đang cài (cũ hơn cả `1.26.12`) |

Chưa muốn đổi minor ngay → tối thiểu lên **go1.26.12** để nhận vá bảo mật. Đã qua `.5` của 1.27 và
`golangci-lint` đã hỗ trợ 1.27 từ `v2.13.0` (2026-08-19; mới nhất **v2.16.0**, 2026-12-09) → đủ
điều kiện lên **go1.27.5** cho repo mới hoặc nhánh nâng cấp riêng.

## 2. `go.mod` vẫn khai `go 1.26` khi toolchain đã là `1.27`

Hai thứ tách rời nhau: **toolchain** (binary compiler/runtime) và **directive `go`** trong `go.mod`
(phần ngôn ngữ, hành vi mặc định và stdlib được phép dùng cho module).

- Build và test vẫn chạy bình thường nhờ cam kết tương thích Go 1.
- Tính năng mới của 1.27 (**generic method**, package `uuid`, `encoding/json/v2`, `encoding/json/jsontext`,
  `crypto/mldsa`) **không dùng được** cho tới khi sửa `go 1.26` → `go 1.27` trong `go.mod`.
- Từ Go 1.27, `go test` tự chạy kiểm tra `stdversion` của `go vet` để bắt symbol stdlib mới hơn
  directive `go` hiện hành; `go mod tidy` cũng chỉ tự gộp các block `require` trùng khi `go >= 1.27`.

**Vì sao phải tách commit nâng `go.mod` khỏi commit dùng tính năng mới:**
1. Nếu bug runtime/JSON/whitespace xuất hiện sau khi nâng toolchain, `git bisect` chỉ rõ nguyên nhân ở
   toolchain hay ở code mới.
2. Rollback sạch: hạ `go.mod` hoặc image CI không phải viết lại code đã dùng generic method hay `uuid`.
3. Code review nhỏ, tập trung — tránh trộn thay đổi hạ tầng, diff của `gofmt`/`go fix` và logic nghiệp vụ.

## 3. Thay đổi hành vi & breaking cần để ý ở Go 1.27

| Khu vực | Hành vi ở 1.27 | Opt-out / lưu ý |
| --- | --- | --- |
| `encoding/json` (v1) | Nay chạy trên lõi v2: marshal tương đương, **unmarshal nhanh hơn đáng kể**; **chữ trong thông báo lỗi có thể khác** | `GOEXPERIMENT=nojsonv2` khi build (dự kiến gỡ ở bản sau); test không được so chuỗi `err.Error()` |
| `encoding/json/v2` + `jsontext` | Chính thức (GA). Mặc định **chặt hơn v1**: từ chối **UTF-8 không hợp lệ** trong chuỗi JSON và từ chối **key trùng** trong object | Chỉ chuyển từ v1 sang v2 sau khi kiểm tra dữ liệu đầu vào thực tế |
| `gofmt` 1.27 | Sửa logic căn cột (trước đây lệch nhẹ giữa kiến trúc CPU) → có thể **đổi nhẹ khoảng trắng** | Chạy `gofmt -l .` trong commit định dạng riêng |
| Size-specialized malloc | Cấp phát nhỏ (**< 80 byte**) rẻ hơn **tới 30%**; cải thiện tổng thể dự kiến **~1%** với chương trình cấp phát nhiều; binary **to thêm ~60 KB** | `GOEXPERIMENT=nosizespecializedmalloc` khi build (**dự kiến gỡ ở 1.28**) |
| `goroutineleak` profile | GA (`runtime/pprof` và `/debug/pprof/goroutineleak`) | `GOEXPERIMENT=goroutineleakprofile` **đã bị xoá ở 1.27** |
| `GODEBUG` cũ | Đã gỡ vĩnh viễn: `asynctimerchan`, `tlsunsafeekm`, `tlsrsakex`, `tls3des`, `tls10server`, `x509keypairleaf`, `gotypesalias` | Từ 1.27, lệnh `go` chấp nhận entry `godebug`/`//go:debug` đã gỡ nếu đặt đúng giá trị mặc định cuối cùng, nhưng **fail** nếu còn giá trị cũ |

Lưu ý thêm từ `go1.27-notes.txt`: `go fix` bỏ analyzer `fmtappendf`, đổi tên `waitgroup` thành
`waitgroupgo`, thêm `atomictypes`, `embedlit`, `slicesbackward`, `unsafefuncs`.

## 4. Quy trình nâng an toàn 7 bước

1. **Đọc release notes trước khi sửa file.** Soát `go.dev/doc/go1.27` (mục `GODEBUG`, `encoding/json`,
   `gofmt`, runtime) và kiểm tra linter hỗ trợ bản mới (`golangci-lint >= v2.13.0`, khuyến nghị `v2.16.0`).
2. **Sửa CI / `setup-go` và `Dockerfile`.** Ghim patch version `1.27.5` ở một PR/commit riêng để CI
   thử toolchain mới trên `go.mod` cũ trước.
3. **Nâng toolchain local.** Cài `go1.27.5` (hoặc kiểm soát qua `GOTOOLCHAIN`; xem output máy soạn bên dưới).
4. **Sửa `go.mod` (`go 1.26` → `go 1.27`).** Giữ nguyên code nghiệp vụ ở commit này; chạy `go mod tidy`
   nếu cần (1.27 tự gộp `require` block trùng).
5. **Chạy trọn cổng chất lượng:** `go build ./...` → `go vet ./...` → `go test -race -count=1 ./...`
   (trên Windows cần CGO + MinGW-w64, không có thì chạy `-race` ở CI Linux) → `golangci-lint run` →
   `govulncheck ./...` (và `go run ./checks/namingcheck ./template` trong repo này).
6. **Chạy `go fix -diff ./...` rồi mới `go fix ./...`.** Đọc diff trước khi áp dụng; commit riêng biệt
   với commit nâng `go.mod` để dễ review và revert. Nếu `gofmt -l .` có file lệch khoảng trắng, tách riêng.
7. **Đo lại benchmark & GC/allocation.** Mặc định đã đổi (1.26: Green Tea GC mặc định; 1.27:
   size-specialized malloc + lõi `encoding/json` v2). So trước/sau bằng `benchstat` (10 lượt `-count=10`).
   Nếu gặp hồi quy hành vi/hiệu năng, dùng tạm `GODEBUG` (hoặc `GOEXPERIMENT=nojsonv2` /
   `GOEXPERIMENT=nosizespecializedmalloc`) kèm issue ghi ngày gỡ — không biến cờ tạm thành cấu hình vĩnh viễn.

## 5. Kiểm chứng trên máy soạn (30/12/2026)

Lệnh chạy thật trên `go1.26.4 windows/amd64` (rút gọn đúng phần liên quan từ output gốc):

```text
> go version
go version go1.26.4 windows/amd64

> go env GOEXPERIMENT
(rỗng)

> go env GOTOOLCHAIN
auto

> go help fix
usage: go fix [build flags] [-fixtool prog] [fix flags] [packages]
...
  -diff
	instead of applying each fix, print the patch as a unified diff;
	exit with a non-zero status if the diff is not empty
...
For help on its fixers and their flags, run 'go tool fix help'.

> go fix -h
usage: go fix [build flags] [-fixtool prog] [fix flags] [packages]
Run 'go help fix' for details.
Run 'go tool fix help' for a full list of flags and analyzers.
Run 'go tool fix -help' for an overview.

> go tool fix help   (trích analyzer có khác biệt với 1.27 & cờ dry-run)
    fmtappendf   replace []byte(fmt.Sprintf) with fmt.Appendf
    waitgroup    replace wg.Add(1)/go/wg.Done() with wg.Go
...
  -diff
    	with -fix, don't update the files, but print a unified diff
  -fix
    	apply all suggested fixes

> cd template && go fix -diff ./...
(không có output; exit code = 0)

> gofmt -h
usage: gofmt [flags] [path ...]
  -cpuprofile string
    	write cpu profile to this file
  -d	display diffs instead of rewriting files
  -e	report all errors (not just the first 10 on different lines)
  -l	list files whose formatting differs from gofmt's
  -r string
    	rewrite rule (e.g., 'a[b:len(a)] -> a[b:]')
  -s	simplify code
  -w	write result to (source) file instead of stdout
```

**Lưu ý quan trọng về `-diff`:** trong **Go 1.26.4**, cờ `-diff` **có tồn tại** (dù `go fix -h`
không in danh sách cờ — phải gõ `go help fix` hoặc `go tool fix help`). Đồng thời đối chiếu thật
cho thấy 1.26.4 vẫn còn `fmtappendf` và `waitgroup` (đến 1.27 mới bỏ `fmtappendf` và đổi tên thành
`waitgroupgo`). Nếu làm việc trên bản Go cũ hơn 1.26 trước đợt viết lại `go fix` `(chưa kiểm chứng
trên binary <1.26 ở máy này)`, hãy dry-run bằng Git: chạy trên cây sạch → `go fix ./...` → `git diff`
→ `git checkout -- .` nếu chưa muốn áp dụng. Với format, dùng `gofmt -d .` hoặc `gofmt -l .`.

## 6. Sáu lỗi người và AI hay gặp khi nâng Go

1. **Tin AI (hoặc tin blog) nói tính năng X ra ở bản Y mà không grep release notes.** Hai cái bẫy
   thật trên máy này: `WaitGroup.Go` là của **1.25** (`go1.25-notes.txt` có 3 lượt "WaitGroup", còn
   `go1.26-notes.txt` là **0** — rất hay bị gán nhầm vì 1.27 mới đổi tên analyzer `waitgroup` →
   `waitgroupgo`); và chuỗi **"v3.3.1" trên trang blog Wails là version của linter
   `exhaustruct`** trong mục changelog, không phải version Wails — bản Wails mới nhất là **v3.2.0**.
   AI lẫn người đều trộn nhớ giữa nhiều minor release / nhiều bảng trong cùng một trang.
2. **Quên bump version trong `Dockerfile`.** `template/Dockerfile` đã được ghim `golang:1.27.5`, nhưng
   đây đúng là chỗ mọi người quên: nâng local + CI xong mà quên Dockerfile thì binary production vẫn
   build bằng toolchain cũ (hoặc tag trôi).
3. **Dùng tính năng mới khi `go.mod` chưa nâng.** Ví dụ gọi `uuid` hoặc viết generic method khi
   `go.mod` còn `go 1.26` → compile fail dù máy đã cài 1.27.
4. **Xoá `GODEBUG` quá sớm — hoặc giữ giá trị cũ quá muộn.** Xoá ngay sau khi nâng khi chưa theo dõi
   traffic thật dễ bật bug tiềm ẩn; giữ giá trị cũ sang bản đã gỡ cờ (`asynctimerchan`, `gotypesalias`...)
   lại làm `go` command fail build.
5. **Tin claim hiệu năng chung mà không đo code mình.** `pgo.txt` ghi **~2–14%** cho *"as of Go 1.22"*
   chứ **không phải** số mới của 1.27; con số **tới 30%** ở 1.27 chỉ áp dụng cho cấp phát nhỏ `< 80 byte`,
   cải thiện tổng thể dự kiến **~1%** và đổi lấy **+60 KB** binary.
6. **Gộp `go fix`/`gofmt` vào commit nâng `go.mod`, hoặc test dựa vào chuỗi `err.Error()`.** Diff phình
   to làm mờ lỗi thực sự khi nâng lõi `encoding/json` v2 (nơi chữ thông báo lỗi có thể đổi).

## 7. Ghim version trong `Dockerfile` và CI

Repo này sau đợt kiểm chứng đã ghim bản vá mới nhất ở mọi nơi — xem
[`template/Dockerfile`](../../template/Dockerfile) và [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml):

```dockerfile
# Đúng: ghim patch version, đừng dùng tag minor trôi (golang:1.26 đổi lặng lẽ theo tuần)
FROM golang:1.27.5 AS build
```

```yaml
# BẪY: go-version-file đọc directive `go 1.26`, KHÔNG đọc dòng `toolchain go1.27.5`.
# Kết quả: CI cài Go 1.26 → golangci-lint fail vì binary của nó build bằng Go cũ hơn module đích.
- uses: actions/setup-go@v7
  with:
    go-version-file: template/go.mod
```

Khuyến nghị (đang áp dụng trong `.github/workflows/ci.yml`) — **ghim rõ patch version `1.27.5`**
để local, CI và Docker build cùng một toolchain:

```dockerfile
FROM golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api
```

```yaml
# Bản mới nhất đã kiểm chứng qua GitHub API `releases/latest`, 30/12/2026:
- uses: actions/checkout@v7            # v7.0.1 (2026-07-20)
- uses: actions/setup-go@v7            # v7.1.0 (2026-11-17)
  with:
    go-version: "1.27.5"
    cache-dependency-path: template/go.sum
- uses: golangci/golangci-lint-action@v10   # v10.0.0 (2026-12-19)
  with:
    version: v2.16.0
    working-directory: template
```

### Cái bẫy thật: golangci-lint từ chối module 1.27 dù đã v2.16.0

Khi thêm `toolchain go1.27.5` vào `template/go.mod` (giữ nguyên `go 1.26`), trên máy này:

```text
ok   .../internal/core
ok   .../internal/httpapi
golangci-lint run:
Error: can't load config: the Go language version (go1.26) used to build golangci-lint
       is lower than the targeted Go version (1.27.5)
```

Quy tắc đúng **không phải** "golangci-lint >= v2.13 là lint được Go 1.27" như nhiều tài liệu ghi,
mà là: **binary golangci-lint phải được build bằng Go >= version module đích**. Bản v2.16.0 tải về
trên máy này tình cờ được build bằng go1.26.4 nên bị chặn. Cách sửa: cài lại khi toolchain mới
đã active

```powershell
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
golangci-lint --version   # dòng "built with goX.Y" phải >= version trong go.mod
```

Trong CI thì `golangci-lint-action@v10` tự lo việc này, nhưng nếu đội cài tay bằng `go install`
thì phải nhớ đúng thứ tự: **nâng toolchain trước, cài lại lint sau**.

Nguyên tắc: đừng chỉ dựa vào `go-version-file: go.mod` nếu `go.mod` chỉ ghi `go 1.27` không có patch;
ghim `"1.27.5"` (CI) và `golang:1.27.5` (Docker) để tránh bản build đổi lặng lẽ giữa hai lần chạy.

## Nguồn đã đối chiếu

- [`docs/FICTIONS-VA-SU-THAT.md`](../FICTIONS-VA-SU-THAT.md) (tổng hợp kiểm chứng 30/12/2026)
- Go 1.27 Release Notes (`docs/sources/go1.27-notes.txt`): <https://go.dev/doc/go1.27>
- Go 1.26 Release Notes (`docs/sources/go1.26-notes.txt`): <https://go.dev/doc/go1.26>
- Release History & DL JSON (`docs/sources/go-release-history.txt`, `go-dl-json.txt`):
  <https://go.dev/doc/devel/release> · <https://go.dev/dl/?mode=json>
- PGO Guide (`docs/sources/pgo.txt`): <https://go.dev/doc/pgo>
- golangci-lint Changelog (`docs/sources/golangci-changelog.txt`):
  <https://golangci-lint.run/docs/product/changelog/>
- File thật trong repo: [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml),
  [`template/Dockerfile`](../../template/Dockerfile), [`template/go.mod`](../../template/go.mod)
- Output lệnh thật trên máy soạn (`go1.26.4 windows/amd64`, ngày 30/12/2026): mục 5
