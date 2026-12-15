# 命令行接口 · CLI

[English](CLI.en.md)

面向 agent：[Agent 入口 Prompt](AGENT_PROMPT.md) · [Agent 安装指南](AGENT_INSTALL.md) · [Agent 使用指南](AGENT_USAGE.md)

松鼠翻译提供独立的命令行程序 `squirrel_translate_cli`，面向 agent 与自动化脚本，复用桌面应用的配置、API Key、词汇表和 `models.dev` 模型目录。

- 所有命令默认输出 JSON；失败时向标准错误输出 `{"error":"..."}`，退出码非零。
- 支持同步与异步翻译，不提供流式输出。
- 异步任务通过 32 位十六进制任务 ID 查询；任务与结果缓存在本地 `jobs/` 目录。
- API Key 仅保存在系统凭据管理器（与桌面应用共用 `Squirrel Translate` 命名空间），不会写入配置、任务文件或日志。
- 配置、词汇表、任务文件均通过跨进程文件锁 + 原子替换更新，多个 CLI 进程、异步 worker 与桌面应用可同时操作。

## 获取程序

发布压缩包中与 `squirrel_translate.exe` 位于同一目录，文件名为 `squirrel_translate_cli.exe`。也可以从源码构建：

```powershell
go build -o squirrel_translate_cli.exe ./cmd/squirrel-cli
```

若安装目录不在 `PATH` 中，请使用完整路径调用。以下示例使用命令名 `squirrel_translate_cli`。

全局选项可放在命令任意位置：

```text
--data-dir <目录>   使用独立数据目录（默认 %APPDATA%\SquirrelTranslate）
--compact           输出单行紧凑 JSON
--version           显示版本
--help              显示帮助；可用 `help <命令>` 查看子命令帮助
```

## 配置

```powershell
squirrel_translate_cli config show
squirrel_translate_cli config get timeout_seconds
squirrel_translate_cli config set timeout_seconds 120
squirrel_translate_cli config set include_context false
squirrel_translate_cli config set appearance dark
squirrel_translate_cli config set current_model deepseek/deepseek-v4-pro
squirrel_translate_cli config fields
squirrel_translate_cli config path
```

支持的配置字段：`ui_language`、`primary_language`、`secondary_language`、`shortcut`、`screenshot_shortcut`、`timeout_seconds`（10–600）、`include_context`、`auto_capture`、`remember_popup_position`、`structured_mode`（`prompt`/`json_object`/`json_schema`）、`excluded_apps`、`appearance`、`current_model`。

`model use` 与 `config set current_model` 等价；`config show` 不包含 API Key。

## 服务商管理

```powershell
# 查看服务商（* 当前、模型数量、API Key 是否已配置）
squirrel_translate_cli provider list
squirrel_translate_cli provider show deepseek

# 从 models.dev 目录添加服务商，并同时添加推荐模型（如 DeepSeek Flash）
squirrel_translate_cli catalog providers --search deepseek
squirrel_translate_cli catalog models deepseek
squirrel_translate_cli provider add deepseek --from-catalog --default-model

# 添加自定义服务商
squirrel_translate_cli provider add my-provider --name "My Provider" --base-url https://api.example.com/v1

# API Key 建议从标准输入传入，避免留在命令历史中
Get-Content key.txt | squirrel_translate_cli provider key set my-provider --stdin
# 或
squirrel_translate_cli provider update my-provider --api-key-stdin

squirrel_translate_cli provider key status my-provider
squirrel_translate_cli provider key delete my-provider
squirrel_translate_cli provider update my-provider --name "New Name" --base-url https://api.example.com/v1
squirrel_translate_cli provider use my-provider
squirrel_translate_cli provider remove my-provider
squirrel_translate_cli provider test my-provider --model my-provider/gpt
```

- 添加或删除服务商会同时维护其模型；不能删除最后一个服务商或最后一个模型。
- 删除服务商会同时删除该服务商的 API Key。
- `provider use <id>` 会选择该服务商的第一个模型。
- `catalog refresh` 刷新本地模型目录缓存（来自 models.dev）。

## 模型管理

```powershell
squirrel_translate_cli model list
squirrel_translate_cli model list --provider deepseek
squirrel_translate_cli model show deepseek/deepseek-flash

# 添加模型（新模型会成为当前模型）
squirrel_translate_cli model add deepseek --model-id deepseek-flash --name "DeepSeek Flash" --reasoning-effort low --temperature 0.2

# 更新模型（只修改显式给出的选项；clear 可清除可选数值参数）
squirrel_translate_cli model update deepseek/deepseek-flash --reasoning-effort low --top-p clear
squirrel_translate_cli model update deepseek/deepseek-flash --vision=false

squirrel_translate_cli model use deepseek/deepseek-v4-pro
squirrel_translate_cli model test deepseek/deepseek-flash
squirrel_translate_cli model remove deepseek/deepseek-v4-pro
```

模型参数选项（`add`/`update` 通用）：`--reasoning-effort`、`--token-limit-field`、`--temperature`、`--top-p`、`--max-output-tokens`、`--presence-penalty`、`--frequency-penalty`、`--seed`、`--vision=true|false`、`--no-vision`。数值参数使用 `clear` 表示不发送该参数。模型配置 ID 默认是 `<providerID>/<modelID>`，可用 `--id` 指定。

`current` 命令返回当前使用的服务商、模型以及 API Key 是否已配置：

```powershell
squirrel_translate_cli current
```

## 翻译

