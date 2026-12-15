# 开发与实现说明

[返回用户指南](../README.md) · [分发流程](DISTRIBUTION.md)

## 界面

浮窗保留圆润外形，内部用字号、留白和少量分隔线组织内容，不嵌套卡片。
所有按钮采用 ghost 样式，默认透明无描边，悬停和键盘焦点保留柔和反馈。
文字按钮默认保留左右 8、上下 6 的内边距，最小点击高度 32；内容对齐由外层布局补偿，
不通过去掉按钮内边距压缩点击范围。选择器同样保留内边距。
界面使用中性的黑白灰，主要操作使用深色（深色外观为浅色），成功使用绿色、危险操作使用红色；不使用蓝色作为界面强调色。导航选中态使用明确背景、字重及 3 DIP 状态条，hover / pressed / focus 分开表达。
输入框的 hover/focus 使用覆盖绘制的下划线：hover 为灰色，focus 为主题色；
不改变边框宽度、内边距或控件尺寸，文字、光标和同行内容在状态切换时保持原位。
演示、自动划词、附带上下文和开机启动统一采用 14px 圆角复选框，选中时显示主题色与对勾，
标签使用中性色。整项可点击，支持 Tab / Space；hover 和键盘焦点保留轻量反馈，切换不改变布局。
设置页的布尔开关统一使用「是否…」提问式标签，开关紧跟在标签右侧并保留 8 DIP 间距。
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
主窗口采用自绘无边框顶栏与左侧导航，默认 1040 × 704；浅色画布为纯白，翻译工作台的输入与流式结果以留白和中性浅底区分，不描边。词汇表分为响应式窄列表与右侧悬浮圆角详情面板：词条、音标和首条释义在列表卡片中纵向排列，卡片之间保留间距；列表右侧为滚动条预留独立槽位，卡片与搜索框右缘对齐；选中行使用 Meta 状态叠加的轻量浅底与深色文字，详情面板、输入框使用中性浅灰底，详情面板保留细描边与轻微阴影。设置页采用 Meta 风格的纯白/纯黑画布、左侧图标导航和图标按钮：不显示「设置」标题，分类通过图标与 tooltip 切换，设置项在图标旁显示可见标签，保存设置位于底部右侧，模型测试位于服务商与模型页的模型行；标题和字段保持紧凑，父容器使用统一留白，左右保留外间距。宽度低于 880 时收起导航文字，翻译内容区不足 600 时上下排列，词汇详情提供返回入口。主题支持跟随系统、浅色、深色。

关闭主窗口会隐藏至托盘，退出使用托盘菜单；首次关闭给出一次提示。拖动和双击最大化沿用原生窗口行为，顶部补充 8 DIP 的缩放命中，最大化按显示器工作区布局。

### 主题与间距

界面颜色和尺寸通过主题令牌读取，不再在组件里写死。`internal/theme` 是 Ant Design 风格的简化主题引擎：seed token 经 `default`、`dark`、`compact` 算法派生 map token。颜色部分沿用 `@ant-design/colors` 的十级色阶和 Ant Design 的主色、状态色、中性色映射；本应用把面板和边框映射到中性色令牌，主色种子也设为中性色，仅用于按钮与激活图标，界面不使用蓝色；悬停、按下和选中态采用 Meta Astryx 的透明叠加规范（`internal/theme/overlay.go`：浅色 `#053659`、深色 `#FFFFFF`，hover 0x0C、pressed 0x19）；尺寸部分沿用其字号指数阶梯、size/controlHeight 和圆角派生规则。`internal/theme/theme_test.go` 锁定默认 seed 的输出与 Ant Design 一致。

`cmd/squirrel/apptheme.go` 定义本应用的 seed（浅色/深色）：主色为中性色（浅色 `#404040`、深色 `#8C8C8C`），状态叠加墨色为 `ColorOverlay`（浅色 `#053659`、深色 `#FFFFFF`），成功/警告/错误沿用 Ant Design 默认种子色，字号基准 12、`sizeUnit`/`sizeStep` 为 4、圆角基准 10、控件高度 28；浅色背景/文字基色为 `#FFFFFF`/`#000000`，深色为 `#000000`/`#FFFFFF`。**所有颜色角色都由 seed 和算法派生，没有手写的角色颜色覆盖**：

