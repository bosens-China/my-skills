---
name: git-step-commit
description: Analyze uncommitted Git changes, organize them into minimal atomic commits, optionally sync and push branches, and follow up on Release PR merging after push. Supports global and per-project preferences via native git config (direct commit by default, manual/ask before merging Release PRs by default). Use when asked to commit changes, review a commit plan, commit and push, configure commit or Release PR merge preferences, or close supplied GitHub issues via commits (提交代码、分组原子提交、审查提交计划、提交并推送、自动合并发版 PR、设置提交或合并偏好).
---

# Git Step Commit

用尽量少的步骤把未提交更改整理为清晰、独立可回滚的原子提交；仅在用户要求时推送。

## 偏好与配置（Git 原生）

优先级：`本轮明确要求 > 项目配置 (--local) > 全局配置 (--global) > 内置默认`。

- `git-step-commit.mode`：`direct`（默认，直接按分组提交）或 `review`（先输出分组计划，确认后再提）。
- `git-step-commit.language`：`auto`（默认，优先沿用当前作者/仓库最近提交语言，多语混合时匹配对话语言否则英文）或合法 BCP 47 标识（如 `zh-CN`、`en`）。
- `git-step-commit.releasePrMerge`（默认按项目独立写入 `--local`，仅用户明确要求全局时写 `--global`）：
  - `ask`（默认）：当前项目未配 `--local` 时首次触发/更新 Release PR 先询问用户，并按选择存入当前项目 `--local`（`auto` 或 `manual`，“仅限本次”除外）；若已显式设 `--local` 为 `ask`，每次仅执行本次不覆写。
  - `auto`：推送触发或更新 Release PR 后自动跟进检查并合并。
  - `manual`：不自动合并、不重复追问，仅附 Release PR 链接。

管理偏好时只读写 `git config --local` / `--global`（`--replace-all` / `--unset-all` 并读回确认），不触碰工作树。

## 提交流程

1. **一次盘点**：合并读取 `git status --short`、`git diff --stat`、最近提交风格、分支/upstream 与 `git-step-commit.*` 配置；仅对意图不明确的文件按需看详细 diff。
2. **原子分组与发版前缀对齐**：按单一意图分成尽量少的独立批次（默认简洁 Conventional Commit）。
   - 若仓库启用了提交前缀自动发版（如 `release-please`、`.releaserc*` 或相关 CI），严格按对外影响选前缀（`fix:` Patch、`feat:` Minor、`type!:` 或正文 `BREAKING CHANGE:` Major，`0.x` 以仓库实际配置为准；`docs:` / `chore:` / `refactor:` / `test:` / `ci:` 默认不发版）。
   - 检测到**疑似破坏性变更**，或用户预期发版但普通前缀易漏触发发版时，**即使在 `direct` 模式下也先暂停提醒用户确认版本级别与前缀**。
   - `review` 模式下先输出每组消息、文件、一句话目的（及预计版本级别）等待确认；`direct` 模式无发版边界风险时直接继续。
3. **复用或轻量验证**：纯文档/轻量配置跳过测试；本轮已有通过的验证结果直接复用；尚未验证的代码改动尽量补跑一次匹配的轻量检查，失败即停。
4. **原子提交**：阻止疑似凭据、本地缓存与意外构建物入库；默认不加 AI 署名或 `Co-authored-by`；仅在用户明确提供编号时加 `Closes #123`；未经明确要求不使用 `amend`、`force push`、`reset --hard` 或 `clean`。

## 按需同步、推送与后续自动化

- **安全推送**：仅在用户明确要求时推送（远端已有同名分支先 `git pull --rebase` 再 `git push`，无远端分支用 `git push -u`；冲突或被拒保留现场立即停止，绝不强推）。仅要求推送时不自动提交或 stash 未提交改动。
- **同步 GitHub 仓库元信息与合并策略**（具备已登录 `gh` CLI 时顺手检查，不可用时静默跳过）：
  - 若仓库 `description`、`homepage`、`topics` 为空或与 `README.md` / `package.json` / `plugin.json` 明显不符，顺手补全或更新（无明确主页不硬填 URL）。
  - 个人仓库或新仓库默认设为仅开启 **Rebase 变基合并**（`gh repo edit --enable-rebase-merge --enable-merge-commit=false --enable-squash-merge=false`）；多人协作旧仓只提醒不擅改。
- **跟进并按偏好合并 Release PR**（仓库含 `release-please` 且具备 `gh` CLI 时检查，仅针对**本次推送触发或更新的 Release PR**，绝不碰普通功能 PR）：
  - 按 `releasePrMerge` 偏好分流（`ask` / `manual` / `auto`）。
  - 执行 `auto`（或用户同意帮忙合并）时：① 确认 Release PR 已包含本次最新提交；② 若存在 `action_required` 的 workflow run，先调 `gh api -X POST repos/{owner}/{repo}/actions/runs/{run_id}/approve` 批准运行，避免合并后过期留红叉；③ 等待关联排队/运行中检查全部跑绿且无冲突后按仓库策略合并（如 `gh pr merge <num> --rebase`），异常即停并如实汇报。

## 结果回报

汇报每条提交的短 hash、提交信息、验证情况、预计触发的版本级别（若启用自动发版）与剩余未提交更改；已推送时附脱敏后的仓库网页链接（绝不暴露用户名/Token），并简短列出顺手完成的仓库元信息更新或 Release PR 跟进结果。
