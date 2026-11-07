<#
.SYNOPSIS
    Builds the toa release files into dist\ for Windows, Linux and macOS, with SHA-256 checksums.

.DESCRIPTION
    Give non-technical Windows users the file toa.exe from dist\windows-amd64\
    (dist\windows-arm64\ for ARM devices such as Surface Pro X or Snapdragon laptops).
    They double-click it and follow the prompts; nothing else is needed.

.EXAMPLE
    git tag v1.5.0
    .\scripts\release.ps1
#>
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)

$version = git describe --tags --always --dirty 2>$null
if ($LASTEXITCODE -ne 0 -or -not $version) { $version = 'dev' }

$targets = @(
    @{ os = 'windows'; arch = 'amd64' },
    @{ os = 'windows'; arch = 'arm64' },
    @{ os = 'linux';   arch = 'amd64' },
    @{ os = 'linux';   arch = 'arm64' },
    @{ os = 'darwin';  arch = 'amd64' },
    @{ os = 'darwin';  arch = 'arm64' }
)

if (Test-Path dist) { Remove-Item -Recurse -Force dist }

$env:CGO_ENABLED = '0'
try {
    foreach ($t in $targets) {
        $name = if ($t.os -eq 'windows') { 'toa.exe' } else { 'toa' }
        $out = "dist\$($t.os)-$($t.arch)\$name"
        Write-Host "==> $($t.os)/$($t.arch)" -ForegroundColor Cyan

        $env:GOOS = $t.os
        $env:GOARCH = $t.arch
        go build -trimpath -ldflags "-s -w -X main.version=$version" -o $out .\cmd\toa
        if ($LASTEXITCODE -ne 0) { throw "build failed for $($t.os)/$($t.arch)" }
    }
} finally {
    Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
}

$sums = Get-ChildItem dist -Recurse -File | Sort-Object FullName | ForEach-Object {
    $hash = (Get-FileHash -Algorithm SHA256 $_.FullName).Hash.ToLower()
    $rel = $_.FullName.Substring((Resolve-Path dist).Path.Length + 1) -replace '\\', '/'
    "$hash  $rel"
}
# LF line endings, as written by sha256sum, so Linux tools and install.sh can read it.
[IO.File]::WriteAllText((Join-Path (Resolve-Path dist) 'SHA256SUMS.txt'), (($sums -join "`n") + "`n"))

Write-Host "Built toa ${version}:" -ForegroundColor Green
Get-ChildItem dist -Recurse -File | ForEach-Object { "  {0,-32} {1,8:N0} KB" -f ($_.FullName.Substring((Resolve-Path dist).Path.Length + 1)), ($_.Length / 1KB) }
