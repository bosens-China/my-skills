# 项目初始化、环境与发版约定

## 1. 产品前置确认（仅在未知且影响实现时询问一次）

- 新建或大改界面时确认：目标用户（地区/语言）、设备范围（PC / 平板 / H5）、主题范围（是否同时支持 Light / Dark）。
- 首次处理 React 项目且配置未体现时，询问一次是否启用 **React Compiler**，后续沿用。
- 跨平台产品同时适配目标平台实际行为与展示文案（如 macOS 与 Windows 的快捷键绑定及界面快捷键提示保持一致）。

## 2. 本地环境、端口与代码检查

- **固定冷门端口**：Hono、Docker Compose 等需显式配端口的服务，创建时选一个未占用的冷门端口（如 `10107`）写入配置并保持固定（Vite 冲突会自动递增，无需配随机端口）。
- **显式指定 IPv4 监听**：新建 Vite、webpack-dev-server 或 Node HTTP 本地开发服务，单机默认显式设为 `host: '127.0.0.1'`（需局域网/真机/容器/WSL 访问时用 `0.0.0.0` 或 `host: true`），避免 `'localhost'` 在 Windows + Node 17+ 下仅监听 IPv6 `::1` 导致本地或代理无法访问；若调整 Node DNS 优先级强制回 IPv4，使用 `ipv4first`（勿误用 `verbatim`）。
- **检查与格式化分离**：新项目配齐主流格式化、Lint 与类型检查（如 TS: Prettier + ESLint + `tsc --noEmit`；Python: Ruff + Pyright/mypy），旧项目缺失时提醒或授权后补齐。日常 Lint/类型检查不隐式改写文件，保留独立手动格式化命令。

## 3. Git Hook、换行与合并策略

- **新项目标配跨平台 pre-commit hook**：由仓库纳管并在安装/初始化时自动启用；只格式化本次暂存的适用文件并保留部分暂存状态。hook、格式化与 Lint 统一忽略 `.agents/`、`CHANGELOG.md`、lockfile、构建与代码生成物。
- **新项目维护 `.gitattributes`**：按仓库实际文件将源码设为 `text eol=lf`（不堆砌不存在的技术栈），必需 CRLF 的 Windows 脚本单独设 `eol=crlf`，图片/字体等二进制标 `-text`。
- **GitHub 合并策略**：新建或个人 GitHub 仓库默认仅开启 **Rebase 变基合并**（关闭 Merge commit 与 Squash merge）；多人协作旧仓只提醒不擅改。

## 4. 版本管理与 `release-please` 发版避坑

- **适用范围**：有版本号的产品、插件、npm 包、CLI 或 GitHub Release 产物默认接入 `googleapis/release-please-action`（无版本概念的内部服务不强加；已稳定使用 Changesets / `semantic-release` 的旧项目继续沿用）。
- **提交前缀与目录粒度**：
  - `fix:`（及按配置纳入的 `perf:`）→ Patch；`feat:` → Minor；`type!:` 或正文 `BREAKING CHANGE:` → Major（注意 `0.x` 下 `bump-minor-pre-major` 等配置影响）；`docs:` / `chore:` / `refactor:` / `test:` / `ci:` 默认不发版。
  - **规则/Skill/模板即产物的仓库**修改生效能力时用 `feat:` / `fix:` 而非 `docs:`，避免漏发版。
  - 单包仓库配根目录 `"."`；Monorepo 在 `release-please-config.json` 与 `.release-please-manifest.json` 按子包声明，只为有实质改动的包升版。
- **同 Workflow 串联下游发布**：合并 Release PR 后，npm OIDC 发包、构建归档上传 Release 等下游 job 放在**同一 workflow** 内，通过 `release-please` 的 `release_created` / `tag_name` outputs 条件触发，避免默认 `GITHUB_TOKEN` 无法触发二次 workflow。
- **杜绝 `github-actions[bot]` Release PR 产生 `Action required` 过期红叉**（禁止留下“默认 `GITHUB_TOKEN` + 裸 `on: pull_request`”半成品组合）：
  - **零额外 Secret（个人/直推主分支仓库）**：默认 `ci.yml` 仅在 `push`（如 `main`）触发，不加裸 `on: pull_request`。
  - **确需 `on: pull_request` CI**：为 `release-please` 配最小权限（`contents: write`、`pull-requests: write`）的 GitHub App Token 或 Fine-grained PAT；若暂未配专属 Token，合并 Release PR 前须先批准并等待 `action_required` run 跑绿（网页点 Approve 或 `gh api -X POST repos/{owner}/{repo}/actions/runs/{run_id}/approve`）。

## 5. `README.md` 极简规范

- **顶部视觉**：支持生图时优先生成简洁克制的顶部 Hero Banner 海报（不支持时不编造占位图）。
- **骨架**：一句话定位与痛点 → 核心能力/适用场景（精简表格或图示）→ 按需保留**成品快速上手**（`npm`/`npx`/Docker/二进制/Skill 接入；**去掉**如何本地 clone 与启动开发服务的说明，内部或纯本地项目直接省略）→ 协议链接（仓库有 `LICENSE` 或已明确协议时仅留 `[MIT](./LICENSE)` 等简洁链接，**不出现作者名**；无协议直接省略）。
- **不放多余内容**：不写工程目录树，不放 `docs/PRD.md` 或接口/类型声明链接，不手写易随代码变动而过时的精确计数。
