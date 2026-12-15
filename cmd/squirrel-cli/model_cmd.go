package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/service"
)

type modelParamFlags struct {
	reasoningEffort  *string
	tokenLimitField  *string
	temperature      *string
	topP             *string
	maxOutputTokens  *string
	presencePenalty  *string
	frequencyPenalty *string
	seed             *string
}

func addModelParamFlags(fs interface {
	String(name, value, usage string) *string
}) *modelParamFlags {
	return &modelParamFlags{
		reasoningEffort:  fs.String("reasoning-effort", "", "思考等级：default|none|minimal|low|medium|high|xhigh|max"),
		tokenLimitField:  fs.String("token-limit-field", "", "输出上限字段：max_tokens|max_completion_tokens"),
		temperature:      fs.String("temperature", "", "温度 0–2；clear 表示不发送"),
		topP:             fs.String("top-p", "", "Top P 0–1；clear 表示不发送"),
		maxOutputTokens:  fs.String("max-output-tokens", "", "最大输出 Token 正整数；clear 表示不发送"),
		presencePenalty:  fs.String("presence-penalty", "", "存在惩罚 -2–2；clear 表示不发送"),
		frequencyPenalty: fs.String("frequency-penalty", "", "频率惩罚 -2–2；clear 表示不发送"),
		seed:             fs.String("seed", "", "随机种子整数；clear 表示不发送"),
	}
}

func parseOptionalFloat(name, value string) (*float64, error) {
	value = strings.TrimSpace(value)
	if value == "" || strings.EqualFold(value, "clear") || strings.EqualFold(value, "none") || strings.EqualFold(value, "null") {
		return nil, nil
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return nil, fmt.Errorf("%s 需要有效数字：%s", name, value)
	}
	return &parsed, nil
}

func parseOptionalInt(name, value string) (*int, error) {
	value = strings.TrimSpace(value)
	if value == "" || strings.EqualFold(value, "clear") || strings.EqualFold(value, "none") || strings.EqualFold(value, "null") {
		return nil, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return nil, fmt.Errorf("%s 需要整数：%s", name, value)
	}
	return &parsed, nil
}

func (f *modelParamFlags) apply(params *core.ModelParameters, set map[string]bool) error {
	if set["reasoning-effort"] {
		params.ReasoningEffort = strings.TrimSpace(*f.reasoningEffort)
		if params.ReasoningEffort == "" {
			params.ReasoningEffort = "default"
		}
	}
	if set["token-limit-field"] {
		params.TokenLimitField = strings.TrimSpace(*f.tokenLimitField)
		if params.TokenLimitField == "" {
			params.TokenLimitField = "max_tokens"
		}
	}
	if set["temperature"] {
		value, err := parseOptionalFloat("temperature", *f.temperature)
		if err != nil {
			return err
		}
		params.Temperature = value
	}
	if set["top-p"] {
		value, err := parseOptionalFloat("top-p", *f.topP)
		if err != nil {
			return err
		}
		params.TopP = value
	}
	if set["max-output-tokens"] {
		value, err := parseOptionalInt("max-output-tokens", *f.maxOutputTokens)
		if err != nil {
			return err
		}
		params.MaxOutputTokens = value
	}
	if set["presence-penalty"] {
		value, err := parseOptionalFloat("presence-penalty", *f.presencePenalty)
		if err != nil {
			return err
		}
		params.PresencePenalty = value
	}
	if set["frequency-penalty"] {
		value, err := parseOptionalFloat("frequency-penalty", *f.frequencyPenalty)
		if err != nil {
			return err
		}
		params.FrequencyPenalty = value
	}
	if set["seed"] {
		value, err := parseOptionalInt("seed", *f.seed)
		if err != nil {
			return err
		}
		params.Seed = value
	}
	return params.Check()
}

func runModel(args []string) error {
	if len(args) == 0 || hasHelp(args) {
		printModelHelp(os.Stdout)
		return nil
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "list":
		fs := newFlagSet("model list")
		provider := fs.String("provider", "", "仅显示指定服务商的模型")
		_, _, err := parseArgs(fs, rest)
		if err != nil {
			return err
		}
		svc, err := openService()
		if err != nil {
			return err
		}
		models, err := svc.ListModels(strings.TrimSpace(*provider))
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, map[string]any{"models": models})
	case "current":
		return runCurrent(rest)
	case "show":
		if len(rest) != 1 {
			return fmt.Errorf("用法：model show <id>")
		}
		svc, err := openService()
		if err != nil {
			return err
		}
		model, err := svc.GetModel(strings.TrimSpace(rest[0]))
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, model)
	case "add":
		return modelAdd(rest)
	case "update":
		return modelUpdate(rest)
	case "remove":
		if len(rest) != 1 {
			return fmt.Errorf("用法：model remove <id>")
		}
		id := strings.TrimSpace(rest[0])
		svc, err := openService()
		if err != nil {
			return err
		}
		if err := svc.RemoveModel(id); err != nil {
			return err
		}
		return writeJSON(os.Stdout, map[string]any{"removed": id})
	case "use":
		if len(rest) != 1 {
			return fmt.Errorf("用法：model use <id>")
		}
		svc, err := openService()
		if err != nil {
			return err
		}
		current, err := svc.UseModel(strings.TrimSpace(rest[0]))
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, current)
	case "test":
		return modelTest(rest)
	default:
		return fmt.Errorf("未知 model 子命令：%s", sub)
	}
}

