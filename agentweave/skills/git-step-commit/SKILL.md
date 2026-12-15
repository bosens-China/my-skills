---
name: git-step-commit
description: Analyze uncommitted Git changes, organize them into minimal atomic commits, and optionally sync and push branches. Supports global and per-project preferences via native git config (direct commit by default, or review before committing). Use when asked to commit changes, review a commit plan, commit and push, configure commit mode or language, or close supplied GitHub issues via commits (提交代码、分组原子提交、审查提交计划、提交并推送、设置提交偏好或语言).
---

# Git Step Commit

用尽量少的步骤把当前未提交更改整理成清晰、独立可回滚的原子提交，节省上下文；仅在用户要求时推送。

## 偏好与配置（纯 Git 原生）

优先级：`本轮明确要求 > 项目配置 (--local) > 全局配置 (--global) > 内置默认`。

配置键：

- `git-step-commit.mode`：`direct`（默认，直接按分组提交）或 `review`（先输出分组计划，确认后再提）
- `git-step-commit.language`：`auto`（默认）或合法 BCP 47 语言标识（如 `zh-CN`、`en`）

管理偏好：用户要求查看、设置或删除持久偏好时，只操作 `git config --local`（当前项目）或 `git config --global`（全局），不检查或提交工作树；写入用 `--replace-all`，删除用 `--unset-all` 或 `--remove-section`，完成后读回确认。配置值非法时停止并指出问题与来源。

## 极简提交流程

1. **一次盘点**：用一条只读命令合并检查 `git status --short`、`git diff --stat`、最近提交与作者历史、分支/upstream 状态，以及 local/global 的 `git-step-commit.*` 配置。没有更改直接说明。只对从文件名看不出意图的改动按需看详细 diff，避免多轮重复读仓库。
2. **原子分组与模式分流**：按单一意图把文件分成尽量少但清晰、可独立回滚的批次，不混入无关修改。
   - 提交消息语言为 `auto` 时：优先沿用当前作者最近历史；其次沿用仓库主要历史；无依据时用当前对话语言的简洁 Conventional Commit。
   - 有效模式为 `review`，或用户只询问建议/审查时：输出精简计划（注明有效模式与来源，列每组消息、文件和一句话目的）并等待确认，不直接提交。
   - 有效模式为 `direct`：跳过确认，直接进入验证与提交。
3. **智能验证（非强制）**：
   - 纯文档、注释或轻量配置微调：跳过测试。
   - 代码改动且本轮已有通过的验证结果：直接复用，不重复运行。
   - 代码改动且本轮尚未验证：尽量补跑一次与改动匹配的轻量检查（如相关单测、lint 或构建）；若项目无合适测试或运行过重，可跳过并在结果中注明原因。若已运行且失败，立即停止提交。
4. **链式原子提交**：
   - 每个文件整体属于同一批次时，用一条以 `&&` 连接的命令链依次完成各批次的 `git add -- <files> && git commit -m "..."`。
   - 需要拆分同一文件或保留已有暂存内容时，再逐批处理；使用 `git add -p` 后，`git commit` 不得再带 pathspec 或 `--only`。

## 安全底线

- 阻止疑似凭据、私钥、本地缓存、编辑器垃圾和意外构建产物进入提交。
- 默认不添加 AI 署名或 `Co-authored-by`。
- 仅在用户明确提供 Issue 编号时才在相关提交 body 添加 `Closes #123`；不要从 diff 或分支名猜测，也不要声称本地提交已关闭远端 Issue。
- 遇到疑似凭据、归属不明、验证失败、冲突或异常 hook 立即停止说明。未经明确要求，不使用 `amend`、`force push`、`reset --hard`、`clean` 或交互式 rebase。

## 按需同步与推送

- 仅用户明确要求推送时才推送当前分支。目标优先使用用户指定值，其次 upstream；无 upstream 且 `origin/<当前分支>` 唯一明确时使用它，否则询问。
- 仅要求推送时，不得自动暂存、提交或 stash 未提交更改；若阻碍安全同步则停止说明。
- 远端已有同名分支时先 `git pull --rebase` 再 `git push`；尚无远端分支时用 `git push -u`。一次重试仍被拒绝即停止，绝不默认强推。
- rebase 冲突时保留现场立即停止，交给用户决定；绝不用 `abort`、`reset --hard` 或 `checkout` 绕过冲突。
- **同步远程仓库元信息与合并策略（推送后按需检查）**：推送到 GitHub 等托管仓库且具备可用工具（如已登录的 `gh` CLI 或等效工具）时：
  - 检查仓库的 **描述（description）、主页 URL（homepage）与关键词（topics）**；若为空或与项目最新定位/配置明显不符（参考 `README.md`、`package.json`、`plugin.json` 等），顺手补全或修订；没有明确对外主页时不要硬填 URL。
  - 检查 GitHub 仓库的 **PR 合并策略**：对个人仓库或新仓库，默认调整为仅保留 **Rebase 变基合并**（`gh repo edit --enable-rebase-merge --enable-merge-commit=false --enable-squash-merge=false`）；若为多人协作的已有仓库，只提醒不擅自关闭其他合并方式。
  - 工具不可用、未登录或无写权限时静默跳过，不影响推送成功。

## 结果回报

仅按实际命令结果回报：列出每条提交的短 hash、提交信息、验证情况（或跳过原因）与剩余未提交更改；若已推送，说明远程、分支和同步结果，附上脱敏后的远程仓库可点击网页链接（如将 `git@github.com:owner/repo.git` 或 `https://github.com/owner/repo.git` 转为 `https://github.com/owner/repo`，推送非默认分支时可附带分支或对比链接；绝不打印 URL 中的用户名或 Token），若同步更新了仓库描述、主页 URL、关键词或合并策略也一并简短列出。
