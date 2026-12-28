// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: wechat-channels workflow coverage helpers
// +----------------------------------------------------------------------
package wechatchannels

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/darkerjoe/liongo-modules/browser/workflow"
)

type coveragePage struct {
	workflow.Page
	url           string
	navigateError error
	evalResult    any
	evalError     error
	screenshot    []byte
	shotError     error
	navigations   []string
}

func (p *coveragePage) Navigate(_ context.Context, target string) error {
	p.navigations = append(p.navigations, target)
	if p.navigateError != nil {
		return p.navigateError
	}
	p.url = target
	return nil
}

func (p *coveragePage) URL() string { return p.url }

func (p *coveragePage) Eval(context.Context, string, ...any) (any, error) {
	return p.evalResult, p.evalError
}

func (p *coveragePage) Screenshot(context.Context) ([]byte, error) {
	return p.screenshot, p.shotError
}

func (p *coveragePage) Close() error { return nil }

type coverageEnvironment struct {
	human workflow.HumanHandler
}

func (e coverageEnvironment) Logger() *slog.Logger         { return slog.New(slog.DiscardHandler) }
func (e coverageEnvironment) Human() workflow.HumanHandler { return e.human }
func (e coverageEnvironment) Browser() workflow.Browser    { return nil }

type coverageHuman struct {
	response workflow.HumanResponse
	err      error
	calls    int
}

func (h *coverageHuman) Request(context.Context, workflow.HumanRequest) (workflow.HumanResponse, error) {
	h.calls++
	return h.response, h.err
}

func TestIsLoggedInBranches(t *testing.T) {
	wf := New()
	if wf.isLoggedIn(context.Background(), &coveragePage{url: "/other", evalResult: true}) {
		t.Fatal("unrelated page should not be logged in")
	}
	if wf.isLoggedIn(context.Background(), &coveragePage{url: "/platform", evalResult: false}) {
		t.Fatal("false Eval should not be logged in")
	}
	if wf.isLoggedIn(context.Background(), &coveragePage{url: "/platform", evalError: errors.New("eval failed")}) {
		t.Fatal("Eval error should not be logged in")
	}
	if wf.isLoggedIn(context.Background(), &coveragePage{url: "/platform", evalResult: true}) != true {
		t.Fatal("true Eval should be logged in")
	}
}

func TestEnsureLoggedInCoverage(t *testing.T) {
	ctx := context.Background()
	wf := New()
	wf.homeURL = "https://mock.test/platform"
	wf.loginURL = "https://mock.test/login.html"
	wf.uiTimeout = time.Millisecond
	wf.loginWait = time.Millisecond
	wf.pollInterval = time.Millisecond

	t.Run("navigate fails", func(t *testing.T) {
		page := &coveragePage{navigateError: errors.New("navigate failed")}
		if _, err := wf.ensureLoggedIn(ctx, coverageEnvironment{}, page); err == nil {
			t.Fatal("expected navigation error")
		}
	})

	t.Run("already logged in", func(t *testing.T) {
		page := &coveragePage{url: wf.homeURL, evalResult: true}
		if request, err := wf.ensureLoggedIn(ctx, coverageEnvironment{}, page); err != nil || request != nil {
			t.Fatalf("request=%v err=%v", request, err)
		}
	})

	t.Run("needs human", func(t *testing.T) {
		page := &coveragePage{url: wf.homeURL, evalResult: false, screenshot: []byte("qr")}
		request, err := wf.ensureLoggedIn(ctx, coverageEnvironment{}, page)
		if err != nil || request == nil || request.Kind != workflow.HumanQRCode || string(request.Image) != "qr" {
			t.Fatalf("request=%+v err=%v", request, err)
		}
	})

	t.Run("human unavailable", func(t *testing.T) {
		page := &coveragePage{url: wf.homeURL, evalResult: false}
		human := &coverageHuman{err: workflow.ErrHumanUnavailable}
		request, err := wf.ensureLoggedIn(ctx, coverageEnvironment{human: human}, page)
		if err != nil || request == nil || human.calls != 1 {
			t.Fatalf("request=%v err=%v calls=%d", request, err, human.calls)
		}
	})

	t.Run("human error", func(t *testing.T) {
		page := &coveragePage{url: wf.homeURL, evalResult: false}
		human := &coverageHuman{err: errors.New("human failed")}
		if _, err := wf.ensureLoggedIn(ctx, coverageEnvironment{human: human}, page); err == nil {
			t.Fatal("expected human error")
		}
	})

	t.Run("human confirms but login not detected", func(t *testing.T) {
		page := &coveragePage{url: wf.homeURL, evalResult: false, screenshot: []byte("new-qr")}
		human := &coverageHuman{response: workflow.HumanResponse{Confirmed: true}}
		request, err := wf.ensureLoggedIn(ctx, coverageEnvironment{human: human}, page)
		if err != nil || request == nil || string(request.Image) != "new-qr" {
			t.Fatalf("request=%+v err=%v", request, err)
		}
	})
}

func TestRunRejectsInvalidInput(t *testing.T) {
	ctx := context.Background()
	wf := New()

	if result, err := wf.Run(ctx, coverageEnvironment{}, []byte(`{`)); err != nil || result.Status != workflow.StatusFailed {
		t.Fatalf("invalid JSON result=%+v err=%v", result, err)
	}
	if result, err := wf.Run(ctx, coverageEnvironment{}, []byte(`{"video":"missing"}`)); err != nil || result.Status != workflow.StatusFailed {
		t.Fatalf("missing title result=%+v err=%v", result, err)
	}
	if result, err := wf.Run(ctx, coverageEnvironment{}, []byte(`{"title":"x","video":"missing"}`)); err != nil || result.Status != workflow.StatusFailed {
		t.Fatalf("missing video result=%+v err=%v", result, err)
	}
	video := filepath.Join(t.TempDir(), "video.mp4")
	if err := os.WriteFile(video, []byte("video"), 0o600); err != nil {
		t.Fatal(err)
	}
	if result, err := wf.Run(ctx, coverageEnvironment{}, []byte(`{"title":"x","video":"`+filepath.ToSlash(video)+`"}`)); err != nil || result.Status != workflow.StatusFailed || result.Error != "browser capability is unavailable" {
		t.Fatalf("missing browser result=%+v err=%v", result, err)
	}
}
