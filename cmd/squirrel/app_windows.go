//go:build windows

package main

import (
	"context"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/credentials"
	"github.com/simiooo/squirrel_translate/internal/i18n"
	"github.com/simiooo/squirrel_translate/internal/native"
)

func (a *application) bump() {
	if a != nil && a.rev != nil {
		a.rev.Update(func(n int) int { return n + 1 })
	}
}

func (a *application) setupTray() {
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: tr("打开") + " " + productName(), Click: func(*mygo.MenuItem, *mygo.Window) { a.window.Show() }},
		{Label: tr("翻译剪贴板"), Click: func(*mygo.MenuItem, *mygo.Window) { a.fromClipboard() }},
		{Label: tr("词汇表"), Click: func(*mygo.MenuItem, *mygo.Window) {
			a.window.Update(func() {
				a.tab = 1
				a.window.Show()
				a.bump()
			})
		}},
		{Label: tr("今日学习"), Click: func(*mygo.MenuItem, *mygo.Window) {
			a.window.Update(func() {
				a.tab = 2
				a.reviewDirty = true
				a.window.Show()
				a.bump()
			})
		}},
		{Label: tr("模型设置"), Click: func(*mygo.MenuItem, *mygo.Window) {
			a.window.Update(func() {
				a.tab = 3
				a.settingsTab = 0
				a.resetModelSettings()
				a.window.Show()
				a.bump()
			})
		}},
		{Label: tr("检查更新"), Click: func(*mygo.MenuItem, *mygo.Window) { a.checkUpdates(true) }},
		{Label: tr("暂停 / 恢复自动划词"), Click: func(*mygo.MenuItem, *mygo.Window) {
			a.window.Update(func() {
				a.paused = !a.paused
				a.closeToolbar()
				a.bump()
			})
		}},
		mygo.Separator(), {Label: tr("退出"), Click: func(*mygo.MenuItem, *mygo.Window) { a.quitting = true; mygo.App.Quit() }},
	})
	if a.tray != nil {
		a.tray.SetMenu(menu)
		a.tray.SetToolTip(productName() + " · " + a.cfg.Shortcut)
		return
	}
	t, e := mygo.NewTray(mygo.TrayOptions{Icon: trayIcon(), ToolTip: productName() + " · " + a.cfg.Shortcut, Menu: menu})
	if e != nil {
		a.status = tr("托盘初始化失败：") + e.Error()
	}
	a.tray = t
	if t != nil {
		t.OnClick(func() { a.window.Show() })
	}
}
func trayIcon() []byte { return appIconPNG }
func (a *application) registerShortcuts(oldSelection, oldScreenshot string) {
	a.unregisterShortcut(oldSelection)
	a.unregisterShortcut(oldScreenshot)
	var errs []string
	if a.cfg.Shortcut != "" {
		if e := a.registerShortcut(a.cfg.Shortcut, func() { a.capture(true) }); e != nil {
			errs = append(errs, tr("划词翻译")+": "+e.Error())
		}
	}
	if a.cfg.ScreenshotShortcut != "" {
		if e := a.registerShortcut(a.cfg.ScreenshotShortcut, func() { a.startScreenshot() }); e != nil {
			errs = append(errs, tr("截图翻译")+": "+e.Error())
		}
	}
	if len(errs) > 0 {
		a.status = tr("快捷键注册失败（可能被占用）：") + strings.Join(errs, "；")
	}
}
func (a *application) fromClipboard() {
	text := strings.TrimSpace(mygo.Clipboard.ReadText())
	if !core.HasText(text) {
		a.window.Update(func() {
			a.status = tr("剪贴板中没有文本")
			a.window.Show()
			a.bump()
		})
		return
	}
	x, y := native.Cursor()
	a.openTranslation(core.Selection{Text: limitText(text, 12000), Locale: native.Locale(), Source: tr("剪贴板"), Bounds: core.Rect{X: x, Y: y, Width: 1, Height: 1}}, a.mode, a.target)
}
func limitText(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
func (a *application) capture(direct bool) {
	if a.busy {
		return
	}
	owner := native.Foreground()
	if native.OwnWindow(owner) {
		if direct {
			a.fromClipboard()
		}
		return
	}
	if native.Excluded(owner, a.cfg.ExcludedApps) {
		return
	}
	a.busy = true
	go func() {
		s, e := native.Capture(context.Background())
		a.window.Update(func() {
			a.busy = false
			if e != nil {
				if direct {
					a.status = e.Error()
					a.window.Show()
					a.bump()
				}
				return
			}
			if native.Foreground() != owner || native.OwnWindow(native.Foreground()) {
				return
			}
			if direct {
				a.openTranslation(s, "自动", "自动")
			} else {
				a.showToolbar(s)
			}
		})
	}()
}
func (a *application) closeToolbar() {
	if a.toolbar != nil {
		w := a.toolbar
		a.toolbar = nil
		w.Destroy()
	}
}
func (a *application) showToolbar(sel core.Selection) {
	// A selection gesture can still resolve to blank text (whitespace, a
	// zero-width range or a selected object). Do not open a popup for it.
	if !core.HasText(sel.Text) {
		a.closeToolbar()
		return
	}
	a.closeToolbar()
	a.toolSelection = sel
	width, height := toolbarSize()
	w := mygo.NewWindow(mygo.WindowOptions{Title: tr("划词翻译工具条"), Width: width, Height: height, UseContentSize: true, Hidden: true, Panel: true, Frameless: true, DisableResize: true, Content: ui.View(a.toolbarView)})
	_ = w.SetIcon(appIconPNG)
	a.toolbar = w
	native.NoActivate(w.NativeHandle())
	native.RoundCorners(w.NativeHandle())
	native.Place(w.NativeHandle(), sel.Bounds, width, height)
	w.ShowInactive()
	w.OnClosed(func() {
		if a.toolbar == w {
			a.toolbar = nil
		}
	})
}

func (a *application) toolbarView() {
	t := minimalTheme()
	s := uiSpacing.Toolbar
	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(s.InsetY, s.InsetX), style.Gap(s.Gap), style.Align(style.Center), style.Background(t.Surface), style.Radius(metric("Radius/Window")), style.Overflow(style.Clip)).Children(func() {
		ui.Box().Style(style.Width(metric("Icon/Size")), style.Height(metric("Space/24")), style.Margin(0, s.GripX), style.NoShrink(true)).DragWindow().Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, "grip", t.TextMuted) })
		accentIconButton("translate", tr("翻译")).OnClick(func() {
			snapshot := a.toolSelection
			a.closeToolbar()
			a.openTranslation(snapshot, "自动", "自动")
		})
		iconButton("close", tr("关闭")).OnClick(func() {
			a.closeToolbar()
		})
	})
}

