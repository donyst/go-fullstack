# 07c · App desktop bằng Go (Wails v3) — kiểm chứng bằng scaffold thật

Kiểm chứng 30/12/2026 trên windows/amd64, Go 1.26.4 + toolchain 1.27.5, Wails CLI **v3.2.0**.
Wails không kèm Chromium — nó dùng webview của hệ điều hành.

## Đã chạy thật, output thật

```text
> go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
exit=0                       # module path ĐÚNG, binary wails3.exe ra đời

> wails3 version
v3.2.0

> wails3 doctor
Wails v3.2.0 › Wails Doctor
 ▀ Scanning system - Please wait (this may take a long time)...

> wails3 version --sysinfo
ERROR  flag provided but not defined: -sysinfo
```

> [!WARNING]
> **`wails3 version --sysinfo` không tồn tại ở v3.2.0.** Dùng `wails3 version` hoặc `wails3 doctor`.
> Nguyên tắc rút ra từ chính phiên soạn tài liệu này: trước khi tin một lệnh CLI, chạy `<lệnh> --help`
> — 5 giây, tiết kiệm một buổi chiều debug theo hướng dẫn sai.

## `wails3 init` — cây thư mục THẬT (không phải tự bày)

Chạy thật: `wails3 init -n demo -t react -mod example.com/demo -d <dir>` → exit 0.

```text
demo/
  main.go                  # package main: application.New(...) + app.Run()
  greetservice.go          # service expose sang JS — đặt ở ROOT
  go.mod  go.sum
  Taskfile.yml             # KHÔNG có wails.json: v3 dùng Taskfile + build/config.yml
  frontend/                # KHÔNG phải web/
    index.html
    package.json           # deps: @wailsio/runtime, react, react-dom
    vite.config.ts  tsconfig.json
    src/App.tsx  src/main.tsx
    public/
    dist/                  # mục tiêu của //go:embed
  build/
    config.yml             # metadata app (tên, bản quyền, icon)
    Taskfile.yml           # + windows/ darwin/ linux/ ios/ android/, mỗi cái một Taskfile
    windows/{nsis,msix,icon.ico,info.json,wails.exe.manifest}
    darwin/{Info.plist,icons.icns,Assets.car}
    linux/{appimage,nfpm}
  .gitignore
```

Ba chỗ tài liệu (gồm cả bản nháp đầu của chính file này) hay đoán sai:

| Hay bị nói | Thực tế v3.2.0 |
| --- | --- |
| `web/` cho frontend | **`frontend/`** |
| `wails.json` ở root | **`Taskfile.yml` + `build/config.yml`** |
| Service nằm trong package riêng | nằm ở **root package main** (`greetservice.go`) |

### Template có sẵn (`wails3 init -l`)

```text
vanilla     Vanilla + TypeScript + Vite   ← default
vanilla-js  Vanilla + JavaScript + Vite
react       React + TypeScript + Vite
react-js    React + JavaScript + Vite
vue  ·  vue-js  ·  svelte  ·  svelte-js  ·  ios
```

`react` kéo theo `@wailsio/runtime` **3.2.0** — khớp version CLI. Ghim cả hai cùng số.

## API thật, chép từ scaffold đã build

```go
package main

import (
    "context"
    "embed"
    "log"

    "github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

// AppService là struct thường; Wails sinh binding JS từ method của nó.
type AppService struct{ svc *core.Service }

func (a *AppService) ListUsers(ctx context.Context) ([]core.User, error) {
    return a.svc.List(ctx)   // không đặt nghiệp vụ ở đây
}

func main() {
    app := application.New(application.Options{
        Name:        "MyApp",
        Description: "Admin desktop",
        Services: []application.Service{
            application.NewService(&AppService{svc: core.NewService(store.New())}),
        },
        Assets: application.AssetOptions{
            Handler: application.AssetFileServerFS(assets),
        },
        Mac: application.MacOptions{
            ApplicationShouldTerminateAfterLastWindowClosed: true,
        },
    })

    app.Window.NewWithOptions(application.WebviewWindowOptions{
        Title: "MyApp", Width: 1000, Height: 618,
        BackgroundColour: application.NewRGB(6, 7, 15),
        URL:              "/",
    })

    if err := app.Run(); err != nil {
        log.Fatal(err)
    }
}
```

Ba cái từng viết sai trong bản nháp: `RegisterIpcCallable(...)`, `NewLocalDirAssetHandler`,
`Assets` kiểu con trỏ. Bản thật dùng **`Services: []application.Service{application.NewService(&X{})}`**
và **`application.AssetFileServerFS(assets)`** với `//go:embed all:frontend/dist`
(`all:` cần để embed cả file bắt đầu bằng `_` hoặc `.`).

## Kiến trúc khi desktop + API dùng chung core

```text
myapp/
  main.go                  # binary desktop (wails3 dev / task build)
  cmd/api/main.go          # binary HTTP API
  internal/core/           # NGHIỆP VỤ: cả hai dùng chung
  internal/store/          # DB
  internal/httpapi/        # handler REST
  internal/desktop/        # (tuỳ chọn) gom service khi có hơn ~2 cái
  frontend/                # web + desktop dùng chung
  build/  Taskfile.yml
```

