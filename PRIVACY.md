# Privacy / 隐私说明

松鼠翻译（Squirrel Translate）在本机保存设置、词汇表和模型目录缓存，默认目录为
`%APPDATA%\SquirrelTranslate`。API Key 通过 Windows 凭据存储保存，不写入配置文件。

翻译时，选中的文本、通过输入卡片附加的图片、目标语言以及启用时的上下文会发送至
用户配置的模型服务。截图翻译还会发送框选区域及其周边扩大的上下文图片；点击原句
查词时发送所选词语、原句上下文和当前译文。上下文图片只用于辅助模型理解框选区域，
不会整段翻译。
该服务如何保存或处理请求取决于其隐私政策。应用不提供自有的翻译中转服务，
不添加遥测或广告。演示模式不发送模型请求。全局输入监听只用于判断划词操作，
不是键盘内容记录器。卸载默认保留设置、词汇表及凭据，便于重装。

正式版默认每天向 GitHub 检查一次新版本，可在「设置 → 更新」关闭。更新检查和下载不发送选文、词汇表、模型配置或 API Key；GitHub 会收到常规网络连接信息。只有用户点击更新后才下载并安装。

应用默认从 [models.dev](https://models.dev) 获取服务商与模型目录，并将目录缓存到本地数据目录。该请求只发送常规网络信息，不包含选文、词汇表、模型配置或 API Key；离线或失败时使用内置回退目录。

Settings, vocabulary and the model catalog cache are stored locally in `%APPDATA%\SquirrelTranslate`.
API keys use the Windows credential store, not the settings file. Translation sends
selected text, images attached through the input card, target language and optional
context to the model endpoint you configure. Screenshot translation also sends the
selected image region and an expanded context image around it. Clicking a word for lookup
sends the chosen word, its source context, and the current translation.
That provider's privacy policy applies. The app adds no telemetry, advertising or
translation relay. Demo mode makes no model requests. Global input monitoring detects
selection gestures; it does not log typed text. Uninstall preserves user data and credentials.

Published builds check GitHub for updates daily by default; disable this under Settings → Updates.
Update requests do not send selected text, vocabulary, model settings or API keys. GitHub receives
ordinary network connection information. Downloads and installation start only after you choose to update.

The app fetches the provider and model catalog from [models.dev](https://models.dev) and caches it locally.
That request carries only ordinary network information, not selected text, vocabulary, model settings, or
API keys. The built-in fallback catalog is used offline or when the update fails.
