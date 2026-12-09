# 仓库维护约定

这个仓库是所有技能的唯一来源，采用 AgentWeave 标准跨平台插件布局。日常只维护 `agentweave/` 和 `agentweave.config.ts`，不要直接修改构建生成的 `dist/` 目录。

## 我们怎样支持不同平台

- `agentweave/plugin.json` 维护中立标准插件元信息。
- `agentweave/skills/` 保存尽量通用的 Agent Skills；Codex 专属展示信息放在对应技能目录的 `agents/openai.yaml` 中（构建到非 Codex 平台时自动排除）。
- `agentweave/.codex/plugin.json` 仅补充 Codex 专属的 `interface` 增强字段，构建时自动深度合并。
- `agentweave.config.ts` 配置构建输出到 `dist/`，统一通过 `dist/agentweave-build.json` 供 `@agentweave/install` 消费安装。
- `dist/` 是构建产物目录，不要手工修改。

## 本地构建与预览

```sh
npm run plugins:build
npm run plugins:check
```

生成后的目录结构如下：

```text
dist/
├── agentweave-build.json
├── codex/yliu-skills/
├── claude/yliu-skills/
├── cursor/yliu-skills/
└── antigravity/yliu-skills/
```

## 发布方式

Pull Request 会构建并校验插件。代码进入 `main` 后，GitHub Actions 使用当前仓库自带的 `GITHUB_TOKEN` 重新构建并提交产物，不需要额外的仓库变量或 token。
