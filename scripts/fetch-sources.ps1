# Tải nguồn tài liệu Go chính thống về docs/sources/ để đối chiếu khi viết cẩm nang.
# Dùng: powershell -File scripts/fetch-sources.ps1
$ErrorActionPreference = 'SilentlyContinue'
$out = Join-Path $PSScriptRoot '..\docs\sources'
New-Item -ItemType Directory -Force -Path $out | Out-Null

$pages = [ordered]@{
    'go1.27-notes'       = 'https://go.dev/doc/go1.27'
    'go-release-history' = 'https://go.dev/doc/devel/release'
    'go-dl-json'         = 'https://go.dev/dl/?mode=json'
    'gc-guide'           = 'https://go.dev/doc/gc-guide'
    'pgo'                = 'https://go.dev/doc/pgo'
    'effective-go'       = 'https://go.dev/doc/effective_go'
    'gopls-mcp'          = 'https://go.dev/gopls/features/mcp'
    'golangci-changelog' = 'https://golangci-lint.run/docs/product/changelog/'
    'wails-blog'         = 'https://wails.io/blog/'
}

foreach ($k in $pages.Keys) {
    $r = Invoke-WebRequest -Uri $pages[$k] -UseBasicParsing -TimeoutSec 30
    if ($r.StatusCode -eq 200) {
        $html = $r.Content -replace '(?s)<(script|style).*?</\1>', ' '
        $txt = ($html -replace '<[^>]+>', ' ') -replace '[ \t]+', ' '
        $txt = [System.Net.WebUtility]::HtmlDecode($txt) -replace '(\r?\n){2,}', "`n"
        Set-Content -Path (Join-Path $out "$k.txt") -Value $txt.Trim() -Encoding utf8
        Write-Host "OK  $k  $([int]($txt.Length/1024))KB"
    } else {
        Write-Host "ERR $k  HTTP $($r.StatusCode)"
    }
}

function Get-Json($uri) {
    try {
        (Invoke-WebRequest -Uri $uri -UseBasicParsing -TimeoutSec 30 -Headers @{
            'Accept'     = 'application/vnd.github+json'
            'User-Agent' = 'go-fullstack-docs'
        }).Content
    } catch { Write-Host "ERR $uri -> $($_.Exception.Message)"; $null }
}

$repos = @(
    'samber/cc-skills-golang', 'golang-standards/project-layout', 'google/go-style-guide',
    'golangci/golangci-lint', 'sqlc-dev/sqlc', 'pressly/goose', 'wailsapp/wails',
    'go-chi/chi', 'jackc/pgx', 'golangci/dupl', 'dmantipov/ocov', 'nanmu42/coro'
)
foreach ($r in $repos) {
    $j = Get-Json "https://api.github.com/repos/$r"
    if ($j) { Set-Content -Path (Join-Path $out "gh-$($r -replace '/', '_').json") -Value $j -Encoding utf8 }
}

$searches = [ordered]@{
    'gh-search-skills-golang' = 'https://api.github.com/search/repositories?q=golang+agent+skills&sort=stars&order=desc&per_page=20'
    'gh-search-claude-go'     = 'https://api.github.com/search/repositories?q=claude+code+golang+skills&sort=stars&order=desc&per_page=20'
    'gh-search-go-perf'       = 'https://api.github.com/search/repositories?q=go+performance+pprof+benchmark&sort=stars&order=desc&per_page=15'
    'gh-search-go-lint'       = 'https://api.github.com/search/repositories?q=go+linter+static+analysis&sort=stars&order=desc&per_page=15'
    'gh-top-go'               = 'https://api.github.com/search/repositories?q=language:go+topic:backend&sort=stars&order=desc&per_page=15'
}
foreach ($k in $searches.Keys) {
    $j = Get-Json $searches[$k]
    if ($j) { Set-Content -Path (Join-Path $out "$k.json") -Value $j -Encoding utf8 }
}

Write-Host "`n== files =="
Get-ChildItem $out | Select-Object Name, @{n = 'KB'; e = { [int]($_.Length / 1KB) } } | Format-Table -AutoSize
