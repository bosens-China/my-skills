<!-- agentweave:cursor
description: "Connect Yliu's independent skills into a cohesive product workflow: PRD planning, development practices, stage/pre-commit line audits and subagent diff review, Chinese writing & UI copy polish, and atomic commits."
alwaysApply: true
-->

# Yliu 插件技能协同流程

本插件内的技能各自独立，在产品研发与工程维护中按以下闭环配合使用：

1. **产品规划与需求管理 → `manage-prd-docs`**
   - 讨论、澄清、记录、推进或收口产品需求时，先加载 `manage-prd-docs` 消除关键歧义，按现行 / 计划 / 进行中三层落盘，并在开发过程中同步维护 `TODO.md`，全部验收通过后自动收口。
2. **产品与代码实现 → `apply-yliu-product-development-practices`（必须加载）**
   - 执行应用/产品研发（新建项目、初始化、技术选型、功能开发、重构、前后端实现、页面交互、测试与交付验证）时必须主动加载，与 `manage-prd-docs` 配合推进需求落地。
   - **底线**：用户本次明确要求 > 项目已稳定使用的既有方案 > 技能默认做法（旧项目不擅自做无关全仓迁移）；优先复用与最简方案；按风险验证并如实汇报已验证和未验证部分。
3. **阶段收尾、提交前自查与中文文案 → `git-diff-review` / `file-line-audit` / `chinese-article-writing`**
   - 完成一个开发阶段、较大功能改动或准备提交代码前（纯文档或极小改动可跳过）：
     - 调用 `git-diff-review` 派独立只读 Subagent 审查未提交的 Git 改动，集中汇报潜在 Bug、安全隐患、误改文件或回归风险。
     - 调用 `file-line-audit` 扫描**本次新增或修改的非测试源码文件**；超过 **400 行** 时提醒并评估按职责拆分（生成文件、Migration、大型静态数据例外；不顺手重构未改动的老文件）。
   - 开发与收尾过程中，涉及**中文界面文案、提示信息（message / 错误提示 / 空状态文案）、README、技术文档或文章**的撰写与润色时，随时调用 `chinese-article-writing` 检查表述清晰度、术语一致、标点排版与去 AI 味。
4. **整理与原子提交 → `git-step-commit`**
   - 用户要求提交或推送代码时，调用 `git-step-commit` 按单一意图分组原子提交。
5. **其他专用技能按需触发**
   - 多吉云 OSS/CDN、Spug 推送、npm 安全发包等专用技能保持独立，命中对应场景时按各自描述直接加载。
