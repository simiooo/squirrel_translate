package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	args, options, err := extractGlobalFlags(os.Args[1:])
	if err != nil {
		abort(err)
	}
	global = options
	if options.version {
		if err := writeJSON(os.Stdout, map[string]string{"version": Version}); err != nil {
			abort(err)
		}
		return
	}
	if len(args) == 0 {
		printRootHelp(os.Stdout)
		return
	}
	if err := dispatch(args); err != nil {
		abort(err)
	}
}

var cliValueFlags = map[string]bool{
	"api-key": true, "base-url": true, "context": true, "context-image": true,
	"file": true, "frequency-penalty": true, "id": true, "image": true,
	"interval": true, "job": true, "key": true, "limit": true, "locale": true,
	"max-output-tokens": true, "mode": true, "model": true, "model-id": true,
	"name": true, "note": true, "older-than": true, "output": true,
	"presence-penalty": true, "provider": true, "reasoning-effort": true,
	"search": true, "seed": true, "source": true, "status": true,
	"target": true, "temperature": true, "text": true, "timeout": true,
	"token-limit-field": true, "top-p": true,
}

func previousArgTakesValue(args []string, index int) bool {
	if index == 0 {
		return false
	}
	prev := args[index-1]
	if prev == "--" || prev == "-" || !strings.HasPrefix(prev, "-") || strings.Contains(prev, "=") {
		return false
	}
	return cliValueFlags[strings.TrimLeft(prev, "-")]
}

func extractGlobalFlags(args []string) ([]string, globalOptions, error) {
	options := globalOptions{}
	remaining := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			remaining = append(remaining, args[i:]...)
			break
		}
		if previousArgTakesValue(args, i) {
			remaining = append(remaining, arg)
			continue
		}
		switch {
		case arg == "--data-dir":
			if i+1 >= len(args) {
				return nil, options, fmt.Errorf("--data-dir 需要一个目录参数")
			}
			options.dataDir = args[i+1]
			i++
		case strings.HasPrefix(arg, "--data-dir="):
			options.dataDir = strings.TrimPrefix(arg, "--data-dir=")
		case arg == "--compact":
			options.compact = true
		case arg == "--version" || arg == "-v":
			options.version = true
		default:
			remaining = append(remaining, arg)
		}
	}
	return remaining, options, nil
}

func dispatch(args []string) error {
	command := args[0]
	rest := args[1:]
	switch command {
	case "help", "-h", "--help":
		if len(rest) > 0 {
			return showHelp(rest[0])
		}
		printRootHelp(os.Stdout)
		return nil
	case "version", "--version", "-v":
		return writeJSON(os.Stdout, map[string]string{"version": Version})
	case "__worker":
		return runWorker(rest)
	case "config":
		return runConfig(rest)
	case "current":
		return runCurrent(rest)
	case "provider":
		return runProvider(rest)
	case "model":
		return runModel(rest)
	case "catalog":
		return runCatalog(rest)
	case "translate":
		return runTranslate(rest)
	case "jobs":
		return runJobs(rest)
	case "vocab":
		return runVocab(rest)
	case "review":
		return runReview(rest)
	default:
		return fmt.Errorf("未知命令：%s（运行 sqt --help 查看用法）", command)
	}
}

func showHelp(topic string) error {
	switch topic {
	case "config":
		printConfigHelp(os.Stdout)
	case "provider":
		printProviderHelp(os.Stdout)
	case "model":
		printModelHelp(os.Stdout)
	case "catalog":
		printCatalogHelp(os.Stdout)
	case "translate":
		printTranslateHelp(os.Stdout)
	case "jobs":
		printJobsHelp(os.Stdout)
	case "vocab":
		printVocabHelp(os.Stdout)
	case "review":
		printReviewHelp(os.Stdout)
	default:
		printRootHelp(os.Stdout)
	}
	return nil
}

func printRootHelp(w *os.File) {
	fmt.Fprint(w, `sqt - 松鼠翻译命令行接口（面向 agent 与自动化）

用法:
  sqt [--data-dir DIR] [--compact] <命令> [参数...]

全局选项:
  --data-dir DIR    使用独立数据目录（默认与桌面应用相同：%APPDATA%\SquirrelTranslate）
  --compact         输出单行紧凑 JSON
  --version         显示版本
  --help            显示帮助

命令:
  config show|get|set|path|fields     查看与修改应用配置
  current                             查看当前使用的服务商与模型
  provider list|show|add|update|remove|use|key|test
                                      管理服务商（地址、名称、API Key）
  model list|show|add|update|remove|use|test
                                      管理模型与模型参数
  catalog providers|models|refresh    查看和刷新 models.dev 服务商/模型目录
  translate [选项] [文本]             同步或异步翻译（文本/多图/词典/词汇收藏）
  jobs get|list|wait|cancel|prune     查询与管理异步翻译任务
  vocab list|show|add|note|remove|export
                                      管理本地词汇表
  review list|rate                    查看今日学习队列并记录 FSRS 复习评分
  version                             显示版本

通用约定:
  - 所有命令默认输出 JSON；失败时向 stderr 输出 {"error":"..."} 并以非零退出码结束。
  - 文本翻译默认同步执行；添加 --async 返回任务 ID，用 jobs get <id> 查询结果。
  - 不提供流式输出。
  - API Key 只保存在系统凭据管理器，绝不写入配置、任务文件或输出。
  - 配置、词汇表与任务存储均使用跨进程文件锁与原子替换。

更多帮助:
  sqt help <命令>
`)
}
