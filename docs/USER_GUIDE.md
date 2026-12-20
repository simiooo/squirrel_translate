# 松鼠翻译 · Squirrel Translate

[English](USER_GUIDE.en.md) · [下载 Releases](https://github.com/simiooo/squirrel_translate/releases) · [国内镜像](https://pub-9142a064575c4952b3f623de991c130b.r2.dev/index.html) · [隐私说明](../PRIVACY.md)

松鼠翻译是一款开源 Windows 划词翻译工具。选中文字即可翻译，也可以使用快捷键、剪贴板或手动输入；支持独立翻译浮窗、置顶和本地词汇收藏。

- 原生桌面界面，支持浅色、深色主题。
- 简体中文、英文界面，可跟随系统或手动选择。
- 接入你自己的 Chat Completions 兼容模型服务，流式显示译文。
- 单词和短语可收藏、搜索、离线查看与导出。

## 安装

支持 Windows x64 与 ARM64。以下任选一种安装方式。

### 方式一：从 Release 页面安装

1. 打开 [Releases 页面](https://github.com/simiooo/squirrel_translate/releases)，选择最新正式版本。
2. 展开 **Assets**，根据电脑架构下载文件：

| 电脑类型 | 安装程序（推荐） | 免安装 ZIP |
| --- | --- | --- |
| Intel / AMD 64 位（x64） | `squirrel_translate-<版本>-windows-amd64-setup.exe` | `squirrel_translate-<版本>-windows-amd64.zip` |
| Windows ARM64 | `squirrel_translate-<版本>-windows-arm64-setup.exe` | `squirrel_translate-<版本>-windows-arm64.zip` |

3. 运行 `-setup.exe` 完成安装，然后从开始菜单打开 **Squirrel Translate**。使用 ZIP 时，将全部文件解压到同一文件夹，运行 `squirrel_translate.exe`。

如果 GitHub 下载较慢，可打开 [Cloudflare R2 国内镜像](https://pub-9142a064575c4952b3f623de991c130b.r2.dev/index.html) 下载相同的安装程序、ZIP 和校验文件；每次正式发布后会自动同步。

可在 Windows「设置 → 系统 → 系统信息」查看系统类型。Release 中的 **Source code** 是源码，不是可直接运行的应用。当前发布包尚未代码签名，Windows 可能显示发布者未知的提示。

### 方式二：PowerShell 安装

打开 **Windows PowerShell 5.1** 或更新版本，粘贴以下命令。脚本会自动选择架构，下载最新正式版并校验 ZIP 的 SHA-256：

```powershell
$ErrorActionPreference = 'Stop'
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
$installer = Join-Path $env:TEMP 'squirrel_translate-install.ps1'
Invoke-WebRequest -UseBasicParsing 'https://github.com/simiooo/squirrel_translate/releases/latest/download/install.ps1' -OutFile $installer
powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer
```

默认安装到 `%LOCALAPPDATA%\Programs\squirrel_translate-portable`，并创建开始菜单快捷方式。无需管理员权限，不修改 PATH；`ExecutionPolicy Bypass` 仅作用于本次启动的 PowerShell 进程。

国内网络可使用 R2 镜像安装（脚本同样从镜像下载并校验 ZIP 的 SHA-256）：

```powershell
$ErrorActionPreference = 'Stop'
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
$mirror = 'https://pub-9142a064575c4952b3f623de991c130b.r2.dev'
$installer = Join-Path $env:TEMP 'squirrel_translate-install.ps1'
Invoke-WebRequest -UseBasicParsing "$mirror/install.ps1" -OutFile $installer
powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer -MirrorBase $mirror
```

下载脚本后，也可以指定版本或安装位置，例如：

```powershell
$installer = Join-Path $env:TEMP 'squirrel_translate-install.ps1'
powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer -Version 0.1.0 -InstallDirectory "$env:LOCALAPPDATA\Programs\MySquirrelTranslate"
```

仅可安装已公开发布的版本。默认自动识别架构，必要时添加 `-Architecture amd64` 或 `-Architecture arm64`。升级时自动从安装器登记、开始菜单快捷方式和默认目录识别旧安装；多个安装并存时会列出路径，请用 `-InstallDirectory` 选定。没有登记或快捷方式的自定义目录需显式指定路径。

## 首次使用

1. 打开应用，进入 **设置 → 模型**。页面顶部会用面包屑显示当前位置；进入子页面后可用左上角的返回图标回到上一级。
2. 点击 **管理服务商与模型**，在二级页顶部点击 **添加服务商**：可以从远程模型目录选择服务商（目录自动从 [models.dev](https://models.dev) 更新），也可以选择「自定义服务商」。独立表单默认只显示 **服务商 ID**；打开 **是否显示更多选项** 后设置 **API 地址和 API Key**。点击 **完成** 返回；需要支持 Chat Completions 兼容接口，基础地址示例为 `https://your-provider.example/v1`。
3. 在每个服务商标题下查看模型列表。鼠标悬停在服务商标题或模型行上时，右侧才显示操作图标：服务商标题提供编辑、删除、添加模型、刷新模型列表；模型行提供编辑、删除、测试模型。模型表单默认只显示 **模型 ID** 和 **是否支持图片输入**（新模型默认开启）；打开 **是否显示更多选项** 后可编辑模型名称、思考等级、温度、输出上限等参数。同一服务商下的模型共享地址和 API Key。
4. 返回 **设置 → 模型**，用 **切换服务商** 和 **切换模型** 选择当前模型（当前模型会高亮显示），然后点击 **保存设置**。删除服务商或模型会先弹出确认，确认后仍需保存设置。悬停模型行后点击测试按钮会发送真实请求，服务商可能计费。应用不附带 API Key。设置页使用图标按钮，悬停可查看说明。
5. 在 **设置 → 翻译** 中选择首选语言和第二语言；翻译时也可手动指定目标语言。

没有 API Key 时，可以打开右上角的 **演示** 开关体验界面。演示在本地运行，显示的是示例内容，不是真实翻译。

### 切换界面语言

进入 **设置 → 外观 → 界面语言**，选择「跟随系统」「简体中文」或「English」，然后保存。英文界面对应 **Settings → Appearance → UI language → Save**。

默认跟随系统：中文区域使用简体中文，其他区域使用英文。界面语言与翻译目标语言分别设置。

## 日常使用

| 操作 | 方法 |
| --- | --- |
| 划词翻译 | 在其他应用中选中文字，点击出现的工具条中的翻译按钮 |
| 快捷键翻译 | 选中文字后按 **Ctrl+Alt+T**；可在「设置 → 快捷键」修改 |
| 截图翻译 | 按 **Ctrl+Alt+S** 框选屏幕区域；单词或短语显示词典详情并可收藏，句子或段落显示原文与译文 |
| 原句查词 | 在截图或手动输入翻译的原文区域，把鼠标移到单词或中文词语上，点击可切换多选，也可长按后滑动选择连续词语，所选词语会在右侧查词栏合并查词 |
| 剪贴板翻译 | 先复制文字，再从托盘菜单选择剪贴板翻译 |
| 手动输入 | 在主窗口输入或粘贴文字，点击翻译 |
| 保留翻译浮窗 | 点击置顶；后续选文不会覆盖已置顶窗口 |
| 收藏单词或短语 | 等待释义完成后点击星星，在「词汇表」搜索、查看、移除或导出 JSON |
| 学习与复习单词 | 打开「学习」页，每天按 FSRS 间隔重复安排到期复习和新词学习：新词先看介绍卡再做题，到期词用选择题或回忆卡巩固，完成后显示正确率与连续学习天数 |
| 暂停自动划词 | 使用托盘菜单中的暂停选项 |
| 完全退出 | 在托盘菜单选择退出；关闭主窗口只会隐藏到托盘 |

翻译浮窗支持复制、停止和重新翻译。未置顶的浮窗在离开后关闭，并取消未完成的请求。自动模式识别不准确时，可切换为单词、短语或句子 / 段落模式；句子不提供词汇收藏。

截图翻译会自动判断框选内容：单词或短语显示音标、词性和释义，可点击扬声器朗读，也可在顶部紧凑工具栏中收藏；句子或段落会在译文上方显示识别出的原文，并保持 Markdown 译文。截图时会同时发送框选区域和四周扩大的上下文画面，帮助模型结合完整句子和版面理解；上下文画面只用于辅助，不会整段翻译。截图识别由视觉模型完成，少量模糊图片可能误判。

主窗口输入卡片支持选择、粘贴或拖入多张图片（最多 9 张），图片与手动输入文本互斥。缩略图会按 1:1 裁切铺满，多张图片横向排列并可滚动；鼠标悬停到某张图片时，右上角才显示小的移除按钮。点击翻译后，图片识别出的原文和译文会直接显示在右侧译文卡片中，不再弹出单独的截图结果窗口；多张图片会按顺序一起发送给支持图片输入的模型。

句子和段落的原文按 Markdown 语义排版，原文区域的单词和中文词语仍支持悬停查词：悬停或激活的词只改变文字颜色并加下划线，不绘制背景。点击词语可切换多选，长按约 350ms 后滑动可选择连续词语；所选词语持续高亮，连续选中相邻词语时下划线会连成一条线，选择停顿后自动把所选词组成短语并在内容区右侧打开查词栏，拖动选择期间会节流更新并对查找请求做防抖。查词栏会自动带入原句上下文和当前译文，可用关闭按钮、Esc 或取消所选词语关闭，不会关闭翻译浮窗。窗口较窄时，查词栏紧跟内容下方，短内容不会留出一段空区。模型返回思考内容时，查词栏会先显示思考过程，再随生成进度更新释义。查词栏的收藏按钮位于顶部「查词」标题右侧。

「学习」页会把你收藏的单词自动排进每日学习计划：顶部显示今日进度、待复习与今日新词数量，以及连续学习天数。点击「开始学习」后进入一次一个练习的学习流程：新词先展示单词卡（音标、朗读与默认遮蔽的释义、例句），点击释义卡右上角的小眼睛可显示或隐藏释义，再通过「选择释义 / 选择单词」练习巩固；已学到期词用选择题（选项不足时使用四档自评回忆卡，同样可点击小眼睛查看释义）复习。点击选项后会立刻判定并显示对错反馈，答错的词会在本轮稍后再次出现；每次评分都会用 FSRS 间隔重复算法安排下次复习日期。学习流程也支持键盘操作：A–D 或 1–4 选择答案，Enter 或空格继续，E 显示或隐藏释义，R 朗读当前单词（扬声器按钮的悬停提示也会标出快捷键），回忆卡用空格显示释义后用 1–4 评分，Esc 退出学习；悬停主要按钮、选项和卡片，以及答对、答错和完成一轮时会有音效反馈。每日新词额度、每轮学习数量和学习音频音量可在「设置 → 学习」调整；一轮结束后如果今日队列还有剩余，可以在结算页点击「再来一轮」，或回到学习首页点击「继续学习」，同一天可以分多轮完成。当天额度用完后如果还有未学新词，可以在结算页或学习首页点击「提前学习新词」，继续学习下一批。完成一轮后显示新学单词、复习单词、正确率和连续学习天数。

## 更新与卸载

在**设置 → 更新**或托盘菜单中选择**检查更新**。发现新版后，点击**下载更新并重启**：应用会下载对应架构的正式版、校验 SHA-256，然后退出、替换程序并重新启动。支持安装程序、PowerShell 和 ZIP 便携版，保留原安装位置、配置、词汇表和 API Key。

默认每天自动检查一次，只提示，不会自动安装；可在更新页关闭。网络或校验失败不会替换当前版本。替换或新版启动失败时会尝试恢复旧版。安装目录不可写时，请使用有写入权限的位置或沿用原安装方式手动更新。

没有更新入口的旧版本，或需要手动更新时，请先从托盘**退出**应用：

- **安装程序**：从 [Releases 页面](https://github.com/simiooo/squirrel_translate/releases) 或 [R2 国内镜像](https://pub-9142a064575c4952b3f623de991c130b.r2.dev/index.html) 下载新版安装程序并运行；卸载使用 Windows「设置 → 应用」。
- **ZIP**：下载新版并解压，退出旧程序后使用新版；卸载时删除解压的程序文件夹。
- **PowerShell**：重新运行上面的 GitHub 或镜像安装命令即可更新到最新正式版；使用镜像安装时保留 `-MirrorBase` 参数。卸载时使用下载过的脚本（临时文件已清理时，先重新执行上面的下载步骤）：

```powershell
$installer = Join-Path $env:TEMP 'squirrel_translate-install.ps1'
powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer -Uninstall
```

PowerShell 脚本也可原地升级安装器版和可识别的 ZIP 便携版，保留安装方式、配置、已有快捷方式（包括自定义启动参数）及卸载入口。校验失败不改动旧版；替换失败会恢复备份，若恢复也失败，会保留备份并显示路径。运行中的程序须先从托盘退出，正在执行的 CLI 命令或异步任务也需结束。安装器版仍通过 Windows「设置 → 应用」卸载，ZIP 版手动删除程序文件，脚本版使用 `-Uninstall`（无法自动发现时加 `-InstallDirectory`）。卸载程序文件会保留配置、词汇表和保存的 API Key。

## 常见问题

**选中文字没有反应？** 部分应用不提供可读取的选文接口；图片、扫描 PDF、自绘控件、远程桌面及高权限窗口可能无法取词。可改用截图翻译，或复制后主动翻译剪贴板，也可以手动输入。截图翻译需要模型服务支持图片输入。

**快捷键无效？** 检查是否与其他软件冲突，在「设置 → 快捷键」更换组合。

**模型连接失败？** 检查当前模型的「服务商」地址、模型 ID、该服务商的 API Key 与网络。只支持 Chat Completions 兼容接口；如果服务商不支持结构化输出模式，可将其改回 `prompt`。其他模型参数可留空使用服务商默认值。截图翻译需要使用开启「是否支持图片输入」的模型。

**可以用 WinGet 安装吗？** 尚未上架。当前请使用 Release 页面、国内镜像或 PowerShell 安装。

## 数据与隐私

配置、词汇表和模型目录缓存保存在 `%APPDATA%\SquirrelTranslate`，API Key 保存于 Windows Credential Manager。备份词汇可使用词汇表的 JSON 导出功能。

翻译时，选文、启用的上下文、输入图片或截图区域及其周边上下文图片会发送给你配置的模型服务商；点击原句查词时，还会发送所选词语、原句上下文和当前译文。自动划词阶段不发送模型请求；普通翻译历史默认不保存。详见 [隐私说明](../PRIVACY.md)。模型生成的释义可能有误。

## 开源

采用 [MIT 许可证](../LICENSE)，第三方依赖保留各自许可证。反馈问题请前往 [GitHub Issues](https://github.com/simiooo/squirrel_translate/issues)。

## 音标与朗读

单词翻译完成后会显示音标（模型无法确定时留空）；收藏时一并保存，词汇表列表与详情均可查看。点击单词旁的扬声器朗读，再次点击可停止；切换朗读对象、重新翻译或关闭对应浮窗也会停止。

朗读在本机使用 Windows 已安装的系统语音，不需要额外的语音 API 或联网。缺少对应语言时，请在 Windows 设置中添加该语言的语音。音标由翻译模型提供，朗读使用系统语音，两者可能有口音差异。

旧词条不会自动请求模型补全。可在词汇表详情点击“补充音标”，待查询完成后点击收藏，更新原词条；这会使用当前配置的翻译模型。
