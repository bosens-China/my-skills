---
description: "Connect Yliu's independent skills into a streamlined workflow: silent three-tier PRD management, mandatory modern ECMAScript check on JS/TS runtime edits, personal development conventions, and an explicit commit-time pipeline (line audit, selective Chinese doc polish, adaptive diff review with README sync/minimalism check, and atomic commits). Never auto-commit without explicit user request."
alwaysApply: true
---

# Yliu 插件技能协同流程

本插件内的技能各自独立，按“日常轻装编码、明确要求时再提交”配合使用：

1. **产品规划与需求管理 → `manage-prd-docs`（无感自动、三档节奏与持续瘦身）**
   - **流程免询问**：讨论产品需求、技术大迁移或沉淀决策时隐式自动生效，直接落盘并附路径告知，**严禁反问“要不要整理/更新 PRD”**（仅在需求方向存在高返工大分叉时顺手抛 1~3 个带推荐项的简短确认）。
   - **三档分流**：① 新产品、大型技术迁移、跨多步/跨会话需求或聊出明确共识的讨论 → 自动落 `docs/plans/` 或 `docs/work/`（含 `TODO.md`），主体上线验收通过后及时全量或阶段性拆封收口（剩远期尾项剥回 `plans/`），绝不堆积僵尸 `work/`；② 单轮即可闭环、但改变了产品能力/默认规则/对外契约或敲定红线的小需求 → 不建 `docs/work/`，先直接做完验证，再顺手将最终结论落盘到现行 `docs/PRD.md` 或 `docs/prd/`（多人协作旧仓或外部开源仓若本无 PRD 体系，不擅自新建目录或改 `AGENTS.md`）；③ 临时整理、纯 Bug 修复、纯内部重构、一次性脚本等极小杂活 → 彻底跳过。
   - **防膨胀与防冲突**：改动、下线产品能力或收口需求时，同步反查并清扫关联 PRD（含「非目标」）、`docs/plans/` 与过期辅助调研中的旧描述，合并重叠文档，收尾核对行数与零断链；首次建立 PRD 体系时顺手在根目录 `AGENTS.md` 留一行入口路标。
2. **JS / TS 运行时代码 → `modernize-ecmascript`（先核对近 4 年标准能力）**
   - 只要**编写或修改 JavaScript / TypeScript 运行时代码**（不限新项目、修 Bug、重构或脚本，仅纯类型/interface/`.d.ts` 修改跳过），**先读取 `modernize-ecmascript`** 核对近 4 年 ECMAScript 能力速览与目标包真实运行基线，避免手写老样板逻辑——重点留意：`Object.groupBy`、`Promise.withResolvers`/`Promise.try`、`Set` 集合方法（`union`/`intersection`/`difference` 等）、`RegExp.escape`、Iterator helpers、`Map` upsert（`getOrInsert`）、`using`/`await using`、`Array.fromAsync`、`Error.isError`、`Uint8Array` Base64/Hex 等。按其基线规则确认目标运行时原生支持（纯语法含转换链，带协议的新语法须同时满足）后优先采用，不顺手重构无关老代码，不擅自加 polyfill。
3. **应用与产品研发 → `apply-yliu-product-development-practices`**
   - 执行应用与产品研发（新建项目、技术选型、功能开发、重构、前后端与 UI 实现、测试验证）时加载 `apply-yliu-product-development-practices`，套用个人默认技术栈与工程偏好（优先级：用户本次明确要求 > 旧项目已稳定方案 > 默认偏好）。
4. **提交前检查与原子提交 → `file-line-audit` / `chinese-article-writing` / `git-diff-review` / `git-step-commit`**
   - **硬刹车**：**仅在用户明确要求提交（或提交并推送）时触发**；日常写完代码、跑完验证或完成 PRD 自动收口后，**严禁擅自执行任何 `git commit`（包括本地提交）**。
   - 收到提交指令后依次智能执行：
     1. **变更源码行数检查（`file-line-audit`）**：仅扫描本次待提交的**新增或修改的非测试源码文件**（阈值 400 行；纯文档/极小配置微调、生成文件、Migration、大型静态数据跳过，不顺手拆分未改动老文件），超标时提醒并评估按职责拆分。
     2. **中文长文智能润色（`chinese-article-writing`）**：仅当待提交改动包含**实质性中文长文或核心中文文档**（如技术文章、博客、中文 `README.md`、正式产品文档或大段面向用户的提示文案）时，按需检查去 AI 味、术语一致与排版标点；纯代码微调、简短常规按钮/状态词、非中文正文与纯配置直接跳过。
     3. **智能分级审查 + 顺带 `README.md` 核对（`git-diff-review`）**：结合仓库性质与改动规模/风险动态决定——外围微调、一目了然的极小低风险改动或本轮已审过无新实质改动时跳过 Subagent（主 Agent 快速自检即可）；常规核心交付物改动派 **1 个只读 Subagent** 快审；跨多模块/子包或兼具复杂逻辑、安全边界与构建发版契约的较大改动，**并行派多个只读 Subagents 分模块或分视角审查**。**审查时顺手做一次 `README.md` 核对**：无论本次 diff 是否改动了 `README.md`，只要改了 `README.md` 或调整了对外能力、产品定位、CLI/配置契约、安装方式或协议，即核对 `README.md` 是否同步且符合极简红线（去目录树、去本地 clone/开发启动说明、去内部 PRD/接口链接、去易过时精确计数、协议区不写作者名；无 `README.md` 或纯内部微调跳过，多人协作旧仓不擅自大改未动过的 `README.md`）。明确可修的真实问题由主 Agent 直接修复并定向验证，仅在命中密钥泄露、不明文件或需用户拍板的取舍红线时暂停汇报。
     4. **分组原子提交（`git-step-commit`）**：上述检查与必要验证通过后，调用 `git-step-commit` 按单一意图分组原子提交（并在最终回复中透明同步如有触发的审查修复摘要）。
5. **其他专用技能按需触发**
   - `publish-npm-packages`、`dogecloud-oss`、`spug-push` 等保持独立，命中对应场景时按各自描述加载。
