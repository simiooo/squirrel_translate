# Command line interface · CLI

[简体中文](CLI.md)

For agents: [Agent prompt](AGENT_PROMPT.md) · [Install guide](AGENT_INSTALL.md) · [Usage guide](AGENT_USAGE.md) (Chinese)

Squirrel Translate ships a standalone console program, `squirrel_translate_cli`, for agents and automation. It shares configuration, API keys, vocabulary and the `models.dev` catalog with the desktop app.

- Every command prints JSON. Failures print `{"error":"..."}` to stderr with a non-zero exit code.
- Translation supports synchronous and asynchronous modes; no streaming output is exposed.
- Async jobs return an ID that can be queried later; job records and results are cached locally under `jobs/`.
- API keys stay in the OS credential store (shared `Squirrel Translate` namespace) and are never written to config, job files or logs.
- Configuration, vocabulary and job files use cross-process file locks and atomic replacement so multiple CLI processes, async workers and the desktop app can operate concurrently.

## Getting the binary

Release archives include `squirrel_translate_cli.exe` next to `squirrel_translate.exe`. Build from source if needed:

```powershell
go build -o squirrel_translate_cli.exe ./cmd/squirrel-cli
```

Use the full path if the install directory is not on `PATH`. Examples below use `squirrel_translate_cli`.

Global options can appear anywhere:

```text
--data-dir <dir>   Use a separate data directory (default %APPDATA%\SquirrelTranslate)
--compact          Single-line compact JSON
--version          Show version
--help             Show help; `help <command>` shows command help
```

## Configuration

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

Fields: `ui_language`, `primary_language`, `secondary_language`, `shortcut`, `screenshot_shortcut`, `timeout_seconds` (10–600), `include_context`, `auto_capture`, `remember_popup_position`, `structured_mode` (`prompt`/`json_object`/`json_schema`), `excluded_apps`, `appearance`, `current_model`.

`model use` is equivalent to `config set current_model`. `config show` never includes API keys.

## Providers

```powershell
squirrel_translate_cli provider list
squirrel_translate_cli provider show deepseek

squirrel_translate_cli catalog providers --search deepseek
squirrel_translate_cli catalog models deepseek
squirrel_translate_cli provider add deepseek --from-catalog --default-model

squirrel_translate_cli provider add my-provider --name "My Provider" --base-url https://api.example.com/v1

# Prefer stdin for API keys so they do not end up in shell history
Get-Content key.txt | squirrel_translate_cli provider key set my-provider --stdin
squirrel_translate_cli provider update my-provider --api-key-stdin

squirrel_translate_cli provider key status my-provider
squirrel_translate_cli provider key delete my-provider
squirrel_translate_cli provider update my-provider --name "New Name" --base-url https://api.example.com/v1
squirrel_translate_cli provider use my-provider
squirrel_translate_cli provider remove my-provider
squirrel_translate_cli provider test my-provider --model my-provider/gpt
```

- Adding/removing a provider keeps its models consistent. The last provider or last model cannot be removed.
- Removing a provider also deletes its API key.
- `provider use <id>` selects the provider's first model.
- `catalog refresh` updates the local models.dev catalog cache.

## Models

```powershell
squirrel_translate_cli model list
squirrel_translate_cli model list --provider deepseek
squirrel_translate_cli model show deepseek/deepseek-flash

# Adding a model selects it as the current model
squirrel_translate_cli model add deepseek --model-id deepseek-flash --name "DeepSeek Flash" --reasoning-effort low --temperature 0.2

# Update only explicitly given fields; clear unsets optional numeric fields
squirrel_translate_cli model update deepseek/deepseek-flash --reasoning-effort low --top-p clear
squirrel_translate_cli model update deepseek/deepseek-flash --vision=false

squirrel_translate_cli model use deepseek/deepseek-v4-pro
squirrel_translate_cli model test deepseek/deepseek-flash
squirrel_translate_cli model remove deepseek/deepseek-v4-pro
```

Model parameter flags: `--reasoning-effort`, `--token-limit-field`, `--temperature`, `--top-p`, `--max-output-tokens`, `--presence-penalty`, `--frequency-penalty`, `--seed`, `--vision=true|false`, `--no-vision`. Use `clear` to omit a numeric parameter. The local model ID defaults to `<providerID>/<modelID>`; override with `--id`.

`current` returns the active provider, model and whether an API key is configured:

```powershell
squirrel_translate_cli current
```

## Translation

