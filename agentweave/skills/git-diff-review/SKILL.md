---
name: git-diff-review
description: Delegate a focused, read-only subagent review of uncommitted Git changes (staged, unstaged, and untracked files) right before committing or when explicitly requested. Checks logic bugs, edge cases, security/secret leaks, unintended files, regressions, and leftover debug code, then reports prioritized findings without modifying files. Do NOT trigger automatically after routine code edits or finishing implementation, and skip when the changes were already reviewed with no code changes since, or when there are no actual code changes (docs/comments/trivial config only); only use as a pre-commit gate when the user asks to commit changes with unreviewed code changes, or when explicitly asked to review uncommitted Git changes with a subagent (提交前审查、审查未提交代码、派子智能体检查改动、检查未提交的 git 变更).
---

# Git Diff Review

准备提交代码前（或用户明确要求审查未提交改动时），通过独立的只读子智能体（Subagent）审查当前仓库的未提交 Git 改动，只做高价值问题汇报，不擅自改写代码。

## 核心原则

1. **仅在提交前或显式请求时触发**：只在用户要求提交代码（作为提交前检查）或明确要求审查未提交改动时调用；不要在日常改完代码、修完问题或开发阶段结束时自动触发。
2. **已审查或无实际代码改动时跳过**：若本轮对话中已对当前改动完成审查且之后没有新的代码改动，或待提交内容没有实际代码改动（纯文档、注释、极小配置调整，或只是整理提交），直接进入提交，不重复审查；用户明确要求再次审查时除外。审查后又有新的代码改动，只需复审增量部分。
3. **优先派只读 Subagent 审查**：将审查任务委派给独立的只读子智能体（具备读文件与查看 diff 能力、不修改工作区），避免编码主上下文的惯性盲区。若当前运行环境不提供 Subagent 工具，则显式切换为独立审查视角执行同等检查并说明。
4. **只审查、不擅自修改**：审查阶段只输出问题与修复建议；除非用户明确要求，不在审查流程中直接改写源码或执行提交。
5. **不只看 diff，看关联上下文**：对关键改动必须读取周围实现、调用方或配置，确认没有破坏既有契约。
6. **少而准，不吹毛求疵**：只报真实缺陷、明确风险或遗漏项，不纠结纯主观风格偏好。

## 审查流程

1. **确认变更范围**：先用只读命令获取 `git status --short`、`git diff --stat` 与 `git diff --cached --stat`。若工作区无任何未提交改动，直接说明并结束。
2. **委派 Subagent 执行检查**：向只读 Subagent 传入仓库路径、变更文件摘要及本次任务目标（若有），要求其重点核查以下 5 类问题：
   - **逻辑与边界缺陷**：空值/异常分支、状态不一致、并发竞态、错误吞掉未透出。
   - **安全与敏感信息**：疑似密钥/Token、硬编码凭据、路径穿越、权限绕过，或误加入的 `.env`/缓存/临时构建产物。
   - **回归与契约破坏**：接口签名、配置项、路由、构建脚本或既有行为被意外破坏，却缺少对应更新或测试。
   - **调试与残留代码**：遗忘的 `console.log`、临时注释、无效开关、未清理的死代码或无关改动混入。
   - **同步遗漏**：核心行为或对外配置变更后，必要的测试、类型或关键文档未同步更新。
3. **汇总分级汇报**：整合 Subagent 的审查结果后按以下格式汇报给用户：
   - **结论**：直接给出 `可提交`、`建议先修再提` 或 `存在阻塞问题`。
   - **问题清单**（按 `严重 / 中等 / 提示` 排序）：每条仅包含 `文件路径 + 行号`、`具体问题与触发场景`、`最小修复建议`。
   - **无问题时**：直接说明已检查的范围与未发现阻塞问题，不硬凑建议。
   - **提交流程衔接**：若本次审查由用户要求提交代码触发，结论为 `可提交` 时直接继续后续提交流程；若为 `建议先修再提` 或 `存在阻塞问题`，暂停提交并等待修复或用户确认。
