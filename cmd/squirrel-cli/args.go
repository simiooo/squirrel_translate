package main

import (
	"flag"
	"fmt"
	"io"
	"strings"
)

func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	return fs
}

func hasHelp(args []string) bool {
	for _, arg := range args {
		if arg == "--" {
			return false
		}
		if arg == "-h" || arg == "--help" {
			return true
		}
	}
	return false
}

// parseArgs allows flags before or after positional arguments while keeping Go
// flag semantics for values and --flag=value syntax.
func parseArgs(fs *flag.FlagSet, args []string) (positional []string, set map[string]bool, err error) {
	var flags []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if len(arg) > 1 && arg[0] == '-' {
			name := strings.TrimLeft(arg, "-")
			hasValue := false
			if eq := strings.IndexByte(name, '='); eq >= 0 {
				name = name[:eq]
				hasValue = true
			}
			definition := fs.Lookup(name)
			if definition == nil {
				return nil, nil, fmt.Errorf("未知选项：%s", arg)
			}
			isBool := false
			if boolFlag, ok := definition.Value.(interface{ IsBoolFlag() bool }); ok {
				isBool = boolFlag.IsBoolFlag()
			}
			flags = append(flags, arg)
			if !isBool && !hasValue {
				if i+1 >= len(args) {
					return nil, nil, fmt.Errorf("选项 %s 缺少参数", arg)
				}
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		positional = append(positional, arg)
	}
	if err := fs.Parse(flags); err != nil {
		return nil, nil, err
	}
	set = map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	return positional, set, nil
}

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }
func (s *stringList) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func validateLimit(limit int) error {
	if limit < 0 {
		return fmt.Errorf("--limit 不能为负数")
	}
	return nil
}

func parseNoArgs(name string, args []string) error {
	positional, _, err := parseArgs(newFlagSet(name), args)
	if err != nil {
		return err
	}
	if len(positional) > 0 {
		return fmt.Errorf("%s 不接受额外参数：%s", name, strings.Join(positional, " "))
	}
	return nil
}

type apiKeyFlags struct {
	value      string
	stdin      bool
	clear      bool
	keyName    string
	stdinName  string
	clearName  string
	allowClear bool
}

func addAPIKeyFlags(fs *flag.FlagSet, allowClear bool) *apiKeyFlags {
	flags := &apiKeyFlags{keyName: "api-key", stdinName: "api-key-stdin", clearName: "clear-api-key", allowClear: allowClear}
	fs.StringVar(&flags.value, flags.keyName, "", "API Key（建议改用标准输入）")
	fs.BoolVar(&flags.stdin, flags.stdinName, false, "从标准输入读取 API Key")
	if allowClear {
		fs.BoolVar(&flags.clear, flags.clearName, false, "清除已保存的 API Key")
	}
	return flags
}

func (f *apiKeyFlags) resolve(set map[string]bool) (*string, error) {
	provided := 0
	if set[f.keyName] {
		provided++
	}
	if f.stdin {
		provided++
	}
	if f.allowClear && f.clear {
		provided++
	}
	if provided == 0 {
		return nil, nil
	}
	if provided > 1 {
		return nil, fmt.Errorf("API Key 参数只能指定一种方式")
	}
	if f.allowClear && f.clear {
		empty := ""
		return &empty, nil
	}
	if f.stdin {
		data, err := readAllStdin()
		if err != nil {
			return nil, err
		}
		key := strings.TrimSpace(string(data))
		if key == "" {
			return nil, fmt.Errorf("API Key 不能为空；清除密钥请使用 --clear-api-key 或 provider key delete")
		}
		return &key, nil
	}
	key := strings.TrimSpace(f.value)
	if key == "" {
		return nil, fmt.Errorf("API Key 不能为空；清除密钥请使用 --clear-api-key 或 provider key delete")
	}
	return &key, nil
}
