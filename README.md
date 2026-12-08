# my-skills

这个是我目前工作沉淀的相关 skills，希望也能对你有所启迪。

## 技能列表

| 技能                                                         | 作用                                                             |
| ------------------------------------------------------------ | ---------------------------------------------------------------- |
| [apply-yliu-product-development-practices](./skills/apply-yliu-product-development-practices/) | 应用 Yliu 的产品开发方法论，覆盖项目、架构、实现、数据、界面、测试和运行。 |
| [chinese-article-writing](./skills/chinese-article-writing/) | 规范中文技术文章、博客和技术分享的结构、语气、术语、标点与排版。 |
| [dogecloud-oss](./skills/dogecloud-oss/)                     | 编写多吉云 OSS 上传管理、图床及融合 CDN 刷新/鉴权/证书接入代码。 |
| [file-line-audit](./skills/file-line-audit/)                 | 扫描仓库中的源码文件，找出达到指定行数阈值的超长文件。           |
| [git-step-commit](./skills/git-step-commit/)                 | 分析未提交更改并按意图分组原子提交，默认直提省上下文，支持全局/项目偏好与按需审查。 |
| [manage-prd-docs](./skills/manage-prd-docs/)                 | 讨论需求时克制追问去歧义，按现行/计划/进行中三层自动分类、维护 AI 交接进度并按语义拆分超长 PRD。 |
| [publish-npm-packages](./skills/publish-npm-packages/)       | 配置符合当前 npm OIDC 政策的单包、组织包与 monorepo 安全发布流程。 |
| [spug-push](./skills/spug-push/)                             | 编写 Spug 推送助手接入代码，覆盖短信/邮件验证码、模板告警、多通道直推与状态/历史查询。 |

## 使用方式

通过 Skills CLI 安装，并按提示选择需要使用的平台：

```sh
npx skills add bosens-China/my-skills
```

也可以作为 Codex marketplace 安装（添加后在 Codex CLI 运行 `/plugins` 或在 ChatGPT 桌面端 Plugins 面板安装 `yliu-skills`）：

```sh
codex plugin marketplace add bosens-China/my-skills
```

Antigravity 可以直接从 GitHub 仓库安装插件：

```sh
agy plugin install https://github.com/bosens-China/my-skills
```

Claude Code 可以从同一仓库安装：

```sh
claude plugin marketplace add bosens-China/my-skills
claude plugin install yliu-skills@yliu-marketplace
```

Cursor 团队可以在 Dashboard 的 Plugins 页面把这个仓库导入 Team Marketplace。

## 协议

[MIT](./LICENSE)
