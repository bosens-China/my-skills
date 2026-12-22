---
name: git-step-commit
description: Analyze uncommitted Git changes, organize them into minimal atomic commits, optionally sync and push branches, and follow up on Release PR merging after push. Supports global and per-project preferences via native git config (direct commit by default, manual/ask before merging Release PRs by default). Use when asked to commit changes, review a commit plan, commit and push, configure commit or Release PR merge preferences, or close supplied GitHub issues via commits (提交代码、分组原子提交、审查提交计划、提交并推送、自动合并发版 PR、设置提交或合并偏好).
---

# Git Step Commit

用尽量少的步骤把当前未提交更改整理成清晰、独立可回滚的原子提交，节省上下文；仅在用户要求时推送。

## 偏好与配置（纯 Git 原生）

优先级：`本轮明确要求 > 项目配置 (--local) > 全局配置 (--global) > 内置默认`。

配置键：

- `git-step-commit.mode`：`direct`（默认，直接按分组提交）或 `review`（先输出分组计划，确认后再提）
- `git-step-commit.language`：`auto`（默认）或合法 BCP 47 语言标识（如 `zh-CN`、`en`）
- `git-step-commit.releasePrMerge`：`ask`（默认，按项目独立生效：当前项目 `--local` 尚未配置时，首次触发或更新 Release PR 不自动合并，先询问用户，用户选择后默认记入当前项目 `--local` 供后续对话沿用；若已显式把 `--local` 设为 `ask`，则每次仅执行本次、不覆写配置）、`auto`（当前项目推送触发或更新 Release PR 后自动跟进检查并合并）或 `manual`（当前项目不自动合并、不重复追问，仅附带 Release PR 链接）

管理偏好：用户要求查看、设置或删除持久偏好时，只操作 `git config --local`（当前项目）或 `git config --global`（全局），不检查或提交工作树；写入用 `--replace-all`，删除用 `--unset-all` 或 `--remove-section`，完成后读回确认。配置值非法时停止并指出问题与来源。对于 `releasePrMerge`，策略默认按项目独立保存（写入当前仓库 `--local`），不跨项目自动套用；仅当用户明确要求设成全局默认时才写入 `--global`（且任意项目的 `--local` 始终优先于 `--global`）。

## 极简提交流程

1. **一次盘点**：用一条只读命令合并检查 `git status --short`、`git diff --stat`、最近提交与作者历史、分支/upstream 状态，以及 local/global 的 `git-step-commit.*` 配置。没有更改直接说明。只对从文件名看不出意图的改动按需看详细 diff，避免多轮重复读仓库。
2. **原子分组与模式分流**：按单一意图把文件分成尽量少但清晰、可独立回滚的批次，不混入无关修改。
   - 提交消息语言为 `auto` 时（默认使用简洁 Conventional Commit）：
     1. **查看历史记录**（优先看当前作者最近提交，其次看仓库历史，忽略合并与机器人自动提交）：若历史语言单一明确，直接沿用该语言。
     2. **结合对话语言判定**：无历史时直接使用当前对话语言；若历史为多语言混合，历史中包含当前对话语言则使用当前对话语言（如中英混合且对话为中文则用中文，日英混合且对话为日语则用日语），否则回退为英文。
   - **版本发版前缀对齐与大版本提醒**：若仓库启用了按提交前缀自动发版（如存在 `release-please-config.json`、`.releaserc*` 或相关 CI workflow），严格按对外影响选用前缀（`fix:` 补丁、`feat:` 次版本、`type!:` 或正文 `BREAKING CHANGE:` 主/大版本；`docs:` / `chore:` / `refactor:` / `test:` / `ci:` 默认不触发发版；若项目处于 `0.x` 阶段，以仓库 `release-please-config.json` 中的 `bump-minor-pre-major` / `bump-patch-for-minor-pre-major` 等实际配置为准）。
     - 检测到**疑似破坏性/不兼容变更**（如删除或改名公开导出/CLI 参数/配置键、破坏性契约变更、提高最低运行版本），或用户预期发版但改动容易因普通前缀（如 `docs:` / `refactor:` / `chore:`）漏触发发版时，**即使在 `direct` 模式下也应先暂停并明确提醒用户确认所需版本级别与前缀**（是否升级大版本并加 `!` / `BREAKING CHANGE:`，或选用 `feat:` / `fix:`），避免静默漏发版或升错版本。
   - 有效模式为 `review`，或用户只询问建议/审查时：输出精简计划（注明有效模式与来源，列每组消息、文件和一句话目的；启用自动发版时顺带注明预计版本级别）并等待确认，不直接提交。
   - 有效模式为 `direct`：无上述大版本/发版边界风险时跳过确认，直接进入验证与提交。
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

