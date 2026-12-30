<#
.SYNOPSIS
  Chay toan bo cong chat luong Go cua repo tren Windows/PowerShell, fail som, bao ro buoc nao.
.DESCRIPTION
  Dung duoc cho repo nay lan du an copy tu template.
  Thu tu: gofmt -> go vet -> golangci-lint -> namingcheck -> go test -> govulncheck -> build.
  Thieu tool thi WARN va di tiep, cuoi cung exit khac 0 neu co buoc fail.
.EXAMPLE
  powershell -File scripts/check.ps1
  powershell -File scripts/check.ps1 -Path .\template -Race
#>
[CmdletBinding()]
param(
    [string]$Path = ".",
    [switch]$Race,
    [switch]$SkipVuln
)

$ErrorActionPreference = 'Continue'
$env:PATH = "$env:USERPROFILE\go\bin;$env:PATH"

$repoRoot = Split-Path -Parent $PSScriptRoot
$fails = @()
$warns = @()

function Step($name, $block) {
    Write-Host "`n== $name" -ForegroundColor Cyan
    try {
        & $block
    } catch {
        Write-Host "  exception: $_" -ForegroundColor Red
        $global:LASTEXITCODE = 1
    }
    if ($LASTEXITCODE -ne 0) {
        Write-Host "  FAIL ($name, exit=$LASTEXITCODE)" -ForegroundColor Red
        $script:fails += $name
    } else {
        Write-Host "  OK" -ForegroundColor Green
    }
}

Push-Location $Path
try {
    Write-Host "check: $((Get-Location).Path)"
    Write-Host "go   : $(go version)"

    Step 'gofmt' {
        $bad = gofmt -l .
        if ($bad) { Write-Host ($bad -join "`n"); $global:LASTEXITCODE = 1 } else { $global:LASTEXITCODE = 0 }
    }
    Step 'go vet' { go vet ./... }

    if (Get-Command golangci-lint -ErrorAction SilentlyContinue) {
        Step 'golangci-lint' { golangci-lint run }
    } else {
        Write-Host "`n== golangci-lint: CHUA CAI (bo qua)" -ForegroundColor Yellow
        $warns += 'golangci-lint'
    }

    if (Test-Path (Join-Path $repoRoot 'checks\namingcheck\main.go')) {
        Step 'namingcheck' {
            # go run khong nhan duoc directory ngoai module hien tai -> phai chay tu module checks
            # va truyen duong dan tuyet doi cua muc can kiem tra.
            # Resolve duong dan TRUOC khi doi cwd, neu khong '.' se tro toi checks.
            $target = (Resolve-Path -LiteralPath $Path).Path
            Push-Location (Join-Path $repoRoot 'checks')
            try { go run ./namingcheck $target } finally { Pop-Location }
        }
    }

    $raceBlocked = ($env:OS -eq 'Windows_NT') -and -not (Get-Command gcc -ErrorAction SilentlyContinue)
    if ($Race -and -not $raceBlocked) {
        Step 'go test -race' { go test -race -count=1 ./... }
    } elseif ($Race) {
        Write-Host "`n== -race tren Windows can CGO + MinGW-w64 (khong thay gcc) -> chay test khong race" -ForegroundColor Yellow
        $warns += 'race'
        Step 'go test' { go test -count=1 ./... }
    } else {
        Step 'go test' { go test -count=1 ./... }
    }

    if (-not $SkipVuln) {
        Step 'govulncheck' { go run golang.org/x/vuln/cmd/govulncheck@latest ./... }
    }

    Step 'build' { go build ./... }
}
finally { Pop-Location }

Write-Host "`n================ KET QUA ================"
if ($warns) { Write-Host ("bo qua : " + ($warns -join ', ')) -ForegroundColor Yellow }
if ($fails.Count -eq 0) {
    Write-Host "toan bo cong da chay deu XANH" -ForegroundColor Green
    exit 0
}
Write-Host ("FAIL   : " + ($fails -join ', ')) -ForegroundColor Red
Write-Host "Sua xong chay lai. AI agent phai dan output nay, khong duoc noi 'da pass'."
exit 1
