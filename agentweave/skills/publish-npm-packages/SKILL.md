---
name: publish-npm-packages
description: Configure, audit, or migrate npm package publishing to current secure practices (OIDC Trusted Publishing, Staged Publishing, dist-tags, granular tokens). Use when publishing or preparing an npm package, filling npm Trusted Publisher settings, creating a GitHub Actions/GitLab/CircleCI release workflow, adopting OIDC, replacing npm tokens, publishing organization-scoped public or private packages, or releasing multiple packages from a monorepo/npm workspaces repository (发布 npm 包、配置 npm OIDC / Trusted Publishing / Staged Publishing、组织包或 monorepo 发包).
---

# Publish npm Packages

## 核心执行红线

- 只有用户明确要求实际发布或变更远端状态时，才执行 `npm publish`、`npm stage publish`、`npm dist-tag add/rm`、修改包可见性或创建/撤销 Trusted Publisher。
- 实际发布前，先展示包名、版本、registry、访问级别和将执行的命令。
- 绝不读取、打印、记录或提交真实 token；不要把真实 token 写入 `.npmrc`、workflow 或仓库文件。

## 标准工作流

1. 检查项目结构（单包/monorepo、包管理器、`package.json`、现有 CI 与发布脚本）。
2. 先核对当前 npm 官方发布政策与版本门槛，再按任务读取下方对应章节。
3. 修改本地配置并运行 `npm pack --dry-run` 等本地检查（不要把 dry run 当作真实 OIDC 认证通过）。
4. 汇报本地改动、仍需用户在 npmjs.com 手动完成或授权执行的步骤，以及已知限制。

## 按需读取章节

不要一次加载无关内容：

- [政策、版本、token 与执行边界](references/policy-and-prerequisites.md)：开始任何发布工作前读取。
- [npm 配置项与 CI 字段映射](references/npm-configuration.md)：填写 npmjs.com、`package.json`、`.npmrc`、`npm trust` 或 CI 配置时读取。
- [推荐最小示例](references/minimal-example.md)：为单个包建立最小 GitHub Actions OIDC 发布流程时读取。
- [组织公共包与私有包](references/organization-packages.md)：处理 npm organization、scope、visibility、Teams 或私有依赖时读取。
- [Monorepo 多包发布](references/monorepo.md)：处理 workspaces、批量 Trusted Publisher 或独立版本发布时读取。
- [发布前验证与排错](references/verification.md)：完成配置后或发布失败时读取。
