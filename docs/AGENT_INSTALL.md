# Agent 安装指南 · Squirrel Translate CLI

本文件面向需要自动安装、升级、卸载或定位 **松鼠翻译命令行程序**（`sqt.exe`）的 agent。

- 使用说明见同目录 [AGENT_USAGE.md](AGENT_USAGE.md)；完整命令参考见 [CLI.md](CLI.md)。
- 仅支持 **Windows x64 / ARM64**，需要 Windows 上的 PowerShell 5.1 或更高版本（`powershell.exe`）。
- 默认用户级安装，不需要管理员权限，不会修改系统 `PATH`。
- 默认与桌面应用共用数据目录和凭据：数据目录为 `%APPDATA%\SquirrelTranslate`，API Key 保存在 Windows 凭据管理器，绝不写入配置或日志。
- 包含 CLI 的发布包中，便携目录、ZIP 与 NSIS 安装包都包含 `sqt.exe`；旧版 `v0.1.34` 使用 `squirrel_translate_cli.exe`，`v0.1.33` 及更早版本不含 CLI。

## 1. 先检查是否已安装

按以下顺序定位现有 CLI（优先使用已安装版本，不要重复安装）：

```powershell
$cli = $null
$cmd = Get-Command sqt.exe -ErrorAction SilentlyContinue
if (-not $cmd) { $cmd = Get-Command squirrel_translate_cli.exe -ErrorAction SilentlyContinue }
if ($cmd) { $cli = $cmd.Source }

if (-not $cli) {
    $candidates = @()
    $defaultDir = Join-Path $env:LOCALAPPDATA 'Programs\squirrel_translate-portable'
    $candidates += $defaultDir

    $registrationKeys = @(
        'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\io.github.simiooo.squirrel_translate',
        'HKCU:\Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\io.github.simiooo.squirrel_translate'
    )
    foreach ($key in $registrationKeys) {
        if (Test-Path -LiteralPath $key) {
            $location = (Get-ItemProperty -LiteralPath $key -ErrorAction SilentlyContinue).InstallLocation
            if ($location) { $candidates += $location }
        }
    }

    $shortcutPath = Join-Path ([Environment]::GetFolderPath('Programs')) 'Squirrel Translate.lnk'
    if (Test-Path -LiteralPath $shortcutPath) {
        $target = (New-Object -ComObject WScript.Shell).CreateShortcut($shortcutPath).TargetPath
        if ($target) { $candidates += (Split-Path -Parent $target) }
    }

    foreach ($dir in ($candidates | Select-Object -Unique)) {
        foreach ($name in @('sqt.exe', 'squirrel_translate_cli.exe')) {
            $candidate = Join-Path $dir $name
            if (Test-Path -LiteralPath $candidate -PathType Leaf) {
                $cli = $candidate
                break
            }
        }
        if ($cli) { break }
    }
}

if (-not $cli) {
    Write-Output 'CLI_NOT_INSTALLED'
} else {
    Write-Output $cli
    & $cli version
    & $cli config path
}
```

- 返回版本 JSON 与 `config path` JSON 即表示 CLI 可用。
- 记住解析出来的 `$cli` 完整路径，后续命令都使用 `& $cli ...` 调用。
- 如果用户已有多个安装目录，不要擅自猜测；向用户确认目标目录。

## 2. 安装

### 方式 A：官方安装脚本（推荐给 agent）

网站在线安装会从 GitHub Releases（或 R2 镜像）下载最新正式版 ZIP 与 `SHA256SUMS-ARCH.txt`，校验 SHA256 后安装。建议先下载脚本再执行，便于检查和控制参数：

```powershell
$installer = Join-Path $env:TEMP 'squirrel-install.ps1'
[Net.ServicePointManager]::SecurityProtocol = 3072
Invoke-WebRequest -UseBasicParsing 'https://github.com/simiooo/squirrel_translate/releases/latest/download/install.ps1' -OutFile $installer
powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer
```

常用参数：

