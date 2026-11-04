<#
.SYNOPSIS
    Kiểm tra và build ccs: gofmt -> go vet -> golangci-lint -> govulncheck -> go test -> go build.

.EXAMPLE
    .\scripts\check.ps1            # chạy tất cả, dừng ở bước đầu tiên lỗi
    .\scripts\check.ps1 -Fix       # tự sửa format (gofmt/goimports) trước khi kiểm tra
    .\scripts\check.ps1 -SkipBuild # chỉ kiểm tra, không build bin\ccs.exe
#>
param(
    [switch]$Fix,
    [switch]$SkipBuild
)

$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)

function Step([string]$name, [scriptblock]$action) {
    Write-Host "==> $name" -ForegroundColor Cyan
    & $action
    if ($LASTEXITCODE -ne 0) {
        Write-Host "FAIL: $name" -ForegroundColor Red
        exit 1
    }
}

function Find-Tool([string]$name) {
    $cmd = Get-Command $name -ErrorAction SilentlyContinue
    if ($cmd) { return $cmd.Source }
    $gopathBin = Join-Path (& go env GOPATH) "bin\$name.exe"
    if (Test-Path $gopathBin) { return $gopathBin }
    return $null
}

# Version from the latest git tag (e.g. v1.2.0-3-gabc123), "dev" outside a tagged repo.
function Get-Version {
    $v = git describe --tags --always --dirty 2>$null
    if ($LASTEXITCODE -ne 0 -or -not $v) { return 'dev' }
    return $v
}

$lint = Find-Tool 'golangci-lint'

if ($Fix) {
    if ($lint) {
        Step 'golangci-lint fmt' { & $lint fmt }
    } else {
        Step 'gofmt -w' { gofmt -w . }
    }
}

Step 'gofmt' {
    $unformatted = gofmt -l .
    if ($unformatted) {
        Write-Host "Chưa format (chạy .\scripts\check.ps1 -Fix):" -ForegroundColor Yellow
        $unformatted | ForEach-Object { Write-Host "  $_" }
        $global:LASTEXITCODE = 1
    }
}

Step 'go vet' { go vet ./... }

if ($lint) {
    Step 'golangci-lint' { & $lint run ./... }
} else {
    Write-Host "==> golangci-lint: chưa cài, bỏ qua. Cài bằng:" -ForegroundColor Yellow
    Write-Host "    go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest"
}

$vuln = Find-Tool 'govulncheck'
if ($vuln) {
    Step 'govulncheck' { & $vuln ./... }
} else {
    Write-Host "==> govulncheck: chưa cài, bỏ qua. Cài bằng:" -ForegroundColor Yellow
    Write-Host "    go install golang.org/x/vuln/cmd/govulncheck@latest"
}

Step 'go test' { go test -count=1 ./... }

if (-not $SkipBuild) {
    $version = Get-Version
    Step "go build ($version)" {
        go build -trimpath -ldflags "-s -w -X main.version=$version" -o bin\ccs.exe .\cmd\ccs
    }
}

Write-Host 'OK' -ForegroundColor Green
