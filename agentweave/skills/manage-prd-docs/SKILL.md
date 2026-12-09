---
name: manage-prd-docs
description: "Automatically manage product requirements across current decisions (docs/PRD.md, docs/prd/), future plans (docs/plans/), and active implementation with AI handoff progress (docs/work/). Intelligently asks high-impact clarifying questions before recording, organizes requirements by lifecycle and module, splits oversized PRD files to save context, and merges verified completed work automatically. Use whenever discussing, clarifying, recording, versioning, planning, handing off, implementing, splitting, or completing product requirements or PRDs (讨论需求、记录需求、整理需求、查看需求进度、接手推进、未来版本、实现需求、收口需求、拆分 PRD)."
---

# Manage PRD Docs

自动沉淀和推进产品需求：在讨论时主动把关消除大歧义，按生命周期自动分类落盘，让任何接手的 AI 一眼看懂现状、进度和下一步，同时通过语义拆分控制单文件体积、避免一次性加载过多上下文。

## 1. 自动进入与智能追问

- 只要对话在讨论、澄清、变更、计划、实现、接手或收口产品需求，立即隐式进入本流程，不要求用户喊口令。
- **克制的反问与追问（记录前先去歧义）**：
  - **必须追问的高影响点**：目标或边界模糊（做/不做没说清）、与现有 PRD/代码契约冲突、存在返工成本高的分叉方案、缺少可验证的验收标准、涉及数据结构/兼容性/安全权限等不可逆决策。
  - **不要追问的低影响细节**：文案措辞、次要样式、常规工程默认项或仓库已有惯例——直接采用合理默认值并简短说明，不要阻塞推进。
  - **追问方式**：一次聚焦 **1~3 个**最关键问题，尽量给出选项与推荐方案（如「默认按 A，还是按 B？」），让用户一句话拍板。
- **自动落盘分流**（不另要落盘授权，也不写随口设想）：
  - 已有实质共识但仍留少量待决项 → 写入 `docs/plans/<slug>/PRD.md`（标明「草案」，单独列出「待决问题」，方便换任何 AI 无缝接着聊）。
  - 成型且未开始实施 → 写入 `docs/plans/<slug>/PRD.md`（只写基于基线的增量）。
  - 本轮直接开始实现 → 直接写入 `docs/work/<slug>/`（同时建 `PRD.md` 与 `TODO.md`），不绕路建 `plans/`。
  - 已生效的现行行为变更 → 直接更新 `docs/PRD.md` 或 `docs/prd/<module>.md`。

## 2. 三层自动分类与接手阅读顺序

```text
docs/
├── index.md                 # 全局地图：现行入口、未来计划、进行中需求（含进度与 TODO 链接）
├── PRD.md                   # 现行产品地图与跨模块决策
├── prd/<module>.md          # 现行各稳定产品模块详情
├── plans/<slug>/            # 已成型或有实质共识但未开始的未来需求（不含 TODO.md）
│   ├── PRD.md
│   └── prd/<topic>.md       # 过长或分域时按主题拆分
└── work/<slug>/             # 正在实施的需求与实时交接进度
    ├── PRD.md
    ├── TODO.md              # 交接看板（状态、下一步、阻塞项、关键入口 + 任务清单）
    └── prd/<topic>.md       # 过长或分域时按主题拆分
```

- **接手推进阅读顺序（省上下文）**：新对话或接手已有项目时，先读仓库 `AGENTS.md`（若有）和 `docs/index.md` → 再读目标 `work/<slug>/TODO.md` 与 `PRD.md` → **仅按需读取涉及的 `prd/<topic>.md`**，绝不一口气加载整个 `docs/`。
- **单权威来源**：不创建空目录；全新产品未上线前不要建空的 `docs/PRD.md`；API 参数表、配置步骤或源码实现留在用户文档/代码里，PRD 只写决策并附链接。
- **版本与阶段**：只有能独立排期、验收、延期或取消的版本（如 `v2`）才拆到 `plans/`；仅为开发顺序服务的 Phase 留在同一 `work/` 需求内，完成后不留阶段档案。

## 3. 激活、推进与自动收口

- **激活计划**：开始实施 `plans/<slug>/` 时，直接把目录**移动**到 `docs/work/<slug>/`（不在两处留副本），核对上游依赖无阻塞，补齐 `TODO.md`，并在同一次变更更新 `docs/index.md` 与受影响链接。
- **实施期实时同步**：每推进一项就同步更新 `work/<slug>/TODO.md`（勾选进度、刷新「下一步」和阻塞项）；需求变动直接改写 `PRD.md` 为当前有效内容，不用删除线记日志。
- **满足全部条件时自动收口**（不再等用户说“合并 PRD”）：
  1. 进行中 PRD 定义的全部范围已完成且无遗漏；
  2. 相关测试或合理验证已通过；
  3. 需同步的用户文档/配置说明已更新；
  4. `TODO.md` 全部完成且无阻塞项。
- **收口动作**：把长期成立的决策合入 `docs/PRD.md` 或 `docs/prd/<module>.md` → 重审并更新所有依赖该需求的下游 `plans/` → 更新 `docs/index.md`（已建立的索引不因只剩一份 PRD 而删除）→ **仅删除本轮已完成需求的 `docs/work/<slug>/`** → 汇报合并结果、重审过的下游计划和删除的目录。
- **禁止过早收口**：纯讨论、部分实现、验证失败或仍有阻塞时，保留 `work/` 或 `plans/`，如实更新 `TODO.md` 并说明剩余工作。删除/迁移非本轮的历史文档（如旧 `phase-*`）前必须取得用户明确授权。

## 4. 按语义与体积自动拆分

- **语义优先**：只要主题有独立产品边界、可独立演进/验收或稳定术语，即使不足 400 行也可拆到 `prd/<topic>.md`；不为拆而拆无意义小碎片。
- **400 行软上限**：每个 PRD 正文文件修改后应保持在 400 物理行以内（`TODO.md` 和 `index.md` 不计入）。接近或超过 400 行时，先去重精简，仍超标则按完整主题拆分，严禁按 `part-1`/`part-2` 机械截断。

## 按需读取参考文档

不要一次加载无关内容，只在对应场景读取：

- [各层文档与交接看板模板](references/templates.md)：新建或重写 `index.md`、现行 PRD、计划 PRD、进行中 PRD 或交接型 `TODO.md` 时读取。
- [PRD 行数审计、拆分与旧 Phase 迁移](references/split-and-migration.md)：PRD 接近/超过 400 行需要扫描拆分，或用户授权迁移旧 `phase-*`/历史文档时读取。