```powershell
# 只安装供自动化使用，不创建开始菜单快捷方式
powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer -NoShortcut

# 固定版本（必须已公开发布）
powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer -Version 0.1.0

# 指定架构与目录
powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer -Architecture amd64 -InstallDirectory "$env:LOCALAPPDATA\Programs\MySquirrelTranslate"
```

默认安装目录：`%LOCALAPPDATA%\Programs\squirrel_translate-portable`。

脚本行为与限制：

- `-Architecture` 默认 `auto`，可显式指定 `amd64` 或 `arm64`。
- 默认安装免安装版（脚本管理模式），写入 `.squirrel-install.json`；不修改 `PATH`、不改全局 ExecutionPolicy。
- 升级时会根据卸载登记、开始菜单快捷方式和默认目录自动定位旧安装；**多个安装并存时会报错并列出路径**，此时必须通过 `-InstallDirectory` 指定目标。
- 安装/升级前若桌面应用或同目录的 CLI 进程正在运行会拒绝覆盖；请让用户先从托盘退出，并等待 CLI 命令或异步任务结束（不要自行强制结束进程）。
- 校验失败不会修改现有安装；替换失败会自动回滚已改动的文件。
- 不接管不属于本安装器的未知目录，删除时只清理安装器拥有的固定文件。

### 方式 B：NSIS 安装包或 ZIP

