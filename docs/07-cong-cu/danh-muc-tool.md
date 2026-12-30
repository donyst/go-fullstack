# 07 · Công cụ — cái gì, để làm gì, cài thế nào

Chỉ liệt kê tool **có thật** và cách cài **nguyên văn**. Version đã đối chiếu ngày 30/12/2026
(xem [`FICTIONS-VA-SU-THAT.md`](../FICTIONS-VA-SU-THAT.md)).

## Nhóm bắt buộc (cổng kiểm tra)

| Tool | Việc | Cài | Version mới đã kiểm chứng |
| --- | --- | --- | --- |
| `gopls` | language server + MCP cho AI | `go install golang.org/x/tools/gopls@latest` | đã có trên máy này |
| `golangci-lint` | gộp ~50 linter, một cổng duy nhất | `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0` | **v2.16.0** (2026-12-09) |
| `govulncheck` | báo CVE **chỉ khi code bạn thực sự gọi** hàm bị ảnh hưởng | `go install golang.org/x/vuln/cmd/govulncheck@latest` | — |
| `dlv` | debugger, attach/spawn, core dump | `go install github.com/go-delve/delve/cmd/dlv@latest` | đã có |
| `staticcheck` | phân tích tĩnh (đã nằm trong `standard` của golangci-lint) | `go install honnef.co/go/tools/cmd/staticcheck@latest` | — |

`govulncheck` khác `npm audit` ở điểm quan trọng: nó dựng call graph nên bỏ qua lỗ hổng
trong package bạn import nhưng không gọi tới. Vì vậy nó ít nhiễu và đáng chạy trong CI.

## Nhóm dev QoL

| Tool | Việc | Cài |
| --- | --- | --- |
| `air` | tự rebuild + reload khi sửa file | `go install github.com/air-verse/air@latest` |
| `gofumpt` | format chặt hơn gofmt (bỏ empty line thừa) | `go install mvdan.cc/gofumpt@latest` |
| `gotestsum` | output test dễ đọc,JUnit XML cho CI | `go install gotest.tools/gotestsum@latest` |
| `benchstat` | so hai bộ benchmark, cho biết khác biệt có ý nghĩa thống kê | `go install golang.org/x/perf/cmd/benchstat@latest` |
| `keyring`/`kooky`… | — | chưa kiểm chứng, tự tra trước khi dùng |

## Nhóm dữ liệu

| Tool | Việc | Cài |
| --- | --- | --- |
| `sqlc` | sinh code Go **có kiểu** từ file `.sql` thật + comment annotation | `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest` |
| `goose` | migration, file SQL đánh số | `go install github.com/pressly/goose/v3/cmd/goose@latest` |
| `atlas` | declarative schema diff (một lựa chọn khác cho migration) | xem docs của Atlas — chưa kiểm chứng lệnh cài ở đây |
| `pg_hint_plan` / `EXPLAIN` | không phải tool Go — dùng để đọc truy vấn chậm | qua `psql` |

Vì sao `sqlc` thay vì ORM: bạn viết SQL, nhận về struct có kiểu, không có magic runtime,
không có N+1 ẩn. Cái giá là phải viết SQL. Với dự án mà truy vấn là trung tâm, cái giá đó rẻ.

## Nhóm phát hành

| Tool | Việc | Cài |
| --- | --- | --- |
| `goreleaser` | build đa nền tảng, checksum, SBOM, upload release | `go install github.com/goreleaser/goreleaser/v2@latest` |
| `syft` + `cosign` | SBOM và ký image | chưa kiểm chứng lệnh cài ở đây — tra docs trước |
| `wires`/`distroless` | base image | xem `template/Dockerfile` |

## Ghim version tool cho cả team (Go 1.24+)

`tool` directive trong go.mod — mỗi người máy dùng đúng một version, không còn
"máy em chạy được".

```bash
cd template
go get -tool golang.org/x/vuln/cmd/govulncheck@latest
go get -tool github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
go tool govulncheck ./...
go tool golangci-lint run
```

Kiểm tra go.mod có đoạn:

```gomod
tool (
    github.com/golangci/golangci-lint/v2/cmd/golangci-lint
    golang.org/x/vuln/cmd/govulncheck
)
```

## IDE

- **VS Code + extension Go** (miễn phí): dùng `gopls` cùng cái mà AI agent dùng → hai bên
  thấy cùng một lỗi. Bật `editor.codeActionsOnSave` → `source.organizeImports`.
- **GoLand**: trả phí, refactor mạnh hơn, debug GUI tốt hơn.
- Editor nào cũng phải cấu hình **save = gofumpt + goimports**, để format không bao giờ
  xuất hiện trong diff.

## Kiểm tra máy của bạn đã có gì

```powershell
# Windows / PowerShell
go version
foreach ($t in 'gopls','golangci-lint','govulncheck','dlv','sqlc','air','goose','gofumpt','benchstat') {
  $p = Get-Command $t -ErrorAction SilentlyContinue
  "{0,-14} {1}" -f $t, $(if ($p) { $p.Source } else { 'CHUA CAI' })
}
```

Trên máy soạn tài liệu này (30/12/2026): đã có `gopls`, `sqlc`, `dlv`; thiếu
`golangci-lint`, `govulncheck`, `air`, `goose`, `staticcheck`, `gofumpt`.

## Windows có gì khác

- `go test -race` **cần CGO** và một trình C (MinGW-w64). Không có thì chạy test không `-race`
  và để `-race` cho CI Linux.
- `curl` trong PowerShell là alias của `Invoke-WebRequest` → dùng `curl.exe`.
- Dấu phân cách path `\`, nhưng trong code Go luôn dùng `/` (vd. `filepath.ToSlash`).
- `go install` đặt binary vào `%USERPROFILE%\go\bin` — thư mục này phải có trong `PATH`.

## Nguồn đã đối chiếu

- golangci-lint release + changelog: <https://golangci-lint.run/docs/product/changelog/>, GitHub API `releases/latest` → v2.16.0
- gopls, `go fix`, release history: <https://go.dev/doc/devel/release>, <https://go.dev/doc/go1.26>
- gopls MCP: <https://go.dev/gopls/features/mcp>
- sqlc: <https://github.com/sqlc-dev/sqlc> · goose: <https://github.com/pressly/goose> · govulncheck: <https://go.dev/vuln/>
- Output `Get-Command` thật trên máy soạn, ghi lại ở trên
