// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: wechat-channels/login
// +----------------------------------------------------------------------
package wechatchannels

import (
	"context"
	"errors"
	"strings"

	"github.com/darkerjoe/liongo-modules/browser/workflow"
)

const loginPrompt = "请在可见的 Chrome 窗口中使用微信扫描二维码，完成登录后确认；如果使用 Headless 模式，请扫描提示中的登录页截图。"

// ensureLoggedIn opens the platform home page and, if necessary, asks the
// HumanHandler to complete QR login. It returns a non-nil HumanRequest when
// the caller should return needs_human and retry with the same Profile.
func (w *PublishWorkflow) ensureLoggedIn(
	ctx context.Context,
	env workflow.Environment,
	page workflow.Page,
) (*workflow.HumanRequest, error) {
	if err := page.Navigate(ctx, w.homeURL); err != nil {
		return nil, err
	}
	if w.isLoggedIn(ctx, page) {
		return nil, nil
	}

	// Give the platform a short chance to redirect to the login page. Stop
	// waiting as soon as the login URL is visible.
	if err := w.waitFor(ctx, w.uiTimeout, func() (bool, error) {
		if w.isLoggedIn(ctx, page) {
			return true, nil
		}
		return strings.Contains(page.URL(), "/login"), nil
	}); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	if w.isLoggedIn(ctx, page) {
		return nil, nil
	}

	if err := page.Navigate(ctx, w.loginURL); err != nil {
		return nil, err
	}
	screenshot, _ := page.Screenshot(ctx)
	request := &workflow.HumanRequest{
		Kind:   workflow.HumanQRCode,
		Prompt: loginPrompt,
		URL:    page.URL(),
		Image:  screenshot,
	}

	human := env.Human()
	if human == nil {
		return request, nil
	}
	response, err := human.Request(ctx, *request)
	if err != nil {
		if errors.Is(err, workflow.ErrHumanUnavailable) {
			return request, nil
		}
		return nil, err
	}
	if !response.Confirmed {
		return request, nil
	}

	err = w.waitFor(ctx, w.loginWait, func() (bool, error) {
		return w.isLoggedIn(ctx, page), nil
	})
	if err == nil {
		return nil, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	// The QR code may have expired or the user may not have finished the
	// platform confirmation. Re-surface a fresh screenshot and let the caller
	// decide to retry.
	if screenshot, shotErr := page.Screenshot(ctx); shotErr == nil {
		request.Image = screenshot
	}
	request.URL = page.URL()
	return request, nil
}

func (w *PublishWorkflow) isLoggedIn(ctx context.Context, page workflow.Page) bool {
	current := page.URL()
	if !strings.Contains(current, "/platform") || strings.Contains(current, "/login") {
		return false
	}
	raw, err := page.Eval(ctx, `(() => {
		const host = document.querySelector('wujie-app');
		if (!host || !host.shadowRoot) return false;
		const button = [...host.shadowRoot.querySelectorAll('button')]
			.find((el) => (el.innerText || '').includes('发表视频'));
		return !!button;
	})()`)
	if err != nil {
		return false
	}
	loggedIn, ok := raw.(bool)
	return ok && loggedIn
}