从 [GitHub Releases](https://github.com/simiooo/squirrel_translate/releases) 或 [R2 国内镜像](https://pub-9142a064575c4952b3f623de991c130b.r2.dev/index.html) 获取对应架构资产（镜像版本路径为 `https://pub-9142a064575c4952b3f623de991c130b.r2.dev/vVERSION/`）：

- `squirrel_translate-VERSION-windows-ARCH-setup.exe`：NSIS 用户级安装器，支持 `/S` 静默安装：
  ```powershell
  Start-Process -FilePath .\squirrel_translate-VERSION-windows-ARCH-setup.exe -ArgumentList '/S' -Wait
  ```
- `squirrel_translate-VERSION-windows-ARCH.zip`：解压后直接使用，同目录包含 `squirrel_translate.exe` 和 `sqt.exe`（`v0.1.34` 为 `squirrel_translate_cli.exe`，`v0.1.33` 及更早版本只有前者）。ZIP 不是“数据也放同目录”的便携模式，数据仍在 `%APPDATA%\SquirrelTranslate`。
- `SHA256SUMS-ARCH.txt`：下载后应核对 ZIP 的 SHA256。
- `install.ps1`：方式 A 的安装脚本，可配合 `-ArchivePath` / `-ChecksumsPath` 离线安装：

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\install.ps1 `
  -Version 0.1.0 -Architecture amd64 `
  -ArchivePath .\squirrel_translate-0.1.0-windows-amd64.zip `
  -ChecksumsPath .\SHA256SUMS-amd64.txt
```

不要把本地自行编译的程序当作官方发布包；正式发布资产由 GitHub Actions 构建。

### 方式 C：国内镜像（Cloudflare R2）

每次正式发布后，官方资产会自动同步到公共只读镜像；镜像中的版本目录文件与 GitHub Release 一致。从 `v0.1.35` 起 CLI 文件名为 `sqt.exe`；`v0.1.34` 为 `squirrel_translate_cli.exe`；`v0.1.33` 及更早版本不含 CLI：

- 下载页：`https://pub-9142a064575c4952b3f623de991c130b.r2.dev/index.html`
- 镜像根地址：`https://pub-9142a064575c4952b3f623de991c130b.r2.dev`

国内网络可使用镜像安装脚本并传入 `-MirrorBase`（仍会校验 ZIP 的 SHA-256）：

```powershell
$mirror = 'https://pub-9142a064575c4952b3f623de991c130b.r2.dev'
$installer = Join-Path $env:TEMP 'squirrel-install.ps1'
[Net.ServicePointManager]::SecurityProtocol = 3072
Invoke-WebRequest -UseBasicParsing "$mirror/install.ps1" -OutFile $installer
powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer -MirrorBase $mirror
```

- `-MirrorBase` 使用镜像的 `latest.json` 定位最新正式版，并从 `vX.Y.Z/` 下载对应架构的 ZIP 与 `SHA256SUMS-ARCH.txt`；`-Version X.Y.Z`、`-Architecture`、`-InstallDirectory`、`-NoShortcut` 用法不变。
- `-MirrorBase` 不能与离线 `-ArchivePath` 同时使用。
- 镜像公共域只读，不支持匿名写入。

## 3. 安装后验证

安装完成后重新运行第 1 节的定位脚本，或直接检查默认安装目录：

```powershell
$cli = Join-Path $env:LOCALAPPDATA 'Programs\squirrel_translate-portable\sqt.exe'
if (-not (Test-Path -LiteralPath $cli)) { throw 'sqt.exe not found' }
& $cli version
& $cli --help
& $cli current
& $cli config path
```

- `version` 输出 `{"version":"..."}`。
- `--help` 输出中文命令概览；子命令帮助可用 `& $cli help provider`、`& $cli help translate` 等。
- `config path` 输出数据目录与 `settings.json`、`vocabulary.json`、`jobs/`、`models.dev.json` 的路径。
- 首次使用还没有配置或 API Key 时，`current` 可能显示 `api_key_configured: false`；这是正常状态，继续按 [AGENT_USAGE.md](AGENT_USAGE.md) 配置。

## 4. 升级与卸载

### 升级

先让用户从托盘退出桌面应用，并确认同目录的 CLI 进程已结束，再重新执行安装命令（默认安装最新正式版；也可用 `-Version X.Y.Z` 固定版本）。安装程序保留 `%APPDATA%\SquirrelTranslate` 下的设置、词汇表和系统凭据管理器中的 API Key；从 `v0.1.34` 升级到新名称版本时会清理旧的 `squirrel_translate_cli.exe`。

### 卸载

- **脚本安装**（默认 `%LOCALAPPDATA%\Programs\squirrel_translate-portable` 或脚本自定义目录）：
  ```powershell
  powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer -Uninstall
  # 自定义目录必须带同一路径
  powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer -Uninstall -InstallDirectory "$env:LOCALAPPDATA\Programs\MySquirrelTranslate"
  ```
  若临时脚本 `$installer` 已不存在，先按上文方式 A 重新下载。卸载只删除安装器拥有的固定文件（含 `sqt.exe` 与旧名称 `squirrel_translate_cli.exe`），保留用户设置、词汇表和凭据。应用或 CLI 运行中会拒绝卸载。
- **NSIS 安装**：通过 Windows“设置 → 应用”或安装目录的 `Uninstall.exe` 卸载；`install.ps1 -Uninstall` 不会处理 NSIS 安装。
- **便携 ZIP**：删除解压出的程序文件即可；不要删除 `%APPDATA%\SquirrelTranslate`，除非用户明确要求清除数据。

## 5. 关键路径速查

| 项目 | 路径 / 位置 |
| --- | --- |
| 默认脚本安装目录 | `%LOCALAPPDATA%\Programs\squirrel_translate-portable` |
| CLI 可执行文件 | 安装目录或 ZIP 解压目录中的 `sqt.exe`（旧版 `v0.1.34` 为 `squirrel_translate_cli.exe`） |
| 默认数据目录 | `%APPDATA%\SquirrelTranslate`（可用 `--data-dir <目录>` 覆盖） |
| R2 国内镜像 | `https://pub-9142a064575c4952b3f623de991c130b.r2.dev/index.html`；版本文件位于 `vX.Y.Z/` |
| 配置文件 | `%APPDATA%\SquirrelTranslate\settings.json` |
| 词汇表 | `%APPDATA%\SquirrelTranslate\vocabulary.json` |
| 异步任务缓存 | `%APPDATA%\SquirrelTranslate\jobs\` |
| API Key | Windows 凭据管理器，服务名 `Squirrel Translate`；账户 `llm-api-key`（旧版 `default`）或 `llm-api-key:<providerID>` |

> Agent 不应直接编辑上述 JSON 文件来修改配置或任务状态；应使用 CLI（它会加跨进程锁并事务写入）。也不要读取或输出凭据管理器中的密钥内容。
