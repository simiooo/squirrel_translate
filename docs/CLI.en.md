# Command line interface · CLI

[简体中文](CLI.md)

For agents: [Agent prompt](AGENT_PROMPT.md) · [Install guide](AGENT_INSTALL.md) · [Usage guide](AGENT_USAGE.md) (Chinese)

Squirrel Translate ships a standalone console program, `sqt`, for agents and automation. It shares configuration, API keys, vocabulary and the `models.dev` catalog with the desktop app.

- Every command prints JSON. Failures print `{"error":"..."}` to stderr with a non-zero exit code.
- Translation supports synchronous and asynchronous modes; no streaming output is exposed.
- Async jobs return an ID that can be queried later; job records and results are cached locally under `jobs/`.
- API keys stay in the OS credential store (shared `Squirrel Translate` namespace) and are never written to config, job files or logs.
- Configuration, vocabulary and job files use cross-process file locks and atomic replacement so multiple CLI processes, async workers and the desktop app can operate concurrently.

## Getting the binary

Release archives include `sqt.exe` next to `squirrel_translate.exe`. Build from source if needed:

```powershell
go build -o sqt.exe ./cmd/squirrel-cli
```

Use the full path if the install directory is not on `PATH`. Examples below use `sqt`.

Global options can appear anywhere:

```text
--data-dir <dir>   Use a separate data directory (default %APPDATA%\SquirrelTranslate)
--compact          Single-line compact JSON
--version          Show version
--help             Show help; `help <command>` shows command help
```

## Configuration

```powershell
sqt config show
sqt config get timeout_seconds
sqt config set timeout_seconds 120
sqt config set include_context false
sqt config set appearance dark
sqt config set current_model deepseek/deepseek-v4-pro
sqt config fields
sqt config path
```

Fields: `ui_language`, `primary_language`, `secondary_language`, `shortcut`, `screenshot_shortcut`, `timeout_seconds` (10–600), `include_context`, `auto_capture`, `remember_popup_position`, `structured_mode` (`prompt`/`json_object`/`json_schema`), `excluded_apps`, `appearance`, `review_new_per_day` (0–50, daily new-word allowance, default 5), `review_session_size` (0–200, maximum words per study session, 0 means unlimited, default 20), `review_audio_volume` (0–100, study audio volume, default 80), `current_model`.

`model use` is equivalent to `config set current_model`. `config show` never includes API keys.

## Providers

```powershell
sqt provider list
sqt provider show deepseek

sqt catalog providers --search deepseek
sqt catalog models deepseek
sqt provider add deepseek --from-catalog --default-model

sqt provider add my-provider --name "My Provider" --base-url https://api.example.com/v1

# Prefer stdin for API keys so they do not end up in shell history
Get-Content key.txt | sqt provider key set my-provider --stdin
sqt provider update my-provider --api-key-stdin

sqt provider key status my-provider
sqt provider key delete my-provider
sqt provider update my-provider --name "New Name" --base-url https://api.example.com/v1
sqt provider use my-provider
sqt provider remove my-provider
sqt provider test my-provider --model my-provider/gpt
```

- Adding/removing a provider keeps its models consistent. The last provider or last model cannot be removed.
- Removing a provider also deletes its API key.
- `provider use <id>` selects the provider's first model.
- `catalog refresh` updates the local models.dev catalog cache.

## Models

```powershell
sqt model list
sqt model list --provider deepseek
sqt model show deepseek/deepseek-flash

# Adding a model selects it as the current model
sqt model add deepseek --model-id deepseek-flash --name "DeepSeek Flash" --reasoning-effort low --temperature 0.2

# Update only explicitly given fields; clear unsets optional numeric fields
sqt model update deepseek/deepseek-flash --reasoning-effort low --top-p clear
sqt model update deepseek/deepseek-flash --vision=false

sqt model use deepseek/deepseek-v4-pro
sqt model test deepseek/deepseek-flash
sqt model remove deepseek/deepseek-v4-pro
```

