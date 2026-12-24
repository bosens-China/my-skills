# 仓库维护约定

这个仓库是所有技能的唯一来源，采用 AgentWeave 标准跨平台插件布局，并通过 **GitHub Releases** 分发构建归档（`agentweave-dist.tar.gz`）。`dist/`、归档文件以及编译生成的 Go 二进制文件均不提交到 Git 仓库。

> 产品规则与决策基线见 [docs/index.md](./docs/index.md) 与 [docs/PRD.md](./docs/PRD.md)；改动已建档技能的核心行为前按需查阅对应 PRD，改完同步更新。

## 我们怎样支持不同平台

- `agentweave/plugin.json` 维护中立标准插件元信息。
- `agentweave/skills/` 保存尽量通用的 Agent Skills；Codex 专属展示信息放在对应技能目录的 `agents/openai.yaml` 中（构建到非 Codex 平台时自动排除）。
- `agentweave/.codex/plugin.json` 仅补充 Codex 专属的 `interface` 增强字段，构建时自动深度合并。
- `packages/file-line-audit/` 保存 Go 源码；跨平台二进制在本地构建或 CI 阶段编译到 `agentweave/skills/file-line-audit/scripts/`（已被 `.gitignore` 忽略）。
- `agentweave.config.ts` 配置构建输出到 `dist/` 与多仓库聚合 `imports`（如聚合 `bosens-China/tc39-atlas` 中的 `modernize-ecmascript`），通过 `agentweave-core build --pack` 生成标准 `agentweave-dist.tar.gz` 供 `@agentweave/install` 消费安装。
- `agentweave-lock.json` 锁定远程聚合上游的精确提交与摘要，必须提交到 Git 以确保本地与 CI 构建结果可复现；本机跨仓联调可使用已被 `.gitignore` 忽略的 `agentweave.local.ts`。

## 本地构建与预览

```sh
# 1. 编译 file-line-audit 跨平台二进制（macOS / Linux）
npm run build:file-line-audit:unix
# Windows 请运行：npm run build:file-line-audit

# 2. 构建多平台产物并打成标准 Release 归档（agentweave-dist.tar.gz）
npm run plugins:pack

# 3. 校验归档是否可正常安装到全部平台
npm run plugins:check

# 按需：刷新远程聚合上游（如 tc39-atlas）并更新 agentweave-lock.json
npm run plugins:update
```

## 自动发布方式（semantic-release）

- **PR 与 Push 校验**：统一由 `.github/workflows/ci.yml` 的 `verify` 任务运行 Go 检查、单测、全平台二进制编译、插件打包与安装校验，不再向 `main` 回写任何构建产物。
- **全自动打 Tag 与发 Release（免发布 PR）**：代码合入或推送到 `main` 且 `verify` 通过后，自动运行 `semantic-release` 根据上次 `v*` 标签以来的 Conventional Commits 决定是否发版：
  - `fix:` / `perf:` → 自动升补丁版（如 `v0.3.1`）
  - `feat:` → 自动升次版本（如 `v0.4.0`）
  - `feat!:` 或 `BREAKING CHANGE:` → 自动升大版本（如 `v1.0.0`）
  - `docs:` / `chore:` / `ci:` / `refactor:` / `test:` → 不触发新版本
- 触发发版时，自动把计算出的版本号写入构建产物，生成 `agentweave-dist.tar.gz`，创建 `v*` 标签并发布到 GitHub Releases。