func modelAdd(args []string) error {
	fs := newFlagSet("model add")
	modelID := fs.String("model-id", "", "供应商 API 使用的模型 ID")
	localID := fs.String("id", "", "本地模型配置 ID（默认 <provider>/<model-id>）")
	name := fs.String("name", "", "模型显示名称")
	vision := fs.Bool("vision", true, "是否支持图片输入（默认 true）")
	noVision := fs.Bool("no-vision", false, "不支持图片输入")
	params := addModelParamFlags(fs)
	positional, set, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(positional) < 1 || len(positional) > 2 {
		return fmt.Errorf("用法：model add <providerID> [model-id] [选项]")
	}
	providerID := positional[0]
	modelValue := strings.TrimSpace(*modelID)
	if len(positional) == 2 {
		candidate := strings.TrimSpace(positional[1])
		if modelValue != "" && modelValue != candidate {
			return fmt.Errorf("模型 ID 只能通过位置参数或 --model-id 提供一次")
		}
		modelValue = candidate
	}
	if modelValue == "" {
		return fmt.Errorf("请填写模型 ID")
	}
	if *noVision {
		*vision = false
	}
	parameters := core.DefaultModelParameters()
	if err := params.apply(&parameters, set); err != nil {
		return err
	}
	svc, err := openService()
	if err != nil {
		return err
	}
	added, err := svc.AddModel(service.ModelInput{
		ProviderID: providerID,
		ID:         strings.TrimSpace(*localID),
		ModelID:    modelValue,
		Name:       strings.TrimSpace(*name),
		Vision:     vision,
		Parameters: &parameters,
	})
	if err != nil {
		return err
	}
	info, err := svc.GetModel(added.ID)
	if err != nil {
		return err
	}
	return writeJSON(os.Stdout, info)
}

func modelUpdate(args []string) error {
	fs := newFlagSet("model update")
	modelID := fs.String("model-id", "", "供应商 API 使用的模型 ID")
	name := fs.String("name", "", "模型显示名称")
	vision := fs.Bool("vision", true, "是否支持图片输入")
	noVision := fs.Bool("no-vision", false, "不支持图片输入")
	params := addModelParamFlags(fs)
	positional, set, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return fmt.Errorf("用法：model update <模型配置ID> [选项]")
	}
	if *noVision {
		*vision = false
		set["vision"] = true
	}
	svc, err := openService()
	if err != nil {
		return err
	}
	existing, err := svc.GetModel(positional[0])
	if err != nil {
		return err
	}
	update := service.ModelUpdate{}
	changed := false
	if set["model-id"] {
		value := strings.TrimSpace(*modelID)
		if value == "" {
			return fmt.Errorf("模型 ID 不能为空")
		}
		update.ModelID = &value
		changed = true
	}
	if set["name"] {
		value := strings.TrimSpace(*name)
		update.Name = &value
		changed = true
	}
	if set["vision"] {
		value := *vision
		update.Vision = &value
		changed = true
	}
	paramFields := []string{"reasoning-effort", "token-limit-field", "temperature", "top-p", "max-output-tokens", "presence-penalty", "frequency-penalty", "seed"}
	for _, field := range paramFields {
		if set[field] {
			changed = true
		}
	}
	if !changed {
		return fmt.Errorf("没有要更新的字段")
	}
	anyParam := false
	for _, field := range paramFields {
		if set[field] {
			anyParam = true
			break
		}
	}
	if anyParam {
		parameters := existing.ModelParameters.Clone()
		if err := params.apply(&parameters, set); err != nil {
			return err
		}
		update.Parameters = &parameters
	}
	updated, err := svc.UpdateModel(positional[0], update)
	if err != nil {
		return err
	}
	info, err := svc.GetModel(updated.ID)
	if err != nil {
		return err
	}
	return writeJSON(os.Stdout, info)
}

func modelTest(args []string) error {
	fs := newFlagSet("model test")
	demo := fs.Bool("demo", false, "使用本地演示模式")
	positional, _, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return fmt.Errorf("用法：model test <模型配置ID> [--demo]")
	}
	svc, err := openService()
	if err != nil {
		return err
	}
	cfg, err := svc.Config()
	if err != nil {
		return err
	}
	modelID := strings.TrimSpace(positional[0])
	if _, ok := cfg.FindModel(modelID); !ok {
		return fmt.Errorf("模型不存在：%s", modelID)
	}
	ctx, cancel := signalContext()
	defer cancel()
	result, err := svc.Translate(ctx, service.TranslateRequest{
		Text:    "Hello, world.",
		Mode:    "sentence",
		Target:  cfg.PrimaryLanguage,
		Locale:  "en-US",
		Source:  "CLI test",
		ModelID: modelID,
		Demo:    *demo,
	})
	if err != nil {
		return err
	}
	return writeJSON(os.Stdout, result)
}

func printModelHelp(w io.Writer) {
	fmt.Fprintf(w, `用法：squirrel_translate_cli model <子命令>

子命令:
  list [--provider <id>]            列出模型（标记当前模型）
  show <id>                         查看单个模型及参数
  add <providerID> [model-id] [选项] 添加模型并设为当前模型
      --model-id <id>               供应商 API 模型 ID（也可用第二个位置参数）
      --id <id>                     本地模型配置 ID（默认 <provider>/<model-id>）
      --name <名称>                 显示名称
      --vision=true|false           是否支持图片输入（默认 true；也可用 --no-vision）
      --reasoning-effort <值>       default|none|minimal|low|medium|high|xhigh|max
      --token-limit-field <字段>    max_tokens|max_completion_tokens
      --temperature <0-2|clear>
      --top-p <0-1|clear>
      --max-output-tokens <正整数|clear>
      --presence-penalty <-2-2|clear>
      --frequency-penalty <-2-2|clear>
      --seed <整数|clear>
  update <id> [选项]                更新模型字段与参数（只修改显式给出的选项）
  remove <id>                       删除模型
  use <id>                          设为当前模型
  test <id> [--demo]                发送一次测试翻译（不改当前模型）
`)
}
