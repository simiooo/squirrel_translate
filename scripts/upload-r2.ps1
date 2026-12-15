#requires -Version 5.1
param(
    [Parameter(Mandatory=$true)][ValidatePattern('^\d+\.\d+\.\d+$')][string]$Version,
    [Parameter(Mandatory=$true)][string]$ReleaseRoot,
    [string]$AccountId = $env:CLOUDFLARE_ACCOUNT_ID,
    [string]$ApiToken = $env:CLOUDFLARE_API_TOKEN,
    [string]$Bucket = $(if ($env:R2_BUCKET) { $env:R2_BUCKET } else { 'squirrel-translate-releases' }),
    [string]$PublicBase = $(if ($env:R2_PUBLIC_BASE) { $env:R2_PUBLIC_BASE } else { 'https://pub-9142a064575c4952b3f623de991c130b.r2.dev' }),
    [switch]$UpdateLatest
)
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
if ([string]::IsNullOrWhiteSpace($AccountId)) { throw 'CLOUDFLARE_ACCOUNT_ID is required.' }
if ([string]::IsNullOrWhiteSpace($ApiToken)) { throw 'CLOUDFLARE_API_TOKEN is required.' }
$PublicBase = $PublicBase.Trim().TrimEnd('/')
$publicUri = $null
if (-not [Uri]::TryCreate($PublicBase, [UriKind]::Absolute, [ref]$publicUri) -or $publicUri.Scheme -ne 'https' -or
    $publicUri.UserInfo -or $publicUri.Query -or $publicUri.Fragment) {
    throw 'PublicBase must be an https base URL without credentials, query or fragment.'
}
if (-not (Test-Path -LiteralPath $ReleaseRoot -PathType Container)) { throw "Release directory not found: $ReleaseRoot" }
$root = (Resolve-Path -LiteralPath $ReleaseRoot).Path

$required = @(
    "squirrel_translate-$Version-windows-amd64-setup.exe",
    "squirrel_translate-$Version-windows-amd64.zip",
    "SHA256SUMS-amd64.txt",
    "squirrel_translate-$Version-windows-arm64-setup.exe",
    "squirrel_translate-$Version-windows-arm64.zip",
    "SHA256SUMS-arm64.txt",
    "install.ps1"
)
$files = @{}
foreach ($name in $required) {
    $matches = @(Get-ChildItem -LiteralPath $root -Recurse -File -Filter $name | Sort-Object FullName)
    if ($name -eq 'install.ps1') {
        if ($matches.Count -eq 0) { throw "Missing release asset: $name" }
        $firstHash = (Get-FileHash -LiteralPath $matches[0].FullName -Algorithm SHA256).Hash
        foreach ($match in $matches) {
            if ((Get-FileHash -LiteralPath $match.FullName -Algorithm SHA256).Hash -ne $firstHash) {
                throw 'Conflicting install.ps1 copies in release directory.'
            }
        }
    } elseif ($matches.Count -ne 1) {
        throw "Expected exactly one release asset $name, found $($matches.Count)."
    }
    $files[$name] = $matches[0].FullName
}

foreach ($arch in @('amd64', 'arm64')) {
    $sumPath = $files["SHA256SUMS-$arch.txt"]
    $lines = @(Get-Content -LiteralPath $sumPath)
    foreach ($assetName in @(
        "squirrel_translate-$Version-windows-$arch-setup.exe",
        "squirrel_translate-$Version-windows-$arch.zip",
        "install.ps1"
    )) {
        $pattern = '^([a-fA-F0-9]{64})  ' + [regex]::Escape($assetName) + '$'
        $found = @($lines | Where-Object { $_ -cmatch $pattern })
        if ($found.Count -ne 1) { throw "Checksum file for $arch is missing $assetName." }
        $expected = [regex]::Match($found[0], $pattern).Groups[1].Value.ToLowerInvariant()
        $actual = (Get-FileHash -LiteralPath $files[$assetName] -Algorithm SHA256).Hash.ToLowerInvariant()
        if ($actual -ne $expected) { throw "Checksum mismatch for $assetName." }
    }
}

