package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/service"
)

func runVocab(args []string) error {
	if len(args) == 0 || hasHelp(args) {
		printVocabHelp(os.Stdout)
		return nil
	}
	sub := args[0]
	rest := args[1:]
	svc, err := openService()
	if err != nil {
		return err
	}
	switch sub {
	case "list":
		fs := newFlagSet("vocab list")
		search := fs.String("search", "", "按单词、释义或备注搜索")
		if _, _, err := parseArgs(fs, rest); err != nil {
			return err
		}
		entries, err := svc.Vocabulary()
		if err != nil {
			return err
		}
		query := strings.ToLower(strings.TrimSpace(*search))
		if query != "" {
			filtered := make([]core.Entry, 0, len(entries))
			for _, entry := range entries {
				matched := matchQuery(query, entry.Word, entry.Definition.Lemma, entry.Note, entry.Context)
				if !matched {
					for _, sense := range entry.Definition.Senses {
						if matchQuery(query, sense.Meaning) {
							matched = true
							break
						}
					}
				}
				if matched {
					filtered = append(filtered, entry)
				}
			}
			entries = filtered
		}
		return writeJSON(os.Stdout, map[string]any{"entries": entries})
	case "show":
		if len(rest) != 1 {
			return fmt.Errorf("用法：vocab show <id>")
		}
		entry, err := svc.VocabularyShow(strings.TrimSpace(rest[0]))
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, entry)
	case "add":
		fs := newFlagSet("vocab add")
		jobID := fs.String("job", "", "从成功的异步任务保存")
		note := fs.String("note", "", "备注")
		positional, set, err := parseArgs(fs, rest)
		if err != nil {
			return err
		}
		if *jobID == "" && len(positional) == 1 {
			*jobID = positional[0]
		}
		if *jobID == "" {
			return fmt.Errorf("用法：vocab add --job <任务ID> [--note 备注]")
		}
		job, err := svc.GetJob(strings.TrimSpace(*jobID))
		if err != nil {
			return err
		}
		if job.Status != service.JobSucceeded || job.Result == nil {
			return fmt.Errorf("任务尚未成功完成（当前状态：%s）", job.Status)
		}
		if job.Result.Dictionary == nil {
			return fmt.Errorf("只有单词与短语可以加入词汇表")
		}
		dict := job.Result.Dictionary
		kind := job.Result.Mode
		if !core.IsLexical(kind) {
			kind = "phrase"
			if core.Classify(dict.Word) == "word" {
				kind = "word"
			}
		}
		source := job.Request.Translate.Source
		if source == "" {
			source = "CLI"
		}
		entryNote := job.Request.Translate.Note
		if set["note"] {
			entryNote = *note
		}
		includeContext := false
		if job.Request.Config != nil {
			includeContext = job.Request.Config.IncludeContext
		} else if cfg, cfgErr := svc.Config(); cfgErr == nil {
			includeContext = cfg.IncludeContext
		}
		if job.Request.Translate.IncludeContext != nil {
			includeContext = *job.Request.Translate.IncludeContext
		}
		contextText := ""
		if includeContext {
			contextText = job.Request.Translate.Context
		}
		added, entryID, err := svc.SaveDictionary(*dict, kind, dict.SourceLanguage, job.Result.TargetLanguage, contextText, source, entryNote)
		if err != nil {
			return err
		}
		entry, err := svc.VocabularyShow(entryID)
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, map[string]any{"added": added, "entry": entry})
	case "note":
		fs := newFlagSet("vocab note")
		noteFlag := fs.String("note", "", "备注内容")
		positional, set, err := parseArgs(fs, rest)
		if err != nil {
			return err
		}
		if len(positional) < 1 {
			return fmt.Errorf("用法：vocab note <id> <备注>（或 --note 备注）")
		}
		note := strings.Join(positional[1:], " ")
		if set["note"] {
			note = *noteFlag
		}
		entry, err := svc.VocabularyNote(strings.TrimSpace(positional[0]), note)
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, entry)
	case "remove":
		if len(rest) != 1 {
			return fmt.Errorf("用法：vocab remove <id>")
		}
		id := strings.TrimSpace(rest[0])
		if err := svc.VocabularyRemove(id); err != nil {
			return err
		}
		return writeJSON(os.Stdout, map[string]any{"removed": id})
	case "export":
		fs := newFlagSet("vocab export")
		output := fs.String("output", "", "输出文件路径（留空或 - 输出到标准输出）")
		positional, _, err := parseArgs(fs, rest)
		if err != nil {
			return err
		}
		path := strings.TrimSpace(*output)
		if path == "" && len(positional) == 1 {
			path = strings.TrimSpace(positional[0])
		}
		if path == "" || path == "-" {
			document, err := svc.VocabularyFile()
			if err != nil {
				return err
			}
			return writeJSON(os.Stdout, document)
		}
		if err := svc.VocabularyExport(path); err != nil {
			return err
		}
		absolute, err := filepath.Abs(path)
		if err != nil {
			absolute = path
		}
		return writeJSON(os.Stdout, map[string]any{"path": absolute})
	default:
		return fmt.Errorf("未知 vocab 子命令：%s", sub)
	}
}

func printVocabHelp(w io.Writer) {
	fmt.Fprintf(w, `用法：squirrel_translate_cli vocab <子命令>

子命令:
  list [--search 关键词]            列出词汇条目
  show <id>                         查看单个词条
  add --job <任务ID> [--note 备注]  把已完成的词/短语翻译结果加入词汇表
  note <id> <备注>                  更新备注
  remove <id>                       删除词条
  export [--output 路径]            导出 JSON（留空或 - 输出到标准输出）
`)
}
