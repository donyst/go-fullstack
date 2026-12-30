# Cây thư mục & đặt tên

Cấu trúc thư mục trong Go không phải thẩm mỹ. Nó là API. Lý do rất vật lý:

- **Đường dẫn import chính là đường dẫn thư mục.** `import "github.com/acme/shop/internal/cart"` —
  đổi tên thư mục nghĩa là đổi mọi dòng import của người dùng bạn. Go không có `re-export`; cái duy
  nhất làm được ở phía caller là đặt alias khi import, và nó không giúp ai ngoài file đó.
- **Không có `private` cấp symbol ngoài chữ cái đầu.** Phạm vi truy cập chỉ hai mức: chữ thường =
  trong package, chữ hoa = ai import cũng thấy. *Ranh giới package* chính là *ranh giới truy cập*.
- **Go team không chuẩn hoá layout.** Không có "chuẩn dự án" trong Go spec. Cái tồn tại là hướng dẫn
  thực hành tại <https://go.dev/doc/modules/layout> và vài quy ước trong Effective Go. Mọi thứ khác là
  ý kiến — kể cả repo 56.766 sao mà nhiều người tưởng là chuẩn (mục dưới).

Bốn cây dưới đây phủ gần hết dự án Go thật. Chọn một, sửa bớt, đừng bày thêm.

## Cây chuẩn theo loại dự án

### (a) Service HTTP thuần — binary duy nhất, không gì xuất ra ngoài

```text
ordersvc/                        # repo = một module, không phải "một app"
├── go.mod                       # module github.com/acme/ordersvc
├── go.sum                       # hash dependency, luôn commit
├── Makefile                     # lint/test/build một lệnh cho cả người lẫn CI
├── .golangci.yml                # luật lint ghim trong repo, không cất trong đầu ai
├── cmd/
│   └── server/
│       └── main.go              # package main: chỉ đọc config, wire dependency, gọi run()
├── internal/                    # không module nào khác import được — mặc định cho service
│   ├── core/                    # nghiệp vụ thuần, không biết HTTP hay DB
│   ├── httpapi/                 # handler: parse request → gọi core → encode response
│   ├── store/                   # implementation của core.Store
│   ├── config/                  # đọc env/cờ, validate, trả struct
│   └── telemetry/               # logger + metrics + tracing setup
├── migrations/                  # file SQL đánh số, không phải code Go
├── deploy/                      # Dockerfile, k8s manifest — tách khỏi code để không lẫn
├── scripts/                     # shell/ps1 nội bộ dev
└── testdata/                    # go tool bỏ qua: trong đây không phải package
```

Vì sao `cmd/server` mà không phải `main.go` ở gốc: service bao giờ cũng lớn lên thêm binary
(worker, CLI admin, migrator). Đặt sẵn một tầng `cmd/<tên>` để thêm binary không phải dọn nhà.
Vì sao `internal/` chứ không phải `pkg/`: doc chính thức nói server project "typically won't have
packages for export, since a server is usually a self-contained binary", và khuyến nghị giữ code logic
trong `internal/` — ở đó bạn refactor thoải mái mà không phá ai.

### (b) Fullstack: Go API + frontend + app desktop

```text
shop/                            # MỘT module Go, nhiều binary
├── go.mod                       # module github.com/acme/shop
├── cmd/
│   ├── api/
│   │   └── main.go              # HTTP API
│   ├── worker/
│   │   └── main.go              # consumer job, cùng internal/, không cùng binary
│   └── admin-desktop/
│       └── main.go              # binary Wails: mở webview, gọi thẳng internal/core
├── internal/
│   ├── core/                    # nghiệp vụ — cả ba binary trên dùng chung chỗ này
│   ├── httpapi/                 # REST handler
│   ├── desktop/                 # Wails bindings: struct method mỏng gọi core
│   ├── store/                   # pgx + code sinh bởi sqlc
│   └── job/                     # khai báo task, hàng đợi, retry
├── web/                         # frontend: package.json, vite/sveltekit/react, build ra web/dist
├── build/                       # tài nguyên desktop: icon, Info.plist, manifest, installer
├── migrations/                  # SQL đánh số + mô tả: 00001_create_users.sql
├── sqlc.yaml                    # config generator — đặt gốc để CI tìm thấy không cần đoán
├── checks/                      # luật viết bằng Go, chạy trong CI (như checks/namingcheck)
├── .github/workflows/           # CI: lint → test → build, cho cả web lẫn Go
└── deploy/
```

