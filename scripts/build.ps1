#requires -Version 5.1
param([ValidateSet('amd64', 'arm64')][string]$Architecture = 'amd64')
$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path -Parent $PSScriptRoot
Push-Location -LiteralPath $projectRoot
try {
    & (Join-Path $PSScriptRoot 'notices.ps1')
    $cliVersion = [string](Get-Content -LiteralPath (Join-Path $projectRoot 'mygo.json') -Raw | ConvertFrom-Json).version
    # Stage the CLI as a platform resource so mygo ships it beside the executable
    # and inside the NSIS installer as well as the portable files.
    $resourcesRoot = Join-Path $projectRoot 'resources'
    $cliResourceDir = Join-Path $resourcesRoot "windows-$Architecture"
    $cliResourcePath = Join-Path $cliResourceDir 'squirrel_translate_cli.exe'
    $createdCliDir = -not (Test-Path -LiteralPath $cliResourceDir)
    try {
        New-Item -ItemType Directory -Path $cliResourceDir -Force | Out-Null
        $previousGOOS = $env:GOOS; $previousGOARCH = $env:GOARCH; $previousCGO = $env:CGO_ENABLED
        try {
            $env:GOOS = 'windows'; $env:GOARCH = $Architecture; $env:CGO_ENABLED = '0'
            go build -trimpath -ldflags "-s -w -X main.Version=$cliVersion" -o $cliResourcePath ./cmd/squirrel-cli
            if ($LASTEXITCODE -ne 0) { throw 'CLI build failed.' }
        }
        finally {
            $env:GOOS = $previousGOOS; $env:GOARCH = $previousGOARCH; $env:CGO_ENABLED = $previousCGO
        }
        go run github.com/egoist/mygo/cmd/mygo build -platform "windows/$Architecture"
        if ($LASTEXITCODE -ne 0) { throw 'Build failed.' }
        # Keep the portable executable's technical filename stable. NSIS uses the display name.
        Move-Item -LiteralPath (Join-Path $projectRoot "dist\windows-$Architecture\Squirrel Translate.exe") -Destination (Join-Path $projectRoot "dist\windows-$Architecture\squirrel_translate.exe") -Force
    }
    finally {
        Remove-Item -LiteralPath $cliResourcePath -Force -ErrorAction SilentlyContinue
        if ($createdCliDir -and (Test-Path -LiteralPath $cliResourceDir) -and @(Get-ChildItem -LiteralPath $cliResourceDir -Force).Count -eq 0) {
            Remove-Item -LiteralPath $cliResourceDir -Force -ErrorAction SilentlyContinue
            if ((Test-Path -LiteralPath $resourcesRoot) -and @(Get-ChildItem -LiteralPath $resourcesRoot -Force).Count -eq 0) {
                Remove-Item -LiteralPath $resourcesRoot -Force -ErrorAction SilentlyContinue
            }
        }
    }
    Write-Output (Join-Path $projectRoot "dist\windows-$Architecture\squirrel_translate.exe")
    Write-Output (Join-Path $projectRoot "dist\windows-$Architecture\squirrel_translate_cli.exe")
}
finally {
    Pop-Location
}
