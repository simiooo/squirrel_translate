package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/simiooo/squirrel_translate/internal/modelsdev"
)

func runCatalog(args []string) error {
	if len(args) == 0 || hasHelp(args) {
		printCatalogHelp(os.Stdout)
		return nil
	}
	sub := args[0]
	rest := args[1:]
	svc, err := openService()
	if err != nil {
		return err
	}
	switch sub {
	case "providers":
		fs := newFlagSet("catalog providers")
		search := fs.String("search", "", "按名称、ID 或地址搜索")
		limit := fs.Int("limit", 0, "最多返回数量（0 表示不限制）")
		if _, _, err := parseArgs(fs, rest); err != nil {
			return err
		}
		if err := validateLimit(*limit); err != nil {
			return err
		}
		catalog := svc.Catalog()
		type summary struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			BaseURL string `json:"base_url"`
			Models  int    `json:"models"`
		}
		query := strings.ToLower(strings.TrimSpace(*search))
		out := make([]summary, 0, len(catalog.Providers))
		for _, provider := range catalog.Providers {
			if query != "" && !matchQuery(query, provider.ID, provider.Name, provider.BaseURL) {
				continue
			}
			if *limit > 0 && len(out) >= *limit {
				break
			}
			out = append(out, summary{ID: provider.ID, Name: provider.Name, BaseURL: provider.BaseURL, Models: len(provider.Models)})
		}
		return writeJSON(os.Stdout, map[string]any{
			"updated_at": catalog.UpdatedAt,
			"source":     catalog.Source,
			"providers":  out,
		})
	case "models":
		fs := newFlagSet("catalog models")
		search := fs.String("search", "", "按名称或 ID 搜索")
		limit := fs.Int("limit", 0, "最多返回数量（0 表示不限制）")
		positional, _, err := parseArgs(fs, rest)
		if err != nil {
			return err
		}
		if len(positional) != 1 {
			return fmt.Errorf("用法：catalog models <providerID> [--search 关键词] [--limit N]")
		}
		if err := validateLimit(*limit); err != nil {
			return err
		}
		catalog := svc.Catalog()
		providerID := strings.TrimSpace(positional[0])
		provider, ok := catalog.FindProvider(providerID)
		if !ok {
			return fmt.Errorf("模型目录中没有服务商：%s", providerID)
		}
		query := strings.ToLower(strings.TrimSpace(*search))
		models := make([]modelsdev.Model, 0, len(provider.Models))
		for _, model := range provider.Models {
			if query != "" && !matchQuery(query, model.ID, model.Name) {
				continue
			}
			if *limit > 0 && len(models) >= *limit {
				break
			}
			models = append(models, model)
		}
		return writeJSON(os.Stdout, map[string]any{
			"provider": map[string]any{"id": provider.ID, "name": provider.Name, "base_url": provider.BaseURL},
			"models":   models,
		})
	case "refresh":
		if err := parseNoArgs("catalog refresh", rest); err != nil {
			return err
		}
		ctx, cancel := signalContext()
		defer cancel()
		ctx, cancelTimeout := context.WithTimeout(ctx, 60*time.Second)
		defer cancelTimeout()
		catalog, err := svc.RefreshCatalog(ctx)
		if err != nil {
			return fmt.Errorf("模型目录更新失败：%w", err)
		}
		return writeJSON(os.Stdout, map[string]any{
			"updated_at": catalog.UpdatedAt,
			"source":     catalog.Source,
			"providers":  len(catalog.Providers),
		})
	default:
		return fmt.Errorf("未知 catalog 子命令：%s", sub)
	}
}

func matchQuery(query string, values ...string) bool {
	for _, value := range values {
		if strings.Contains(strings.ToLower(value), query) {
			return true
		}
	}
	return false
}

func printCatalogHelp(w io.Writer) {
	fmt.Fprintf(w, `用法：squirrel_translate_cli catalog <子命令>

子命令:
  providers [--search 关键词] [--limit N]   列出 models.dev 目录中的服务商
  models <providerID> [--search 关键词] [--limit N]
                                            列出某个服务商在目录中的模型
  refresh                                   从 models.dev 下载并保存模型目录
`)
}