```powershell
# Synchronous (default)
squirrel_translate_cli translate --text "Hello world" --target 简体中文

# Text from positional argument, stdin or a file
squirrel_translate_cli translate --stdin --mode sentence < input.txt
squirrel_translate_cli translate --file article.txt --target English

# Word/phrase lookup saved to vocabulary
squirrel_translate_cli translate --text "take off" --mode phrase --context "The plane will take off soon." --save --note "aviation"

# Images (up to 9; PNG/JPEG/GIF/WebP)
squirrel_translate_cli translate --image shot1.png --image shot2.png --target 简体中文
squirrel_translate_cli translate --image shot.png --context-image wider.png

# Override the model for one request without changing the current model
squirrel_translate_cli translate --text "Hello" --model deepseek/deepseek-v4-pro

# Offline demo (no network, no API key)
squirrel_translate_cli translate --text "hello" --demo
```

Main options:

| Option | Description |
| --- | --- |
| `--text` / positional / `--stdin` / `--file` | Text input, choose one |
| `--image` | Input image, repeatable, up to 9; mutually exclusive with text |
| `--context-image` | Wider context image sent with images |
| `--mode` | `auto` (default), `word`, `phrase`, `sentence` |
| `--target` | Target language; empty or `auto` means auto |
| `--context` | Surrounding context |
| `--include-context=true\|false` | Override the include-context setting |
| `--locale` | Locale hint |
| `--source` / `--note` | Source label / vocabulary note |
| `--model` | Override model config ID for this request |
| `--demo` | Offline demo mode |
| `--save` | Save word/phrase result to vocabulary |
| `--async` | Run asynchronously and return a job ID |

Synchronous result:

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

Lexical results include `dictionary`; image results include `recognized_text`; `--save` sets `saved` and `vocabulary_entry_id`, or `save_error` when saving is not possible.

## Async jobs

```powershell
squirrel_translate_cli translate --async --text "Hello world" --target 简体中文
# => {"id":"2df6...","status":"queued","created_at":"...","updated_at":"..."}

squirrel_translate_cli jobs get <id>
squirrel_translate_cli jobs wait <id> --timeout 120
squirrel_translate_cli jobs list --status succeeded --limit 20
squirrel_translate_cli jobs cancel <id>
squirrel_translate_cli jobs prune --older-than 7d
squirrel_translate_cli jobs prune --all
```

Statuses: `queued`, `running`, `succeeded`, `failed`, `cancelled`. Job views contain `result` with the same shape as synchronous results. Submission snapshots configuration and input; workers read API keys from the OS credential store.

### Resource management

- Each async job runs in a detached one-shot worker process. The parent does not wait or keep pipes open, so agents see immediate output while the job continues.
- Workers are bounded by the request timeout plus a 60-second hard timeout and release connections when they exit.
- `jobs cancel` marks the job cancelled and terminates the worker; workers check the cancelled state before writing results.
- `jobs get` / `jobs list` repair stale records: jobs whose worker died or exceeded its deadline are marked `failed` and lingering worker processes are terminated.
- Local cache lives in `<data dir>/jobs/<id>.json`; clean it with `jobs prune`. Job records never contain API keys.

## Vocabulary

```powershell
squirrel_translate_cli vocab list
squirrel_translate_cli vocab list --search bank
squirrel_translate_cli vocab show <entry-id>
squirrel_translate_cli vocab add --job <job-id>
squirrel_translate_cli vocab add --job <job-id> --note "finance"
squirrel_translate_cli vocab note <entry-id> "new note"
squirrel_translate_cli vocab remove <entry-id>
squirrel_translate_cli vocab export --output vocab.json
squirrel_translate_cli vocab export --output -
```

Shares `vocabulary.json` with the desktop app. `vocab add --job` stores the dictionary result of a completed lexical job.

## Concurrency and consistency

- `settings.json`, `vocabulary.json`, `window-state.json` and each job record are serialized across processes with OS file locks (Windows `LockFileEx`) and written via temporary file + atomic replacement.
- Provider/model/config-field/API-key operations perform their read-modify-write inside the configuration lock; failed validation or writes roll back credential side effects.
- Multiple CLI processes, async workers and the desktop app can run concurrently without unrelated provider/model updates overwriting each other.
- Desktop settings still save the user's explicit draft; if you edit the same configuration from multiple surfaces, reopen/save desktop settings after CLI changes.

## Sharing data with the desktop app

- The default data directory matches the desktop app (`%APPDATA%\SquirrelTranslate`); use `--data-dir` for an isolated directory.
- The desktop app loads configuration at startup; restart it after CLI changes. CLI translation always reads the latest config.
- Credential names match the app: `llm-api-key` (legacy `default` provider) and `llm-api-key:<providerID>`.