Ba điểm hay vấp:

1. **Frontend không nằm trong `internal/`** — `internal/` là không gian import của Go, còn `web/` thì
   npm/vite/CI cần thấy với đường dẫn ổn định. Nhét `web/` vào `internal/web/` "cho gọn" chỉ khiến
   `go:embed` và script build vấp.
2. **Desktop app là một *binary khác*, không phải một *dịch vụ khác*.** Nó gọi thẳng
   `internal/core` qua binding, không HTTP tới chính nó. Nếu `desktop/` phải gọi HTTP để lấy dữ
   liệu, nghiệp vụ đã rơi nhầm xuống tầng HTTP.
3. **Code sinh tự động nằm cạnh package tiêu thụ** (`internal/store/query/` + `internal/store/sqlcgen/`),
   không rải `generated/` khắp repo — xoá một tính năng là xoá một chỗ.

Về phiên bản: Wails mới nhất là **v3.2.0** (published 2026-12-23 UTC, repo ~37,5k sao),
đúng như tài liệu gốc. Cẩn thận khi tra blog Wails: chuỗi "v3.3.1" xuất hiện trên trang đó nhưng
là version của linter `exhaustruct` trong mục changelog, **không phải** version Wails.

### (c) CLI tool

```text
gostats/                         # module github.com/acme/gostats — cài bằng go install
├── go.mod
├── main.go                      # package main: parse cờ, gọi run(cmd), os.Exit
├── internal/
│   ├── cli/                     # one package per subcommand, mỗi file một lệnh
│   │   ├── root.go
│   │   ├── report.go
│   │   └── report_test.go
│   ├── config/                  # ~/.config/gostats, env override
│   ├── output/                  # table / json / plain — render, không quyết định nội dung
│   └── scan/                    # nghiệp vụ thật, không import os, không in ra màn hình
├── testdata/
│   └── simple-module/           # input cố định cho golden test
├── scripts/
└── README.md
```

CLI **không cần** `cmd/<name>/` — doc chính thức nói với repo chỉ gồm commands thì `cmd/` "isn't
strictly necessary". Một binary duy nhất thì `main.go` ở gốc đủ hơn. `cmd/` đáng dùng khi *mixed*:
vừa có package để import vừa có binary để cài.

Nguyên tắc vàng: **`scan/` không được gọi `fmt.Println`.** Nghiệp vụ trả dữ liệu, `output/` mới in.
Không tách được thì không test được output, và golden test phải đi bắt stdout — đắt và giòn.

### (d) Library / module publish cho người ngoài

```text
ratelimit/                       # module github.com/acme/ratelimit — package gốc là API
├── go.mod                       # module path = tên import, không trang trí
├── ratelimit.go                 # package ratelimit: type chính + doc package ở đây
├── ratelimit_test.go
├── tokenbucket/                 # sub-package public: import .../ratelimit/tokenbucket
├── slidingwindow/
├── internal/                    # hàng riêng của bạn — người ngoài import không được
│   └── clock/
├── example_test.go              # runnable examples: doc trên pkg.go.dev lấy từ đây
├── LICENSE                      # không có file này = người ta không dùng được
└── README.md
```

Khác biệt cốt lõi so với service: **thứ ở gốc là API công khai và bạn giữ nó ổn định mãi.** Thêm thì
dễ, gỡ là breaking change — nên giữ API nhỏ. `internal/` vẫn dùng được, và doc chính thức nói rõ
packages trong repo server bắt đầu hữu ích cho dự án khác thì "best to split these off to separate
modules", không phải chuyển sang public. Package name **khớp path component cuối**
(`github.com/someuser/modname` khai `package modname`) — không khớp thì người dùng phải đọc go.mod
mới biết import gì.

## Quy tắc đặt tên thư mục và package

