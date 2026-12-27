# liongo-workflows

Liongo 生态平台 Workflow 示例仓库。完整文档在团队文档中心：

```text
C:\doc-workspace\liongo-workflows
```

远端：

```text
git@github.com:darkerjoe/liongo-browser-workflows.git
```

## 模块

```text
wechat-channels/   微信视频号助手发布 Workflow
```

## 入口文档

```text
C:\doc-workspace\liongo-workflows\README.md
C:\doc-workspace\liongo-workflows\docs\guides\wechat-channels.md
C:\doc-workspace\liongo-workflows\docs\test-guide.md
C:\doc-workspace\liongo-workflows\docs\deployment.md
```

## 约定

```text
每个平台目录独立 go.mod、独立 tag
Workflow 只依赖 browser/workflow SPI 和 browser 运行时
凭据、真实 Profile、二维码与验证码不进入仓库
真实发布必须取得账号所有者授权
```

## 版本

版本变更见 `CHANGELOG.md`；历史通过 Git 和 CHANGELOG 追踪。
