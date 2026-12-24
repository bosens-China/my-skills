---
description: "Connect Yliu's independent skills into a streamlined workflow: scale-aware PRD planning, personal development conventions, and an explicit commit-time pipeline (line audit, selective Chinese doc polish, adaptive single/multi-subagent diff review, and atomic commits). Never auto-commit without explicit user request."
alwaysApply: true
---

# Yliu 插件技能协同流程

本插件内的技能各自独立，按“日常轻装编码、明确要求时再提交”配合使用：

1. **产品规划与需求管理 → `manage-prd-docs`（按规模智能启用）**
   - 仅在仓库已建立 `docs/PRD.md`（或 `docs/index.md`）体系、跨多步/多会话的中大型需求，或用户明确要求规划/记录 PRD 时加载，按现行 / 计划 / 进行中三层落盘并在验收完成后自动收口；单轮对话可顺手闭环的小功能、局部调整或缺陷修复直接实施，不创建临时 PRD 目录。
   - **让 PRD 持续生效**：仓库已有 `docs/PRD.md` 时，改动产品规则或对外行为前先按需查阅对应 PRD 对齐边界，改完同步更新对应 PRD；新建 PRD 体系时顺手在根目录 `AGENTS.md` 留一行入口路标。
2. **产品与代码实现 → `apply-yliu-product-development-practices` + `modernize-ecmascript`（JS/TS 运行时代码）**
   - 执行应用与产品研发（新建项目、技术选型、功能开发、重构、前后端与 UI 实现、测试验证）时加载 `apply-yliu-product-development-practices`，套用个人默认技术栈与工程偏好（优先级：用户本次明确要求 > 旧项目已稳定方案 > 默认偏好）。
   - 编写或修改 JavaScript / TypeScript **运行时代码**时，配合 `modernize-ecmascript` 扫一眼其内置的近 4 年能力速览，在项目转换链或目标运行时原生支持的前提下优先采用现代语法与标准内置 API（纯类型修改跳过，不顺手改无关老代码，不擅自加 polyfill）。
3. **提交前检查与原子提交 → `file-line-audit` / `chinese-article-writing` / `git-diff-review` / `git-step-commit`**
   - **硬刹车**：**仅在用户明确要求提交（或提交并推送）时触发**；日常写完代码、跑完验证或完成 PRD 自动收口后，**严禁擅自执行任何 `git commit`（包括本地提交）**。
   - 收到提交指令后依次智能执行：
     1. **变更源码行数检查（`file-line-audit`）**：仅扫描本次待提交的**新增或修改的非测试源码文件**（阈值 400 行；纯文档/极小配置微调、生成文件、Migration、大型静态数据跳过，不顺手拆分未改动老文件），超标时提醒并评估按职责拆分。
     2. **中文文档与 `README.md` 智能检查（`chinese-article-writing`）**：包含**实质性中文长文或对外核心文档**（如技术文章、博客、`README.md`、正式产品文档或大段面向用户的提示文案）时，按需检查去 AI 味、术语一致与排版标点（简短常规按钮/状态词、非中文正文跳过中文润色）；此外，凡本次改动了 `README.md` 或实质调整了产品定位、核心对外能力、安装方式与协议，同时核对 `README.md` 是否同步且符合极简规范（去目录树、去本地开发启动说明、去内部 PRD/接口链接、去易过时精确计数、协议区不写作者名；无 `README.md` 或无关小改动跳过，多人协作旧仓不擅自大改未动过的 `README.md`）。其余无关代码微调与纯配置直接跳过。
     3. **智能分级审查（`git-diff-review`）**：结合仓库性质与改动规模/风险动态决定——外围微调、一目了然的极小低风险改动或本轮已审过无新实质改动时直接跳过；常规核心交付物改动派 **1 个只读 Subagent** 快审；跨多模块/子包或兼具复杂逻辑、安全边界与构建发版契约的较大改动，**并行派多个只读 Subagents 分模块或分视角审查**。明确可修的真实问题由主 Agent 直接修复并定向验证，仅在命中密钥泄露、不明文件或需用户拍板的取舍红线时暂停汇报。
     4. **分组原子提交（`git-step-commit`）**：上述检查与必要验证通过后，调用 `git-step-commit` 按单一意图分组原子提交（并在最终回复中透明同步如有触发的审查修复摘要）。
4. **其他专用技能按需触发**
   - `publish-npm-packages`、`dogecloud-oss`、`spug-push` 等保持独立，命中对应场景时按各自描述加载。