| Quy tắc | Vì sao (không phải "vì thuần túy") | Máy kiểm tra được? |
| --- | --- | --- |
| Chữ thường liền mạch, `^[a-z][a-z0-9]*$` | Import path gõ tay mỗi ngày. Windows và macOS mặc định là filesystem **không phân biệt hoa/thường**, nên hai thư mục `Cart`/`cart` đứng cạnh nhau không ai kêu gì — tới Linux CI mới vỡ | `pkg-name` |
| Không gạch dưới, không mixedCaps | Effective Go: "lower case, single-word names; there should be no need for underscores or mixedCaps" | `pkg-name` |
| Tên package = tên thư mục cha | `encoding/base64` có package `base64`, không phải `encoding_base64`. Go doc chính thức dùng quy tắc này làm ví dụ | `pkg-dir-mismatch` |
| Một thư mục một package | Go compile theo thư mục, không theo file. Hai package một thư mục = một nửa thư mục không import được như bạn nghĩ | `one-pkg-per-dir` |
| Danh từ miền nghiệp vụ, số ít | Người đọc suy ra nội dung từ tên. `cart`, `billing`, `user` mô tả *cái gì*; `utils` mô tả *tính chất kỹ thuật* — thứ luôn đổi | `pkg-forbidden` |
| Ngắn vì mọi caller phải gõ lại | Effective Go: "Err on the side of brevity, since everyone using your package will be typing that name" | không |
| Không lặp tên package trong tên symbol | `user.NewUserService` → caller gọi `user.New` rồi vẫn đọc đủ nghĩa; lặp tên là trả phí hai lần cho một thông tin | không |
| File Go: chữ thường + gạch dưới (`user_repo.go`) | Không phải chuẩn Go, là luật repo — nhất quán để `grep`/`glob` dự đoán được | `file-name` |
| Symbol export có doc bắt đầu bằng chính tên | `go doc` và gopls cắt dòng đầu làm tóm tắt; không khớp tên thì hover/out-of-contextDocs vô dụng | `export-doc` / `export-doc-prefix` |

Gốc của mọi quy tắc trên: **tên package là danh từ miền, không phải tính chất kỹ thuật.** Tên kỹ thuật
không có ranh giới nội dung nên thư mục chỉ có thể phình — sau sáu tháng `utils/` chứa một hàm parse
date, một helper retry và ba thứ không liên quan, lúc đó muốn tách cũng không biết tách cho ai.

### Tên nên dùng / tên cấm / vì sao

Danh sách cấm dưới đây **không phải ý kiến của tôi**. Nó là map `pkgForbidden` có thật trong
[`checks/namingcheck/main.go`](../../checks/namingcheck/main.go) và CI fail khi bạn vi phạm.

| Tên | Kết luận | Vì sao (lý do nguyên văn từ `pkgForbidden`) |
| --- | --- | --- |
| `utils` | CẤM | tách theo miền nghiệp vụ thay vì gom linh tinh |
| `common` | CẤM | không có ranh giới rõ, sẽ phình to |
| `helpers` | CẤM | như utils |
| `misc` | CẤM | như utils |
| `shared` | CẤM | chia sẻ bằng package cụ thể, không gom |
| `base` | CẤM | kế thừa bằng nhúng struct, không cần package `base` |
| `model` | CẤM | quá mơ hồ; đặt tên theo miền cụ thể (user, order) |
| `util` | CẤM | như utils |
| `user`, `order`, `cart`, `billing`, `inventory` | NÊN | danh từ miền, đọc tên biết trong đó có gì |
| `core`, `store`, `httpapi`, `config`, `telemetry` | NÊN (tầng, không phải bãi gom) | tên tầng kiến trúc có trách nhiệm duy nhất, mô tả được bằng một câu |
| `platform`, `infra`, `generic` | TRÁNH | nghe kiến trúc nhưng không có ranh giới — đường dẫn tới `utils` thứ hai |

