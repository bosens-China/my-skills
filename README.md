# my-skills

这个是我目前工作沉淀的相关 skills，希望也能对你有所启迪。

## 技能列表

| 技能                                                                                                      | 作用                                                                                       |
| --------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| [apply-yliu-product-development-practices](./agentweave/skills/apply-yliu-product-development-practices/) | 应用 Yliu 的产品开发方法论，覆盖项目、架构、实现、数据、界面、测试和运行。                 |
| [chinese-article-writing](./agentweave/skills/chinese-article-writing/)                                   | 规范中文技术文章、博客、技术分享、文档与界面文案/提示的结构、语气、术语、标点与排版。      |
| [dogecloud-oss](./agentweave/skills/dogecloud-oss/)                                                       | 编写多吉云 OSS 上传管理、图床及融合 CDN 刷新/鉴权/证书接入代码。                           |
| [file-line-audit](./agentweave/skills/file-line-audit/)                                                   | 扫描仓库中的源码文件，找出达到指定行数阈值的超长文件。                                     |
| [git-diff-review](./agentweave/skills/git-diff-review/)                                                   | 提交代码前或按需派只读子智能体审查未提交的 Git 改动，分级汇报 Bug、安全与回归风险。         |
| [git-step-commit](./agentweave/skills/git-step-commit/)                                                   | 分析未提交更改并按意图分组原子提交，默认直提省上下文，支持全局/项目偏好与按需审查。        |
| [manage-prd-docs](./agentweave/skills/manage-prd-docs/)                                                   | 讨论需求时克制追问去歧义，按现行/计划/进行中三层自动分类、维护 AI 交接进度并按语义拆分超长 PRD。 |
| [modernize-ecmascript](https://github.com/bosens-China/tc39-atlas/tree/main/.agents/skills/modernize-ecmascript) | 结合真实解析器、转换器与输出目标，安全采用现代 ECMAScript 语法并查询 TC39 提案（构建期聚合自 `tc39-atlas`）。 |
| [publish-npm-packages](./agentweave/skills/publish-npm-packages/)                                         | 配置符合当前 npm OIDC 政策的单包、组织包与 monorepo 安全发布流程。                         |
| [spug-push](./agentweave/skills/spug-push/)                                                               | 编写 Spug 推送助手接入代码，覆盖短信/邮件验证码、模板告警、多通道直推与状态/历史查询。     |

## 使用方式

本仓库通过 **GitHub Releases** 分发包含跨平台二进制产物的标准归档（`agentweave-dist.tar.gz`），无需本地安装 `git` 或 Go 编译环境。

一键安装到本机已检测到的全部平台（Codex / Claude Code / Cursor / Antigravity / Pi）：

```sh
npx @agentweave/install bosens-China/my-skills --all -y
```

指定单个或多个平台：

```sh
npx @agentweave/install bosens-China/my-skills -t codex,cursor,antigravity -y
```

安装指定的 Release 版本（如 `v0.4.0`）：

```sh
npx @agentweave/install bosens-China/my-skills --release --ref v0.4.0 --all -y
```

## 协议

[MIT](./LICENSE)
