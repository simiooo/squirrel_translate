# Agent 使用指南 · Squirrel Translate CLI

本文件面向通过命令行操作松鼠翻译的 agent。安装与定位 `squirrel_translate_cli.exe` 见 [AGENT_INSTALL.md](AGENT_INSTALL.md)；完整参数清单见 [CLI.md](CLI.md)（英文版 [CLI.en.md](CLI.en.md)）。

## 1. 基本调用约定

- 仅支持 **Windows**；以下示例使用 PowerShell 中的 `$cli` 表示 `squirrel_translate_cli.exe` 的完整路径（见安装指南的定位脚本）。
- 所有命令默认向 **stdout 输出 JSON**；失败时向 **stderr 输出 `{"error":"..."}`** 并以非零退出码结束。
- 使用 `--compact` 可输出单行 JSON，便于脚本解析：

```powershell
$result = & $cli --compact translate --text "Hello world"
if ($LASTEXITCODE -ne 0) { throw "翻译失败" }
$data = $result | ConvertFrom-Json
$data.text
```

- `--data-dir <目录>` 可将数据目录隔离到测试/临时目录；不指定则使用默认 `%APPDATA%\SquirrelTranslate`，与桌面应用共享配置、词汇表和目录缓存。
- **不提供流式输出**。长任务请使用异步模式并轮询 `jobs get` / `jobs wait`。
- 所有命令都支持 `& $cli help <命令>` 查看中文帮助；不要猜测不存在的参数或手工修改数据文件。

## 2. 安全与凭据规则

- **绝不要求用户在对话中粘贴 API Key**，也不要把 Key 放进命令行参数、日志、提交记录或任务文件。
- 检查是否已配置 Key 只用：

```powershell
& $cli current
& $cli provider key status <providerID>
```

  看返回中的 `api_key_configured` 或 `configured` 布尔值。

- 需要设置 Key 时，让用户在桌面应用“设置 → 模型”里填写并保存，或由用户在本地自行执行下面的安全输入命令（建议 `--stdin`，不要把密钥放进命令历史）：

```powershell
& $cli provider key set <providerID> --stdin
# 然后在终端中粘贴密钥并回车（Ctrl+Z 后回车结束输入）
```

  如果用户提供了密钥文件路径，也只管道给 `--stdin`，不要回显内容：

```powershell
Get-Content -LiteralPath $keyFile -Raw | & $cli provider key set <providerID> --stdin
```

- 不建议使用明文 `--api-key <key>`（会进入命令历史/进程列表）。
- 清除 Key 用 `& $cli provider update <providerID> --clear-api-key` 或 `& $cli provider key delete <providerID>`；空字符串不会被当作“清除”。
- 删除服务商/模型、`jobs prune --all`、卸载、升级正在运行的应用前，先向用户确认。

## 3. 首次配置流程（服务商、模型、当前模型）

先看现状：

```powershell
& $cli config show
& $cli provider list
& $cli model list
& $cli current
```

### 3.1 添加已有目录中的服务商与默认模型

```powershell
& $cli catalog refresh
& $cli catalog providers --search deepseek
& $cli catalog models deepseek

# 目录中没有本地同 ID 服务商时添加，并同时添加推荐默认模型
& $cli provider add deepseek --from-catalog --default-model
```

- `provider add --from-catalog --default-model` 会创建服务商、添加目录推荐模型，并把该新模型设为当前模型；返回 `provider` 与可选 `default_model`。
- 如果服务商已经存在，`provider add` 会返回错误；改用 `provider list` 查看，必要时用 `model add` 补模型。
- 需要先从目录查服务商/模型时使用 `catalog providers` / `catalog models`；`catalog refresh` 需要联网。

### 3.2 添加自定义服务商

```powershell
& $cli provider add my-provider --name "My Provider" --base-url https://api.example.com/v1
& $cli model add my-provider --model-id gpt-4o-mini --name "My Model"
```

- `--base-url` 必须是 `http(s)` 基础地址，不能带用户名、查询参数或锚点。
- `model add` 的新模型会自动成为当前模型；本地模型配置 ID 默认是 `<providerID>/<modelID>`，可用 `--id` 指定。
- 更新服务商：`provider update my-provider --name "新名称" --base-url https://...`。
- 切换服务商：`provider use my-provider`（选择该服务商的第一个模型）；切换模型：`model use <模型配置ID>`。
- 不能删除最后一个服务商或最后一个模型；删除服务商会同时删除它的模型与 API Key。

