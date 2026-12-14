# 开发与实现说明

[返回用户指南](../README.md) · [分发流程](DISTRIBUTION.md)

## 界面

浮窗保留圆润外形，内部用字号、留白和少量分隔线组织内容，不嵌套卡片。
所有按钮采用 ghost 样式，默认透明无描边，悬停和键盘焦点保留柔和反馈。
文字按钮默认保留左右 8、上下 6 的内边距，最小点击高度 32；内容对齐由外层布局补偿，
不通过去掉按钮内边距压缩点击范围。选择器同样保留内边距。
普通操作使用中性色，主要操作使用蓝色，成功使用绿色、危险操作使用红色。导航选中态使用明确背景、字重及 3 DIP 状态条，hover / pressed / focus 分开表达。
输入框的 hover/focus 使用覆盖绘制的下划线：hover 为灰色，focus 为主题色；
不改变边框宽度、内边距或控件尺寸，文字、光标和同行内容在状态切换时保持原位。
演示、自动划词、附带上下文和开机启动统一采用 14px 圆角复选框，选中时显示主题色与对勾，
标签使用中性色。整项可点击，支持 Tab / Space；hover 和键盘焦点保留轻量反馈，切换不改变布局。
复选框的内距、尺寸、图文间距和最小点击高度由 `controls.toggle_*` 统一调整。
同类界面遵循同一规则：相关信息紧密成组，文字沿同一条线对齐，
不添加义项序号或折叠前缀符号，展开状态由字重及无障碍语义表达。
刷新图标位于「翻译」标题旁，目标语言、置顶和关闭集中在右侧。
目标语言为无箭头的文字选择器，保留内边距、键盘选择与可滚动菜单。
浮窗不显示原文、查词入口或可展开的思考面板；译文中的选词查询仍可通过右键菜单使用。
等待时显示轻量 loading；思考每 100ms 合并更新一次，只显示最新一行，换行时轻微淡入。
节流在 UI 调度之前完成，正文和词典义项仍即时流式更新。
模型开始输出正文时立即隐藏思考，停止、完成或出错也会清理；遵循系统减少动态效果的偏好。
短句默认使用较矮的浮窗，底部操作始终可见。
主窗口采用自绘无边框顶栏与左侧导航，默认 1040 × 704；翻译工作台并排显示输入与流式结果。词汇表分为列表与详情。设置页采用 Meta 风格的纯白/纯黑画布、左侧图标导航和图标按钮：不显示「设置」标题，分类通过图标与 tooltip 切换，设置项在图标旁显示可见标签，保存/测试连接在底部右侧；标题和字段保持紧凑，父容器使用统一留白，左右保留外间距。宽度低于 880 时收起导航文字，翻译内容区不足 600 时上下排列，词汇详情提供返回入口。主题支持跟随系统、浅色、深色。

关闭主窗口会隐藏至托盘，退出使用托盘菜单；首次关闭给出一次提示。拖动和双击最大化沿用原生窗口行为，顶部补充 8 DIP 的缩放命中，最大化按显示器工作区布局。

### 间距主题

颜色、字阶、圆角与主要布局尺寸直接嵌入 OpenPencil 共用的 `design/tokens.json`。细分间距定义在 `cmd/squirrel/theme/spacing.json`。主窗口左右留白为 28，
翻译窗为 16；页面与翻译正文上下留白为 16。词典元信息、
义项和例句分别分组，只使用一层间距，避免 `gap` 与上下 `padding` 叠加。
设置行间距为 8，输入和选择器上下内距为 6；词性/释义与例句/译文的
配对间距由 `dictionary.pair_gap` 控制，默认为 4，义项之间保持独立分组。

| 主题分组 | 调整范围 |
|---|---|
| `main` | 主窗口边距、导航、区块、表单行、标签列宽 |
| `translation` | 浮窗边距、顶部/底部、loading 行、操作间距、正文段落与行高 |
| `controls` | ghost 按钮内距、图文间距、输入、选择器、下拉选项 |
| `dictionary` | 单词元信息、区块、义项、释义细节 |
| `vocabulary` | 词汇表行内距与详情间距 |
| `toolbar` | 划词工具条内距、控件间距与拖拽区内距 |

