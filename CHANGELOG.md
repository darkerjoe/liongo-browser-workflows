# Changelog

## wechat-channels/v0.1.1 - 2026-12-27

### Security

- 登录截图改用安全临时文件创建，避免共享临时目录中的可预测路径。

### Fixed

- 生成并提交 `go.sum`，CI 可以在独立 checkout 中构建和测试。

## wechat-channels/v0.1.0 - 2026-12-21

### Added

- 微信视频号助手发布 Workflow：二维码登录、持久 Profile、Shadow DOM 操作、视频/封面上传、标题/话题填写和发布确认。