### 3.3 模型参数

```powershell
# 添加或更新模型参数；update 只修改显式给出的字段
& $cli model update deepseek/deepseek-flash --reasoning-effort low --temperature 0.2
& $cli model update deepseek/deepseek-flash --top-p clear
& $cli model update deepseek/deepseek-flash --vision=false

# 查看模型及当前参数
& $cli model show deepseek/deepseek-flash
```

可用参数：`--reasoning-effort`（`default|none|minimal|low|medium|high|xhigh|max`）、`--token-limit-field`（`max_tokens|max_completion_tokens`）、`--temperature`（0–2）、`--top-p`（0–1）、`--max-output-tokens`（正整数）、`--presence-penalty`（-2–2）、`--frequency-penalty`（-2–2）、`--seed`（整数）、`--vision=true|false` / `--no-vision`。数值参数传 `clear` 表示不发送该参数（`--temperature clear`）。

若使用 DeepSeek，推荐 `deepseek/deepseek-flash` 并将 `reasoning_effort` 设为 `low`（DeepSeek Flash 支持图片输入，速度与质量较均衡）。

### 3.4 常用配置字段

```powershell
& $cli config fields
& $cli config get timeout_seconds
& $cli config set timeout_seconds 120
& $cli config set include_context false
& $cli config set appearance dark
& $cli config set current_model deepseek/deepseek-flash
```

支持字段：`ui_language`、`primary_language`、`secondary_language`、`shortcut`、`screenshot_shortcut`、`timeout_seconds`（10–600）、`include_context`、`auto_capture`、`remember_popup_position`、`structured_mode`、`excluded_apps`、`appearance`、`current_model`。`config show` 不包含 API Key。

### 3.5 验证配置

```powershell
# 不联网：使用指定模型跑演示翻译（不需要 API Key）
& $cli model test deepseek/deepseek-flash --demo

# 真实测试：会发起网络请求，需要已保存 API Key
& $cli model test deepseek/deepseek-flash
& $cli provider test deepseek --model deepseek/deepseek-flash
```

## 4. 翻译

### 4.1 同步翻译（默认）

```powershell
# 文本翻译：位置参数、--text、--stdin、--file 四选一
& $cli translate --text "Hello world" --target 简体中文
& $cli translate --stdin --mode sentence
& $cli translate --file article.txt --target English

# 指定模式：auto（默认）、word、phrase、sentence；目标语言留空或 auto 为自动
& $cli translate --text "take off" --mode phrase --context "The plane will take off soon." --target 简体中文

# 查词并保存到词汇表（仅词/短语可保存）
& $cli translate --text "take off" --mode phrase --context "The plane will take off soon." --save --note "aviation"

# 临时覆盖模型，不改变当前模型
& $cli translate --text "Hello" --model deepseek/deepseek-v4-pro

# 本地演示：不联网、不需要 API Key
& $cli translate --demo --text "hello"
```

文本输入规则：位置参数 / `--text` / `--stdin` / `--file` 只能选一种；文本与图片互斥（不能同时提供）。

### 4.2 图片翻译

```powershell
# 最多 9 张；支持 PNG / JPEG / GIF / WebP，每张不超过 20 MB
& $cli translate --image shot1.png --image shot2.png --target 简体中文

# 上下文图：仅与输入图片一起使用，帮助模型消歧
& $cli translate --image shot.png --context-image wider.png
```

- 超过 9 张、格式不支持、单张超过 20 MB 或尺寸过大都会在请求前报错。
- 图片模式 (`mode`) 为 `image`；识别原文在 `recognized_text`，译文在 `text`。
- 当前模型 `vision=false` 时图片翻译会报错；可切换支持图片的模型或先用 `model update <id> --vision=true` 明确启用。

### 4.3 同步结果 JSON

常见字段：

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

- 单词/短语结果额外包含 `dictionary` 对象。
- 图片结果包含 `recognized_text`。
- `--save` 时包含 `saved`（布尔）、`vocabulary_entry_id`；无法保存时包含 `save_error`。
- 关键参数：`--context`、`--include-context=true|false`（覆盖配置中的上下文开关）、`--locale`、`--source`、`--note`。

### 4.4 异步翻译与任务管理

适合图片、长文本或调用方有工具超时限制的场景；父进程立即返回任务 ID：