距离采用 DIP 逻辑像素；`*_line_height` 为行高倍数。
默认主题内嵌在程序中。调试时完全退出托盘程序，再加载外部主题，无需重新编译：

```powershell
.\dist\windows-amd64\squirrel_translate.exe --demo --spacing-file .\cmd\squirrel\theme\spacing.json
```

外部 JSON 也可只写需要覆盖的字段，其他字段沿用默认值，例如：

```json
{"translation":{"inset_x":8},"dictionary":{"sense_gap":14}}
```

未知字段、类型错误及超出范围的值会被拒绝。工具条窗口尺寸随内距调整。
loading 的上边距、图文间距与行高分别由 `translation.loading_y`、`loading_gap`、
`loading_line_height` 控制；旧的原文/思考展开面板间距已移除。
可离线渲染调试主题，不打开窗口、不发送模型请求：

```powershell
$env:SQUIRREL_UI_PREVIEW_DIR = "$PWD\artifacts"
$env:SQUIRREL_SPACING_FILE = "$PWD\cmd\squirrel\theme\spacing.json"
go test ./cmd/squirrel -run TestUIPreviews -count=1
```

## 模型配置

配置文件把服务商、模型和当前模型分开保存：

- `providers`：`id`、`name`、`base_url`。API Key 不写入配置文件，而是按服务商保存在 Windows 凭据存储；迁移前的 `llm-api-key` 继续供 `default` 服务商使用，新服务商使用 `llm-api-key:<provider-id>`。
- `models`：稳定配置标识 `id`、所属 `provider_id`、发给接口的 `model_id`、显示名、是否接受图片输入，以及该模型自己的请求参数。
- `current_model`：当前使用的模型配置 `id`。请求时通过 `Config.ActiveModel()` 解析出服务商和模型；保存的翻译会话使用自己的配置快照。

