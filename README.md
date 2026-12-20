# liongo-workflows

平台 Workflow 示例，独立于框架和官方模块。

```text
wechat-channels/   视频号助手发布 Workflow（真实平台范例）
```

## 当前示例

- [wechat-channels](wechat-channels/README.md)：`wechat-channels.publish`，二维码登录、持久 Profile、Shadow DOM、视频/封面上传、标题/话题输入、发布。

## 约定

```text
每个平台目录独立 go.mod、独立 tag
Workflow 只依赖 browser/workflow SPI 和 browser 运行时
不把平台流程放进框架 core
凭据、真实 Profile、二维码与验证码不进入仓库
真实发布必须取得账号所有者授权
```

本地开发可通过 `C:\eco-workspace\go.work` 联调本地模块；CI 使用发布后的模块版本。