Quy tắc bất biến: **`internal/core` không import Wails.** Chỉ lớp ngoài cùng biết `pkg/application`.
Scaffold gốc đặt service ở root package `main`; khi có nhiều service thì dời vào `internal/desktop/`
— `application.NewService()` nhận con trỏ tới kiểu bất kỳ, không bắt buộc ở main.

Nếu core import Wails thì mất khả năng chạy web API, tức mất luôn lý do tách lớp.

## `wails3 mcp` — thứ docs cũ chưa nhắc

```text
> wails3 mcp --help
wails mcp - Run the Wails project MCP server
  -http        Use Streamable HTTP instead of automatic transport selection
  -port int    HTTP port (0 chooses a free loopback port)
  -root string ...
```

Wails có MCP server riêng cho project — cùng hướng với `gopls mcp`: agent tra được task/config của
chính dự án thay vì đoán. Đáng bật nếu đội dùng agent viết app desktop. (Mới chỉ xem `--help`.)

## Chọn version nào

`go list -m -versions github.com/wailsapp/wails/v3` (proxy, 30/12/2026):

```text
v3.0.0  v3.1.0  v3.2.0                    ← bản ổn định
v3.3.0-nightly.20261226 ... 20261229      ← nightly ra hằng ngày
```

- Ổn định mới nhất: **v3.2.0** (proxy `Time` 2026-12-23T20:25:08Z = 24/12 giờ VN).
- **Không tồn tại v3.3.1.** Chuỗi "v3.3.1" trên blog Wails là version của linter `exhaustruct`
  trong mục changelog. Luôn verify bằng `go list -m -versions <module>`.
- `wailsapp/wails` ~37,5k sao, push 30/12/2026.
- Ghim version cụ thể, đừng `@latest` — nightly đang chạy hằng ngày:

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
```

## Wails vs Electron — đánh đổi thật

| | Wails v3 | Electron |
| --- | --- | --- |
| Webview | hệ điều hành (WebView2 / WebKit / WebKitGTK) | Chromium nhúng |
| Dung lượng | nhỏ (không kèm Chromium) | hàng chục MB |
| RAM | thấp hơn | cao hơn |
| Hành vi render | **khác nhau giữa OS** | nhất quán |
| Gọi Go | trực tiếp qua binding sinh tự động | phải qua Node main process |
| Windows | cần WebView2 runtime | không cần gì thêm |

Wails rẻ hơn nhiều nhưng **không** kiểm soát được version renderer. UI dùng CSS/JS tính năng mới thì
bắt buộc test cả ba nền tảng. Electron trả dung lượng để lấy nhất quán — trade-off, không phải ai hơn.

## Windows: mấy thứ sẽ làm mất thời gian

- **WebView2 Runtime**: Win11 có sẵn; Win10/LTSC có thể thiếu → `wails3 doctor` sẽ báo.
- **`frontend/dist` phải tồn tại trước khi build Go**, vì `//go:embed all:frontend/dist` fail ngay ở
  bước compile nếu thư mục chưa có. Dùng `wails3 dev` / `task build` thay vì chạy npm tay.
- **CGO**: Wails core không bắt buộc. Nhưng kèm `mattn/go-sqlite3` thì cần MinGW-w64;
  muốn sạch CGO → `modernc.org/sqlite`.
- **Binary chưa ký** ăn SmartScreen/antivirus. Đã có sẵn `wails3 signing` / `sign` / `entitlements`.
- **Đường dẫn dữ liệu**: `os.UserConfigDir()` (%AppData%), đừng ghi vào thư mục install.
- Scaffold sinh sẵn `build/docker/Dockerfile.server` + task `build:server` (build web server từ cùng
  codebase) — chưa chạy thật nên chưa khuyến nghị mạnh.

## Khi nào KHÔNG nên dùng Wails

- Cần UI native thật sự (menu hệ điều hành, accessibility sâu) → Flutter desktop / .NET.
- Chạy headless trên server → sai công cụ, dùng API.
- Team chưa có web frontend nào → thêm React/TS là thêm hai stack để vận hành.
- App chỉ là form cấu hình → CLI hoặc TUI rẻ hơn nhiều.

## Nguồn đã kiểm chứng

- `go install .../wails3@v3.2.0` → exit 0; `wails3 version` → `v3.2.0`; `wails3 doctor` chạy được;
  `wails3 version --sysinfo` báo flag không hợp lệ.
- `wails3 --help` (subcommands), `wails3 init --help` (cờ `-n -t -mod -d -l`), `wails3 init -l`
  (9 template), `wails3 mcp --help`.
- **`wails3 init -n demo -t react -mod example.com/demo -d ...` → exit 0.** Cây thư mục, `main.go`,
  `greetservice.go`, `frontend/package.json`, `Taskfile.yml` chép nguyên văn từ scaffold tạo ra.
  Ghi chú: `-d` được hiểu là **thư mục cha**, CLI tự tạo thêm thư mục con theo tên project
  (`-d ...\demo` + `-n demo` → `...\demo\demo`).
- `go list -m -versions github.com/wailsapp/wails/v3`; `proxy.golang.org/.../v3/@latest` → v3.2.0.
- Chưa kiểm chứng: chạy thật `wails3 mcp`, `wails3 build`/`dev` (cần Node + WebView2 pipeline),
  FluidUI (`wails3 constructor`, CLI tự nhãn *experimental*), ngày ra v3.0.0.