> [!IMPORTANT]
> `model` bị cấm ở đây nhưng **xuất hiện trong ví dụ của doc chính thức**:
> `go.dev/doc/modules/layout` minh hoạ `internal/ auth/ metrics/ model/`. Tức lệnh cấm `model`
> là luật **riêng của repo này, chặt hơn** Go team, vì trong thực tế `model/` thoái hoá thành
> struct trần không hành vi + validation lẫn lộn. Nếu bạn thấy mâu thuẫn với go.dev: không mâu
> thuẫn đâu, chỉ là ta chọn chặt hơn — và `namingcheck` thì fail thật.

`checks/namingcheck` cũng miễn kiểm tra cho: `.git`, `node_modules`, `testdata`, thư mục bắt đầu
bằng `.`, file `*.pb.go`, path chứa `go_generated`. Lưu ý `checks/` là **một module riêng**
(`checks/go.mod` → `github.com/example/go-fullstack-checks`): build từ gốc repo fail
`cannot find main module`, phải `cd checks` rồi build.

```powershell
cd checks; go build -o namingcheck.exe .\namingcheck; cd ..
.\checks\namingcheck.exe .\template
# namingcheck: OK — .\template tuân thủ quy ước
```

Bổ sung song song trong [`template/.golangci.yml`](../../template/.golangci.yml) (`default: standard`
= errcheck, govet, ineffassign, staticcheck, unused, cộng `revive` với rule `exported` và
`package-comments`, formatters `gofumpt` + `goimports`). Lint bắt cái đã có luật viết;
`namingcheck` bắt cái Go toolchain không bao giờ phàn nàn — và ngược lại.

---

## `golang-standards/project-layout` ≠ chuẩn của Go team

| | `golang-standards/project-layout` | Khuyến nghị của Go team |
| --- | --- | --- |
| Bản chất | **Thoả thuận cộng đồng**, tự nhận trong README: *"NOT an official standard defined by the core Go dev team"* · 56.766 sao | Doc chính thức của Go team: <https://go.dev/doc/modules/layout> |
| Có cơ chế ép? | Không. Không có gì trong spec hay `go` command enforce nó | `internal/` **có** cơ chế ép: bộ compile từ chối import chéo module |
| Đề xuất | `cmd/`, `internal/`, `pkg/`, `api/`, `docs/`… (danh sách đầy đủ đọc trong README repo) | `cmd/`, `internal/`, package ở gốc, module = một đơn vị phát hành |

Điểm khác nhau thực dụng:

- **`pkg/`**: repo cộng đồng coi là bắt buộc cho code public. Không dùng nó cho module đơn lẻ — tên module đã là namespace. Để `pkg/` cạnh
  `internal/` thì sau 6 tháng không ai nhớ cái nào thuộc hợp đồng. → **Mặc định: không có `pkg/`.**
- **`api/`** với `api/v1/order.proto`: có nghĩa cho hệ đa ngôn ngữ. Một service Go thuần thì
  version nằm trong route (`POST /v1/users`, xem [`template/internal/httpapi/server.go`](../../template/internal/httpapi/server.go)),
  không cần tầng thư mục `api/v1/`.
- **`configs/`**: Go đọc config từ env/cờ lúc chạy. Một thư mục `configs/` toàn YAML thường thành
  nơi cất config mẫu không ai dùng — và là cách phổ biến nhất để lộ secret thật vào git.
- **`third_party/`**: Go đã có cơ chế riêng cho code của người khác — module + proxy. Không copy
  vendor vào thư mục tay nữa.

Repo đã theo `project-layout` thì đừng dọn một mình: layout sai nhưng nhất quán vẫn tốt hơn layout đúng
nhưng nửa nọ nửa kia.

## Khi nào tách package, khi nào gộp lại

Luật nền: **bắt đầu phẳng.** Ba file trong một package vẫn là một package (điều A.5 trong
[luật bất di bất dịch](../00-luat-bat-di-bat-dich.md)). Package không phải folder — nó là đơn vị
truy cập và đơn vị compile.

**Tách khi có một trong các bằng chứng sau:**

1. Cần giấu API thật — thứ không nên thuộc hợp đồng → xuống `internal/`.
2. Có vòng import *thật* đang hình thành (không phải vòng tưởng tượng do đặt type chung một chỗ).
3. Một nhóm code có dependency khác hẳn: phần `net/http` tách khỏi phần `database/sql`, để test
   nghiệp vụ không phải dựng server.
