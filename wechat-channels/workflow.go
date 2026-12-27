// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: wechat-channels/workflow
// +----------------------------------------------------------------------
package wechatchannels

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/darkerjoe/liongo-modules/browser/workflow"
)

const (
	defaultHomeURL         = "https://channels.weixin.qq.com/platform"
	defaultLoginURL        = "https://channels.weixin.qq.com/login.html"
	defaultShadowHost      = "wujie-app"
	defaultVideoInput      = `input[type=file][accept*="video"]`
	defaultCoverInput      = `input[type=file][accept*="image"]`
	defaultTitleInput      = `input[placeholder="填写短标题有机会获得更多流量"]`
	defaultDescriptionArea = ".input-editor"
)

// PublishWorkflow publishes a local video to 视频号助手. It is an example of
// a real platform Workflow using Shadow DOM, file upload, keyboard input and
// HumanHandler-based QR login.
type PublishWorkflow struct {
	homeURL  string
	loginURL string

	shadowHost      string
	videoInput      string
	coverInput      string
	titleInput      string
	descriptionArea string

	loginWait      time.Duration
	uploadTimeout  time.Duration
	uiTimeout      time.Duration
	publishTimeout time.Duration
	coverWait      time.Duration
	pollInterval   time.Duration
}

// New returns the 视频号 publish Workflow with production platform settings.
func New() *PublishWorkflow {
	return &PublishWorkflow{
		homeURL:         defaultHomeURL,
		loginURL:        defaultLoginURL,
		shadowHost:      defaultShadowHost,
		videoInput:      defaultVideoInput,
		coverInput:      defaultCoverInput,
		titleInput:      defaultTitleInput,
		descriptionArea: defaultDescriptionArea,
		loginWait:       2 * time.Minute,
		uploadTimeout:   3 * time.Minute,
		uiTimeout:       30 * time.Second,
		publishTimeout:  30 * time.Second,
		coverWait:       8 * time.Second,
		pollInterval:    500 * time.Millisecond,
	}
}

func (w *PublishWorkflow) Name() string    { return "wechat-channels.publish" }
func (w *PublishWorkflow) Version() string { return "0.1.0" }
func (w *PublishWorkflow) Description() string {
	return "发布视频到微信视频号助手（真实平台范例）"
}
func (w *PublishWorkflow) Maturity() workflow.Maturity {
	return workflow.MaturityExperimental
}
func (w *PublishWorkflow) Risk() workflow.Risk {
	return workflow.Risk{
		Level:        workflow.RiskHigh,
		Capabilities: []string{"browser", "upload", "publish", "human"},
		Description:  "上传视频、封面并测试发布到视频号助手；发布可能产生公开内容",
	}
}
func (w *PublishWorkflow) InputSchema() json.RawMessage { return inputSchema }

// Run implements workflow.Workflow.
func (w *PublishWorkflow) Run(
	ctx context.Context,
	env workflow.Environment,
	raw json.RawMessage,
) (workflow.Result, error) {
	var input Input
	if err := json.Unmarshal(raw, &input); err != nil {
		return failed("invalid input"), nil
	}
	topics, err := prepareInput(&input)
	if err != nil {
		return failed(err.Error()), nil
	}

	browserEnv := env.Browser()
	if browserEnv == nil {
		return failed("browser capability is unavailable"), nil
	}
	page, err := browserEnv.NewPage(ctx)
	if err != nil {
		env.Logger().Debug("wechat-channels: create page failed", "error", err)
		return failed("could not create browser page"), nil
	}
	defer func() {
		if err := page.Close(); err != nil {
			env.Logger().Debug("wechat-channels: close page failed", "error", err)
		}
	}()

	if pending, err := w.ensureLoggedIn(ctx, env, page); err != nil {
		env.Logger().Debug("wechat-channels: login check failed", "error", err)
		return failed("login check failed"), nil
	} else if pending != nil {
		return workflow.Result{Status: workflow.StatusNeedsHuman, Human: pending}, nil
	}
	if err := w.openCreatePage(ctx, page); err != nil {
		env.Logger().Debug("wechat-channels: open create page failed", "error", err)
		return failed("could not open 视频号 create page"), nil
	}
	if err := w.uploadVideo(ctx, page, input.Video); err != nil {
		env.Logger().Debug("wechat-channels: upload video failed", "error", err)
		return failed("video upload failed"), nil
	}
	if input.Cover != "" {
		if err := w.uploadCover(ctx, page, input.Cover); err != nil {
			env.Logger().Debug("wechat-channels: upload cover failed", "error", err)
			return failed("cover upload failed"), nil
		}
	}
	if err := w.fillMetadata(ctx, page, input.Title, buildDescription(input)); err != nil {
		env.Logger().Debug("wechat-channels: fill metadata failed", "error", err)
		return failed("could not fill publish form"), nil
	}

	if input.DryRun {
		data, err := json.Marshal(Output{
			Published: false,
			DryRun:    true,
			FinalURL:  page.URL(),
			Title:     input.Title,
			Topics:    topics,
		})
		if err != nil {
			return workflow.Result{}, err
		}
		return workflow.Result{Status: workflow.StatusSucceeded, Output: data}, nil
	}

	if err := w.publish(ctx, page); err != nil {
		env.Logger().Debug("wechat-channels: publish failed", "error", err)
		return failed("publish action did not complete"), nil
	}
	data, err := json.Marshal(Output{
		Published: true,
		FinalURL:  page.URL(),
		Title:     input.Title,
		Topics:    topics,
	})
	if err != nil {
		return workflow.Result{}, err
	}
	return workflow.Result{Status: workflow.StatusSucceeded, Output: data}, nil
}

func failed(message string) workflow.Result {
	return workflow.Result{Status: workflow.StatusFailed, Error: message}
}

func prepareInput(input *Input) ([]string, error) {
	if strings.TrimSpace(input.Title) == "" {
		return nil, errors.New("title is required")
	}
	video, err := filepath.Abs(input.Video)
	if err != nil || !regularFile(video) {
		return nil, errors.New("video file not found or not readable")
	}
	input.Video = video
	if strings.TrimSpace(input.Cover) != "" {
		cover, err := filepath.Abs(input.Cover)
		if err != nil || !regularFile(cover) {
			return nil, errors.New("cover file not found or not readable")
		}
		input.Cover = cover
	}
	topics := normalizeTopics(input.Topics)
	input.Topics = topics
	return topics, nil
}

func regularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func normalizeTopics(topics []string) []string {
	out := make([]string, 0, len(topics))
	seen := make(map[string]struct{}, len(topics))
	for _, topic := range topics {
		topic = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(topic), "#"))
		if topic == "" {
			continue
		}
		if _, exists := seen[topic]; exists {
			continue
		}
		seen[topic] = struct{}{}
		out = append(out, topic)
	}
	return out
}

func buildDescription(input Input) string {
	description := strings.TrimSpace(input.Description)
	if description == "" {
		description = strings.TrimSpace(input.Title)
	}
	topics := normalizeTopics(input.Topics)
	if len(topics) == 0 {
		return description
	}
	hashtags := make([]string, 0, len(topics))
	for _, topic := range topics {
		hashtags = append(hashtags, "#"+topic)
	}
	if description != "" {
		description += "\n"
	}
	return description + strings.Join(hashtags, " ")
}

func (w *PublishWorkflow) waitFor(
	ctx context.Context,
	timeout time.Duration,
	check func() (bool, error),
) error {
	deadline := time.Now().Add(timeout)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		ok, err := check()
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out after %s", timeout)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.pollInterval):
		}
	}
}
