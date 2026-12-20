# wechat-channels

`github.com/darkerjoe/liongo-workflows/wechat-channels`

视频号助手发布 Workflow，真实平台范例。

```text
Workflow Name: wechat-channels.publish
Version:       0.1.0
Platform:      微信视频号助手
```

## 用途

把本地视频上传到视频号助手，填写短标题、视频描述、话题和可选封面，然后发布。测试使用的真实流程已经验证：

```text
二维码登录
持久 Profile 登录态复用
wujie-app Shadow Root 页面操作
视频上传
自定义封面上传
短标题/视频描述输入
话题解析（#深夜 #包 #打工人）
点击发表并在管理列表确认
```

## 输入

```json
{
  "video": "C:\\path\\video.mp4",
  "cover": "C:\\path\\cover.jpg",
  "title": "深更半夜发个包",
  "description": "可选；为空时使用 title",
  "topics": ["深夜", "包", "打工人"],
  "dry_run": false
}
```

- `video`、`title` 必填；
- `cover` 可选；
- `description` 可选，默认使用 `title`；
- `topics` 会追加到视频描述；
- `dry_run=true` 只填写表单，不点击发表。

## 输出

```json
{
  "published": true,
  "dry_run": false,
  "final_url": "https://channels.weixin.qq.com/platform/post/list",
  "title": "深更半夜发个包",
  "topics": ["深夜", "包", "打工人"]
}
```

发布结果以页面跳转到 `/platform/post/list` 为准。正式使用时应结合平台管理列表或发布结果接口做进一步确认。

## 登录

Workflow 先打开视频号助手主页：

- 已有登录态：直接继续，不调用人工交互；
- 未登录：打开登录页，通过 `HumanHandler` 发出 `HumanQRCode` 请求，附带登录页截图；人工完成后确认，再轮询登录态；
- 登录未完成时返回 `needs_human`，调用方可用同一 Profile 重新执行。

首次扫码建议使用可见浏览器（`Headless=false`）。Headless 模式需要调用方把 `HumanRequest.Image` 展示给用户扫码。

## 平台适配要点

```text
入口：https://channels.weixin.qq.com/platform
登录：https://channels.weixin.qq.com/login.html
发布页：从主页点击 Shadow Root 中的“发表视频”进入
Shadow Host：wujie-app
视频输入：input[type=file][accept*="video"]
封面输入：input[type=file][accept*="image"]
短标题：input[placeholder="填写短标题有机会获得更多流量"]
描述：.input-editor（contenteditable）
发表：可见按钮“发表”
```

直接访问 `/platform/post/create` 在当前平台会跳回 `/platform`，因此 Workflow 通过界面点击进入。平台改版时优先更新本包的选择器与操作函数。

## 本地运行

```go
registry := workflow.NewRegistry()
_ = registry.Register(wechatchannels.New())

runner, _ := browser.NewRunner(browser.RunnerOptions{
    Manager:  manager,
    Registry: registry,
    Human:    humanHandler,
})
result, err := runner.Run(ctx, "wechat-channels.publish", input, browser.RunOptions{
    Profile: "wechat-channels-default",
})
```

示例 CLI：

```powershell
go run ./cmd/wechat-publish `
  -video "C:\Users\joehall\Downloads\test_autoupload.mp4" `
  -cover "C:\eco-workspace\products\永\HOOVER.H-GO-700系列电池包\微信图片_20261122144017_34_14.jpg" `
  -title "深更半夜发个包" `
  -topics "深夜,包,打工人" `
  -profile wechat-channels-test `
  -profile-root "C:\eco-data\liongo-profiles"
```

首次请保持可见窗口，扫码登录；之后可以复用同一 Profile。CI/自动化测试不会真实发布。

## 本地测试

```powershell
go test ./...
```

测试包含：

- 描述/话题拼接；
- 本地 mock 平台浏览器集成测试（需要 Chrome/Chromium，找不到时跳过）；
- `wujie-app` Shadow Root、隐藏 file input、封面临时弹窗、发表后跳转。

当前本地的 `browser v0.3.0` 还是本地 tag，CI 依赖发布后版本；本地开发可使用工作区 `go.work`。仓库尚未推送到远端。

## 安全

```text
真实发布前应确认账号所有者授权
持久 Profile 含登录态，不提交仓库
不记录 Cookie、二维码、验证码、账户密码
不绕过平台风控或验证码；登录异常时交给人工
真实平台测试不进入默认 CI
```