4. Cần compile-time enforcement cho việc ai được gọi ai — lý do mạnh nhất và hay bị bỏ qua: Go không
   có access modifier cấp module, nên `internal/` + ranh giới package *là* kiến trúc.
5. Tái sử dụng sang binary/dự án khác → tách **module riêng**, không phải package public trong module này.

**Gộp lại khi thấy:** package 40 dòng một caller duy nhất; tên package phải giải thích bằng comment
("`manager` quản lý các thứ liên quan tới job"); hai package luôn sửa cùng một PR; hoặc bạn chữa
import vòng bằng cách đẻ package `types/` chứa toàn struct trần.

### Dấu hiệu "architecture astronaut" trong Go

- Repository interface cho mọi struct, mỗi cái đúng một implementation, không test nào cần fake
  → abstraction trả phí mà không mua gì.
- `base/`, `entity/`, `dto/`, `vo/`, `mapper/` — tầng thư mục mô phỏng Java, trong khi Go tái dùng bằng
  nhúng struct và interface nhỏ khai báo ở nơi dùng.
- `internal/framework/` tự viết DI container, router, config binder khi stdlib đã có `ServeMux` với
  pattern method; generic cho hai call site trùng nhau 12 dòng.
- Handler `func Handle(w, r)` 200 dòng chứa hết nghiệp vụ, bên dưới vẫn có `Service`/`Repository` rỗng
  tuếch — kiến trúc trên giấy.
- Cổng abstraction "sau này đổi DB không đụng core" trong khi query đã là SQL riêng của Postgres: đổi
  DB thật vẫn viết lại hết, chỉ thêm một tầng phải đọc.

Phép thử thực tế: xoá package đi thì dự án có hỏng gì không? Nếu câu trả lời chỉ là "bớt một tầng
import" → package đó không nên tồn tại.

---

## Cây thực tế: API + worker + admin desktop + migrations + sqlc + web

Lấy [`template/`](../../template) làm hạt nhân rồi mở rộng — comment nào ghi "có trong template" là thứ
đã tồn tại, còn lại là phần thêm:

```text
shop/
├── go.mod                                   # module github.com/acme/shop; go 1.26
├── go.sum
├── .golangci.yml                            # luật lint, chạy ở CI, không chạy bằng lời nhắc
├── Makefile                                 # make lint / make test / make build
├── sqlc.yaml                                # config generator, đặt gốc để CI tìm thấy không cần đoán
├── cmd/
│   ├── api/main.go                          # HTTP API (mẫu: template/cmd/api/main.go)
│   ├── worker/main.go                       # chạy job, cùng internal/core, KHÔNG cùng binary
│   └── admin-desktop/main.go                # Wails v3: webview + binding vào core
├── internal/
│   ├── core/
│   │   ├── user.go                          # Service + interface Store khai báo ngay đây
│   │   ├── user_test.go                     # fakeStore ở trong package test — không mock lib
│   │   ├── order.go
│   │   └── invoice.go
│   ├── httpapi/
│   │   ├── server.go                        # mux + middleware, handler mỏng
│   │   ├── user_handler.go
│   │   └── server_test.go
│   ├── store/
│   │   ├── memory.go                        # impl in-process cho test/demo (có trong template)
│   │   ├── postgres.go                      # pgx pool + implement core.Store
│   │   ├── query/
│   │   │   ├── user.sql                     # SQL nguồn — cái ta sửa tay
│   │   │   └── order.sql
│   │   └── sqlcgen/                         # CODE SINH: cấm sửa tay, commit để CI reproduce
│   ├── job/                                 # khai báo task + scheduler, không import net/http
│   ├── desktop/                             # struct binding cho webview, gọi core thẳng
│   ├── config/
│   └── telemetry/
├── migrations/
│   ├── 00001_create_users.sql                 # số thứ tự + hành động (luật "Migration" trong PDF gốc)
│   └── 00002_add_orders.sql
├── web/                                     # frontend, build ra web/dist, nhúng vào desktop
│   ├── package.json
│   └── src/
├── build/                                   # icon, Windows manifest, macOS Info.plist
├── checks/
│   └── namingcheck/main.go                  # luật chạy được (đã tồn tại trong repo này)
├── scripts/                                 # dev-only, không phải code production
├── deploy/
│   ├── Dockerfile                           # multi-stage: builder dùng go1.27.5, runtime scratch
│   └── compose.yaml
└── .github/workflows/ci.yaml                # gofmt → vet → lint → test -race → build
```