// Polling observes key/button state only. Selection text is requested after
// an actual selection gesture; no clipboard mutation or document scraping.
func (a *application) monitor() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { <-a.stop; cancel() }()
	input, err := native.WatchInput(ctx)
	if err != nil {
		a.window.Update(func() {
			a.status = err.Error() + tr("；仍可使用全局快捷键与手动输入")
			a.bump()
		})
	}
	ticker := time.NewTicker(90 * time.Millisecond)
	defer ticker.Stop()
	var startX, startY int
	var lastClick time.Time
	var pending time.Time
	for {
		select {
		case <-a.stop:
			return
		case e, ok := <-input:
			if !ok {
				input = nil
				continue
			}
			now := time.Now()
			fg := native.Foreground()
			gesture := false
			switch e.Kind {
			case "down":
				startX, startY = e.X, e.Y
			case "up":
				gesture = math.Abs(float64(e.X-startX))+math.Abs(float64(e.Y-startY)) >= 4 || now.Sub(lastClick) < 400*time.Millisecond
				lastClick = now
			case "selection":
				gesture = true
			}
			if gesture && !native.OwnWindow(fg) {
				pending = now.Add(140 * time.Millisecond)
			}
			if e.Kind == "changed" || e.Kind == "selection" {
				mygo.RunOnMain(a.closeToolbar)
			}
			if e.Kind == "down" || e.Kind == "wheel" {
				mygo.RunOnMain(func() {
					if a.toolbar != nil && !native.Contains(a.toolbar.NativeHandle(), e.X, e.Y) {
						a.closeToolbar()
					}
					if e.Kind == "down" {
						for _, s := range a.sessions {
							if !s.closed && !s.pinned && s.window != nil && !native.Contains(s.window.NativeHandle(), e.X, e.Y) && !native.Related(native.Foreground(), s.window.NativeHandle()) {
								s.window.Close()
							}
						}
						for _, s := range a.imageSessions {
							if !s.closed && !s.pinned && !s.dragging && time.Since(s.openedAt) >= 250*time.Millisecond && s.window != nil && !native.Contains(s.window.NativeHandle(), e.X, e.Y) && !native.Related(native.Foreground(), s.window.NativeHandle()) {
								s.close()
							}
						}
					}
				})
			}
		case now := <-ticker.C:
			checkCapture := !pending.IsZero() && now.After(pending)
			if checkCapture {
				pending = time.Time{}
			}
			mygo.RunOnMain(func() {
				if a.quitting {
					return
				}
				// Read on the UI thread, not before queuing this callback: a click
				// may have activated a window in the meantime.
				fg := native.Foreground()
				if a.toolbar != nil {
					h := a.toolbar.NativeHandle()
					if fg != a.toolSelection.Owner && !native.Related(fg, h) {
						a.closeToolbar()
					} else {
						native.Clamp(h)
					}
				}
				for _, s := range a.sessions {
					if s.closed || s.window == nil {
						continue
					}
					h := s.window.NativeHandle()
					s.closeOnFocusChange(fg)
					if s.closed || s.dragging {
						continue
					}
					native.Clamp(h)
				}
				for _, s := range a.imageSessions {
					if s.closed || s.window == nil {
						continue
					}
					h := s.window.NativeHandle()
					s.closeOnFocusChange(fg)
					if s.closed || s.dragging {
						continue
					}
					native.Clamp(h)
				}
				if checkCapture && a.cfg.AutoCapture && !a.paused && !native.OwnWindow(fg) {
					a.capture(false)
				}
			})
		}
	}
}