应用默认接入 [models.dev](https://models.dev) 的服务商与模型目录（MIT）：启动时若本地缓存超过 24 小时会在后台更新，模型设置页右上角的刷新按钮可手动更新；缓存写入数据目录的 `models.dev.json`。目录通过 v2 API 的 `chat-completions` 端点筛选可用的 Chat Completions 服务商，保留模型 ID、显示名、图片/推理/结构化输出能力；依赖部署变量的地址（如 Azure、Bedrock、Vertex）不自动导入，需要自定义服务商。首次启动、离线或更新失败时使用内置的少量精选服务商作为回退。

设置页支持切换服务商/模型、添加/删除模型和服务商，以及通过可搜索的目录面板从 models.dev 添加服务商和模型。基础地址、模型 ID、显示名和 API Key 均可修改；模型列表按服务商保存，当前模型只保存引用。

旧版 `settings.json` 中的单一 `endpoint`、`model` 及模型参数会在加载时迁移为 `default` 服务商下的一个模型；保存后只写新结构。不同模型的参数互不影响，切换模型时读取对应模型的参数。

原型实现 **Chat Completions 兼容接口**。基础地址如
`https://api.deepseek.com`、`https://your-provider.example/v1`，模型 ID 以供应商为准。
没有路径的基础地址会补 `/v1`；带有路径的地址（例如 models.dev 提供的 `/v1beta/openai`、`/v3`）按原样使用。
不要把 API Key 放进 URL，地址中不允许用户名、查询参数或锚点。

词典结构化输出支持三种设置：

| 设置 | 用途 |
|---|---|
| `prompt` | 由提示词要求 JSON，兼容性优先，作为初始默认值 |
| `json_object` | 供应商支持 JSON 对象模式时使用 |
| `json_schema` | 供应商支持 JSON Schema 时使用；Schema 由 Go 类型生成 |

模型不支持某种模式时会明确报错，用户可以切回 `prompt`。
程序不会在失败后静默发起额外收费请求。
单词的请求与 JSON Schema 均使用精简格式：`senses` 最先输出，每个义项最多 80 字符，
再输出收藏去重所需的 `source_language` 和 `lemma`。所选单词由本地会话提供，模型无需重复生成。
第一条完整释义解析完成即显示，无需等待后续元数据；旧词汇表中的详细释义仍可正常打开。
精简通过减少请求的字段与义项数量实现，不会截断 JSON 或覆盖已配置的思考等级、输出上限。
思考等级、温度和输出上限直接显示在当前模型的设置中；其他选项位于「更多参数」。截图翻译前会检查当前模型是否勾选了图片输入支持。

| 参数 | 配置 |
|---|---|
| 思考等级 | 默认、关闭、极低、低、中、高、极高、最高；发送 `none/minimal/low/medium/high/xhigh/max` |
| 温度 | 0–2 |
| 输出上限 | 正整数；按接口选择 `max_tokens` 或 `max_completion_tokens`，只发送一种 |
| Top P | 0–1 |
| 频率惩罚、存在惩罚 | -2–2 |
| Seed | 整数；需要模型支持，不保证完全复现 |

数值留空时不发送，使用供应商默认值；明确填写 `0` 会发送零值。
思考等级「默认」不发送 `reasoning_effort`，各等级是否可用取决于模型。
`max_completion_tokens` 包含正文与思考 token；通常只调整温度或 Top P 中的一项。
参数约定参考 [OpenAI 官方 Chat Completions 文档](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create)，
兼容供应商的实际支持范围以该模型为准。SDK 或供应商报告不兼容时显示错误，
不在失败后静默删除参数或重试。
「重置参数」只重置当前模型的参数，保存后生效；「测试连接」使用已保存的当前模型配置。
旧版设置文件会自动迁移并沿用默认值，不会强制添加采样参数。
没有 `reasoning_content` 的模型只显示正文；不要求或伪造隐藏思考。
尚未实现供应商原生 Responses、Messages 等其他协议。
HTTP 客户端遵循 Go 的 `HTTP_PROXY` / `HTTPS_PROXY` / `NO_PROXY` 环境变量。

## 数据与窗口生命周期

默认目录是 `%APPDATA%\SquirrelTranslate`：

- `settings.json`：不含 API Key 的偏好配置。
- `models.dev.json`：models.dev 服务商/模型目录的本地缓存。
- `vocabulary.json`：带版本号的词汇表；通过临时文件、同步和原子替换写入。
- `vocabulary-export.json`：用户主动点击导出后生成。

可用 `--data-dir <目录>` 指定独立数据目录。
API Key 属于应用的 Windows 凭据空间，不随 `--data-dir` 分开。
原型使用版本化 JSON 持久化词汇表；数据量和查询需求增长后可替换为 SQLite。
窗口生命周期与词汇表独立：关闭翻译不会删除已收藏的词汇。
普通翻译历史默认不保存；思考不写入词汇表。

选文最多读取 12000 个 UTF-16 字符，上下文最多 2400 个。
只有显式翻译、重新翻译或连接测试才会请求模型；自动划词阶段不会联网。
原文是翻译主体，上下文只用于消歧，locale 是语言偏好提示。

## 构建和测试

需要 Windows amd64/arm64 与 Go 1.27.1+。Go 1.21+ 的自动工具链功能可下载所需版本。

```powershell
.\scripts\build.ps1
go test ./...
go vet ./...
```

打包构建使用 `-H=windowsgui`，双击运行没有终端窗口。
依赖已通过 `go.mod` / `go.sum` 固定：

- `github.com/egoist/mygo`：原生窗口、控件、托盘、Markdown 和系统凭据。
- `github.com/sashabaranov/go-openai`：兼容模型请求、流式 SSE 与推理字段。
- `github.com/go-playground/validator/v10`：配置、义项和收藏数据校验。
- `github.com/invopop/jsonschema`：从 Go 类型生成模型响应 Schema。
- `golang.org/x/sys/windows`、`golang.org/x/text`：Windows API、Unicode 处理。
- `internal/segment/zh_words.txt`：由 go-ego/gse 和 jieba 的中文词频数据精简的离线分词表，许可证记录在 `THIRD_PARTY_NOTICES.txt`。
- `cmd/squirrel/icons_windows.go`：设置、导航与浮层图标使用 Lucide v1.91.0 的 24 网格圆角 SVG 几何，许可证记录在 `THIRD_PARTY_NOTICES.txt`。

测试覆盖流式字段、完整义项的增量解码、截图单词/短语词典分流、双图截图请求与原文标记解析、
离线中文分词、悬停查词上下文传递、异常输出、请求中断、上下文关闭、
本地持久化/去重/损坏保护、显示器边界，以及取词辅助进程超时回收。
UI 测试覆盖小窗口操作可见性、下拉菜单的键盘选择与滚动、状态控件键盘绑定。
可设置 `SQUIRREL_UI_PREVIEW_DIR` 后运行 `go test ./cmd/squirrel -count=1`，生成离线界面预览。

## 取词兼容性与原型边界

取词使用 UI Automation TextPattern；没有读取整个文档，也不会自动发送 Ctrl+C。
首先沿焦点和鼠标命中元素的 Raw View 父链查找，最多 32 层，到前台窗口根节点停止。
未找到可读选区时，仅在该窗口的 Document 后代节点中补查 TextPattern，最多检查 64 个文档节点，
跳过屏幕外及密码文档。此路径用于兼容选区位于嵌套文档、焦点仍在外层查看器的情况（如 Chrome PDF）。
对象占位符及空选区不会中止后续查找；始终只接受 GetSelection 返回的可读文字。
查询方式参考 [Microsoft UI Automation 元素查找文档](https://learn.microsoft.com/en-us/windows/win32/winauto/uiauto-obtainingelements)。
COM 在独立进程的 MTA 线程中运行，1500ms 超时；Windows Job Object 确保辅助进程
不会在主程序结束后遗留。输入监听只提取选择手势，不记录键入内容。

支持程度取决于目标应用是否提供选文接口。密码控件会被跳过；高权限应用、
图片、扫描 PDF、自绘控件及远程桌面中的选文不保证可读。失败时可主动使用剪贴板或手动输入。
取词准确度与上下文可用性需要逐应用验证。部分控件只给出整个编辑区坐标，此时使用鼠标位置作锚点。

自动模式使用本地启发式区分单词、短语和句子，不增加独立模型请求：
排除明显句子标点和部分常见主谓结构后，将 2–8 个词、最多 120 字符的片段视为短语；
中日无空格文本按长度作初判（1–4 字符为单词、5–16 字符为短语）。
这些规则无法准确解析所有语言的语法，短句、长词和短语仍可能有歧义；
可在首页或浮窗底部切换类别重新翻译。历史词条没有类别时按文本推断，备注和旧版丰富释义保持可读。
LLM 内容是生成释义，并非经过词典数据库核验的完整辞条。

截图翻译由视觉模型在同一次图片请求中判定内容类型：单词或短语返回包含识别词、义项、词形和音标的精简词典 JSON；句子或段落返回 `<source>` 与 `<translation>` 两个标记块。请求同时附带框选图片和四周扩大的上下文图片，模型只翻译框选图片，上下文图片仅用于消歧。客户端只缓存开头少量字节用于区分词典 JSON、标记块和纯文本回退，随后分别复用词典义项流式解析和正文流式显示；模型偶尔用 ` ```json ` 包裹词典时也会去掉代码围栏，避免把协议数据直接展示给用户。

原文区域的悬停查词使用 `internal/segment` 的离线分词：拉丁文字按单词边界切分，中文使用内置的紧凑词频表做最短路径切分，不额外发起模型请求。悬停状态和查词卡片由共享的 `source_windows.go` 组件渲染。点击词语时，第二级请求沿用现有词典 JSON 协议，并强制附带原句附近的上下文和当前译文，因此仍然复用词形、词性、收藏与朗读逻辑；未置顶窗口关闭时，父请求和查词请求都会取消。

本次桌面实测验证了：原型渲染、释义展示、收藏、置顶保留、独立进程取词、
不抢焦点的工具条，以及工具条到流式浮窗的切换。
浏览器兼容性实测被自动化工具的 URL 识别保护中止，**未标为通过**。
嵌套 PDF 文档选区、深层父节点、空选区、密码与屏幕外节点过滤、前台窗口查找边界和 COM 引用释放已有模拟提供程序回归测试；
这些测试不替代 Chrome PDF 的实机验证。
尚未完成真实 API Key 联调、Office/PDF/终端矩阵和混合 DPI 的实机覆盖。
已提供安装器与 ZIP 分发，以及应用内检查、校验和重启更新，详见 [更新机制](UPDATES.md)。尚未提供 OCR 和代码签名。