- 界面底色：Canvas/Surface 取自 `colorBgBase`/`colorBgContainer`；浅色 Panel 取 `colorBgLayout`（`#F5F5F5`），深色 Panel 取 `colorBgElevated`；Rule/Border/PanelBorder 取 `colorBorderSecondary`/`colorBorder`。Text 取自 `colorText`，Secondary/Muted/Close 统一取自 `colorTextSecondary`（`colorTextTertiary` 在小字号说明文字上对比度不足 4.5:1，因此不使用）；SelectionText/ActiveText 取自 `colorText`。
- 强调与状态色：Accent、AccentHover、AccentPressed 取自主色色阶（主色种子本身为中性灰）；主按钮的 hover/pressed 在浅色主题取更深色阶、在深色主题取更浅色阶，保证 AccentText 对比度。Focus 取自 `colorTextTertiary`，作为柔和的中性焦点环颜色；焦点环宽 2px、外偏移 3px，词汇表卡片把焦点环内嵌 2px，避免被滚动区域裁切。Success/Danger/Warning 前景取自对应色阶的深色档（浅色主题）或浅色档（深色主题），以保证文字对比度；SuccessSubtle/DangerHover/DangerPressed 使用 Ant Design 的语义背景 token。深色主题下 Accent 也取主色色阶的浅色档，因为本应用把 Accent 用作深色表面上的前景色。
- 交互与遮罩：Hover/Pressed/Selection/SelectionHover 使用 `ColorOverlay` 按 Meta 的 0x0C/0x19 alpha 生成半透明叠加（浅色 `#053659`、深色 `#FFFFFF`），在任意表面合成；选中激活行沿用 hover 叠加，hover 时不再二次加深。Disabled 使用 `colorTextDisabled`，文本选区使用 `colorFill`，Shadow/Scrim 使用 `colorBgMask`，AccentText 使用 `colorBgBase`。颜色统一写为 `#RRGGBB`/`#RRGGBBAA`，与 mygo 的 `ui.Hex` 和设计快照兼容。

`TestAppThemeColorsAreDerivedFromSeeds` 验证修改主色会带动强调色，修改状态叠加墨色会带动 Hover/Pressed/Selection/Active，修改背景色或文字基色会带动对应角色变化；`TestAppThemeTextContrast` 验证浅色和深色下所有文字角色在画布、卡片、面板及各交互/状态背景上的对比度不低于 4.5:1。`Space/4`–`Space/32` 和 `Type/*` 由 seed 派生；`Space/1`、`Space/2` 是紧凑排版的补充细分值。

`cmd/squirrel/theme_windows.go` 是对应的 mygo ThemeProvider。每个界面构建时调用 `minimalTheme(c)`（内部为 `provideTheme(c)`）：按 `appearance`（跟随系统/浅色/深色）和系统外观选择浅色或深色算法，缓存两个 `ui.Theme`（同一外观复用同一指针），通过 `c.SetTheme` 注入当前 context。`colorToken(c, name)` 按 context 的主题取角色色，嵌套 `ui.Themed` 可切换颜色；`metric(name)` 读取当前活动主题的度量。系统外观变化会触发重构并重新选择主题。

大块背景、面板和边框使用中性色阶，悬停、按下与选中态使用 Meta 状态叠加，强调色为中性深色/浅色，界面不使用蓝色；浅色画布为纯白。细分组件间距（按钮、输入框、选择器内距，工具栏、词典、词汇表、浮窗的具体间距）是组件 token，集中在 `cmd/squirrel/theme/spacing.json`，与通用 `Space/*` 阶梯分开，便于按组件调优。默认主题内嵌在程序中。调试时完全退出托盘程序，再加载外部间距主题，无需重新编译：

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

