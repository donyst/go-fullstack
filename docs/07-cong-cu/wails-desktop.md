# 07c · App desktop bằng Go (Wails v3) — đã kiểm chứng trên Windows

Kiểm chứng 30/12/2026 trên máy windows/amd64, Go 1.26.4.

## Đã chạy thật, output thật

```text
> go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
exit=0                                    # cài được, module path ĐÚNG

> wails3 version
v3.2.0

> wails3 doctor
Wails v3.2.0 Wails Doctor
 ▀ Scanning system - Please wait (this may take a long time)...

> wails3 version --sysinfo
ERROR  flag provided but not defined: -sysinfo
       See 'wails version --help' for usage
```

> [!WARNING]
> **`wails3 version --sysinfo` không tồn tại ở v3.2.0.** Lệnh đúng là `wails3 version` và
> `wails3 doctor`. Tài liệu hay AI nào ghi `--sysinfo` là nhớ nhầm (cờ đó thuộc bản khác / plugin khác).
> Nguyên tắc chung: trước khi tin một lệnh CLI, chạy `<lệnh> --help` — 5 giây, tiết kiệm một buổi chiều.

## Chọn version nào

`go list -m -versions github.com/wailsapp/wails/v3` (proxy, 30/12/2026) cho thấy chuỗi release thật:

```text
v3.0.0  v3.1.0  v3.2.0            ← bản ổn định
v3.2.0-nightly.20261216 ...
v3.3.0-nightly.20261226..29       ← CHƯA có bản ổn định 3.3
```

- Bản ổn định mới nhất: **v3.2.0** (`Time` trên proxy 2026-12-23T20:25:08Z = 24/12 giờ VN).
- **Không tồn tại v3.3.1.** Chỉ có `v3.3.0-nightly.*`. Nếu thấy "Wails v3.3.1" ở đâu đó thì đó
  nhiều khả năng là version của linter `exhaustruct` (v3.3.1) bị đọc nhầm từ changelog.
- `wailsapp/wails` ~37,5k sao, push 30/12/2026 — còn maintain rất mạnh.
- Ghim version cụ thể, đừng `@latest` — 3.x đang ra rất nhanh:

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
```

## Cấu trúc dự án: desktop + API dùng chung core

```text
myapp/
  cmd/
    api/main.go          # binary HTTP API (chạy server)
    desktop/main.go      # binary Wails (app desktop)
  internal/
    core/                # NGHIỆP VỤ: cả hai binary dùng chung
    store/               # DB
    httpapi/             # handler REST
    desktop/             # binding: expose service cho JS
  web/                   # Vite + React/TS — dùng chung cho web lẫn desktop
  build/                 # asset, icon
  wails.json
  go.mod
```

Điểm quyết định: **`internal/core` không được import Wails.** Lớp `internal/desktop` chỉ là adapter
mỏng gọi core. Nếu core biết tới Wails thì bạn mất khả năng chạy web API — mất luôn lý do tách lớp.

```go
// internal/desktop/binding.go — lớp duy nhất chạm vào UI concern
package desktop

import "myapp/internal/core"

type App struct{ svc *core.Service }

func New(svc *core.Service) *App { return &App{svc: svc} }

// ListUsers được JS gọi qua IPC. Không có logic nghiệp vụ ở đây.
func (a *App) ListUsers(ctx context.Context) ([]core.User, error) {
    return a.svc.List(ctx)
}
```

```go
// cmd/desktop/main.go
package main

import (
    "myapp/internal/core"
    "myapp/internal/desktop"
    "myapp/internal/store"

    "github.com/wailsapp/wails/v3/pkg/application"
)

func main() {
    app := application.New(application.Options{
        Name:        "MyApp",
        Description: "Admin desktop",
    })
    app.Window.NewWithOptions(application.WebviewWindowOptions{
        Title: "MyApp", Width: 1200, Height: 800,
    }).RegisterIpcCallable(desktop.New(core.NewService(store.New())))
    _ = app.Run()
}
```

> [!IMPORTANT]
> Hai đoạn trên minh hoạ **hình dạng kiến trúc**, chưa compile được nguyên văn. Tên API chính xác của
> v3 (`AssetOptions`, `RegisterIpcCallable`, cách khai báo service) còn đổi giữa các bản — tra
> `go doc github.com/wailsapp/wails/v3/pkg/application` trên bản bạn cài, hoặc chạy `wails3 init` để
> lấy scaffold đúng rồi sửa theo cây ở trên. (Chưa chạy `wails3 init` trong phiên soạn này — chưa
> kiểm chứng cờ và template của nó.)

## Wails vs Electron — đánh đổi thật

| | Wails v3 | Electron |
| --- | --- | --- |
| Webview | của hệ điều hành (WebView2 / WebKit / WebKitGTK) | Chromium nhúng |
| Dung lượng bundle | nhỏ (không kèm Chromium) | hàng chục MB |
| RAM | thấp hơn | cao hơn |
| Hành vi render | **khác nhau giữa OS** | nhất quán |
| Gọi code Go | trực tiếp qua IPC | phải qua Node main process |
| Windows | cần WebView2 runtime | không cần gì thêm |

Wails rẻ hơn nhiều nhưng bạn **không** kiểm soát version renderer. UI dùng tính năng CSS/JS mới thì
bắt buộc test trên cả ba nền tảng. Electron trả giá dung lượng để lấy sự nhất quán — đó là trade-off,
không phải "ai tốt hơn".

## Windows: mấy thứ sẽ làm bạn mất thời gian

- **WebView2 Runtime**: Win11 có sẵn; Win10/LTSC có thể thiếu → kiểm tra bằng `wails3 doctor`.
- **CGO**: `mattn/go-sqlite3` cần MinGW-w64. Muốn thuần Go → `modernc.org/sqlite`.
- **Binary chưa ký** sẽ ăn cảnh báo SmartScreen/antivirus. Ký code là việc của bước release.
- **`web/dist` phải tồn tại** khi build desktop; dùng hook task của Wails thay vì chạy npm tay.
- **Đường dẫn dữ liệu**: dùng `os.UserConfigDir()` (%AppData%), đừng ghi vào thư mục install —
  Program Files cần quyền admin.

## Khi nào KHÔNG nên dùng Wails

- Cần UI native thật sự (menu hệ điều hành, accessibility sâu) → Flutter desktop / .NET.
- Chạy headless trên server → sai công cụ, dùng API.
- Team chưa có web frontend nào → thêm React/TS là thêm hai stack để vận hành.
- App chỉ là form cấu hình → CLI hoặc TUI rẻ hơn nhiều.

## Nguồn đã kiểm chứng

- `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0` → exit 0; `wails3.exe` xuất hiện; `wails3 version` → `v3.2.0`; `wails3 doctor` chạy được; `wails3 version --sysinfo` báo flag không tồn tại.
- Danh sách version: `go list -m -versions github.com/wailsapp/wails/v3`; `proxy.golang.org/github.com/wailsapp/wails/v3/@latest` → `v3.2.0`, Time 2026-12-23T20:25:08Z.
- Repo metadata: [`../sources/gh-wailsapp_wails.json`](../sources/).
- Chưa kiểm chứng: cờ của `wails3 init`, API Go của `pkg/application`, FluidUI, ngày ra v3.0.0.