[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

function Compare-MirrorVersion([string]$left, [string]$right) {
    $leftParts = @($left.Split('.') | ForEach-Object { [uint64]$_ })
    $rightParts = @($right.Split('.') | ForEach-Object { [uint64]$_ })
    for ($i = 0; $i -lt 3; $i++) {
        if ($leftParts[$i] -lt $rightParts[$i]) { return -1 }
        if ($leftParts[$i] -gt $rightParts[$i]) { return 1 }
    }
    return 0
}

function Get-ExistingLatestVersion {
    try {
        $latest = Invoke-RestMethod -Uri "$PublicBase/latest.json" -TimeoutSec 30
    } catch {
        $response = $_.Exception.Response
        if ($null -ne $response -and [int]$response.StatusCode -eq 404) { return $null }
        throw "Unable to read existing latest.json before updating latest: $($_.Exception.Message)"
    }
    if ($null -eq $latest -or [string]::IsNullOrWhiteSpace([string]$latest.version)) { throw 'Existing latest.json is missing version.' }
    $existing = [string]$latest.version
    if ($existing -notmatch '^\d+\.\d+\.\d+$') { throw "Existing latest.json has an invalid version: $existing" }
    return $existing
}

if ($UpdateLatest) {
    $installerSource = [IO.File]::ReadAllText($files['install.ps1'])
    if ($installerSource -notmatch '\[string\]\$MirrorBase\b') {
        throw 'Release install.ps1 does not support -MirrorBase; refusing to replace the mirror root installer.'
    }
    $existingVersion = Get-ExistingLatestVersion
    if ($null -ne $existingVersion -and (Compare-MirrorVersion $Version $existingVersion) -lt 0) {
        throw "Refusing to move latest.json backwards from v$existingVersion to v$Version."
    }
}

function Get-ContentType([string]$name) {
    switch ([IO.Path]::GetExtension($name).ToLowerInvariant()) {
        '.exe'  { return 'application/octet-stream' }
        '.zip'  { return 'application/zip' }
        '.ps1'  { return 'text/plain; charset=utf-8' }
        '.txt'  { return 'text/plain; charset=utf-8' }
        '.json' { return 'application/json; charset=utf-8' }
        '.html' { return 'text/html; charset=utf-8' }
        default { return 'application/octet-stream' }
    }
}

function Put-R2Object([string]$key, [string]$localPath, [string]$contentType) {
    $size = (Get-Item -LiteralPath $localPath).Length
    if ($size -gt 300MB) { throw "Object exceeds Cloudflare REST upload limit: $key" }
    $segments = $key.Split('/') | ForEach-Object { [Uri]::EscapeDataString($_) }
    $uri = "https://api.cloudflare.com/client/v4/accounts/$AccountId/r2/buckets/$Bucket/objects/$($segments -join '/')"
    try {
        $response = Invoke-WebRequest -UseBasicParsing -Method Put -Uri $uri -InFile $localPath -ContentType $contentType -Headers @{ Authorization = "Bearer $ApiToken" } -TimeoutSec 300
    } catch {
        $detail = ''
        if ($_.Exception.Response) {
            try {
                $stream = $_.Exception.Response.GetResponseStream()
                if ($stream) {
                    $reader = New-Object IO.StreamReader($stream)
                    $detail = $reader.ReadToEnd()
                    $reader.Dispose()
                }
            } catch {}
        }
        if ($detail.Length -gt 1000) { $detail = $detail.Substring(0, 1000) }
        throw "R2 upload failed for ${key}: $($_.Exception.Message) $detail"
    }
    $parsed = $response.Content | ConvertFrom-Json
    if (-not $parsed.success) {
        throw "R2 upload was rejected for ${key}: $($parsed.errors | ConvertTo-Json -Compress)"
    }
}

function Assert-PublicObject([string]$url) {
    for ($attempt = 0; $attempt -lt 6; $attempt++) {
        try {
            $response = Invoke-WebRequest -UseBasicParsing -Method Head -Uri $url -TimeoutSec 60
            if ($response.StatusCode -eq 200) { return }
        } catch {}
        Start-Sleep -Seconds 2
    }
    throw "Public verification failed for $url"
}

$temp = Join-Path ([IO.Path]::GetTempPath()) ('squirrel-r2-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $temp | Out-Null
try {
    foreach ($name in $required) {
        Put-R2Object "v$Version/$name" $files[$name] (Get-ContentType $name)
        Write-Output "Uploaded v$Version/$name"
    }
    foreach ($name in $required) {
        Assert-PublicObject "$PublicBase/v$Version/$name"
    }
    if ($UpdateLatest) {
        $publicHtml = [System.Net.WebUtility]::HtmlEncode($PublicBase)
        $html = @'
<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>松鼠翻译 Squirrel Translate {{VERSION}} 下载</title>
<style>
body{font-family:system-ui,-apple-system,"Segoe UI","Microsoft YaHei",sans-serif;max-width:760px;margin:40px auto;padding:0 20px;line-height:1.65;color:#1f2328}
a{color:#0969da}
code,pre{background:#f6f8fa;border-radius:6px}
code{padding:2px 6px}
pre{padding:12px 14px;overflow:auto}
.card{border:1px solid #d0d7de;border-radius:12px;padding:16px 20px;margin:16px 0}
.muted{color:#656d76}
small{font-weight:400;color:#656d76}
</style>
</head>
<body>
<h1>松鼠翻译 · Squirrel Translate <small>v{{VERSION}}</small></h1>
<p class="muted">Cloudflare R2 国内下载镜像（公共只读）。文件与 GitHub Release 一致，发布后自动同步。</p>
<div class="card">
<h2>Windows x64 (amd64)</h2>
<p><a href="v{{VERSION}}/squirrel_translate-{{VERSION}}-windows-amd64-setup.exe">安装程序 setup.exe</a></p>
<p><a href="v{{VERSION}}/squirrel_translate-{{VERSION}}-windows-amd64.zip">免安装 ZIP</a></p>
<p><a href="v{{VERSION}}/SHA256SUMS-amd64.txt">SHA256SUMS-amd64.txt</a></p>
</div>
<div class="card">
<h2>Windows ARM64</h2>
<p><a href="v{{VERSION}}/squirrel_translate-{{VERSION}}-windows-arm64-setup.exe">安装程序 setup.exe</a></p>
<p><a href="v{{VERSION}}/squirrel_translate-{{VERSION}}-windows-arm64.zip">免安装 ZIP</a></p>
<p><a href="v{{VERSION}}/SHA256SUMS-arm64.txt">SHA256SUMS-arm64.txt</a></p>
</div>
<div class="card">
<h2>PowerShell 安装（镜像）</h2>
<pre><code>$installer = Join-Path $env:TEMP 'squirrel-install.ps1'
[Net.ServicePointManager]::SecurityProtocol = 3072
Invoke-WebRequest -UseBasicParsing '{{PUBLIC_BASE}}/install.ps1' -OutFile $installer
powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer -MirrorBase {{PUBLIC_BASE}}</code></pre>
<p><a href="install.ps1">install.ps1</a> · <a href="latest.json">latest.json</a> · <a href="https://github.com/simiooo/squirrel_translate/releases">GitHub Releases</a></p>
</div>
</body>
</html>
'@
        $html = $html.Replace('{{VERSION}}', $Version).Replace('{{PUBLIC_BASE}}', $publicHtml)
        $indexPath = Join-Path $temp 'index.html'
        [IO.File]::WriteAllText($indexPath, $html, (New-Object Text.UTF8Encoding($false)))
        Put-R2Object 'install.ps1' $files['install.ps1'] (Get-ContentType 'install.ps1')
        Put-R2Object 'index.html' $indexPath (Get-ContentType 'index.html')
        foreach ($arch in @('amd64', 'arm64')) {
            Put-R2Object "SHA256SUMS-$arch.txt" $files["SHA256SUMS-$arch.txt"] (Get-ContentType "SHA256SUMS-$arch.txt")
        }
        $latest = [ordered]@{ version = $Version; tag = "v$Version" }
        $latestPath = Join-Path $temp 'latest.json'
        [IO.File]::WriteAllText($latestPath, ($latest | ConvertTo-Json -Compress), (New-Object Text.UTF8Encoding($false)))
        Put-R2Object 'latest.json' $latestPath (Get-ContentType 'latest.json')
        foreach ($key in @('install.ps1', 'latest.json', 'index.html', 'SHA256SUMS-amd64.txt', 'SHA256SUMS-arm64.txt')) {
            Assert-PublicObject "$PublicBase/$key"
        }
        Write-Output "Latest mirror updated: $PublicBase/index.html"
    }
} finally {
    $tempRoot = [IO.Path]::GetFullPath([IO.Path]::GetTempPath()).TrimEnd('\') + '\'
    $resolvedTemp = [IO.Path]::GetFullPath($temp)
    if ($resolvedTemp.StartsWith($tempRoot, [StringComparison]::OrdinalIgnoreCase) -and
        [IO.Path]::GetFileName($resolvedTemp) -match '^squirrel-r2-[a-f0-9]{32}$') {
        Remove-Item -LiteralPath $resolvedTemp -Recurse -Force
    }
}
Write-Output "R2 mirror published for v$Version ($Bucket)."
