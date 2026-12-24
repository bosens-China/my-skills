---
name: manage-prd-docs
description: "Manage product requirements across current decisions (docs/PRD.md, docs/prd/), future plans (docs/plans/), and active multi-step implementation with AI handoff progress (docs/work/). Scale-aware: activates for projects with an existing PRD tree, multi-step/cross-session features, or explicit PRD requests while skipping trivial one-shot changes. Asks high-impact clarifying questions, splits oversized PRDs semantically, and merges completed work automatically (讨论需求、记录需求、整理需求、查看需求进度、接手推进、未来版本、收口需求、拆分 PRD)."
---

# Manage PRD Docs

沉淀和推进产品需求：消除关键歧义，按生命周期三层落盘，让任何接手的 AI 一眼看懂现状、进度与下一步，并通过语义拆分控制单文件体积。

## 1. 按规模智能启用与克制追问

- **何时启用**：
  1. 仓库已存在 `docs/PRD.md`、`docs/index.md`、`docs/plans/` 或 `docs/work/`，且本次涉及产品行为或需求变更；
  2. 跨多阶段、跨会话或多模块协同的中大型新产品/复杂需求；
  3. 用户明确要求讨论、记录、整理、拆分、交接或收口 PRD。
- **何时跳过**：尚无 PRD 目录的轻量工具，或单次对话即可顺手完成的小功能、局部交互微调、缺陷修复与纯技术重构——直接动手闭环，**不创建临时 `docs/work/` 目录**。
- **克制追问（落盘前先去大歧义）**：只聚焦目标边界模糊、与现有契约冲突、高返工成本分叉或数据结构/权限不可逆的 **1~3 个**高影响问题，尽量附推荐选项（如「默认按 A，还是按 B？」）；次要文案/样式细节直接取合理默认并简短说明。
- **落盘分流**：
  - 已有实质共识但留待决项 → `docs/plans/<slug>/PRD.md`（标「草案」并单列「待决问题」）；
  - 已成型未动工 → `docs/plans/<slug>/PRD.md`（只写基于基线的增量）；
  - 本轮直接实施的多步需求 → `docs/work/<slug>/`（建 `PRD.md` 与交接 `TODO.md`，不绕路 `plans/`）；
  - 已有 PRD 项目的轻量现行行为调整 → 直接更新 `docs/PRD.md` 或 `docs/prd/<module>.md`。

## 2. 三层结构与省上下文阅读顺序

```text
docs/
├── index.md                 # 全局地图：现行入口、未来计划、进行中需求（含进度与 TODO 链接）
├── PRD.md                   # 现行产品地图与跨模块决策
├── prd/<module>.md          # 现行各稳定产品模块详情
├── plans/<slug>/PRD.md      # 未动工的未来版本增量（过长拆同级 prd/<topic>.md，不建 TODO.md）
└── work/<slug>/             # 正在实施的需求与实时交接看板
    ├── PRD.md
    ├── TODO.md              # 状态、下一步、阻塞项、关键入口 + 任务清单
    └── prd/<topic>.md       # 过长或分域时按主题拆分
```

- **在 `AGENTS.md` 留路标**：项目首次建立 `docs/index.md` / `docs/PRD.md` 时，在仓库根目录 `AGENTS.md`（若存在）顶部顺手补一行入口指引（如「产品规则与决策见 `docs/index.md` / `docs/PRD.md`，改动产品行为前按需查阅、改完同步更新」），确保任意 Agent 进仓都能感知、遵循并自动维护 PRD。
- **接手阅读顺序**：先读 `AGENTS.md`（若有）与 `docs/index.md` → 再读目标 `work/<slug>/TODO.md` 与 `PRD.md` → **仅按需读涉及的 `prd/<topic>.md`**，不一次性全量加载 `docs/`。
- **单权威来源**：不建空目录或未上线空 `docs/PRD.md`；接口参数细节与源码实现留在用户文档/代码里，PRD 只记产品决策并附链接；仅为开发顺序服务的 Phase 留在同一 `work/` 内，只有可独立排期/取消的版本（如 `v2`）才进 `plans/`。

## 3. 激活、推进与自动收口

- **激活与推进**：实施 `plans/<slug>/` 时直接**移动**目录到 `docs/work/<slug>/`，补齐 `TODO.md` 并同步 `docs/index.md`。推进期间实时勾选 `TODO.md`、刷新「下一步」；需求变更直接覆写 `PRD.md` 为当前有效结论，不留删除线流水账。
- **全部满足时自动收口**（无需等口令）：① 进行中 PRD 范围全部完成；② 相关测试或验证已通过；③ 关联用户文档/配置已同步；④ `TODO.md` 全部完成且无阻塞。
- **收口动作**：将长期有效决策合入 `docs/PRD.md` 或 `docs/prd/<module>.md` → 重审并更新受影响的下游 `plans/` → 更新 `docs/index.md`（已建立的索引不因只剩一份 PRD 而删除）→ **仅删除本轮已完成的 `docs/work/<slug>/`** 并汇报结果。未满足条件时严禁提前收口。

## 4. 语义拆分与历史迁移

- **语义优先 + 400 行软上限**：有独立产品边界的模块可提前拆入 `prd/<topic>.md`。每个 PRD 正文保持在 **400 物理行**以内（`TODO.md`、`index.md` 不计；已装 `file-line-audit` 时优先用它扫 `docs` 并排除 `index.md`、`TODO.md`）；接近或超标时**先删重复与施工流水账减脂**，仍超标则按完整产品主题拆分，严禁按 `part-1`/`part-2` 机械截断。
- **历史 Phase 迁移**：非本轮的旧 `phase-*` 或历史文档仅在**用户明确授权后**整理吸收、核对代码存量承诺并清理旧目录，绝不擅自删除。

## 按需读取模板

- 新建或整理 `index.md`、各层 `PRD.md` 或交接型 `TODO.md` 时，参考 [各层文档与交接看板模板](references/templates.md)。
