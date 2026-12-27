// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: wechat-channels/workflow_test
// +----------------------------------------------------------------------
package wechatchannels

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo-modules/browser"
	"github.com/darkerjoe/liongo-modules/browser/workflow"
)

func TestBuildDescriptionAndTopics(t *testing.T) {
	got := buildDescription(Input{
		Title:  "深更半夜发个包",
		Topics: []string{"深夜", "#包", " 打工人 ", "深夜", ""},
	})
	want := "深更半夜发个包\n#深夜 #包 #打工人"
	if got != want {
		t.Fatalf("buildDescription = %q, want %q", got, want)
	}
	got = buildDescription(Input{Title: "title", Description: "desc", Topics: []string{"tag"}})
	if got != "desc\n#tag" {
		t.Fatalf("buildDescription with explicit description = %q", got)
	}
}

func TestPublishWorkflowPublishesToMockPlatform(t *testing.T) {
	chrome := testChromePath(t)
	server := newMockPlatformServer(t)

	wf := New()
	wf.homeURL = server.URL + "/platform"
	wf.loginURL = server.URL + "/login.html"
	wf.coverWait = 100 * time.Millisecond
	wf.uiTimeout = 10 * time.Second
	wf.publishTimeout = 10 * time.Second

	manager, err := browser.NewManager(browser.ManagerOptions{
		ExecutablePath: chrome,
		UserDataRoot:   t.TempDir(),
		Headless:       true,
		MaxWorkers:     1,
	})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	defer manager.Close()

	registry := workflow.NewRegistry()
	if err := registry.Register(wf); err != nil {
		t.Fatalf("Register: %v", err)
	}
	runner, err := browser.NewRunner(browser.RunnerOptions{Manager: manager, Registry: registry})
	if err != nil {
		t.Fatalf("NewRunner: %v", err)
	}
	defer runner.Close()

	dir := t.TempDir()
	video := filepath.Join(dir, "video.mp4")
	cover := filepath.Join(dir, "cover.jpg")
	if err := os.WriteFile(video, []byte("video"), 0o600); err != nil {
		t.Fatalf("write video: %v", err)
	}
	if err := os.WriteFile(cover, []byte("cover"), 0o600); err != nil {
		t.Fatalf("write cover: %v", err)
	}
	input, err := json.Marshal(Input{
		Video:  video,
		Cover:  cover,
		Title:  "深更半夜发个包",
		Topics: []string{"深夜", "包", "打工人"},
	})
	if err != nil {
		t.Fatalf("marshal input: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	result, err := runner.Run(ctx, wf.Name(), input, browser.RunOptions{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Status != workflow.StatusSucceeded {
		t.Fatalf("status = %q, error = %q", result.Status, result.Error)
	}
	var output Output
	if err := json.Unmarshal(result.Output, &output); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	if !output.Published || output.DryRun {
		t.Fatalf("output = %+v", output)
	}
	if !strings.HasSuffix(output.FinalURL, "/platform/post/list") {
		t.Fatalf("FinalURL = %q, want post list", output.FinalURL)
	}
	if output.Title != "深更半夜发个包" {
		t.Fatalf("Title = %q", output.Title)
	}
}

func newMockPlatformServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/platform", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body>
<wujie-app></wujie-app>
<script>
customElements.define('wujie-app', class extends HTMLElement {
  connectedCallback() {
    const root = this.attachShadow({mode: 'open'});
    root.innerHTML = '<button id="create">发表视频</button>';
    root.getElementById('create').addEventListener('click', function () {
      location.href = '/platform/post/create';
    });
  }
});
</script></body></html>`)
	})
	mux.HandleFunc("/platform/post/create", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body>
<wujie-app></wujie-app>
<script>
customElements.define('wujie-app', class extends HTMLElement {
  connectedCallback() {
    const root = this.attachShadow({mode: 'open'});
    root.innerHTML =
      '<input id="video" type="file" accept="video/mp4,video/*" style="display:none">' +
      '<div class="cover-preview">封面预览 <div id="edit" class="edit-btn">编辑</div></div>' +
      '<div id="modal" style="display:none"><input id="cover" type="file" accept="image/jpeg,image/png" style="display:none"><button id="confirm">确认</button></div>' +
      '<input id="title" placeholder="填写短标题有机会获得更多流量">' +
      '<div id="desc" class="input-editor" contenteditable="true"></div>' +
      '<button id="publish" class="weui-desktop-btn weui-desktop-btn_primary weui-desktop-btn_disabled">发表</button>' +
      '<div id="toast"></div>';
    root.getElementById('video').addEventListener('change', function () {
      root.getElementById('publish').classList.remove('weui-desktop-btn_disabled');
    });
    root.getElementById('edit').addEventListener('click', function () {
      root.getElementById('modal').style.display = 'block';
    });
    root.getElementById('confirm').addEventListener('click', function () {
      root.getElementById('modal').style.display = 'none';
      root.getElementById('toast').textContent = '封面已更新';
    });
    root.getElementById('publish').addEventListener('click', function () {
      if (this.classList.contains('weui-desktop-btn_disabled')) return;
      localStorage.setItem('liongo.title', root.getElementById('title').value);
      localStorage.setItem('liongo.description', root.getElementById('desc').innerText);
      location.href = '/platform/post/list';
    });
  }
});
</script></body></html>`)
	})
	mux.HandleFunc("/platform/post/list", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body><h1>视频管理</h1></body></html>`)
	})
	mux.HandleFunc("/login.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body><h1>登录</h1></body></html>`)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func testChromePath(t *testing.T) string {
	t.Helper()
	if path := os.Getenv("LIONGO_BROWSER_PATH"); path != "" {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("LIONGO_BROWSER_PATH: %v", err)
		}
		return path
	}
	for _, path := range []string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		"/usr/bin/google-chrome",
		"/usr/bin/google-chrome-stable",
		"/usr/bin/chromium",
		"/usr/bin/chromium-browser",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	} {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	t.Skip("Chrome/Chromium not found; set LIONGO_BROWSER_PATH to run browser workflow tests")
	return ""
}
