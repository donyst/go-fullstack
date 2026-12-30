# Ranh giới & dependency

Kiến trúc trong Go đo bằng **hướng của mũi tên import**, không bằng số thư mục. Đọc ngược được
mũi tên là đọc được kiến trúc:

```powershell
# Ai import ai, in ra cho module hiện tại (chạy trong template/, go1.26.4):
go list -f "{{.ImportPath}} -> {{.Imports}}" ./...
```

Output thật (rút gọn prefix `github.com/example/go-fullstack-template` thành `...` cho vừa dòng):

```text
github.com/example/go-fullstack-template/cmd/api -> [context errors flag .../internal/core .../internal/httpapi .../internal/store log/slog net net/http net/http/pprof os os/signal syscall time]
github.com/example/go-fullstack-template/internal/core -> [context crypto/rand encoding/hex errors fmt strings time]
github.com/example/go-fullstack-template/internal/httpapi -> [encoding/json errors .../internal/core log/slog net/http time]
github.com/example/go-fullstack-template/internal/store -> [context fmt .../internal/core sync]
```

Bốn dòng đó *là* kiến trúc, không cần ai vẽ: `core` chỉ phụ thuộc stdlib (không `net/http`, không
`database/sql`), còn `store` và `httpapi` đều mũi tên vào `core`. Muốn soi dependency transitif của
một package: `go list -deps ./internal/core`.

## Luật hướng

1. **Core không biết gì về HTTP, JSON, DB, CLI.** Không `net/http`, không `database/sql`,
   không `os.Getenv`, không `log/slog` trong [`template/internal/core/user.go`](../../template/internal/core/user.go).
   Lý do không phải "sạch sẽ": nếu core import `net/http` thì mỗi test nghiệp vụ phải dựng server,
   và nghiệp vụ không dùng lại được cho worker hay app desktop.
2. **Handler mỏng.** [`template/internal/httpapi/server.go`](../../template/internal/httpapi/server.go)
   chỉ làm ba việc: parse → gọi `s.svc` → encode. Validation nghiệp vụ (email có `@`) nằm ở
   `core.Create`, không nằm ở handler — vì CLI sẽ parse theo cách khác nhưng phải cùng một luật.
3. **Repository ở ngoài.** [`template/internal/store/memory.go`](../../template/internal/store/memory.go)
   import core, không ngược lại. Cái biết nhiều phụ thuộc cái biết ít.
4. **Dependency chảy vào trong, dữ liệu chảy ra ngoài.** `main.go` là nơi duy nhất biết mọi tầng.

```mermaid
flowchart TD
    MAIN["cmd/api/main.go (duy nhất biết hết)"] --> API["internal/httpapi (handler mỏng)"]
    MAIN --> STORE["internal/store (pgx, sqlc)"]
    MAIN --> DESK["internal/desktop (binding Wails)"]
    API -->|"gọi interface"| CORE["internal/core (nghiệp vụ thuần)"]
    DESK -->|"gọi interface"| CORE
    STORE -->|"import type + sentinel error"| CORE
    CORE -->|"khai báo interface Store"| I["core.Store (1-3 method)"]
    STORE -.->|"implements"| I
    EXT["Postgres / Redis"] --> STORE
    API --> X["net/http (stdlib)"]
```

Nét đứt = "đáp ứng interface" chứ không phải import. Interface nằm **bên trong** core, không nằm
trong `store`: core quyết định nó cần gì, DB không quyết định core là gì.

## DI kiểu Go: constructor, không framework

Pattern của template — không đăng ký toàn cục, không reflection:

```go
// Package core: khai báo cái nó cần, không khai báo cái nó dùng để làm gì.
type Store interface {
	Get(ctx context.Context, id UserID) (User, error)
	Save(ctx context.Context, u User) error
}

type Service struct {
	store Store
	now   func() time.Time // đồng hồ tiêm được -> test deterministic
}

// NewService là DI container của bạn.
func NewService(store Store) *Service { return &Service{store: store, now: time.Now} }
```

```go
// cmd/api/main.go: wiring thật, đúng một chỗ, đọc từ trên xuống là hiểu cả đồ thị.
st := store.NewMemory()
svc := core.NewService(st)
api := httpapi.NewServer(svc, log)
```

