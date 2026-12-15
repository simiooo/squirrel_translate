package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/simiooo/squirrel_translate/internal/service"
)

func runConfig(args []string) error {
	if len(args) == 0 || hasHelp(args) {
		printConfigHelp(os.Stdout)
		return nil
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "show":
		if err := parseNoArgs("config show", rest); err != nil {
			return err
		}
		svc, err := openService()
		if err != nil {
			return err
		}
		cfg, err := svc.Config()
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, cfg)
	case "fields":
		if err := parseNoArgs("config fields", rest); err != nil {
			return err
		}
		return writeJSON(os.Stdout, map[string]any{"fields": service.ConfigFields()})
	case "path":
		if err := parseNoArgs("config path", rest); err != nil {
			return err
		}
		svc, err := openService()
		if err != nil {
			return err
		}
		dir := svc.Store.Dir
		return writeJSON(os.Stdout, map[string]string{
			"data_dir":        dir,
			"settings_file":   filepath.Join(dir, "settings.json"),
			"vocabulary_file": filepath.Join(dir, "vocabulary.json"),
			"jobs_dir":        filepath.Join(dir, "jobs"),
			"catalog_file":    filepath.Join(dir, "models.dev.json"),
		})
	case "get":
		if len(rest) != 1 {
			return fmt.Errorf("用法：config get <字段名>")
		}
		field := strings.TrimSpace(rest[0])
		svc, err := openService()
		if err != nil {
			return err
		}
		cfg, err := svc.Config()
		if err != nil {
			return err
		}
		value, err := service.GetConfigField(cfg, field)
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, map[string]any{"field": field, "value": value})
	case "set":
		field := ""
		value := ""
		switch len(rest) {
		case 1:
			if idx := strings.IndexByte(rest[0], '='); idx > 0 {
				field, value = rest[0][:idx], rest[0][idx+1:]
			} else {
				return fmt.Errorf("用法：config set <字段名> <值>")
			}
		case 2:
			field, value = rest[0], rest[1]
		default:
			return fmt.Errorf("用法：config set <字段名> <值>")
		}
		field = strings.TrimSpace(field)
		svc, err := openService()
		if err != nil {
			return err
		}
		updated, err := svc.SetConfigField(field, value)
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, map[string]any{"field": field, "value": updated})
	default:
		return fmt.Errorf("未知 config 子命令：%s", sub)
	}
}

func runCurrent(args []string) error {
	if hasHelp(args) {
		fmt.Fprintln(os.Stdout, "用法：squirrel_translate_cli current\n查看当前使用的服务商与模型（不输出 API Key）。")
		return nil
	}
	if err := parseNoArgs("current", args); err != nil {
		return err
	}
	svc, err := openService()
	if err != nil {
		return err
	}
	current, err := svc.Current()
	if err != nil {
		return err
	}
	return writeJSON(os.Stdout, current)
}

func printConfigHelp(w io.Writer) {
	fmt.Fprintf(w, `用法：squirrel_translate_cli config <子命令>

子命令:
  show                 显示完整配置（不含 API Key）
  get <字段>           读取单个配置字段
  set <字段> <值>      修改单个配置字段（事务写入）
  fields               列出可修改字段
  path                 显示数据目录与配置文件路径

可修改字段:
  ui_language (system|zh-CN|en)
  primary_language, secondary_language
  shortcut, screenshot_shortcut
  timeout_seconds (10-600)
  include_context, auto_capture, remember_popup_position (true|false)
  structured_mode (prompt|json_object|json_schema)
  excluded_apps
  appearance (跟随系统|浅色|深色，或 system|light|dark)
  current_model
`)
}

func readAllStdin() ([]byte, error) {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return nil, fmt.Errorf("读取标准输入失败：%w", err)
	}
	return data, nil
}
