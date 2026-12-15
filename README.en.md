# Squirrel Translate · 松鼠翻译

[简体中文](README.md)

An open-source Windows selection and screenshot translator with Chinese and English UI, multi-image input, source word lookup, and saved vocabulary.

## Agent and CLI

Release packages include a standalone console program `sqt.exe` (command `sqt`) that shares configuration, API keys, vocabulary, and the model catalog with the desktop app. Agents should start here:

- [Agent entry prompt](docs/AGENT_PROMPT.md): prompt for agents with the file paths to read (Chinese)
- [Agent install guide](docs/AGENT_INSTALL.md): locate, install, upgrade, and uninstall the CLI (Chinese)
- [Agent usage guide](docs/AGENT_USAGE.md): configuration, sync/async translation, jobs, and vocabulary (Chinese)
- [Full CLI reference](docs/CLI.en.md)

## Install

Supports Windows x64 and ARM64. The release package includes both the desktop app and `sqt.exe`.

### Option 1: Download

[Download the latest stable release](https://github.com/simiooo/squirrel_translate/releases) and run the installer, or use the portable ZIP.

In mainland China you can use the [Cloudflare R2 download mirror](https://pub-9142a064575c4952b3f623de991c130b.r2.dev/index.html); the versioned files match the GitHub release.

### Option 2: Install via PowerShell 5.1

```powershell
[Net.ServicePointManager]::SecurityProtocol = 3072; irm https://github.com/simiooo/squirrel_translate/releases/latest/download/install.ps1 | iex
```

Open **Squirrel Translate** from the Start menu after installation. To update, check under **Settings → Updates**, or quit from the tray and run the same command again. In mainland China, the [R2 mirror page](https://pub-9142a064575c4952b3f623de991c130b.r2.dev/index.html) provides the installer script and mirror install command.

## Screenshots

![Main window (demo mode)](docs/images/main-window.png)

![Translation window (demo mode)](docs/images/translation-window.png)

## First use

1. Open **Settings → Model**, click **Manage providers & models** → **Add provider**, and choose **DeepSeek** (the provider and model catalog updates automatically from models.dev; custom providers are supported too). Turn on **Show more options** to enter your API key, then click **Done**.
2. **DeepSeek Flash** (model ID: `deepseek-flash`) is recommended: it accepts image input and balances speed with quality. Adding DeepSeek creates this model automatically; if it is missing, hover the DeepSeek heading and click the add model icon to select it. Hover the model row and click Edit, turn on **Show more options**, set **Reasoning effort** to **Low**, and click **Done**.
3. Back in **Settings → Model**, make sure the provider is DeepSeek and the model is DeepSeek Flash, then click **Save settings**. No API key? Turn on **Demo** in the top-right corner to try the interface.
4. In other apps, select text and click Translate, or press **Ctrl+Alt+T**. Press **Ctrl+Alt+S** to translate a screen region. In the main window, type text or add, paste, or drop up to 9 images.

## Features

- **Selection translation**: automatic selection capture, global shortcut, and clipboard translation from the tray; floating windows support pinning, copying, stopping, retranslating, and word / phrase / sentence modes.
- **Screenshot translation**: select a region to detect words, phrases, or paragraphs; words show dictionary details, phonetics, and read-aloud, while sentences and paragraphs show the source and translation.
- **Source word lookup**: click to select words in the source text, or hold and swipe across consecutive words, then look them up together in the lookup pane on the right.
- **Multi-image input**: add up to 9 images in the main window; the recognized source text and translation appear directly in the result card.
- **Vocabulary and appearance**: save, search, remove, and export words and phrases; Light / Dark / System themes and Chinese / English UI.

Click **Pin** to keep a translation window open; after the definition finishes, click the star to save a word or phrase.
Change the UI language and theme under **Settings → Appearance**, then save.

[More help](docs/USER_GUIDE.en.md) · [Privacy](PRIVACY.md) · [Report an issue](https://github.com/simiooo/squirrel_translate/issues) · [MIT](LICENSE)
