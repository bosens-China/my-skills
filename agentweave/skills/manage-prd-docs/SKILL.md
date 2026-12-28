---
name: manage-prd-docs
description: "Silently and automatically manage product requirements across current decisions (docs/PRD.md, docs/prd/), future plans (docs/plans/), and active multi-step implementation with AI handoff progress (docs/work/). Zero-prompt workflow: automatically records discussions and decisions without asking for write permission; uses full work/TODO tracking for large/multi-step work, writes final decisions directly to current PRD after completing small changes, and skips trivial chores. Asks only high-impact clarifying questions on requirement ambiguities, splits oversized PRDs semantically, and merges completed work automatically (讨论需求、记录需求、整理需求、查看需求进度、接手推进、未来版本、收口需求、拆分 PRD)."
---

# Manage PRD Docs

无感自动沉淀和推进产品需求：流程上免询问自动落盘，按规模分层控制落盘时机，让任何接手的 AI 一眼看懂现状、进度与下一步，并通过语义拆分控制单文件体积。

## 1. 无感自动启用、三档落盘与克制追问

- **流程免询问（硬原则）**：只要命中需要记录的场景，**隐式自动进入并直接落盘，严禁询问“要不要整理/更新/写入 PRD”或索要落盘授权**；落盘后在回复末尾简短附文件路径告知即可。
- **一句话边界标尺**：「一周后换一个全新 AI 接手，如果不知道这件事，会不会改坏功能、踩同样的坑，或把今天刚拍板的取舍再讨论一遍？」——**会就记，不会就跳过**。
- **按规模三档自动分流**：
  1. **大需求 / 长讨论 / 新产品 / 大迁移（讨论即落盘、开工先建看板）**
     - 场景：新产品或新核心模块、大型技术迁移/架构切换（换库、换协议、换构建分发机制等）、跨多步/跨会话协作，或尚未动工但已聊出明确产品规则/边界/取舍结论的讨论。
     - 落盘：有实质共识未动工 → 自动写入 `docs/plans/<slug>/PRD.md`（留少量待决项标「草案」并单列「待决问题」）；本轮直接开工 → 自动建立 `docs/work/<slug>/`（含 `PRD.md` 与交接 `TODO.md`，不绕路 `plans/`）。
  2. **小需求（先做完，再顺手落盘到现行 PRD）**
     - 场景：单轮对话即可闭环的独立小功能、对外行为/默认规则调整、踩坑敲定的红线或「非目标」、对外契约（CLI/API/配置语义）微调。
     - 落盘：**不建临时 `docs/work/` 和 `TODO.md`**，直接实现并验证；完成后顺手把最终生效的结论直接更新/补记进 `docs/PRD.md` 或 `docs/prd/<module>.md`（仅在**个人/自有长期维护仓库**尚无 PRD 时顺手建最小 `docs/PRD.md` 并在 `AGENTS.md` 留路标；多人协作旧仓或外部开源仓若本无 PRD 体系，不擅自新建目录或改 `AGENTS.md`），兼顾干活效率与长期可读性。
  3. **极小杂活（彻底跳过，不碰 PRD）**
     - 场景：临时整理（挪目录、格式化、改名、修错别字、删死代码）、纯 Bug 修复（仅恢复既有预期、未改规则）、纯内部重构（对外行为零变化）、一次性脚本/Demo/问答探索、琐碎依赖或 lint 微调，以及不打算长期维护的临时玩具仓。
- **克制追问（只问需求大分叉，绝不问流程）**：只在需求本身存在目标边界模糊、与现有契约冲突、高返工分叉或数据结构/权限不可逆时，简短追问 **1~3 个**高影响问题并附推荐选项（如「默认按 A，还是按 B？」）；次要文案/样式/常规细节直接取合理默认并顺手说明。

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
