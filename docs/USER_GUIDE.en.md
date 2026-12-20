# Squirrel Translate · 松鼠翻译

[简体中文](USER_GUIDE.md) · [Download releases](https://github.com/simiooo/squirrel_translate/releases) · [China mirror](https://pub-9142a064575c4952b3f623de991c130b.r2.dev/index.html) · [Privacy](../PRIVACY.md)

An open-source Windows selection translator. Translate selected text, use a keyboard shortcut, translate the clipboard, or type manually. Keep independent translation windows pinned and save words to your local vocabulary.

- Native desktop interface with light and dark themes.
- Simplified Chinese and English UI, selected manually or from your system locale.
- Streaming translations through your own Chat Completions-compatible model provider.
- Save, search, browse offline, and export word and phrase definitions.

## Install

Windows x64 and ARM64 are supported. Choose either installation method below.

### Option 1: Install from GitHub Releases

1. Open [Releases](https://github.com/simiooo/squirrel_translate/releases) and select the latest stable version.
2. Expand **Assets** and download the file for your computer:

| Computer | Installer (recommended) | Portable ZIP |
| --- | --- | --- |
| Intel / AMD 64-bit (x64) | `squirrel_translate-<version>-windows-amd64-setup.exe` | `squirrel_translate-<version>-windows-amd64.zip` |
| Windows ARM64 | `squirrel_translate-<version>-windows-arm64-setup.exe` | `squirrel_translate-<version>-windows-arm64.zip` |

3. Run `-setup.exe`, then open **Squirrel Translate** from the Start menu. For the ZIP, extract all files into the same folder and run `squirrel_translate.exe`.

If GitHub downloads are slow, use the [Cloudflare R2 mirror](https://pub-9142a064575c4952b3f623de991c130b.r2.dev/index.html) for the same installer, ZIP, and checksum files; it is synchronized after each stable release.

Find your system type under Windows **Settings → System → About**. The **Source code** downloads are not runnable applications. Packages are currently unsigned, so Windows may show an unknown-publisher prompt.

### Option 2: Install with PowerShell

Open **Windows PowerShell 5.1** or later and paste these commands. The script detects your architecture, downloads the latest stable release, and verifies the ZIP's SHA-256 checksum:

```powershell
$ErrorActionPreference = 'Stop'
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
$installer = Join-Path $env:TEMP 'squirrel_translate-install.ps1'
Invoke-WebRequest -UseBasicParsing 'https://github.com/simiooo/squirrel_translate/releases/latest/download/install.ps1' -OutFile $installer
powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer
```

The default location is `%LOCALAPPDATA%\Programs\squirrel_translate-portable`, with a Start menu shortcut. Administrator privileges are not required. The script does not change PATH; `ExecutionPolicy Bypass` applies only to the PowerShell process launched by this command.

In mainland China, you can install from the R2 mirror. The script still downloads the ZIP from the mirror and verifies its SHA-256 checksum:

```powershell
$ErrorActionPreference = 'Stop'
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
$mirror = 'https://pub-9142a064575c4952b3f623de991c130b.r2.dev'
$installer = Join-Path $env:TEMP 'squirrel_translate-install.ps1'
Invoke-WebRequest -UseBasicParsing "$mirror/install.ps1" -OutFile $installer
powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer -MirrorBase $mirror
```

After downloading the script, you can choose a version or location:

```powershell
$installer = Join-Path $env:TEMP 'squirrel_translate-install.ps1'
powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer -Version 0.1.0 -InstallDirectory "$env:LOCALAPPDATA\Programs\MySquirrelTranslate"
```

Only publicly released versions can be installed. Architecture detection is automatic; override it with `-Architecture amd64` or `-Architecture arm64` if needed. Updates discover existing installations from installer registration, the Start menu shortcut, and the default directory. If multiple installations exist, the script lists their paths; select one with `-InstallDirectory`. Custom locations without registration or a shortcut require an explicit path.

## First launch

1. Open **Settings → Model**. The breadcrumb at the top shows where you are; on sub-pages, use the back icon to return one level.
2. Click **Manage providers & models**, then **Add provider** at the top of the page. Choose a provider from the remote catalog (updated automatically from [models.dev](https://models.dev)) or **Custom provider**. The separate form shows only the **provider ID** by default; turn on **Show more options** to set the **API endpoint and API key**, then click **Done** to return. The provider must support a Chat Completions-compatible endpoint; replace the example `https://your-provider.example/v1` with your actual base URL.
3. Each provider heading shows its models. The action icons appear on the right only when you hover a provider heading or model row: a provider heading offers edit, delete, add model, and refresh model list; a model row offers edit, delete, and test. The model form shows only the **model ID** and **Accept image input** (new models default to on); turn on **Show more options** to edit the model name, reasoning effort, temperature, token limit, and other parameters. Models under the same provider share the address and API key.
4. Return to **Settings → Model** and use **Switch provider** and **Switch model** to choose the current model (it is highlighted), then click **Save settings**. Deleting a provider or model asks for confirmation first; after confirming, you still need to save settings. Hover a model row before clicking its test button; this sends a real request and your provider may charge for it. An API key is not included with the app. Settings use icon buttons; hover to see what each control does.
5. Choose your preferred and second languages under **Settings → Translate**. You can also select a target language when translating.

Without an API key, turn on **Demo** in the top-right corner to try the interface. Demo mode runs locally and displays sample content, not real translations.

### Change the UI language

Go to **Settings → Appearance → UI language**, choose system default, Simplified Chinese, or English, then **Save**. In Chinese, this is **设置 → 外观 → 界面语言 → 保存**.

The default follows your system: Chinese locales use Simplified Chinese; other locales use English. UI language and translation target languages are configured separately.

## Everyday use

| Action | How |
| --- | --- |
| Translate a selection | Select text in another app, then click Translate on the selection toolbar |
| Translate with a shortcut | Select text and press **Ctrl+Alt+T**; change it under Settings → Shortcuts |
| Translate a screenshot | Press **Ctrl+Alt+S** and drag a screen region; words and phrases show dictionary details and can be saved, while sentences and paragraphs show the source and translation |
| Look up words in the source | In the source area of a screenshot or typed translation, hover a word or Chinese term and click to add words, or hold and swipe to select a range, then view the phrase in the lookup pane on the right |
| Translate the clipboard | Copy text, then choose clipboard translation from the tray menu |
| Type manually | Enter or paste text in the main window and click Translate |
| Keep a translation window | Pin it; later selections will not replace its content |
| Save a word or phrase | Wait for the definition to finish, then click the star; use Vocabulary to search, view, remove, or export JSON |
| Study and review words | Open Study: each day schedules due reviews and new words with FSRS. New words start with an introduction card and short exercises; due words use choice questions or recall cards. Finishing a session shows accuracy and your study streak |
| Pause automatic selection | Use the pause option in the tray menu |
| Exit completely | Choose Quit from the tray menu; closing the main window hides it to the tray |

Translation windows support copy, stop, and retranslate. Unpinned windows close when you leave them and cancel unfinished requests. If automatic classification is incorrect, switch to word, phrase, or sentence / paragraph mode. Sentence translations cannot be saved as vocabulary entries.

Screenshot translation classifies the captured content automatically. Words and phrases show pronunciation, part of speech, and definitions, with a speaker button for reading aloud and a save button in the compact top toolbar; sentences and paragraphs show the recognized source above the Markdown translation. The screenshot request also includes an expanded view of the area around the selection so the model can use the full sentence and layout as context; that wider view is for context only and is not translated as a whole. A visual model performs the recognition, so blurry images may occasionally be misclassified.

The input card supports choosing, pasting, or dropping multiple images (up to 9); images and typed text are mutually exclusive. Thumbnails are cropped to fill a square and arranged in a horizontally scrollable row. The small remove button appears at a thumbnail's top-right corner only while that thumbnail is hovered. Clicking Translate shows the recognized source and translation directly in the result card instead of opening a separate screenshot result window; multiple images are sent to the image-capable model in order.

Sentences and paragraphs in the source area are laid out as Markdown, and words and Chinese terms there still support hover lookup: hovering or activating a word changes only its text color and underlines it, with no background. Click words to toggle a multi-word selection, or hold for about 350 ms and swipe to select a contiguous range; selected words stay highlighted, the underline bridges adjacent selected words into one continuous line, and after the selection settles the chosen words are joined into a phrase and looked up in the pane on the right. Drag selection updates are throttled and lookup requests are debounced. The pane carries the local source context and the current translation into the lookup request, and close it with its close button, Esc, or by clearing the selected words; closing the pane does not close the translation window. In a narrow window, the pane follows the content directly below without leaving a blank gap. When the model returns reasoning, the pane shows it first and then updates definitions as they stream in. The lookup pane's save button sits to the right of its top title.

The Study page turns saved vocabulary into a daily plan: the top card shows today's progress, due and new-word counts, and your study streak. Start a session to practice one exercise at a time — new words show an introduction card (word, pronunciation, audio, and a masked meaning card with an example; click the eye icon on the card to show or hide the meaning) followed by choose-the-meaning and choose-the-word exercises, while due words use choice questions or a four-level self-rating recall card when there are not enough distractors (the eye icon reveals its meaning too). Picking an option checks immediately and shows feedback; wrong words come back later in the same session. Every rating schedules the next review with the FSRS spaced repetition algorithm. You can also use the keyboard: A–D or 1–4 to pick an answer, Enter or Space to continue, E to show or hide the meaning, R to read the current word aloud (the speaker button's hover tooltip shows the shortcut too), Space to reveal a recall card and 1–4 to rate it, and Esc to leave the session. Hovering primary buttons, options and cards, as well as correct answers, wrong answers and finishing a round, play sound feedback. Adjust the daily new-word allowance, words per session, and study audio volume under Settings → Study. If words remain in today's queue after a round, press Another round on the summary or Continue studying on the Study home to split the day into multiple sessions. Once today's allowance is used up and new words are still unlearned, press Study more new words on the summary or Study home to start the next batch early. The completion summary shows new words, reviewed words, accuracy and your study streak.

## Update and uninstall

Choose **Check for updates** under **Settings → Updates** or in the tray menu. When a newer version is available, click **Download update and restart**. The app downloads the stable release for your architecture, verifies SHA-256, quits, replaces its files and restarts. Installer, PowerShell and portable ZIP installations keep their location, settings, vocabulary and API key.

Automatic checks run daily and only notify; they never install without your action. You can disable them on the Updates page. Network or verification failures leave the current version intact. Replacement or startup failures trigger an attempt to restore the previous version. If the installation directory is not writable, use a writable location or update manually using your original installation method.

For older versions without the update entry, or when updating manually, **quit from the tray** first:

- **Installer:** Download and run the newer installer from [Releases](https://github.com/simiooo/squirrel_translate/releases) or the [R2 mirror](https://pub-9142a064575c4952b3f623de991c130b.r2.dev/index.html). Uninstall through Windows Settings → Apps.
- **ZIP:** Download and extract the newer version, then quit the old app before using it. Delete the extracted program folder to uninstall.
- **PowerShell:** Run the GitHub or mirror installation commands above again to update to the latest stable version; keep `-MirrorBase` when using the mirror. To uninstall, use the downloaded script; if your temporary files were cleared, repeat the download step first:

```powershell
$installer = Join-Path $env:TEMP 'squirrel_translate-install.ps1'
powershell.exe -NoProfile -ExecutionPolicy Bypass -File $installer -Uninstall
```

The PowerShell script can also upgrade installer and recognized portable ZIP installations in place. It preserves the installation type, settings, existing shortcuts (including custom arguments), and uninstaller. Verification failures leave the old version intact. Replacement failures restore backups; if recovery fails too, backups are retained and their path is shown. Quit the running app from the tray first, and let any running CLI command or async job finish. Uninstall installer editions through Windows Settings, remove ZIP application files manually, and use `-Uninstall` for script installations (add `-InstallDirectory` if discovery cannot find them). Removing the program preserves settings, vocabulary, and the saved API key.

## Troubleshooting

**Nothing happens when selecting text?** Some apps do not expose readable selections. Images, scanned PDFs, custom controls, remote desktops, and elevated windows may not work. Try screenshot translation, copy the text and explicitly translate the clipboard, or type it manually. Screenshot translation requires a model service with image input support.

**Shortcut does not work?** Check for conflicts with other apps and change it under Settings → Shortcuts.

**Model connection fails?** Check the current model's provider URL, model ID, that provider's API key, and your network. Only Chat Completions-compatible endpoints are supported. If your provider rejects structured output, switch its mode back to `prompt`. Leave other model parameters empty to use provider defaults. Screenshot translation requires a model with **Accept image input** enabled.

**Can I install with WinGet?** The package is not listed yet. Use Releases, the R2 mirror, or PowerShell for now.

## Data and privacy

Settings, vocabulary, and the cached model catalog are stored in `%APPDATA%\SquirrelTranslate`. API keys are stored in Windows Credential Manager. Use Vocabulary's JSON export to back up saved entries.

When translating, selected text, any enabled context, selected input images, or the captured screenshot region and its wider context image are sent to your configured model provider. Clicking a word for lookup also sends the chosen word, its source context, and the current translation. Selection detection alone does not send model requests. Ordinary translation history is not saved by default. See [Privacy](../PRIVACY.md). Model-generated definitions can be inaccurate.

## Open source

Licensed under [MIT](../LICENSE). Third-party dependencies retain their own licenses. Report problems through [GitHub Issues](https://github.com/simiooo/squirrel_translate/issues).

## Pronunciation and reading aloud

Word translations show a phonetic transcription when the model can provide one. Saving a word preserves it in the vocabulary list and detail view. Click the speaker next to a word to read it aloud, and click again to stop. Starting another reading, retranslating, or closing its floating window also stops playback.

Reading uses Windows voices installed on your computer, with no additional speech API or internet connection. If a voice is missing, add speech for that language in Windows Settings. Transcriptions come from your translation model; system voices may use a different accent.

Existing entries are not queried automatically. Click **Add pronunciation** in the vocabulary detail view, then save the completed result to update the entry. This uses your configured translation model.