Ba quyết định trong cây này nên hiểu lý do, nếu không bạn sẽ bị lôi ngược lại:

**1. `sqlcgen/` là package con của `store/`, không ngang hàng với `core/`.** Code sinh chỉ xuất hiện ở
rìa: `store` bọc `sqlcgen` phía sau `core.Store`, nên core không bao giờ import tên hàm SQL. Đổi query
= đổi một file `.sql` + chạy `sqlc generate`; core và test core không đổi.

**2. `worker` và `api` là hai binary, một module, một `internal/core`.** Đừng tách hai module để
"isolated deployment": hai module = hai bản sao type `User` = một cuộc chiến chuyển đổi kiểu vĩnh viễn.

**3. `web/` là một đơn vị build riêng, không phải "static asset của Go".** Nhúng `web/dist` bằng `embed`
thì được, nhúng `node_modules` thì không. Ghi rõ trong Makefile rằng `make build` phải chạy
`npm run build` trước — nếu không bạn sẽ debug một frontend cũ hơn code ba tiếng.

---

## Nguồn đã đối chiếu

- <https://go.dev/doc/modules/layout> — "Organizing a Go module": basic package, basic command,
  `internal/` cho package hỗ trợ, `cmd/` convention cho mixed repo, layout server project,
  khuyến nghị tách package dùng chung ra module riêng.
- <https://go.dev/doc/effective_go> — mục *Package names*: single-word lowercase, không underscore/
  mixedCaps, package name = base name của thư mục (`encoding/base64` → `base64`), ưu tiên ngắn.
- <https://github.com/golang-standards/project-layout> — 56.766 sao
  ([`sources/gh-golang-standards_project-layout.json`](../sources/gh-golang-standards_project-layout.json),
  `pushed_at` 2026-04-28). Câu "NOT an official standard defined by the core Go dev team" lấy từ
  README gốc (`raw.githubusercontent.com/.../master/README.md`, tải từ máy này 30/12/2026).
- <https://go.dev/doc/modules/layout> — chính repo đó cũng dẫn tới trang này: "the core Go team provides
  a great set of general guidelines", và trang đó có sẵn `internal` + `cmd`.
- <https://go.dev/doc/modules> · <https://go.dev/doc/code> — module, package path.
- <https://github.com/wailsapp/wails> — v3.2.0, 37.469 sao (theo FICTIONS + `sources/gh-wailsapp_wails.json`).
- <https://github.com/sqlc-dev/sqlc> · <https://github.com/pressly/goose> ·
  <https://github.com/jackc/pgx> — tool trong cây fullstack, số sao lấy từ `docs/sources/gh-*.json`.
- <https://github.com/golangci/golangci-lint> — v2.16.0; trên máy này `golangci-lint --version`
  báo `2.16.0 built with go1.26.4`.
- [`docs/FICTIONS-VA-SU-THAT.md`](../FICTIONS-VA-SU-THAT.md) — version Go/Wails, danh sách
  package tên cấm do `namingcheck` thực thi.
- [`checks/namingcheck/main.go`](../../checks/namingcheck/main.go) — regex `rePkgName`, map
  `pkgForbidden`, và các rule ID in ra lỗi: `pkg-name`, `pkg-forbidden`, `pkg-dir-mismatch`,
  `one-pkg-per-dir`, `file-name`, `export-doc`, `export-doc-prefix` (thêm `parse` khi file không parse được).
  Output thật chạy trên máy: `namingcheck: OK — .\template tuân thủ quy ước`.
- [`template/`](../../template) — cây thật: `cmd/api`, `internal/{core,httpapi,store}`,
  `go.mod` ghi `go 1.26`, kèm [`.golangci.yml`](../../template/.golangci.yml).
