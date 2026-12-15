# 松鼠翻译 · Squirrel Translate

[English](README.en.md)

开源 Windows 划词与截图翻译工具，支持中英文界面、多图输入、原句查词和词汇收藏。

## Agent 与命令行

发布包包含独立的命令行程序 `sqt.exe`（命令 `sqt`），与桌面应用共用配置、API Key、词汇表和模型目录。Agent 用户请直接从这里开始：

- [Agent 入口 Prompt](docs/AGENT_PROMPT.md)：给 Agent 的入口提示词，列出需要读取的文件路径
- [Agent 安装指南](docs/AGENT_INSTALL.md)：定位、安装、升级与卸载 CLI
- [Agent 使用指南](docs/AGENT_USAGE.md)：配置、同步/异步翻译、任务与词汇表操作
- [完整 CLI 参考](docs/CLI.md)

## 安装

支持 Windows x64 与 ARM64。发布包会同时包含桌面应用与 `sqt.exe`。

### 方式一：下载安装

[前往 Releases 下载](https://github.com/simiooo/squirrel_translate/releases) 最新正式版，运行安装程序，或使用免安装 ZIP。

国内网络也可使用 [Cloudflare R2 下载镜像](https://pub-9142a064575c4952b3f623de991c130b.r2.dev/index.html)，版本目录中的文件与 GitHub 发布一致。

### 方式二：通过 PowerShell 5.1 安装

```powershell
[Net.ServicePointManager]::SecurityProtocol = 3072; irm https://github.com/simiooo/squirrel_translate/releases/latest/download/install.ps1 | iex
```

安装后从开始菜单打开 **Squirrel Translate**。更新可在 **设置 → 更新** 中检查和下载，或先从托盘退出后重新运行同一条命令。国内网络可从 [R2 镜像页](https://pub-9142a064575c4952b3f623de991c130b.r2.dev/index.html) 获取安装脚本和镜像安装命令。

## 界面预览

![主界面（演示模式）](docs/images/main-window.png)

![翻译浮窗（演示模式）](docs/images/translation-window.png)

## 首次使用

1. 打开 **设置 → 模型**，点击 **管理服务商与模型** → **添加服务商**，选择 **DeepSeek**（服务商与模型目录自动从 models.dev 更新，也支持自定义服务商）。打开 **是否显示更多选项** 填写 API Key，点击 **完成**。
2. 推荐使用 **DeepSeek Flash**（模型 ID：`deepseek-flash`），支持图片输入，响应快、质量均衡。添加 DeepSeek 后会自动创建该模型；如果尚未添加，可在 DeepSeek 标题下悬停并点击添加模型图标选择它。悬停模型行点击编辑，打开 **是否显示更多选项**，将 **思考等级** 设为 **低**，点击 **完成**。
3. 返回 **设置 → 模型**，确认服务商为 DeepSeek、模型为 DeepSeek Flash，点击 **保存设置**。没有 API Key？打开右上角 **演示** 即可体验界面。
4. 在其他应用中选中文字，点击翻译或按 **Ctrl+Alt+T**；按 **Ctrl+Alt+S** 框选屏幕区域进行截图翻译。也可在主窗口手动输入文字，或添加、粘贴、拖入最多 9 张图片。

## 主要功能

- **划词与翻译浮窗**：自动划词、全局快捷键和托盘剪贴板翻译；浮窗支持置顶、复制、停止、重新翻译，以及单词 / 短语 / 句子模式切换。
- **截图翻译**：框选区域后自动识别单词、短语或段落；单词显示词典详情、音标并可朗读，句子和段落显示原文与译文。
- **原句查词**：在原文中点击多选词语，或长按后滑动选择连续词语，在右侧查词栏合并查词。
- **多图输入**：主窗口一次最多添加 9 张图片，识别出的原文和译文直接显示在译文卡片中。
- **词汇表与外观**：收藏、搜索、移除和导出单词与短语；支持浅色 / 深色 / 跟随系统主题，以及中文 / English 界面。

点击 **置顶** 保留翻译浮窗；等待释义完成后点击星标可收藏单词或短语。
在 **设置 → 外观** 中切换界面语言和主题，保存生效。

[更多使用帮助](docs/USER_GUIDE.md) · [隐私](PRIVACY.md) · [反馈问题](https://github.com/simiooo/squirrel_translate/issues) · [MIT](LICENSE)
