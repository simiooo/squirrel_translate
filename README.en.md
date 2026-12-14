# Squirrel Translate · 松鼠翻译

[简体中文](README.md)

A Windows selection translator with Chinese and English UI, floating translations, and saved vocabulary.

## Install

### Option 1: Download

[Download from Releases](https://github.com/simiooo/squirrel_translate/releases)

### Option 2: Install via PowerShell

```powershell
[Net.ServicePointManager]::SecurityProtocol = 3072; irm https://github.com/simiooo/squirrel_translate/releases/latest/download/install.ps1 | iex
```

Open **Squirrel Translate** from the Start menu. To update, quit from the tray and run the same command again.

## Screenshots

![Main window (demo mode)](docs/images/main-window.jpg)

![Translation window (demo mode)](docs/images/translation-window.jpg)

## First use

1. Open **Settings → Model**, click **Manage providers & models**, add a provider (its API endpoint and API key are under **More options**), then add a model and choose the **current model**. The provider and model catalog updates automatically from models.dev; custom providers are supported too. Chat Completions-compatible endpoints are required.
2. Click **Save settings**. Hover a model row and click its test button to send a real test request. No key? Turn on **Demo** in the top-right corner to try it.
3. Select text in another app and click Translate, or press **Ctrl+Alt+T**.

**Pin** a translation window to keep it open; click **☆** to save a word or phrase.
Change the UI language under **Settings → Appearance → UI language**, then save.

[More help](docs/USER_GUIDE.en.md) · [Privacy](PRIVACY.md) · [Report an issue](https://github.com/simiooo/squirrel_translate/issues) · [MIT](LICENSE)