Model parameter flags: `--reasoning-effort`, `--token-limit-field`, `--temperature`, `--top-p`, `--max-output-tokens`, `--presence-penalty`, `--frequency-penalty`, `--seed`, `--vision=true|false`, `--no-vision`. Use `clear` to omit a numeric parameter. The local model ID defaults to `<providerID>/<modelID>`; override with `--id`.

`current` returns the active provider, model and whether an API key is configured:

```powershell
sqt current
```

## Translation

```powershell
# Synchronous (default)
sqt translate --text "Hello world" --target 简体中文

# Text from positional argument, stdin or a file
sqt translate --stdin --mode sentence < input.txt
sqt translate --file article.txt --target English

# Word/phrase lookup saved to vocabulary
sqt translate --text "take off" --mode phrase --context "The plane will take off soon." --save --note "aviation"

# Images (up to 9; PNG/JPEG/GIF/WebP)
sqt translate --image shot1.png --image shot2.png --target 简体中文
sqt translate --image shot.png --context-image wider.png

# Override the model for one request without changing the current model
sqt translate --text "Hello" --model deepseek/deepseek-v4-pro

# Offline demo (no network, no API key)
sqt translate --text "hello" --demo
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
sqt translate --async --text "Hello world" --target 简体中文
# => {"id":"2df6...","status":"queued","created_at":"...","updated_at":"..."}

sqt jobs get <id>
sqt jobs wait <id> --timeout 120
sqt jobs list --status succeeded --limit 20
sqt jobs cancel <id>
sqt jobs prune --older-than 7d
sqt jobs prune --all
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
sqt vocab list
sqt vocab list --search bank
sqt vocab show <entry-id>
sqt vocab add --job <job-id>
sqt vocab add --job <job-id> --note "finance"
sqt vocab note <entry-id> "new note"
sqt vocab remove <entry-id>
sqt vocab export --output vocab.json
sqt vocab export --output -
```

Shares `vocabulary.json` with the desktop app. `vocab add --job` stores the dictionary result of a completed lexical job.

## Study and review

```powershell
sqt review list
sqt review rate <entry-id> good
sqt config set review_new_per_day 5
sqt config set review_session_size 20
sqt config set review_audio_volume 80
```

- `review list` returns today's study queue: due words first, then new words within the daily allowance in oldest-first order. Each item includes FSRS-5 previews for all four ratings (`again` / `hard` / `good` / `easy`) with the next interval and due date.
- `review rate <entry-id> <again|hard|good|easy>` records a rating and returns the new due date, stability, difficulty and queue summary. The Chinese labels `重来`, `困难`, `记得`, and `简单` are also accepted.
- Review state lives in the `review` field of each vocabulary entry and is shared with the desktop Study page. The output also includes `streak` and `learned`.
- Due dates use local calendar days with a one-day minimum interval; `review_new_per_day` controls the daily new-word allowance.
- `review list` always returns today's full queue. Each desktop study session covers at most `review_session_size` words (0 finishes the whole daily queue at once); after a session the remaining queue is kept so you can start another round at any time until today's queue is empty.

## Concurrency and consistency

- `settings.json`, `vocabulary.json`, `window-state.json` and each job record are serialized across processes with OS file locks (Windows `LockFileEx`) and written via temporary file + atomic replacement.
- Provider/model/config-field/API-key operations perform their read-modify-write inside the configuration lock; failed validation or writes roll back credential side effects.
- Multiple CLI processes, async workers and the desktop app can run concurrently without unrelated provider/model updates overwriting each other.
- Desktop settings still save the user's explicit draft; if you edit the same configuration from multiple surfaces, reopen/save desktop settings after CLI changes.

## Sharing data with the desktop app

- The default data directory matches the desktop app (`%APPDATA%\SquirrelTranslate`); use `--data-dir` for an isolated directory.
- The desktop app loads configuration at startup; restart it after CLI changes. CLI translation always reads the latest config.
- Credential names match the app: `llm-api-key` (legacy `default` provider) and `llm-api-key:<providerID>`.