`design/tokens.json` 是 OpenPencil 设计文件使用的快照。应用运行时不再直接读取它，`TestAppThemeMatchesDesignTokens` 会校验生成主题与快照中所有颜色和度量的值一致。修改 seed 后运行下面的命令重写快照，再运行完整测试：

```powershell
go test ./cmd/squirrel -run '^TestAppThemeMatchesDesignTokens$' -count=1 -update-design-tokens
```

`design/tools/build-design.mjs` 也从该快照读取变量，不再维护独立调色板；设计稿中的历史角色名（Sidebar/Selected/Indicator 等）在脚本中映射到当前的 Panel/Active/Accent 等 token。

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

应用默认接入 [models.dev](https://models.dev) 的服务商与模型目录（MIT）：启动时若本地缓存超过 24 小时会在后台更新，「服务商与模型」二级页中悬停服务商标题后显示的刷新模型列表按钮可手动更新；缓存写入数据目录的 `models.dev.json`。目录通过 v2 API 的 `chat-completions` 端点筛选可用的 Chat Completions 服务商，保留模型 ID、显示名、图片/推理/结构化输出能力；依赖部署变量的地址（如 Azure、Bedrock、Vertex）不自动导入，需要自定义服务商。首次启动、离线或更新失败时使用内置的少量精选服务商作为回退。

设置「模型」一级页只保留服务商与模型级联选择、当前模型高亮和空状态；当前模型为空或引用失效时自动选择第一个可用模型。管理位于「服务商与模型」二级页：顶部可从 models.dev 远程目录或自定义添加服务商，服务商和模型的操作图标只在悬停对应行或确认框打开时显示；供应商和模型分别在独立表单中编辑，删除均使用 popconfirm 二次确认。两张表单默认精简：服务商只显示服务商 ID，API 地址与 API Key 在「是否显示更多选项」后；模型只显示模型 ID 与「是否支持图片输入」开关，新模型默认开启图片输入，模型名称及请求参数在「是否显示更多选项」后；隐藏字段校验失败时会自动展开更多选项。表单完成时只应用设置草稿，底部保存设置后写入配置。基础地址、模型 ID、显示名和 API Key 均可修改；模型列表按服务商保存，当前模型只保存引用。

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
模型默认只展示模型 ID 与「是否支持图片输入」；思考等级、温度、输出上限及其他参数位于「是否显示更多选项」后。截图翻译前会检查当前模型是否开启图片输入支持。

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
- `jobs/<id>.json`：异步翻译任务记录与结果缓存（不含 API Key）。
- `vocabulary-export.json`：用户主动点击导出后生成。

配置、词汇表、窗口状态与任务文件都使用进程内互斥 + 操作系统级文件锁（Windows `LockFileEx`）跨进程串行化，并通过临时文件 + 原子替换写入。配置修改通过 `store.UpdateConfig` 在配置锁内完成读改写；凭据变更附带回滚闭包，校验或写入失败时恢复原 API Key。任务文件按任务 ID 独立加锁，状态迁移（queued → running → succeeded/failed/cancelled）在锁内完成。

## 内核与命令行

`internal/service` 是与界面无关的应用内核，供桌面应用、命令行和未来交互入口复用：

- 配置事务、服务商/模型 CRUD 与当前模型切换（校验、级联删除、唯一 ID 生成、密钥写入/删除及回滚）。
- 翻译请求校验（文本/图片互斥、图片数量/大小/格式/尺寸、模型图片能力、API Key 是否存在）、模式与目标语言解析、模型覆盖、词典/译文聚合与词汇收藏；不对外暴露流式接口。
- 异步任务存储与生命周期：独立任务锁、崩溃/超时 worker 回收、取消并终止 worker 进程、`jobs prune` 清理。
- 词汇表与模型目录操作；共享类型与纯配置编辑规则在 `internal/core`，凭据命名与系统凭据存储封装在 `internal/credentials`，跨进程锁在 `internal/filelock`。

`cmd/squirrel-cli` 是独立控制台程序，默认输出 JSON，覆盖配置、当前模型、服务商与模型管理/测试、models.dev 目录、同步/异步翻译、任务查询/等待/取消/清理、词汇表管理。异步任务通过独立的一次性后台 worker 执行：父进程不等待也不继承管道，worker 将标准输入输出连接到空设备，受请求超时 + 60 秒硬超时约束，完成、失败或取消后退出；任务记录保存提交时的配置快照，worker 执行时从系统凭据存储读取 API Key。构建脚本会将 CLI 暂存为平台资源，使便携目录、ZIP 与 NSIS 安装包都包含 `squirrel_translate_cli.exe`。详见 [CLI 文档](CLI.md)。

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

主窗口输入卡片支持最多 9 张图片（`inputImages`），缩略图以 `ui.Cover` 裁切铺满为同尺寸方块，并用 `ui.ScrollHorizontal` 横向排列；移除图标只在悬停对应缩略图时显示在右上角。点击翻译后直接创建嵌入式 `translation` 结果并设置 `core.Selection.Images`，原文、译文和词典都在右侧结果卡片内流式显示，不再为输入图片打开截图结果浮窗；多张图片按顺序作为同一请求的多模态图片发送，输入图片与手动文本仍互斥，继续添加图片、移除图片或输入文本会释放旧的工作区结果会话。

原文区域的悬停查词使用 `internal/segment` 的离线分词：拉丁文字按单词边界切分（句号后紧跟大写词时保持为两个可查词，不把 `artificial.This` 合成一个词；小数、首字母缩写和域名中的句点仍保留在同一词内），中文使用内置的紧凑词频表做最短路径切分，不额外发起模型请求。非单词或短语的原文通过 Markdown 渲染（标题、段落、列表、引用、代码块与表格），段落和标题中的词语仍保留查词；`source_markdown_windows.go` 替换 Markdown 的段落/标题叶子来维持逐词交互，原文容器右侧预留滚动条槽位。悬停或激活的词只改变文字颜色并加下划线，不绘制背景。点击词语可切换多选，长按约 350ms 后拖动可选择连续词语；拖动选择以 40ms 节流更新，查找请求在 220ms 防抖后合并发送，多选词按顺序拼接成查词短语，选中词持续高亮；相邻选中词之间的可见分隔符也延伸下划线，使连续选词的下划线连成一条线。查词内容由共享的 `source_windows.go` 组件作为内容栏渲染：窗口达到 `Layout/PaneBreakpoint` 时固定在右侧，窄窗口时紧跟主内容下方，短内容不会在主内容与查词栏之间留下空白，长译文仍由主区域自己滚动，不再覆盖原文或译文。查词栏顶部的收藏按钮紧随「查词」标题；复制、关闭等右侧操作统一右对齐，视觉右缘与标题栏关闭按钮一致。点击词语时，第二级请求沿用现有词典 JSON 协议，并强制附带原句附近的上下文和当前译文，因此仍然复用词形、词性、收藏与朗读逻辑；请求期间与主翻译共用思考预览，先展示思考文字，再逐条追加词典义项并跟随末尾。思考文字不使用左侧竖线，改为比正文更淡的灰色。未置顶窗口关闭时，父请求和查词请求都会取消。

本次桌面实测验证了：原型渲染、释义展示、收藏、置顶保留、独立进程取词、
不抢焦点的工具条，以及工具条到流式浮窗的切换。
浏览器兼容性实测被自动化工具的 URL 识别保护中止，**未标为通过**。
嵌套 PDF 文档选区、深层父节点、空选区、密码与屏幕外节点过滤、前台窗口查找边界和 COM 引用释放已有模拟提供程序回归测试；
这些测试不替代 Chrome PDF 的实机验证。
尚未完成真实 API Key 联调、Office/PDF/终端矩阵和混合 DPI 的实机覆盖。
已提供安装器与 ZIP 分发，以及应用内检查、校验和重启更新，详见 [更新机制](UPDATES.md)。尚未提供 OCR 和代码签名。
