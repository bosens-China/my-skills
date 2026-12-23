---
name: publish-npm-packages
description: Configure, audit, or migrate npm package publishing to current secure practices (OIDC Trusted Publishing, Staged Publishing, dist-tags, granular tokens) with a CLI-first + browser web-auth workflow. Use when publishing or preparing an npm package, binding Trusted Publishers via `npm trust`, creating a GitHub Actions/GitLab/CircleCI release workflow, adopting OIDC, replacing npm tokens, publishing organization-scoped public or private packages, or releasing multiple packages from a monorepo/npm workspaces repository (发布 npm 包、通过 CLI + 浏览器授权配置 npm OIDC / Trusted Publishing / Staged Publishing、组织包或 monorepo 发包).
---

# Publish npm Packages

## 核心执行原则

- **远端写操作先确认**：只有用户明确要求实际发布或变更远端状态时，才执行 `npm publish`、`npm stage publish`、`npm dist-tag add/rm`、`npm access` 或 `npm trust` 创建/撤销。实际执行前，先展示包名、版本、registry、访问级别和具体命令。
- **尽量全部走 CLI + 浏览器授权（少让用户手动翻网页后台）**：
  - 登录（`npm login`）、新包首发（`npm publish`）、绑定/查看/撤销 Trusted Publisher（`npm trust`）、包访问与 2FA 策略（`npm access`）、Staged 审批（`npm stage approve/reject`）、清理旧 Token（`npm token`）及触发 CI 验证（如 `gh workflow run`），**一律优先由 Agent 通过 CLI 直接发起**，不要默认把表单丢给用户去 npmjs.com 手填。
  - 执行前先用 `npm whoami` 复用已有登录态；遇到需要登录或 2FA 现身验证时，使用默认 Web 认证（`--auth-type=web`），把 CLI 输出的 **npmjs.com 浏览器授权链接**展示给用户（或自动打开浏览器），用户在浏览器点一下确认/Passkey 后 CLI 自动继续完成。
  - 仅在当前 `npm` CLI 版本确无对应开关时（如开启 `Allow npm dist-tag`、CLI 单连接限制下新增第 2~10 条连接，或勾选网页端专属的 `disallow tokens` 细分项），才引导用户去对应包的精确网页设置页点选该单项。
- **48 小时首次 CI 发布激活提示**：新建的 Trusted Publisher 必须在 **48 小时（2 天）内通过绑定的 CI Workflow 成功跑通一次 OIDC 发布（`npm publish` 或 `npm stage publish`）** 才算完成绑定激活（本地手动 `npm publish` 或 `--dry-run` 不算；**让该 CI 发布流程再次触发并成功发版一次即算激活**）。完成 `npm trust` 后必须明确提示用户：可直接通过推送发版提交/合并 Release PR/推新 Tag/`gh workflow run` 触发一次 CI 发布完成永久激活，否则 48 小时超时过期后需撤销重建。
- **密钥零接触**：绝不读取、打印、记录或提交真实 token；不要把真实 token 写入 `.npmrc`、workflow 或仓库文件。

## 标准工作流

1. 检查项目结构（单包/monorepo、包管理器、`package.json`、现有 CI 与发布脚本）及本地 `node`/`npm` 版本与 `npm whoami` 状态。
2. 核对当前 npm 官方发布政策与版本门槛，按任务读取下方对应章节。
3. 修改本地配置并运行 `npm pack --dry-run` 等本地检查（不要把 dry run 当作真实 OIDC 认证通过）。
4. 若用户授权完成远端配置或首发，直接通过 CLI 发起操作并配合用户在浏览器点击授权；若暂未触发 CI 首次 OIDC 发布，明确提示 **48 小时内由 CI 触发一次发布流程即可完成绑定激活**。

## 按需读取章节

不要一次加载无关内容：

- [政策、版本、token 与执行边界](references/policy-and-prerequisites.md)：开始任何发布工作前读取。
- [npm CLI 优先配置与 CI 字段映射](references/npm-configuration.md)：执行 `npm trust`、配置 `package.json`/`.npmrc`/CI 或核对网页兜底字段时读取。
- [推荐最小示例](references/minimal-example.md)：建立单包 CLI 首发 + `npm trust` + GitHub Actions OIDC 闭环时读取。
- [组织公共包与私有包](references/organization-packages.md)：处理 npm organization、scope、visibility、Teams 或私有依赖时读取。
- [Monorepo 多包发布](references/monorepo.md)：处理 workspaces、批量 `npm trust` 或独立版本发布时读取。
- [发布前验证与排错](references/verification.md)：完成配置后或发布失败时读取。