- **跟进并按偏好合并 Release PR（推送后按需检查）**：推送到 GitHub 等托管仓库且仓库配置了 Release PR 发版流程（如 `.github/workflows/` 含 `release-please`），并具备可用工具（如已登录的 `gh` CLI）时，检查本次推送是否触发新建或更新了对应的 **Release PR**（如 `release-please--*` 分支）：
  - **严格限定范围**：仅针对**本次提交触发或更新的发版用 Release PR**，绝不自动合并普通功能、修复或重构 PR。
  - **按项目偏好分流**（优先级：`本轮明确要求 > 当前项目 --local > --global > 默认 ask`）：
    - `ask`（当前项目首次运行 / 未配置时的内置默认，或已显式将 `--local` 设为 `ask`）：**默认不自动合并**；附带 Release PR 链接，询问用户是否需要帮忙合并以完成版本更新。
      - 若当前项目 `--local` **尚未配置** `releasePrMerge`：告知用户选择后将记住为**当前项目**的默认策略（互不影响其他项目）；同意帮忙合并则写入 `--local` 为 `auto` 并执行合并，选择自行合并则写入 `--local` 为 `manual`，仅在用户明确表示“仅限本次”时不写入配置。
      - 若当前项目 `--local` **已显式配置**为 `ask`：尊重每次确认的设置，回复后默认仅执行本次、不静默覆写 `--local`（除非用户明确要求改存为 `auto` 或 `manual`）。
    - `manual`：不合并、不重复追问，仅在回报中附带 Release PR 链接。
    - `auto`（当前项目已设为自动合并，或用户本轮同意帮忙合并）：执行安全合并：
      1. 确认目标 Release PR 已同步包含本次推送的最新提交（刚推送后按需短暂等待 `release-please` workflow 完成）；
      2. 检查该 PR 上是否存在处于 `action_required`（待维护者审批）的 workflow run（典型场景：`release-please` 使用默认 `GITHUB_TOKEN` 触发 `pull_request` 审批门禁）；若有，合并前先通过 `gh api -X POST repos/{owner}/{repo}/actions/runs/{run_id}/approve` 批准运行，避免直接合并导致 CI 过期留下红叉；
      3. 等待刚批准的 workflow run 以及当前 PR 关联的所有排队/运行中检查全部完成且通过（不仅限于分支保护的必需检查），并确认无合并冲突后，按仓库合并策略执行合并（如 `gh pr merge <num> --rebase`）；
      4. 若检查失败、存在冲突、缺少权限或工具不可用，立即停止合并并如实汇报，绝不强行绕过检查。
  - 仓库未配置 Release PR 流程、工具不可用或本次推送未触发/更新 Release PR 时静默跳过，不影响推送成功。

## 结果回报

仅按实际命令结果回报：列出每条提交的短 hash、提交信息、验证情况（或跳过原因）与剩余未提交更改；若仓库启用了基于提交前缀的自动发版，简明标注本次提交预计触发的版本级别（`Major` / `Minor` / `Patch` / `不触发发版`）；若已推送，说明远程、分支和同步结果，附上脱敏后的远程仓库可点击网页链接（如将 `git@github.com:owner/repo.git` 或 `https://github.com/owner/repo.git` 转为 `https://github.com/owner/repo`，推送非默认分支时可附带分支或对比链接；绝不打印 URL 中的用户名或 Token），若同步更新了仓库描述、主页 URL、关键词、合并策略，或跟进/合并了 Release PR（含是否已保存合并偏好）也一并简短列出。
