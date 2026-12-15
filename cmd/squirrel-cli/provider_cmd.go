package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/simiooo/squirrel_translate/internal/service"
)

func runProvider(args []string) error {
	if len(args) == 0 || hasHelp(args) {
		printProviderHelp(os.Stdout)
		return nil
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "list":
		if err := parseNoArgs("provider list", rest); err != nil {
			return err
		}
		svc, err := openService()
		if err != nil {
			return err
		}
		providers, err := svc.ListProviders()
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, map[string]any{"providers": providers})
	case "current":
		return runCurrent(rest)
	case "show":
		if len(rest) != 1 {
			return fmt.Errorf("用法：provider show <id>")
		}
		id := strings.TrimSpace(rest[0])
		svc, err := openService()
		if err != nil {
			return err
		}
		provider, err := svc.GetProvider(id)
		if err != nil {
			return err
		}
		models, err := svc.ListModels(id)
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, map[string]any{"provider": provider, "models": models})
	case "add":
		return providerAdd(rest)
	case "update":
		return providerUpdate(rest)
	case "remove":
		if len(rest) != 1 {
			return fmt.Errorf("用法：provider remove <id>")
		}
		id := strings.TrimSpace(rest[0])
		svc, err := openService()
		if err != nil {
			return err
		}
		if err := svc.RemoveProvider(id); err != nil {
			return err
		}
		return writeJSON(os.Stdout, map[string]any{"removed": id})
	case "use":
		if len(rest) != 1 {
			return fmt.Errorf("用法：provider use <id>")
		}
		svc, err := openService()
		if err != nil {
			return err
		}
		current, err := svc.UseProvider(strings.TrimSpace(rest[0]))
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, current)
	case "key":
		return providerKey(rest)
	case "test":
		return providerTest(rest)
	default:
		return fmt.Errorf("未知 provider 子命令：%s", sub)
	}
}

func providerAdd(args []string) error {
	fs := newFlagSet("provider add")
	name := fs.String("name", "", "服务商显示名称")
	baseURL := fs.String("base-url", "", "Chat Completions 接口基础地址")
	fromCatalog := fs.Bool("from-catalog", false, "从 models.dev 目录填充名称与地址")
	defaultModel := fs.Bool("default-model", false, "同时添加目录推荐的默认模型")
	keyFlags := addAPIKeyFlags(fs, false)
	positional, set, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return fmt.Errorf("用法：provider add <id> [--name 名称] [--base-url 地址] [--from-catalog] [--default-model] [--api-key-stdin]")
	}
	id := strings.TrimSpace(positional[0])
	if id == "" {
		return fmt.Errorf("服务商标识不能为空")
	}
	svc, err := openService()
	if err != nil {
		return err
	}
	if *defaultModel && !*fromCatalog {
		return fmt.Errorf("--default-model 需要与 --from-catalog 一起使用")
	}
	providerName := strings.TrimSpace(*name)
	providerURL := strings.TrimSpace(*baseURL)
	type suggestedModel struct {
		modelID string
		name    string
		vision  bool
	}
	var suggested *suggestedModel
	if *fromCatalog {
		catalog := svc.Catalog()
		catalogProvider, ok := catalog.FindProvider(id)
		if !ok {
			return fmt.Errorf("模型目录中没有服务商：%s（可先运行 catalog refresh）", id)
		}
		if providerName == "" {
			providerName = catalogProvider.Name
		}
		if providerURL == "" {
			providerURL = catalogProvider.BaseURL
		}
		if *defaultModel {
			_, model, ok := catalog.DefaultModel(id)
			if !ok {
				return fmt.Errorf("模型目录中该服务商没有可用模型：%s", id)
			}
			suggested = &suggestedModel{modelID: model.ID, name: model.Name, vision: model.Vision}
		}
	}
	if providerName == "" || providerURL == "" {
		return fmt.Errorf("添加自定义服务商需要 --name 与 --base-url，或使用 --from-catalog")
	}
	key, err := keyFlags.resolve(set)
	if err != nil {
		return err
	}
	provider, err := svc.AddProvider(service.ProviderInput{ID: id, Name: providerName, BaseURL: providerURL, APIKey: key})
	if err != nil {
		return err
	}
	var addedModel *service.ModelInfo
	if suggested != nil {
		vision := suggested.vision
		model, err := svc.AddModel(service.ModelInput{
			ProviderID: id,
			ModelID:    suggested.modelID,
			Name:       suggested.name,
			Vision:     &vision,
		})
		if err != nil {
			if removeErr := svc.RemoveProvider(id); removeErr != nil {
				return fmt.Errorf("%w；回滚服务商失败：%v", err, removeErr)
			}
			return err
		}
		info, _ := svc.GetModel(model.ID)
		addedModel = &info
	}
	info, err := svc.GetProvider(provider.ID)
	if err != nil {
		return err
	}
	out := map[string]any{"provider": info}
	if addedModel != nil {
		out["default_model"] = addedModel
	}
	return writeJSON(os.Stdout, out)
}

func providerUpdate(args []string) error {
	fs := newFlagSet("provider update")
	name := fs.String("name", "", "服务商显示名称")
	baseURL := fs.String("base-url", "", "Chat Completions 接口基础地址")
	keyFlags := addAPIKeyFlags(fs, true)
	positional, set, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return fmt.Errorf("用法：provider update <id> [--name 名称] [--base-url 地址] [--api-key-stdin] [--clear-api-key]")
	}
	id := strings.TrimSpace(positional[0])
	update := service.ProviderUpdate{}
	if set["name"] {
		value := strings.TrimSpace(*name)
		update.Name = &value
	}
	if set["base-url"] {
		value := strings.TrimSpace(*baseURL)
		update.BaseURL = &value
	}
	key, err := keyFlags.resolve(set)
	if err != nil {
		return err
	}
	update.APIKey = key
	if update.Name == nil && update.BaseURL == nil && update.APIKey == nil {
		return fmt.Errorf("没有要更新的字段")
	}
	svc, err := openService()
	if err != nil {
		return err
	}
	provider, err := svc.UpdateProvider(id, update)
	if err != nil {
		return err
	}
	info, err := svc.GetProvider(provider.ID)
	if err != nil {
		return err
	}
	return writeJSON(os.Stdout, map[string]any{"provider": info})
}

