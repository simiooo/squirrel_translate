package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/simiooo/squirrel_translate/internal/service"
)

func runTranslate(args []string) error {
	if hasHelp(args) {
		printTranslateHelp(os.Stdout)
		return nil
	}
	fs := newFlagSet("translate")
	textFlag := fs.String("text", "", "待翻译文本")
	fromStdin := fs.Bool("stdin", false, "从标准输入读取待翻译文本")
	fileFlag := fs.String("file", "", "从 UTF-8 文本文件读取待翻译文本")
	var imagePaths stringList
	fs.Var(&imagePaths, "image", "添加一张输入图片（可重复，最多 9 张）")
	contextImage := fs.String("context-image", "", "辅助消歧的上下文图片路径（可选）")
	contextText := fs.String("context", "", "原文上下文（仅用于消歧）")
	mode := fs.String("mode", "auto", "模式：auto|word|phrase|sentence")
	target := fs.String("target", "", "目标语言（留空或 auto 为自动）")
	locale := fs.String("locale", "", "语言环境提示（如 zh-CN、en-US）")
	source := fs.String("source", "", "来源标签（默认 CLI）")
	includeContext := fs.Bool("include-context", false, "是否发送 --context（显式设置时覆盖配置）")
	modelID := fs.String("model", "", "使用指定模型配置 ID（不改变当前模型）")
	demo := fs.Bool("demo", false, "本地演示模式（不联网）")
	save := fs.Bool("save", false, "词/短语结果自动加入词汇表")
	note := fs.String("note", "", "收藏词汇时附带的备注")
	async := fs.Bool("async", false, "异步执行，立即返回任务 ID")
	positional, set, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	textSources := 0
	if set["text"] {
		textSources++
	}
	if len(positional) > 0 {
		textSources++
	}
	if *fromStdin {
		textSources++
	}
	if *fileFlag != "" {
		textSources++
	}
	if textSources > 1 {
		return fmt.Errorf("文本只能通过位置参数、--text、--stdin 或 --file 中的一种提供")
	}
	if len(imagePaths) > service.MaxInputImages {
		return fmt.Errorf("最多只能选择 %d 张图片", service.MaxInputImages)
	}
	if *contextImage != "" && len(imagePaths) == 0 {
		return fmt.Errorf("上下文图片需要与至少一张输入图片一起使用")
	}
	text := ""
	switch {
	case set["text"]:
		text = *textFlag
	case len(positional) > 0:
		text = strings.Join(positional, " ")
	case *fromStdin:
		data, err := readAllStdin()
		if err != nil {
			return err
		}
		text = string(data)
	case *fileFlag != "":
		data, err := os.ReadFile(*fileFlag)
		if err != nil {
			return fmt.Errorf("读取文本文件失败：%w", err)
		}
		text = string(data)
	}
	var images [][]byte
	for _, path := range imagePaths {
		data, err := readImageFile(path)
		if err != nil {
			return fmt.Errorf("读取图片失败：%s：%w", path, err)
		}
		images = append(images, data)
	}
	var contextImageData []byte
	if *contextImage != "" {
		data, err := readImageFile(*contextImage)
		if err != nil {
			return fmt.Errorf("读取上下文图片失败：%s：%w", *contextImage, err)
		}
		contextImageData = data
	}
	req := service.TranslateRequest{
		Text:         text,
		Images:       images,
		ContextImage: contextImageData,
		Context:      *contextText,
		Mode:         *mode,
		Target:       *target,
		Locale:       *locale,
		Source:       strings.TrimSpace(*source),
		ModelID:      strings.TrimSpace(*modelID),
		Demo:         *demo,
		Save:         *save,
		Note:         *note,
	}
	if req.Source == "" {
		req.Source = "CLI"
	}
	if set["include-context"] {
		value := *includeContext
		req.IncludeContext = &value
	}
	if err := service.ValidateTranslateRequest(req); err != nil {
		return err
	}
	svc, err := openService()
	if err != nil {
		return err
	}
	ctx, cancel := signalContext()
	defer cancel()
	if *async {
		cfg, err := svc.Config()
		if err != nil {
			return err
		}
		if err := svc.PrepareTranslate(&cfg, req); err != nil {
			return err
		}
		job, err := spawnAndTrack(svc, service.JobRequest{Translate: req, Config: &cfg})
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, makeJobView(job))
	}
	result, err := svc.Translate(ctx, req)
	if err != nil {
		return err
	}
	return writeJSON(os.Stdout, result)
}

func readImageFile(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > int64(service.MaxInputImageBytes) {
		return nil, fmt.Errorf("图片文件不能超过 20 MB")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) > service.MaxInputImageBytes {
		return nil, fmt.Errorf("图片文件不能超过 20 MB")
	}
	return data, nil
}

func printTranslateHelp(w io.Writer) {
	fmt.Fprintf(w, `用法：squirrel_translate_cli translate [选项] [文本]

输入（四选一，图片与文本互斥）:
  位置参数 / --text <文本>           直接提供文本
  --stdin                            从标准输入读取文本
  --file <路径>                      从 UTF-8 文件读取文本
  --image <路径>                     添加输入图片（可重复，最多 9 张，支持 PNG/JPEG/GIF/WebP）
  --context-image <路径>             随输入图片发送的更大范围上下文图（仅辅助消歧）

翻译选项:
  --mode auto|word|phrase|sentence   指定内容模式（默认 auto 自动判断）
  --target <语言>                    目标语言（留空为自动）
  --context <文本>                   原文上下文
  --include-context=true|false       覆盖配置中的上下文开关
  --locale <locale>                  语言环境提示
  --source <标签>                    来源标签（默认 CLI）
  --model <模型配置ID>               临时使用指定模型（不改变当前模型）
  --demo                             使用本地演示，不发起网络请求
  --save                             词/短语结果自动加入词汇表
  --note <备注>                      与 --save 一起保存备注
  --async                            异步执行，立即返回任务 ID

输出:
  同步：直接输出翻译结果 JSON（mode、target_language、text、dictionary 等）。
  异步：输出任务 JSON（id、status 等），使用 jobs get <id> 查询结果。

示例:
  squirrel_translate_cli translate --text "Hello world" --target 简体中文
  squirrel_translate_cli translate --async --image shot.png
  echo "good morning" | squirrel_translate_cli translate --stdin --mode phrase --save
`)
}
