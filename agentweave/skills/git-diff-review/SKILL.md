---
name: git-diff-review
description: Delegate a focused, read-only subagent review of uncommitted Git changes (staged, unstaged, and untracked files) right before committing or when explicitly requested. Checks logic bugs, edge cases, security/secret leaks, unintended files, regressions, and leftover debug code (or rule/contract conflicts in docs-as-product repos). In standalone review mode, reports prioritized findings without modifying files; in pre-commit gate mode, runs an autonomous Reviewer-Fixer loop (up to 2 rounds) for clear fixable issues before proceeding to commit, pausing only on high-risk or ambiguous decisions. Do NOT trigger automatically after routine edits or finishing implementation, and skip when changes were already reviewed with no substantive changes since, or only touch peripheral files outside the repo's core deliverables (提交前审查、审查未提交代码、派子智能体检查改动、检查未提交的 git 变更).
---

# Git Diff Review

准备提交改动前（或用户明确要求审查未提交改动时），通过独立的只读子智能体（Subagent）审查当前仓库的未提交 Git 改动。作为提交前门禁时，支持「只读 Reviewer 审查 → 直接修复明确问题 → 复用同一 Reviewer 增量复审 → 衔接提交」的轻量多角色协同闭环，并透明同步修复摘要。

## 核心原则

1. **仅在提交前或显式请求时触发**：只在用户要求提交改动（作为提交前检查）或明确要求审查未提交改动时调用；不要在日常改完代码、修完问题或开发阶段结束时自动触发。
2. **按仓库性质判断是否跳过**：先判断当前仓库的核心交付物是什么，再决定是否跳过审查：
   - **代码/工程类仓库**（核心交付物为源码、脚本、配置或 CI）：若改动仅涉及外围文档（如 `README.md`、说明文档）、注释或极小非运行配置，不涉及实际代码或构建/发版行为，直接跳过审查进入提交。
   - **文档/规则/Skill/Prompt 本身即核心交付物的仓库**（如 Agent Skills、规则库、规范与知识库仓库）：改动 `SKILL.md`、`references/`、`rules/` 等生效规则或核心文档时，视为核心交付物变更，**必须走完整审查**；仅修外围介绍（如 `README.md` 错别字或纯排版微调）时才可跳过。
   - **已审查去重**：若本轮对话中已对当前改动完成审查且之后没有新的实质改动，直接进入提交，不重复审查（用户明确要求复审时除外）；审查后又有新改动时，只复审增量部分。
3. **优先派只读 Subagent 审查**：将审查任务委派给独立的只读子智能体（具备读文件与查看 diff 能力、不修改工作区），避免编码主上下文的惯性盲区。若当前运行环境不提供 Subagent 工具，则显式切换为独立审查视角执行同等检查并说明。
4. **区分单独审查与提交前门禁**：
   - **用户单独要求审查（未要求提交）**：只输出分级问题与修复建议，不擅自改写文件。
   - **作为提交前门禁（用户要求提交或提交并推送）**：保持 Reviewer Subagent 只读，由修复侧（主 Agent 或独立写权限协作角色）直接修复明确可修的问题，并复用同一 Reviewer Subagent 增量复审，减少来回打断用户；仅在命中安全止损红线时暂停交由用户拍板。
5. **不只看 diff，看关联上下文**：对关键改动必须读取周围实现、调用方或配置，确认没有破坏既有契约。
6. **少而准，不吹毛求疵**：只报真实缺陷、明确风险或遗漏项，不纠结纯主观风格偏好。

## 审查流程

1. **确认变更范围**：先用只读命令获取 `git status --short`、`git diff --stat` 与 `git diff --cached --stat`。若工作区无任何未提交改动，直接说明并结束。
2. **委派 Subagent 执行检查**：向只读 Subagent 传入仓库路径、仓库性质、变更文件摘要及本次任务目标（若有），要求其按仓库性质重点核查以下 5 类问题：
   - **逻辑与边界缺陷（或规则/契约冲突）**：代码中的空值/异常分支、状态不一致、并发竞态、错误吞掉未透出；或 Skill/规则/核心文档中的触发条件冲突、前后自相矛盾、边界漏判。
   - **安全与敏感信息**：疑似密钥/Token、硬编码凭据、路径穿越、权限绕过，或误加入的 `.env`/缓存/临时构建产物。
   - **回归与契约破坏**：接口签名、配置项、路由、构建脚本、发版流程或既有约束被意外破坏，却缺少对应更新或测试。
   - **调试与残留内容**：遗忘的 `console.log`、临时注释、无效开关、未清理的死代码、失效链接或无关改动混入。
   - **同步遗漏**：核心行为、规则或对外配置变更后，必要的测试、类型、PRD 或关联说明文件未同步更新。
3. **汇总分级与闭环处理**：整合 Subagent 的审查结果后按场景推进：
   - **结论等级**：`可提交`、`建议先修再提` 或 `存在阻塞问题`。
   - **问题清单**（按 `严重 / 中等 / 提示` 排序）：每条仅包含 `文件路径 + 行号`、`具体问题与触发场景`、`最小修复建议`。无问题时直接说明已检查的范围与未发现阻塞问题，不硬凑建议。
   - **单独审查模式**：直接向用户输出结论与问题清单，不改文件、不提交。
   - **提交前门禁模式（Reviewer ↔ Fixer 自动闭环）**：
     - 结论为 `可提交`：直接进入 `git-step-commit` 提交（及按要求推送）。
     - 结论为 `建议先修再提` 或 `存在阻塞问题`：先检查是否命中**暂停红线**：
       - 涉及疑似凭据/密钥泄露，或归属不明的未跟踪文件需确认保留还是删除；
       - 涉及产品需求/架构方向取舍，或需要用户拍板的破坏性大版本变更；
       - 自动修复循环已达上限（最多 **2 轮**）仍未通过，或验证持续失败。
     - **未命中暂停红线**（属于明确可修复的 Bug、边界漏洞、规则冲突、残留调试代码或跨文件同步遗漏）：直接动手修复并补跑相关验证 → 复用同一个 Reviewer Subagent 仅复审增量修复 → 复审结论为 `可提交` 后直接进入 `git-step-commit` 完成提交（与推送）。
     - **命中暂停红线**：暂停提交，向用户清晰汇报阻塞项与可选处理方式，待确认后再继续。
   - **透明同步摘要**：走完自动修复闭环并完成提交后，必须在最终回复中简明同步「审查发现的问题 → 自动修复了什么 → 增量复审与验证结果 → 最终提交/推送结果」（若有未处理的低优先级提示项也一并列出）。
