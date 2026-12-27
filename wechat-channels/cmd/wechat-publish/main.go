// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: wechat-channels/cmd/wechat-publish/main
// +----------------------------------------------------------------------
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/darkerjoe/liongo-modules/browser"
	"github.com/darkerjoe/liongo-modules/browser/workflow"
	wechatchannels "github.com/darkerjoe/liongo-workflows/wechat-channels"
)

type consoleHuman struct{}

func (consoleHuman) Request(_ context.Context, req workflow.HumanRequest) (workflow.HumanResponse, error) {
	fmt.Println()
	fmt.Println(req.Prompt)
	if req.URL != "" {
		fmt.Println("URL:", req.URL)
	}
	if len(req.Image) > 0 {
		file, err := os.CreateTemp("", "liongo-human-*.png")
		if err == nil {
			_, writeErr := file.Write(req.Image)
			closeErr := file.Close()
			if writeErr == nil && closeErr == nil {
				fmt.Println("login screenshot:", file.Name())
			} else {
				_ = os.Remove(file.Name())
			}
		}
	}
	fmt.Print("按 Enter 表示已完成；输入 n 取消: ")
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	answer := strings.TrimSpace(strings.ToLower(line))
	return workflow.HumanResponse{Confirmed: answer != "n" && answer != "no"}, nil
}

func main() {
	var (
		video       = flag.String("video", "", "本地视频文件路径（必填）")
		cover       = flag.String("cover", "", "本地封面图片路径（可选）")
		title       = flag.String("title", "", "视频短标题（必填）")
		description = flag.String("description", "", "视频描述；为空时使用标题")
		topics      = flag.String("topics", "", "话题，逗号分隔，例如：深夜,包,打工人")
		profile     = flag.String("profile", "wechat-channels-default", "持久 Profile 名称")
		profileRoot = flag.String("profile-root", defaultProfileRoot(), "持久 Profile 根目录")
		headless    = flag.Bool("headless", false, "使用 headless 浏览器；首次扫码登录建议 false")
		dryRun      = flag.Bool("dry-run", false, "只填写发布表单，不点击发表")
		browserPath = flag.String("browser", "", "Chrome/Chromium 可执行文件路径；留空自动查找")
		timeout     = flag.Duration("timeout", 10*time.Minute, "整个 Run 的超时时间")
		debug       = flag.Bool("debug", false, "输出调试日志")
	)
	flag.Parse()
	if *video == "" || *title == "" {
		flag.Usage()
		os.Exit(2)
	}

	manager, err := browser.NewManager(browser.ManagerOptions{
		ExecutablePath: *browserPath,
		UserDataRoot:   *profileRoot,
		Headless:       *headless,
		MaxWorkers:     1,
		IdleTimeout:    10 * time.Minute,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "create browser manager:", err)
		os.Exit(1)
	}
	defer manager.Close()

	registry := workflow.NewRegistry()
	if err := registry.Register(wechatchannels.New()); err != nil {
		fmt.Fprintln(os.Stderr, "register workflow:", err)
		os.Exit(1)
	}
	level := slog.LevelInfo
	if *debug {
		level = slog.LevelDebug
	}
	runner, err := browser.NewRunner(browser.RunnerOptions{
		Manager:  manager,
		Registry: registry,
		Logger:   slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})),
		Human:    consoleHuman{},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "create runner:", err)
		os.Exit(1)
	}
	defer runner.Close()

	input, err := json.Marshal(wechatchannels.Input{
		Video:       *video,
		Cover:       *cover,
		Title:       *title,
		Description: *description,
		Topics:      splitTopics(*topics),
		DryRun:      *dryRun,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "marshal input:", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	result, err := runner.Run(ctx, "wechat-channels.publish", input, browser.RunOptions{Profile: *profile})
	if err != nil {
		fmt.Fprintln(os.Stderr, "run:", err)
		os.Exit(1)
	}
	if result.Output != nil {
		fmt.Println(string(result.Output))
	}
	if result.Status != workflow.StatusSucceeded {
		fmt.Fprintln(os.Stderr, "status:", result.Status, "error:", result.Error)
		os.Exit(1)
	}
}

func splitTopics(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func defaultProfileRoot() string {
	if root := os.Getenv("LIONGO_PROFILE_ROOT"); root != "" {
		return root
	}
	return ".liongo-profiles"
}
