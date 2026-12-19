package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/simiooo/squirrel_translate/internal/review"
)

func runReview(args []string) error {
	if len(args) > 0 && hasHelp(args) {
		printReviewHelp(os.Stdout)
		return nil
	}
	if len(args) == 0 {
		args = []string{"list"}
	}
	sub := args[0]
	rest := args[1:]
	svc, err := openService()
	if err != nil {
		return err
	}
	switch sub {
	case "list":
		if err := parseNoArgs("review list", rest); err != nil {
			return err
		}
		overview, err := svc.ReviewOverview(time.Now())
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, overview)
	case "rate":
		fs := newFlagSet("review rate")
		positional, _, err := parseArgs(fs, rest)
		if err != nil {
			return err
		}
		if len(positional) != 2 {
			return fmt.Errorf("用法：review rate <词条ID> <again|hard|good|easy>")
		}
		rating, err := review.ParseRating(positional[1])
		if err != nil {
			return err
		}
		result, err := svc.ReviewRate(strings.TrimSpace(positional[0]), rating, time.Now())
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, result)
	default:
		return fmt.Errorf("未知 review 子命令：%s", sub)
	}
}

func printReviewHelp(w io.Writer) {
	fmt.Fprintf(w, `用法：sqt review <子命令>

子命令:
  list                                  查看今日学习队列（FSRS 调度与四档评分预览）
  rate <词条ID> <again|hard|good|easy>  记录复习评分

说明:
  - 复习状态保存在词汇条目的 review 字段中，评分采用 FSRS-5 间隔重复算法。
  - 今日队列 = 已到期词 + 每日新词额度（review_new_per_day），按到期时间与新词加入顺序排序。
  - 桌面应用每轮最多学习 review_session_size 个词（0 表示不限，默认 20），支持同一天分多轮完成。
  - list 输出包含每个词的四档评分预览（下次间隔天数与到期日）。
`)
}
