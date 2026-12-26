# my-skills

这个是我目前工作沉淀的相关 skills，希望也能对你有所启迪。

## 技能列表

| 技能                                                                                                      | 作用                                                                                       |
| --------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| [apply-yliu-product-development-practices](./agentweave/skills/apply-yliu-product-development-practices/) | 应用 Yliu 的产品开发方法论，覆盖项目、架构、实现、数据、界面、测试和运行。                 |
| [chinese-article-writing](./agentweave/skills/chinese-article-writing/)                                   | 规范中文技术文章、博客、技术分享、文档与长文案的结构、语气、术语、标点与排版，支持提交前智能检查。 |
| [dogecloud-oss](./agentweave/skills/dogecloud-oss/)                                                       | 编写多吉云 OSS 上传管理、图床及融合 CDN 刷新/鉴权/证书接入代码。                           |
| [file-line-audit](./agentweave/skills/file-line-audit/)                                                   | 提交前自查待提交源码、按需扫描全仓超长文件或配置 CI 行数卡点。                             |
| [git-diff-review](./agentweave/skills/git-diff-review/)                                                   | 提交前或按需按风险派单个或多个并行只读子智能体审查未提交改动，分级排查硬伤与回归风险。     |
| [git-step-commit](./agentweave/skills/git-step-commit/)                                                   | 分析未提交更改并按意图分组原子提交，默认直提省上下文，支持全局/项目偏好与按需审查。        |
| [manage-prd-docs](./agentweave/skills/manage-prd-docs/)                                                   | 按规模智能启用，克制追问去歧义，按现行/计划/进行中三层管理需求与 AI 交接进度。             |
| [modernize-ecmascript](https://github.com/bosens-China/tc39-atlas/tree/main/.agents/skills/modernize-ecmascript) | 结合真实解析器、转换器与输出目标，安全采用现代 ECMAScript 语法并查询 TC39 提案（构建期聚合自 `tc39-atlas`）。 |
| [publish-npm-packages](./agentweave/skills/publish-npm-packages/)                                         | 优先通过 CLI + 浏览器授权配置符合当前 npm OIDC 政策的单包、组织包与 monorepo 安全发布流程。 |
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

## 在 CI 中单独使用 file-line-audit

从 [Releases](https://github.com/bosens-China/my-skills/releases) 选择固定版本，直接下载对应平台的独立附件（例如 Linux x64 使用 `line-audit-linux-amd64`），核对 SHA-256 后再执行。无需解压插件归档。构建脚本关闭 Go 的 VCS 元信息嵌入，避免无关技能提交改变二进制摘要。

## 协议

[MIT](./LICENSE)
