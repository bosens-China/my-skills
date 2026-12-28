---
name: git-step-commit
description: Analyze uncommitted Git changes, organize them into minimal atomic commits, optionally sync and push branches, and follow up on Release PR merging after push. Supports global and per-project preferences via native git config (direct commit by default, manual/ask before merging Release PRs by default). Use ONLY when explicitly asked to commit changes, review a commit plan, commit and push, configure commit or Release PR merge preferences, or close supplied GitHub issues via commits — never run git commit automatically without an explicit user request (提交代码、分组原子提交、审查提交计划、提交并推送、自动合并发版 PR、设置提交或合并偏好).
---

# Git Step Commit

用尽量少的步骤把未提交更改整理为清晰、独立可回滚的原子提交。**仅在用户明确要求提交时才执行 `git commit`（包括本地提交），仅在明确要求推送时才执行 `git push`。**

## 偏好与配置（Git 原生）

优先级：`本轮明确要求 > 项目配置 (--local) > 全局配置 (--global) > 内置默认`。

- `git-step-commit.mode`：`direct`（默认，直接按分组提交）或 `review`（先输出分组计划，确认后再提）。
- `git-step-commit.releasePrMerge`（默认按项目独立写入 `--local`，仅用户明确要求全局时写 `--global`）：
  - `ask`（默认）：当前项目未配 `--local` 时首次触发/更新 Release PR 先询问用户，并按选择存入当前项目 `--local`（`auto` 或 `manual`，“仅限本次”除外）；若已显式设 `--local` 为 `ask`，每次仅执行本次不覆写。
  - `auto`：推送触发或更新 Release PR 后自动跟进检查并合并。
  - `manual`：不自动合并、不重复追问，仅附 Release PR 链接。

管理偏好时只读写 `git config --local` / `--global`（`--replace-all` / `--unset-all` 并读回确认），不触碰工作树。

## 提交流程

1. **一次盘点**：合并读取 `git status --short`、`git diff --stat`、分支/upstream 与 `git-step-commit.*` 配置；仅对意图不明确的文件按需看详细 diff。
2. **原子分组、语言与前缀规范**：按单一意图分成尽量少的独立批次（默认简洁 Conventional Commit）。
   - **提交语言**：不看历史提交语言，**直接使用当前对话语言**描述（仅在用户本轮明确指定其他语言时按指定语言）。
   - **前缀与大版本变更**：按对外影响选前缀（`fix:` 补丁修复、`feat:` 新功能、`perf:` 性能优化；`docs:` / `chore:` / `refactor:` / `test:` / `ci:` 默认不触发发版）。
     - **大版本 / 破坏性变更**（不区分仓库当前版本号，只要涉及不兼容改动——如删除或改名公开导出/API/CLI 参数/配置键、破坏既有契约、提高最低运行版本）：统一在标题加 **`!`**（如 `feat!:`、`feat(core)!:`、`refactor!:`），并在正文空一行写 **`BREAKING CHANGE: <变更内容与迁移说明>`**。
   - **边界暂停确认**：检测到**疑似大版本 / 破坏性变更**，或仓库启用自动发版且普通前缀易漏触发发版时，**即使在 `direct` 模式下也先暂停提醒用户确认前缀**；`review` 模式下先输出每组消息、文件、一句话目的等待确认；`direct` 模式无上述边界风险时直接继续。
3. **复用或轻量验证**：纯文档/轻量配置跳过测试；本轮已有通过的验证结果直接复用；尚未验证的代码改动尽量补跑一次匹配的轻量检查，失败即停。
4. **原子提交**：阻止疑似凭据、本地缓存与意外构建物入库；默认不加 AI 署名或 `Co-authored-by`；仅在用户明确提供编号时加 `Closes #123`；未经明确要求不使用 `amend`、`force push`、`reset --hard` 或 `clean`。

## 按需同步、推送与后续自动化

- **安全推送**：仅在用户明确要求时推送（远端已有同名分支先 `git pull --rebase` 再 `git push`，无远端分支用 `git push -u`；冲突或被拒保留现场立即停止，绝不强推）。仅要求推送时不自动提交或 stash 未提交改动。
- **同步 GitHub 仓库元信息与合并策略**（仅在实际**推送到 GitHub 远端**且本机具备已登录、有管理写权限的 `gh` CLI 时按需检查；仅本地提交、非 GitHub 托管如 GitLab/Gitee/自建 Git、无 remote、`gh` 未装/未登录或无权限时**一律静默跳过**，绝不报错或阻塞推送）：
  - **按需触发**：仅在新仓首次推送，或推送默认分支且本次改动了 `README.md`、`package.json`、`plugin.json` 等项目定位信息时顺手检查（日常纯代码微调或非默认特性分支推送直接跳过）。
  - **个人仓/新仓**：若 `description`、`homepage`、`topics` 为空或与项目最新定位明显不符，顺手补全或更新（无明确对外主页不硬填 URL）；PR 合并策略默认设为仅开启 **Rebase 变基合并**（`gh repo edit --enable-rebase-merge --enable-merge-commit=false --enable-squash-merge=false`）。
  - **多人协作旧仓**：发现描述、主页、关键词或合并策略明显不符时**仅提醒、绝不擅自修改**远端配置。
- **跟进并按偏好合并 Release PR**（仓库含 `release-please` 且具备 `gh` CLI 时检查，仅针对**本次推送触发或更新的 Release PR**，绝不碰普通功能 PR）：
  - 按 `releasePrMerge` 偏好分流（`ask` / `manual` / `auto`）。
  - 执行 `auto`（或用户同意帮忙合并）时：① 确认 Release PR 已包含本次最新提交；② 若存在 `action_required` 的 workflow run，先调 `gh api -X POST repos/{owner}/{repo}/actions/runs/{run_id}/approve` 批准运行，避免合并后过期留红叉；③ **智能自适应静默等待终态**：禁止用 `gh pr checks --watch` 或高频轮询把中间进度刷入上下文；根据 workflow 类型、运行中的 job 复杂度或最近同类成功 run 的历史耗时动态决定检查间隔（通常按预计剩余耗时的 60%~80% 估算，封顶 2~3 分钟）——轻量检查（约 ≤1 分钟）首轮等 **30s**，中长构建/测试（如编译、多平台打包、E2E，约 1~5 分钟）首轮直接等 **1~2 分钟**，超长 CI（>5 分钟）首轮等 **2~3 分钟**；后续若仍在进行中则渐进拉长（如 30s → 60s → 120s，封顶 2~3 分钟），临近预计完成或仅剩收尾步骤时适当缩回 30~60s（支持定时器/异步回调的环境优先用定时器避免阻塞；无定时器时用单条静默后台检查且仅在终态输出 1 行结果）；全部跑绿且无冲突后按仓库策略合并（如 `gh pr merge <num> --rebase`）。
  - **终态监控（成功不管、失败排障）**：合并触发下游 CI/发版 workflow（或 PR 检查本身失败）时，同样按上述**智能自适应间隔**静默关注至终态——**最终成功不刷 CI 日志**，**仅在失败时**拉取失败 job 关键报错（如 `gh run view <id> --log-failed`）定位根因并协助修复（遇冲突/缺权限同样立即停止汇报）。

## 结果回报

汇报每条提交的短 hash、提交信息、验证情况、预计触发的版本级别（若启用自动发版）与剩余未提交更改；已推送时附脱敏后的仓库网页链接（绝不暴露用户名/Token），并简短列出顺手完成的仓库元信息更新或 Release PR 跟进结果。