func formRow(label string, content func()) {
	s := uiSpacing.Main
	ui.Row().Style(style.MinHeight(metric("Control/Height")+2*metric("Space/4")), style.Padding(metric("Space/4"), 0), style.Gap(s.InlineGap), style.Align(style.Center)).Children(func() {
		ui.Text(tr(label)).Style(style.Width(s.LabelWidth), style.NoShrink(true), style.FontSize(metric("Type/Label")), style.TextColor(style.Palette.TextMuted))
		content()
	})
}
func (a *application) saveSettings() {
	a.endShortcutRecording()
	// The provider and model forms keep isolated drafts. Saving while a form is
	// open must either apply that form or fail; never report success while the
	// visible edits are still outside the configuration.
	if a.settingsTab == 0 {
		if a.modelPage == modelPageProviderForm && !a.applyProviderForm(false) {
			return
		}
		if a.modelPage == modelPageModelForm && !a.applyModelForm(false) {
			return
		}
	}
	timeout, e := strconv.Atoi(strings.TrimSpace(a.timeoutDraft))
	if e != nil {
		a.status = tr("超时需要填写 10–600 的整数")
		return
	}
	a.draft.TimeoutSeconds = timeout
	if !a.commitModelParameters() {
		return
	}
	a.draft.Normalize()
	a.draft.Shortcut = strings.TrimSpace(a.draft.Shortcut)
	a.draft.ScreenshotShortcut = strings.TrimSpace(a.draft.ScreenshotShortcut)
	if e := a.draft.Check(); e != nil {
		a.status = e.Error()
		return
	}
	oldSel := a.cfg.Shortcut
	oldShot := a.cfg.ScreenshotShortcut
	var registered []string
	rollbackShortcuts := func() {
		for _, sc := range registered {
			a.unregisterShortcut(sc)
		}
	}
	if oldSel != a.draft.Shortcut {
		if e := a.registerShortcut(a.draft.Shortcut, func() { a.capture(true) }); e != nil {
			a.status = tr("快捷键不可用：") + e.Error()
			return
		}
		registered = append(registered, a.draft.Shortcut)
	}
	if oldShot != a.draft.ScreenshotShortcut && a.draft.ScreenshotShortcut != "" {
		if e := a.registerShortcut(a.draft.ScreenshotShortcut, func() { a.startScreenshot() }); e != nil {
			rollbackShortcuts()
			a.status = tr("快捷键不可用：") + e.Error()
			return
		}
		registered = append(registered, a.draft.ScreenshotShortcut)
	}
	type keyChange struct{ id, old, new string }
	var keyChanges []keyChange
	for _, provider := range a.draft.Providers {
		draft := a.keyDrafts[provider.ID]
		if draft == nil {
			continue
		}
		if old := a.keys[provider.ID]; *draft != old {
			keyChanges = append(keyChanges, keyChange{provider.ID, old, *draft})
		}
	}
	var savedKeys []keyChange
	rollbackKeys := func() error {
		var firstErr error
		for i := len(savedKeys) - 1; i >= 0; i-- {
			if err := saveProviderKey(savedKeys[i].id, savedKeys[i].old); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		return firstErr
	}
	for _, change := range keyChanges {
		if err := saveProviderKey(change.id, change.new); err != nil {
			_ = rollbackKeys()
			rollbackShortcuts()
			a.status = tr("密钥保存失败：") + err.Error()
			return
		}
		savedKeys = append(savedKeys, change)
	}
	if e := a.store.SaveConfig(a.draft); e != nil {
		rollbackErr := rollbackKeys()
		rollbackShortcuts()
		a.status = e.Error()
		if rollbackErr != nil {
			a.status += tr("；凭据恢复失败，请重新保存模型配置")
		}
		return
	}
	if oldSel != a.draft.Shortcut {
		a.unregisterShortcut(oldSel)
	}
	if oldShot != a.draft.ScreenshotShortcut {
		a.unregisterShortcut(oldShot)
	}
	a.cfg = a.draft.Clone()
	if a.keys == nil {
		a.keys = map[string]string{}
	}
	appearance = a.cfg.Appearance
	i18n.Set(a.cfg.UILanguage, native.Locale())
	mygo.App.SetLocale(i18n.Locale())
	a.window.SetTitle(productName())
	a.setupTray()
	a.closeToolbar()
	for _, s := range a.sessions {
		if s.window != nil {
			s.window.SetTitle(tr("翻译") + " · " + productName())
			s.bump()
		}
	}
	for _, s := range a.imageSessions {
		if s.window != nil {
			s.window.SetTitle(tr("截图翻译") + " · " + productName())
			s.bump()
		}
	}
	for _, provider := range a.cfg.Providers {
		if draft := a.keyDrafts[provider.ID]; draft != nil {
			a.keys[provider.ID] = *draft
		}
	}
	if a.tray != nil {
		a.tray.SetToolTip(productName() + " · " + a.cfg.Shortcut)
	}
	a.status = tr("设置已保存")
	a.reviewDirty = true
	if !a.cfg.AutoCapture {
		a.closeToolbar()
	}
	a.bump()
}

func (a *application) openPopupBounds(exclude uintptr) []core.Rect {
	var out []core.Rect
	for _, s := range a.sessions {
		if !s.closed && s.window != nil {
			if h := s.window.NativeHandle(); h != 0 && h != exclude {
				if r, ok := native.WindowBounds(h); ok {
					out = append(out, r)
				}
			}
		}
	}
	for _, s := range a.imageSessions {
		if !s.closed && s.window != nil {
			if h := s.window.NativeHandle(); h != 0 && h != exclude {
				if r, ok := native.WindowBounds(h); ok {
					out = append(out, r)
				}
			}
		}
	}
	return out
}

func (a *application) savePopupBounds(kind string, r core.Rect) {
	if a == nil || r.Width <= 0 || r.Height <= 0 {
		return
	}
	copy := r
	switch kind {
	case "translation":
		a.windowState.TranslationPopup = &copy
	default:
		return
	}
	if a.store != nil {
		_ = a.store.SaveWindowState(a.windowState)
	}
}

func (a *application) persistMainBounds() {
	if a == nil || a.store == nil {
		return
	}
	if a.window != nil && !a.window.IsDestroyed() && !a.window.IsMaximized() && !a.window.IsMinimized() {
		if r, ok := native.WindowBounds(a.window.NativeHandle()); ok {
			copy := r
			a.windowState.Main = &copy
		}
	}
	if a.windowState.Main != nil || a.windowState.TranslationPopup != nil {
		_ = a.store.SaveWindowState(a.windowState)
	}
}

func providerSecretName(providerID string) string {
	// Preserve the pre-provider credential name so settings migrated from the
	// single-endpoint format keep their existing API key.
	return credentials.ProviderSecretName(providerID)
}

func saveProviderKey(providerID, key string) error {
	return credentials.System().SetProviderKey(providerID, key)
}
func (a *application) testConnection() {
	key := a.currentKey(a.cfg)
	if key == "" {
		a.status = tr("请先保存 API Key")
		a.bump()
		return
	}
	a.status = tr("正在通过真实 API 测试连接……")
	a.busy = true
	a.bump()
	cfg := a.cfg.Clone()
	go func() {
		e := testModel(cfg, key)
		a.window.Update(func() {
			a.busy = false
			if e != nil {
				a.status = tr("连接测试失败：") + e.Error()
			} else {
				a.status = tr("连接成功：模型已返回测试译文")
			}
			a.bump()
		})
	}()
}

func (a *application) testModelByID(modelID string) {
	if a.busy {
		return
	}
	model, ok := a.cfg.FindModel(modelID)
	if !ok {
		a.status = tr("请先保存设置，再测试这个模型")
		a.bump()
		return
	}
	provider, ok := a.cfg.FindProvider(model.ProviderID)
	if !ok {
		a.status = tr("当前模型引用了不存在的服务商")
		a.bump()
		return
	}
	key := a.keys[provider.ID]
	if key == "" {
		a.status = tr("请先保存 API Key")
		a.bump()
		return
	}
	a.status = tr("正在通过真实 API 测试连接……")
	a.busy = true
	a.bump()
	cfg := a.cfg.Clone()
	cfg.CurrentModelID = modelID
	go func() {
		e := testModel(cfg, key)
		finish := func() {
			a.busy = false
			if e != nil {
				a.status = tr("连接测试失败：") + e.Error()
			} else {
				a.status = tr("连接成功：模型已返回测试译文")
			}
		}
		if a.window == nil || a.window.IsDestroyed() {
			finish()
			return
		}
		a.window.Update(func() {
			finish()
			a.bump()
		})
	}()
}
