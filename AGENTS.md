# 仓库维护约定

这个仓库是所有技能的唯一来源，采用 AgentWeave 标准跨平台插件布局，并通过 **GitHub Releases** 分发构建归档（`agentweave-dist.tar.gz`）。`dist/`、归档文件以及编译生成的 Go 二进制文件均不提交到 Git 仓库。

## 我们怎样支持不同平台

- `agentweave/plugin.json` 维护中立标准插件元信息。
- `agentweave/skills/` 保存尽量通用的 Agent Skills；Codex 专属展示信息放在对应技能目录的 `agents/openai.yaml` 中（构建到非 Codex 平台时自动排除）。
- `agentweave/.codex/plugin.json` 仅补充 Codex 专属的 `interface` 增强字段，构建时自动深度合并。
- `packages/file-line-audit/` 保存 Go 源码；跨平台二进制在本地构建或 CI/Release 阶段编译到 `agentweave/skills/file-line-audit/scripts/`（已被 `.gitignore` 忽略）。
- `agentweave.config.ts` 配置构建输出到 `dist/`，通过 `agentweave-core build --pack` 生成标准 `agentweave-dist.tar.gz` 供 `@agentweave/install` 消费安装。

## 本地构建与预览

```sh
# 1. 编译 file-line-audit 跨平台二进制（macOS / Linux）
npm run build:file-line-audit:unix
# Windows 请运行：npm run build:file-line-audit

# 2. 构建多平台产物并打成标准 Release 归档（agentweave-dist.tar.gz）
npm run plugins:pack

# 3. 校验归档是否可正常安装到全部平台
npm run plugins:check
```

## 发布方式

- **日常校验（`CI` 工作流）**：Push 到 `main` 或提 PR 时自动运行 Go 检查、单测、全平台二进制编译、插件打包与安装校验，不再向 `main` 回写任何构建产物。
- **发布版本（`Release` 工作流）**：推送 `v*` 标签（如 `git tag v0.3.0 && git push origin v0.3.0`）或在 GitHub Actions 手动触发 `Release` 工作流，自动构建并上传 `agentweave-dist.tar.gz` 到对应的 GitHub Release。
