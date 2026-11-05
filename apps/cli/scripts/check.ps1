<#
.SYNOPSIS
    Checks and builds toa: gofmt -> go vet -> golangci-lint -> govulncheck -> go test -> go build.

.EXAMPLE
    .\scripts\check.ps1            # run everything; stop at the first failure
    .\scripts\check.ps1 -Fix       # apply gofumpt/goimports formatting first
    .\scripts\check.ps1 -SkipBuild # check only; do not build bin\toa.exe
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

function Skip-Tool([string]$name, [string]$package) {
    Write-Host "==> ${name}: not installed, skipping. Install it with:" -ForegroundColor Yellow
    Write-Host "    go install $package@latest"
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
        Write-Host "Unformatted files (run .\scripts\check.ps1 -Fix):" -ForegroundColor Yellow
        $unformatted | ForEach-Object { Write-Host "  $_" }
        $global:LASTEXITCODE = 1
    }
}

Step 'go vet' { go vet ./... }

if ($lint) {
    Step 'golangci-lint' { & $lint run ./... }
} else {
    Skip-Tool 'golangci-lint' 'github.com/golangci/golangci-lint/v2/cmd/golangci-lint'
}

$vuln = Find-Tool 'govulncheck'
if ($vuln) {
    Step 'govulncheck' { & $vuln ./... }
} else {
    Skip-Tool 'govulncheck' 'golang.org/x/vuln/cmd/govulncheck'
}

Step 'go test' { go test -count=1 ./... }

if (-not $SkipBuild) {
    $version = Get-Version
    Step "go build ($version)" {
        go build -trimpath -ldflags "-s -w -X main.version=$version" -o bin\toa.exe .\cmd\toa
    }
}

Write-Host 'OK' -ForegroundColor Green
