<#
.SYNOPSIS
  Dựng dự án Go mới từ template của repo này, đã thay module path và sẵn cổng kiểm tra.
.EXAMPLE
  powershell -File scripts/new-project.ps1 -Name myapp -Module github.com/me/myapp
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$Name,
    [Parameter(Mandatory = $true)][string]$Module,
    [string]$Destination = ".",
    [switch]$SkipChecks
)

$ErrorActionPreference = 'Stop'

if ($Name -notmatch '^[a-z][a-z0-9-]*$') {
    throw "Tên project '$Name' phải chữ thường, bắt đầu bằng chữ cái, chỉ [a-z0-9-]."
}
if ($Module -notmatch '^\S+$') { throw "Module path không được chứa khoảng trắng." }

$repoRoot = Split-Path -Parent $PSScriptRoot
$src = Join-Path $repoRoot 'template'
$dst = Join-Path $Destination $Name

if (Test-Path $dst) { throw "Đã tồn tại: $dst" }

Write-Host "== copy template -> $dst"
Copy-Item -Recurse $src $dst

# Xoá artefact build nếu có sót
Get-ChildItem -Recurse $dst -Include *.exe, *.test, *.prof, *.out -Force -ErrorAction SilentlyContinue |
    Remove-Item -Force

Write-Host "== thay module path: github.com/example/go-fullstack-template -> $Module"
$old = 'github.com/example/go-fullstack-template'
Get-ChildItem -Recurse $dst -Include *.go, go.mod, *.md, *.yml, Dockerfile, Makefile -File -Force | ForEach-Object {
    $c = [System.IO.File]::ReadAllText($_.FullName)
    if ($c -and $c.Contains($old)) {
        # PowerShell 5.1: Set-Content -Encoding utf8 thêm BOM -> go.mod và .golangci.yml
        # sẽ hỏng ('\ufeff' unexpected / yaml control characters). Phải ghi UTF-8 không BOM.
        [System.IO.File]::WriteAllText($_.FullName, $c.Replace($old, $Module), (New-Object System.Text.UTF8Encoding($false)))
    }
}

Write-Host "== cắm luật AI"
Copy-Item (Join-Path $repoRoot 'rules\go-rules.md') (Join-Path $dst 'AGENTS.md') -Force
Copy-Item (Join-Path $repoRoot 'rules\go-rules.md') (Join-Path $dst 'CLAUDE.md') -Force

# namingcheck đi kèm dưới dạng package thuộc module của dự án (chỉ dùng stdlib),
# để `go run ./tools/namingcheck .` chạy được mà không cần module riêng.
New-Item -ItemType Directory -Force -Path (Join-Path $dst 'tools\namingcheck') | Out-Null
Copy-Item (Join-Path $repoRoot 'checks\namingcheck\main.go') (Join-Path $dst 'tools\namingcheck\main.go') -Force

Push-Location $dst
try {
    Write-Host "== tidy + build"
    go mod tidy
    go build ./...
    if (-not $SkipChecks) {
        Write-Host "== cổng kiểm tra"
        go vet ./...
        go test ./...
        $gcl = Get-Command golangci-lint -ErrorAction SilentlyContinue
        if ($gcl) { golangci-lint run } else {
            Write-Warning "Thiếu golangci-lint. Cài: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0"
        }
        go run ./tools/namingcheck .
    }
}
finally { Pop-Location }

Write-Host @"

== xong: $dst
cd $Name
go run ./cmd/api                 # http://localhost:8080/healthz , pprof ở localhost:6060

Việc nên làm tiếp:
  1. Sửa README: mô tả domain thật, xoá ví dụ user.
  2. Thay internal/store/memory.go bằng sqlc + pgx, thêm migrations/.
  3. git init + tạo repo GitHub (quyết định public/private xem README mục tương ứng).
"@
