# 松鼠翻译 · Squirrel Translate

[English](README.en.md)

Windows 划词翻译工具，支持中英文界面、翻译浮窗和单词收藏。

## 安装

### 方式一：下载安装

[前往 Releases 下载](https://github.com/simiooo/squirrel_translate/releases)

### 方式二：通过 PowerShell 安装

```powershell
[Net.ServicePointManager]::SecurityProtocol = 3072; irm https://github.com/simiooo/squirrel_translate/releases/latest/download/install.ps1 | iex
```

安装后从开始菜单打开 **Squirrel Translate**。更新时先从托盘退出，再运行同一条命令。

## 界面预览

![主界面（演示模式）](docs/images/main-window.jpg)

![翻译浮窗（演示模式）](docs/images/translation-window.jpg)

## 首次使用

1. 打开 **设置 → 模型**，点击 **管理服务商与模型**，添加服务商（API 地址与 API Key 在「更多选项」中），再添加模型和选择 **当前模型**。服务商和模型目录自动从 models.dev 更新，也可自定义；支持 Chat Completions 兼容接口。
2. 点击 **保存设置**。可在服务商与模型页悬停模型行后点击测试按钮；连接测试会发送真实请求。没有 Key？打开右上角 **演示** 即可体验。
3. 在其他应用中选中文字，点击翻译，或按 **Ctrl+Alt+T**。

点击 **置顶** 保留翻译浮窗，点击 **☆** 收藏单词或短语。
在 **设置 → 外观 → 界面语言** 切换中文 / English，保存生效。

[更多使用帮助](docs/USER_GUIDE.md) · [隐私](PRIVACY.md) · [反馈问题](https://github.com/simiooo/squirrel_translate/issues) · [MIT](LICENSE)
