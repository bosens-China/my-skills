---
description: "Connect Yliu's independent skills into a cohesive product workflow: PRD planning, development practices with modern ECMAScript assistance, stage line audits, Chinese writing & UI copy polish, pre-commit subagent diff review, and atomic commits."
alwaysApply: true
---

# Yliu 插件技能协同流程

本插件内的技能各自独立，在产品研发与工程维护中按以下闭环配合使用：

1. **产品规划与需求管理 → `manage-prd-docs`**
   - 讨论、澄清、记录、推进或收口产品需求时，先加载 `manage-prd-docs` 消除关键歧义，按现行 / 计划 / 进行中三层落盘，并在开发过程中同步维护 `TODO.md`，全部验收通过后自动收口。
2. **产品与代码实现 → `apply-yliu-product-development-practices`（必须加载） + `modernize-ecmascript`（JS/TS 运行时代码配合）**
   - 执行应用/产品研发（新建项目、初始化、技术选型、功能开发、重构、前后端实现、页面交互、测试与交付验证）时必须主动加载 `apply-yliu-product-development-practices`，与 `manage-prd-docs` 配合推进需求落地。
   - **JS/TS 现代化写法**：编写或修改 JavaScript / TypeScript **运行时代码**（以及用户指定 ES 版本、运行环境、询问提案兼容性或要求现代化重构）时，主动配合 `modernize-ecmascript`，基于项目真实的解析器、转换器与输出目标，智能采用更简洁、意图更清晰的安全现代语法。
     - 仅改动纯类型定义（`type` / `interface` / `.d.ts`）或非 JS/TS 代码时不必触发；
     - 日常开发只作用在本次新写或正在修改的区域，不借机顺手重构无关老代码；工具链或运行目标不明确时静默沿用项目既有写法，不擅自加 polyfill 或改构建目标。
   - **底线**：用户本次明确要求 > 项目已稳定使用的既有方案 > 技能默认做法（旧项目不擅自做无关全仓迁移）；优先复用与最简方案；按风险验证并如实汇报已验证和未验证部分。
3. **阶段收尾自查与中文文案 → `file-line-audit` / `chinese-article-writing`**
   - 完成一个开发阶段、较大功能改动或准备提交代码前（纯文档或极小改动可跳过）：
     - 调用 `file-line-audit` 扫描**本次新增或修改的非测试源码文件**；超过 **400 行** 时提醒并评估按职责拆分（生成文件、Migration、大型静态数据例外；不顺手重构未改动的老文件）。
   - 开发与收尾过程中，涉及**中文界面文案、提示信息（message / 错误提示 / 空状态文案）、README、技术文档或文章**的撰写与润色时，随时调用 `chinese-article-writing` 检查表述清晰度、术语一致、标点排版与去 AI 味。
4. **提交前审查与原子提交 → `git-diff-review` / `git-step-commit`**
   - 仅在用户要求提交（或提交并推送）时，将 `git-diff-review` 作为提交前检查触发；**不要在普通改完代码或开发阶段收尾时自动触发**（用户明确要求审查未提交改动时除外）。
   - **按仓库性质判断是否需要审查**：
     - 提交涉及**尚未审查过的核心交付物改动**（代码仓库的源码/运行与构建配置/CI；或 Skill、规则、Prompt、知识库这类以文档为核心交付物的仓库中的生效规则/核心文档）时，先调用 `git-diff-review` 派独立只读 Subagent 审查未提交的 Git 改动：
       - 结论为 `可提交`（含仅存纯 `提示` 级建议）时，按需补跑收口验证后直接调用 `git-step-commit` 按单一意图分组原子提交；
       - 结论为 `建议先修再提` 或 `存在阻塞问题` 时：若属于明确可修复的缺陷、边界漏洞或同步遗漏（纯 `提示` 级建议不阻断提交），由主 Agent（或写权限角色）直接修复并只跑受影响的局部快检：机械单一小修在定向验证通过后直接放行；涉及核心逻辑、跨文件联动或安全边界的修复，由主 Agent 直接投喂修复片段交 Reviewer 做**靶向增量复审**（禁止重跑全仓 `git diff`，单次提交最多 2 轮，后续新迭代再次提交时重新计数）。确认可提交后再统一补跑 1 次全量验证并调用 `git-step-commit` 复用结果提交（在最终回复中透明同步审查与修复摘要）；仅在命中暂停红线（疑似密钥泄露、归属不明的未跟踪文件、需用户拍板的需求/架构/大版本取舍，或本次提交 2 轮后仍未通过）时暂停并汇报。
     - **跳过审查**：代码仓库中仅改 `README`/外围说明文档、注释或极小非运行配置；文档/Skill 仓库中仅改外围介绍（如 `README` 错别字/纯排版）；或本轮已审查过且之后无新的实质改动时，按需补跑收口验证后直接调用 `git-step-commit` 按单一意图分组原子提交。
5. **其他专用技能按需触发**
   - 多吉云 OSS/CDN、Spug 推送、npm 安全发包等专用技能保持独立，命中对应场景时按各自描述直接加载。