```powershell
& $cli translate --async --text "Hello world" --target 简体中文
# => {"id":"<32位十六进制任务ID>","status":"queued","created_at":"...","updated_at":"..."}

# 推荐等待方式（默认 --timeout 120 秒，--interval 200 毫秒）
& $cli jobs wait <job-id> --timeout 120

# 或手动轮询 / 检查状态
& $cli jobs get <job-id>
& $cli jobs list --status succeeded --limit 20
& $cli jobs list --status failed --limit 20
```

- 状态：`queued`、`running`、`succeeded`、`failed`、`cancelled`。
- 终态为 `succeeded` 时结果在 `result` 字段，结构与同步结果相同；`failed` 时看 `error`。
- `jobs wait` 等待超时会返回错误，但任务仍在后台继续；可稍后再次 `jobs get <id>` 或 `jobs wait <id>`。
- 取消正在运行的任务：

```powershell
& $cli jobs cancel <job-id>
# 返回任务对象，包含 worker_terminated（布尔）
```

- 清理本地缓存（只删除已结束任务）：

```powershell
& $cli jobs prune --older-than 7d
& $cli jobs prune --all
```

  `--older-than` 必须大于 0（如 `24h`、`7d`）；`--all` 会删除全部已结束任务，执行前请确认。
- 异步任务保存提交时的配置快照和输入内容；worker 执行时从系统凭据管理器读取 API Key（任务文件不包含 Key）。每个任务由独立的一次性后台 worker 执行，超时范围为配置的 `timeout_seconds` + 60 秒，完成/失败/取消后会退出；异常残留由 `jobs get` / `jobs list` 自动清理并终止对应 worker。
- 如果异步任务的词/短语结果需要加入词汇表，用 `jobs get` 检查成功后：

```powershell
& $cli vocab add --job <job-id>
& $cli vocab add --job <job-id> --note "财务"
```

## 5. 词汇表

```powershell
& $cli vocab list
& $cli vocab list --search bank
& $cli vocab show <entry-id>
& $cli vocab note <entry-id> "新备注"
& $cli vocab remove <entry-id>
& $cli vocab export --output vocab.json
& $cli vocab export --output -    # 输出版本化 JSON 到 stdout
```

`vocab add --job` 会用已完成任务中的 `dictionary` 保存词条；`--save` 则是在同步/异步翻译时直接保存。

## 6. 常见错误排查

| 现象 | 处理 |
| --- | --- |
| stderr 返回 `{"error":"..."}` 且退出码非零 | 读取错误信息；先检查参数（`help <命令>`）与 `current`，不要忽略退出码 |
| `请先在模型设置中保存 API Key，或打开演示模式` | 让用户按安全流程保存 Key，或确认是否为演示请求（`--demo`） |
| `模型不存在` / `服务商不存在` | `model list` / `provider list` 查看当前 ID；模型配置 ID 与 API Model ID 不同 |
| 图片相关错误 | 检查格式（PNG/JPEG/GIF/WebP）、单张 ≤20MB、最多 9 张、模型 `vision` 是否为 true |
| `jobs wait` 超时 | 任务不会因此取消；用 `jobs get <id>` 再查，或再次 `jobs wait <id> --timeout ...` |
| 找不到 CLI | 按 [AGENT_INSTALL.md](AGENT_INSTALL.md) 第 1 节定位；ZIP 版使用解压目录完整路径，不需要加入 PATH |
| 桌面应用与 CLI 配置不同步 | 桌面应用启动时加载配置；CLI 修改后重启桌面应用 |

## 7. 并发与数据目录注意事项

- 多个 CLI 进程、异步 worker 与桌面应用可同时运行；配置、词汇表和每个任务文件都有跨进程文件锁与原子写入。
- 服务商/模型/API Key 的复合操作在配置锁内完成并在失败时回滚；不要直接编辑 `settings.json`、`vocabulary.json` 或 `jobs/` 下的文件。
- 桌面设置页保存时会写入其完整草稿；如果同时从 CLI 修改同一配置，建议在 CLI 操作后重新打开/保存桌面设置页。
- 做重复测试或隔离验证时使用 `--data-dir <临时目录>`，避免污染用户 `%APPDATA%\SquirrelTranslate`（系统凭据管理器中的 Key 仍按服务商的系统账户共享；不要用临时目录测试已保存密钥的清理逻辑）。