```powershell
# 同步翻译（默认）
squirrel_translate_cli translate --text "Hello world" --target 简体中文

# 文本也可以来自位置参数、标准输入或文件
squirrel_translate_cli translate --stdin --mode sentence < input.txt
squirrel_translate_cli translate --file article.txt --target English

# 单词/短语查词并保存到词汇表
squirrel_translate_cli translate --text "take off" --mode phrase --context "The plane will take off soon." --save --note "aviation"

# 图片翻译（最多 9 张，支持 PNG/JPEG/GIF/WebP）
squirrel_translate_cli translate --image shot1.png --image shot2.png --target 简体中文
squirrel_translate_cli translate --image shot.png --context-image wider.png

# 临时使用其他模型，不改变当前模型
squirrel_translate_cli translate --text "Hello" --model deepseek/deepseek-v4-pro

# 本地演示（不联网、不需要 API Key）
squirrel_translate_cli translate --text "hello" --demo
```

主要选项：

| 选项 | 说明 |
| --- | --- |
| `--text` / 位置参数 / `--stdin` / `--file` | 文本输入，四选一 |
| `--image` | 图片输入，可重复，最多 9 张；与文本互斥 |
| `--context-image` | 随图片发送的上下文画面（仅辅助消歧） |
| `--mode` | `auto`（默认）、`word`、`phrase`、`sentence` |
| `--target` | 目标语言，留空或 `auto` 为自动 |
| `--context` | 原文上下文 |
| `--include-context=true\|false` | 覆盖配置中的上下文开关 |
| `--locale` | 语言环境提示 |
| `--source` / `--note` | 来源标签 / 词汇备注 |
| `--model` | 临时指定模型配置 ID |
| `--demo` | 本地演示 |
| `--save` | 词/短语结果自动加入词汇表 |
| `--async` | 异步执行，立即返回任务 ID |

同步输出示例：

```json
{
  "mode": "sentence",
  "target_language": "简体中文",
  "text": "你好，世界",
  "provider": {"id": "deepseek", "name": "DeepSeek"},
  "model": {"id": "deepseek/deepseek-flash", "model_id": "deepseek-flash", "name": "DeepSeek Flash"},
  "demo": false
}
```

单词/短语结果包含 `dictionary` 字段；图片翻译的识别原文在 `recognized_text`；`--save` 时包含 `saved`、`vocabulary_entry_id`，无法保存时包含 `save_error`。

## 异步任务

```powershell
# 提交后立即返回任务 ID（与同步译文字段相同，另加 --async）
squirrel_translate_cli translate --async --text "Hello world" --target 简体中文
# => {"id":"2df6...","status":"queued","created_at":"...","updated_at":"..."}

squirrel_translate_cli jobs get <id>
squirrel_translate_cli jobs wait <id> --timeout 120
squirrel_translate_cli jobs list --status succeeded --limit 20
squirrel_translate_cli jobs cancel <id>
squirrel_translate_cli jobs prune --older-than 7d
squirrel_translate_cli jobs prune --all
```

任务状态：`queued`、`running`、`succeeded`、`failed`、`cancelled`。`jobs get` / `jobs wait` 返回包含 `result` 的任务对象，结构与同步结果相同。异步任务提交时会保存配置快照和输入内容，worker 执行时从系统凭据管理器读取 API Key。

### 资源管理

- 每个异步任务由独立的一次性后台 worker 执行，父进程不等待、不持有管道句柄，CLI 退出后仍可查询结果。
- worker 受请求超时 + 60 秒硬超时约束；正常完成、失败或取消后立即退出并释放连接。
- `jobs cancel` 会标记任务取消并终止对应 worker 进程；worker 完成时会检查取消状态，不会覆盖取消结果。
- `jobs get` / `jobs list` 会清理异常记录：worker 意外退出或超时的任务自动标记为 `failed`，并终止残留进程。
- 本地缓存位于 `<数据目录>/jobs/<id>.json`，可用 `jobs prune` 清理；任务记录不包含 API Key。

## 词汇表

```powershell
squirrel_translate_cli vocab list
squirrel_translate_cli vocab list --search bank
squirrel_translate_cli vocab show <entry-id>
squirrel_translate_cli vocab add --job <任务ID>
squirrel_translate_cli vocab add --job <任务ID> --note "财务"
squirrel_translate_cli vocab note <entry-id> "新备注"
squirrel_translate_cli vocab remove <entry-id>
squirrel_translate_cli vocab export --output vocab.json
squirrel_translate_cli vocab export --output -
```

与桌面应用共用 `vocabulary.json`；`vocab add --job` 会把已完成任务的词/短语词典结果写入词汇表。

## 并发与数据一致性

- 配置文件（`settings.json`）、词汇表（`vocabulary.json`）、窗口状态（`window-state.json`）和每个任务文件都使用操作系统级文件锁（Windows `LockFileEx`）进行跨进程串行化，并通过临时文件 + 原子替换写入。
- 服务商/模型/配置字段/API Key 的组合操作在配置锁内完成读改写；校验或写入失败时自动回滚已修改的凭据。
- 多个 CLI 命令、异步 worker 与桌面应用可以同时运行；互不相关的服务商/模型修改不会互相覆盖。
- 桌面应用设置页保存仍以用户显式保存的完整配置为准；跨入口同时编辑同一配置时，建议在 CLI 操作后重新打开/保存桌面设置页。

## 与桌面应用共用

- 数据目录默认与桌面应用相同（`%APPDATA%\SquirrelTranslate`），可通过 `--data-dir` 指向独立目录。
- 桌面应用在启动时加载配置；CLI 修改后重启桌面应用即可生效。CLI 翻译请求始终读取最新配置。
- API Key 使用相同的系统凭据命名：`llm-api-key`（旧版 default 服务商）与 `llm-api-key:<providerID>`。
