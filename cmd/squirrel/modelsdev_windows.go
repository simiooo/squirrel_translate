//go:build windows

package main

import (
	"context"
	"net/http"
	"path/filepath"
	"time"

	"github.com/simiooo/squirrel_translate/internal/modelsdev"
)

// refreshModelsDev updates the local provider/model catalog. The cached copy is
// used immediately; a failed refresh keeps the previous catalog and surfaces
// the reason only through the icon tooltip or an explicit manual refresh.
func (a *application) refreshModelsDev(manual bool) {
	if a.catalogBusy {
		return
	}
	a.catalogBusy = true
	if manual {
		a.status = tr("正在更新模型目录……")
	}
	a.bump()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		catalog, err := modelsdev.Fetch(ctx, &http.Client{Timeout: 60 * time.Second}, modelsdev.DefaultURL)
		if err == nil && a.store != nil {
			if saveErr := modelsdev.Save(filepath.Join(a.store.Dir, "models.dev.json"), catalog); saveErr != nil {
				err = saveErr
			}
		}
		finish := func() {
			a.catalogBusy = false
			if err != nil {
				a.catalogError = err.Error()
				if manual {
					a.status = tr("模型目录更新失败：") + err.Error()
				}
				return
			}
			a.catalog = catalog
			a.catalogError = ""
			if manual {
				a.status = tr("模型目录已更新")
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

func (a *application) catalogTooltip() string {
	if a.catalogBusy {
		return tr("正在更新模型目录")
	}
	label := tr("刷新模型目录")
	if a.catalogError != "" {
		return label + " · " + tr("上次更新失败")
	}
	if updated := a.modelCatalog().UpdatedAt; !updated.IsZero() {
		return label + " · " + updated.Local().Format("2006-01-02 15:04")
	}
	return tr("使用内置模型目录")
}