Vì sao đủ tốt mà không cần framework:

- Dây sai = lỗi biên dịch hoặc lỗi ngay dòng khởi tạo. DI framework đẩy nó vào `reflect` và bạn đọc
  stack trace dài hơn để tìm lại đúng dòng đó.
- Thứ tự tạo/huỷ tài nguyên tường minh (`defer db.Close()` ngay sau chỗ mở), không phải lifecycle hook.
- Không `init()` giấu state toàn cục — thứ khiến `go test -run X` chạy khác `go test ./...`.

**Khi nào DI framework đáng dùng** — chỉ khi có đủ dấu hiệu:

| Tình huống | uber-go/fx | google/wire |
| --- | --- | --- |
| Dependency nhiều tới mức `main()` wiring dài hơn cả nghiệp vụ, cần teardown theo thứ tự đảo | có lý do | không cần tới |
| Graph dựng lúc chạy, dependency chọn động theo config / multi-tenant | có lý do | không làm được (sinh code tĩnh) |
| Đồ thị dựng 1 lần ở `main()`, đọc hết trong một màn hình | **không** | **không** |
| Plugin/CLI tự đăng ký module, cần vòng đời start/stop | có lý do | không có |

[`google/wire`](https://github.com/google/wire) sinh code tĩnh (bạn đọc được file kết quả, không có
magic lúc chạy). [`uber-go/fx`](https://github.com/uber-go/fx) dựng graph lúc chạy kèm vòng đời
module. Cả hai đều là dependency ngoài → phải xin trước theo luật E.23 của
[00-luat](../00-luat-bat-di-bat-dich.md).

> [!WARNING]
> Dấu hiệu dùng DI framework sai: nó giải quyết *số lượng dependency* bằng cách tăng *số tầng gián tiếp*.
> Vài constructor dài vài dòng thì fx/wire chỉ đổi code dễ đọc lấy annotation dài hơn. Chỉ đáng khi bạn
> thật sự cần vòng đời module hoặc graph dựng động.

## Import cycle: vì sao xảy ra và cách thoát

Compiler Go **không có forward declaration và không cho phép vòng khởi tạo package**: A cần B compile
xong, B cần A. Nên đây là lỗi build, không phải cảnh báo. Tái hiện thật trên go1.26.4 — module tạm
`cyc` với `core/u.go`, `store/m.go` (import core), và `core/u_test.go` (import store); chạy
`go test ./...`, output nguyên văn:

```text
# cyc/core
package cyc/core
	imports cyc/store from u_test.go
	imports cyc/core from m.go: import cycle not allowed in test
FAIL	cyc/core [setup failed]
?   	cyc/store	[no test files]
FAIL
```

**Cách thoát chuẩn: khai báo interface ở phía DÙNG.** Đây đúng là cách template đã làm. Core khai báo
`Store` với 2 method nó cần; `store` import `core` để lấy type nghiệp vụ + sentinel error. Hướng
dependency do đó chỉ đi một chiều: `store → core`, `httpapi → core`.

```go
// template/internal/store/memory.go — store biết core, core không biết store.
func (m *Memory) Get(_ context.Context, id core.UserID) (core.User, error) {
	u, ok := m.users[id]
	if !ok {
		return core.User{}, fmt.Errorf("store.get %s: %w", id, core.ErrUserNotFound)
	}
	return u, nil
}

var _ core.Store = (*Memory)(nil) // assertion biên dịch: Memory đáp ứng core.Store
```

Hệ quả trực tiếp cho test, ghi nguyên văn trong comment của
[`template/internal/core/user_test.go`](../../template/internal/core/user_test.go):

> `internal/store` import `internal/core`, nên test của core không được import `internal/store`
> (sẽ thành import cycle). Core chỉ phụ thuộc interface `Store` của chính nó, nên test cũng chỉ cần
> một implementation tối giản.

```go
package core

// fakeStore khai báo NGAY trong package test. Không mock/, không gomock, không testify.
type fakeStore struct {
	saved map[UserID]User
	err   error // đường tiêm lỗi để test nhánh lỗi
}

func (f *fakeStore) Save(_ context.Context, u User) error {
	if f.err != nil {
		return f.err
	}
	f.saved[u.ID] = u
	return nil
}
```

Ba lợi ích của fake-trong-package-test so với mock framework: fake là code Go thường (F12 nhảy được);
hành vi lỗi tiêm qua field `err` chứ không qua `.EXPECT().Times(1)` (mock kiểu đó biến test thành bản
sao của implementation); và không thêm dependency.

**Bảng thoát cycle** — thử theo thứ tự từ trên xuống:

| Cách | Khi nào | Giá phải trả |
| --- | --- | --- |
| Interface ở nơi dùng (mặc định) | Bên A chỉ cần 1–3 method của B | gần như không |
| Chuyển type chung xuống package "sâu hơn" (`core`) | Hai bên cùng cần một value type | phải giữ type đó ổn định |
| Callback thay interface (`now func() time.Time`) | Chỉ cần một hàm, không cần cả interface | thêm một field, nhưng test tốt hơn hẳn |
| Tách interface sang package `xxxapi` | Hai domain ngang hàng, cả hai đều import | package chỉ-toàn-interface thường là dấu hiệu ranh giới đặt sai |
| Generics ở signature | Caller đã biết kiểu, không muốn boxing | lỗi infer khó đọc |
| Bỏ dependency luôn (copy 20 dòng) | Dependency chỉ để dùng một hàm | lặp code — thường vẫn rẻ hơn nuôi một dependency |

> [!IMPORTANT]
> Đừng "sửa" cycle bằng cách nhét mọi struct vào package `model/` rồi cho tất cả import `model/`.
> `model` bị [`checks/namingcheck`](../../checks/namingcheck/main.go) cấm chính vì biến thể này: bạn
> xoá được mũi tên vòng nhưng đổi lấy một bãi không ranh giới. Sửa cycle là sửa **hướng**, không phải
> sửa tên thư mục.

## Versioning module

### `/v2` suffix — chỗ dễ hiểu sai nhất

Major version lớn hơn 1 **đổi module path**, tức đổi đường dẫn import:

```text
module github.com/acme/mymodule        # tag v1.x
module github.com/acme/mymodule/v2     # tag v2.0.0  ← path khác, repo có thể vẫn một
```

Doc [module reference](https://go.dev/ref/mod) ("Major version suffixes") nói thẳng: *"Starting with
major version 2, module paths must have a major version suffix like `/v2` that matches the major
version"* — và *"Major version suffixes are not allowed at major versions v0 or v1"*. `go.dev/doc/modules/version-numbers`
còn ghi rõ đây là lý do người tiêu dùng phải cập nhật mọi chỗ import. Nghĩa thực hành:

- **v0 → v1 không đổi path**, và không được gắn `/v2` khi đang ở v0/v1. v0 không cam kết ổn định; ai nâng
  v0→v1 tự chịu việc sửa code.
- **v2 không phải "một bản nâng cấp", là một module khác dùng chung repo.** Suffix tồn tại để *import
  compatibility rule* còn đúng: cùng import path thì phải tương thích ngược. v1 và v2 song song hợp lệ.
- **Tag phải khớp path:** module path kết thúc `/v2` ↔ tag `v2.3.1`. Hai câu trong ref/mod là ràng buộc
  đầy đủ: suffix *required* từ major 2, và *not allowed* ở v0/v1.
- **Đừng lên v2 cho API internal.** Code trong `internal/` đổi thẳng, không ai import từ ngoài — tạo
  `internal/v2/` là thuê thêm bảo trì cho không.

### Semver, và semver trong Go hơi khác

| Mức | Tín hiệu | Ràng buộc thật trong Go |
| --- | --- | --- |
| patch `v1.2.3` | chỉ bug fix, không đổi API công khai, không đổi dependency | nâng tự do |
| minor `v1.3.0` | thêm hàm/method/field/type mới | **vẫn có thể phá vỡ**: thêm method vào interface phá mọi implementation bên ngoài; struct literal không ghi tên field (`User{"a","b"}`) vỡ khi thêm field |
| major `v2.0.0` | phá API công khai | đổi module path, thành module mới |

Vì minor không an toàn tuyệt đối như lời quảng cáo, luật thực dụng cho app: **commit `go.mod` +
`go.sum` và ghim version**, không `-u` trong build, autobump chỉ ở mức patch
(khuyến nghị của repo này, chưa kiểm chứng bằng chính sách ngoài).

### `go mod tidy` và tối minor dependency

Usage thật trên máy này (go1.26.4, từ `go help mod tidy`):

```text
usage: go mod tidy [-e] [-v] [-x] [-diff] [-go=version] [-compat=version]
```

```powershell
go mod tidy                # thêm module thiếu, bỏ module thừa, dọn go.sum
go mod tidy -diff          # chỉ báo "chưa tidy", exit != 0 -> dùng trong CI
go mod tidy -compat=1.25   # giữ thêm checksum để `go` bản 1.25 vẫn tải được module graph
```

Tidy **không hạ version**. Muốn hạ: `go get example.com/dep@v1.2.3` rồi tidy lại. Mặc định tidy
hành xử như thể `-compat` được đặt bằng bản đứng ngay trước `go` directive trong go.mod.

Đo độ sâu transitif *trước* khi thêm bất cứ thứ gì:

```powershell
go mod graph | Select-String "example-dep@"   # nó kéo theo những gì
go list -m -u all                             # cái nào đang lạc hậu
```

Thứ tự ưu tiên theo luật E: **stdlib → tool đã có trong project → lib nhỏ có kiểm soát**.
`ServeMux` với pattern method (`"POST /v1/users"`, có sẵn từ Go 1.22, dùng thật trong template) không
phải dependency. Framework thì có — và `go mod graph` sẽ cho biết bao nhiêu. Độ sâu transitif là thứ bạn
bảo trì suốt đời; thứ nó mua được thường nhỏ hơn nhiều.

Cổng cuối, không thương lượng (`rules/go-rules.md` đã ghi, và AI cũng phải chạy đúng cổng này):

```powershell
gofmt -l .
go vet ./...
golangci-lint run
go build ./...
go test -race ./...     # Windows: cần CGO + gcc, xem docs/01-nen-tang/toi-thieu-hoa-go.md
govulncheck ./...
```

---

## Nguồn đã đối chiếu

- [`template/internal/core/user.go`](../../template/internal/core/user.go) — interface `Store` khai báo
  ở nơi dùng, `NewService(store Store)`, field `now func() time.Time`, sentinel `ErrUserNotFound`.
- [`template/internal/core/user_test.go`](../../template/internal/core/user_test.go) — `fakeStore` nằm
  trong package test, kèm comment giải thích import cycle (trích nguyên văn ở trên).
- [`template/internal/store/memory.go`](../../template/internal/store/memory.go) — `store` import
  `core`; `var _ core.Store = (*Memory)(nil)`.
- [`template/internal/httpapi/server.go`](../../template/internal/httpapi/server.go) — handler mỏng,
  `mux.HandleFunc("POST /v1/users", …)`, `r.PathValue("id")`.
- [`template/cmd/api/main.go`](../../template/cmd/api/main.go) — wiring một chỗ, `run()` tách khỏi `main()`.
- [`checks/namingcheck/main.go`](../../checks/namingcheck/main.go) — cấm `model`, `shared`, `base`.
- [`docs/00-luat-bat-di-bat-dich.md`](../00-luat-bat-di-bat-dich.md) — luật A.3, C.13, E.23, E.25.
- <https://go.dev/doc/modules/version-numbers> — major > v1 đổi module path; định nghĩa patch/minor/major;
  v0 không cam kết ổn định.
- <https://go.dev/doc/modules/layout> — giữ logic server trong `internal/`; package chia sẻ được thì tách
  ra module riêng.
- <https://go.dev/doc/modules/gomod-ref> · <https://go.dev/ref/mod#workspaces> — directive trong go.mod.
- <https://github.com/uber-go/fx> · <https://github.com/google/wire> — HEAD 200, kiểm tra từ máy này 30/12/2026.
- [`docs/FICTIONS-VA-SU-THAT.md`](../FICTIONS-VA-SU-THAT.md) — go1.27.5 stable, go1.26.12 hỗ trợ song song,
  máy soạn go1.26.4 windows/amd64, golangci-lint v2.16.0.