func providerKey(args []string) error {
	if len(args) == 0 || hasHelp(args) {
		printProviderKeyHelp(os.Stdout)
		return nil
	}
	sub := args[0]
	rest := args[1:]
	svc, err := openService()
	if err != nil {
		return err
	}
	switch sub {
	case "set":
		fs := newFlagSet("provider key set")
		keyValue := fs.String("key", "", "API Key")
		fromStdin := fs.Bool("stdin", false, "从标准输入读取 API Key")
		positional, set, err := parseArgs(fs, rest)
		if err != nil {
			return err
		}
		if len(positional) != 1 {
			return fmt.Errorf("用法：provider key set <id> (--key <key> | --stdin)")
		}
		id := strings.TrimSpace(positional[0])
		provided := 0
		if set["key"] {
			provided++
		}
		if *fromStdin {
			provided++
		}
		if provided != 1 {
			return fmt.Errorf("请通过 --key 或 --stdin 提供 API Key（二选一）")
		}
		var key string
		if *fromStdin {
			data, err := readAllStdin()
			if err != nil {
				return err
			}
			key = strings.TrimSpace(string(data))
		} else {
			key = strings.TrimSpace(*keyValue)
		}
		if key == "" {
			return fmt.Errorf("API Key 不能为空；删除密钥请使用 provider key delete <id>")
		}
		if err := svc.SetProviderKey(id, key); err != nil {
			return err
		}
		return writeJSON(os.Stdout, map[string]any{"provider_id": id, "configured": key != ""})
	case "status", "show":
		if len(rest) != 1 {
			return fmt.Errorf("用法：provider key status <id>")
		}
		id := strings.TrimSpace(rest[0])
		configured, err := svc.ProviderKeyConfigured(id)
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, map[string]any{"provider_id": id, "configured": configured})
	case "delete", "clear":
		if len(rest) != 1 {
			return fmt.Errorf("用法：provider key delete <id>")
		}
		id := strings.TrimSpace(rest[0])
		if err := svc.ClearProviderKey(id); err != nil {
			return err
		}
		return writeJSON(os.Stdout, map[string]any{"provider_id": id, "configured": false})
	default:
		return fmt.Errorf("未知 provider key 子命令：%s", sub)
	}
}

func providerTest(args []string) error {
	fs := newFlagSet("provider test")
	modelID := fs.String("model", "", "指定该服务商下的模型配置 ID（默认第一个模型）")
	positional, _, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return fmt.Errorf("用法：provider test <id> [--model 模型配置 ID]")
	}
	svc, err := openService()
	if err != nil {
		return err
	}
	cfg, err := svc.Config()
	if err != nil {
		return err
	}
	providerID := strings.TrimSpace(positional[0])
	provider, ok := cfg.FindProvider(providerID)
	if !ok {
		return fmt.Errorf("服务商不存在：%s", providerID)
	}
	selected := strings.TrimSpace(*modelID)
	if selected != "" {
		model, ok := cfg.FindModel(selected)
		if !ok || model.ProviderID != provider.ID {
			return fmt.Errorf("模型 %s 不属于服务商 %s", selected, provider.ID)
		}
	} else {
		models := cfg.ProviderModels(provider.ID)
		if len(models) == 0 {
			return fmt.Errorf("服务商还没有可用模型：%s", provider.ID)
		}
		selected = models[0].ID
	}
	ctx, cancel := signalContext()
	defer cancel()
	result, err := svc.Translate(ctx, service.TranslateRequest{Text: "Hello, world.", Mode: "sentence", Target: cfg.PrimaryLanguage, Locale: "en-US", Source: "CLI test", ModelID: selected})
	if err != nil {
		return err
	}
	return writeJSON(os.Stdout, result)
}

func printProviderHelp(w io.Writer) {
	fmt.Fprintf(w, `用法：squirrel_translate_cli provider <子命令>

子命令:
  list                              列出服务商（标记当前、模型数量、API Key 状态）
  show <id>                         查看服务商及其模型
  add <id> [选项]                   添加服务商
      --name <名称>                 显示名称
      --base-url <地址>             Chat Completions 基础地址
      --from-catalog                从 models.dev 缓存目录填充名称与地址
      --default-model               与 --from-catalog 合用，同时添加推荐默认模型
      --api-key <key>               设置 API Key（可选）
      --api-key-stdin               从标准输入读取 API Key
  update <id> [选项]                更新名称、地址或 API Key
      --name / --base-url / --api-key / --api-key-stdin / --clear-api-key
  remove <id>                       删除服务商及其模型与 API Key
  use <id>                          把该服务商的第一个模型设为当前模型
  key set|status|delete <id>        独立管理服务商 API Key
  test <id> [--model <模型ID>]      发送一次真实测试翻译
`)
}

func printProviderKeyHelp(w io.Writer) {
	fmt.Fprintf(w, `用法：squirrel_translate_cli provider key <set|status|delete> <id>

  set <id> --key <key>              设置 API Key（明文参数会出现在命令历史中）
  set <id> --stdin                  从标准输入读取 API Key（推荐）
  status <id>                       查看是否已保存 API Key（不返回密钥内容）
  delete <id>                       删除已保存的 API Key
`)
}
