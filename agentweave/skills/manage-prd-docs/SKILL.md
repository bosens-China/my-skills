---
name: manage-prd-docs
description: "Silently and automatically manage product requirements across current decisions (docs/PRD.md, docs/prd/), future plans (docs/plans/), and active multi-step implementation with AI handoff progress (docs/work/). Zero-prompt workflow: automatically records discussions and decisions without asking for write permission; uses full work/TODO tracking for large/multi-step work, writes final decisions directly to current PRD after completing small changes, and skips trivial chores. Prevents doc bloat and drift via staged closure, reverse conflict sweeps, module merging, auxiliary doc sunsetting, and full-repo PRD audits (讨论需求、记录需求、整理需求、查看需求进度、接手推进、未来版本、收口需求、拆分 PRD、合并 PRD、巡检 PRD、清理过期文档)."
---

# Manage PRD Docs

无感自动沉淀、推进并持续瘦身产品需求：流程上免询问自动落盘，按规模分层控制落盘时机，通过阶段性收口、反向清扫与定期巡检防止文档膨胀、过期和互相打架。

## 1. 无感自动启用、三档落盘与克制追问

- **流程免询问（硬原则）**：只要命中需要记录的场景，**隐式自动进入并直接落盘，严禁询问“要不要整理/更新/写入 PRD”或索要落盘授权**；落盘后在回复末尾简短附文件路径告知即可。
- **一句话边界标尺**：「一周后换一个全新 AI 接手，如果不知道这件事，会不会改坏功能、踩同样的坑，或把今天刚拍板的取舍再讨论一遍？」——**会就记，不会就跳过**。
- **按规模三档自动分流**：
  1. **大需求 / 长讨论 / 新产品 / 大迁移（讨论即落盘、开工先建看板）**
     - 场景：新产品或新核心模块、大型技术迁移/架构切换（换库、换协议、换构建分发机制等）、跨多步/跨会话协作，或尚未动工但已聊出明确产品规则/边界/取舍结论的讨论。
     - 落盘：有实质共识未动工 → 自动写入 `docs/plans/<slug>/PRD.md`（留少量待决项标「草案」并单列「待决问题」）；本轮直接开工 → 自动建立 `docs/work/<slug>/`（含 `PRD.md` 与交接 `TODO.md`，不绕路 `plans/`）。
  2. **小需求（先做完，再顺手落盘到现行 PRD）**
     - 场景：单轮对话即可闭环的独立小功能、对外行为/默认规则调整、踩坑敲定的红线或「非目标」、对外契约（CLI/API/配置语义）微调，以及功能下线或架构简化。
     - 落盘：**不建临时 `docs/work/` 和 `TODO.md`**，直接实现并验证；完成后顺手把最终生效的结论直接更新/覆写进 `docs/PRD.md` 或 `docs/prd/<module>.md`（仅在**个人/自有长期维护仓库**尚无 PRD 时顺手建最小 `docs/PRD.md` 并在 `AGENTS.md` 留路标；多人协作旧仓或外部开源仓若本无 PRD 体系，不擅自新建目录或改 `AGENTS.md`）。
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
- **单权威来源**：不建空目录或未上线空 `docs/PRD.md`；接口参数、字段明细与源码实现留在代码、Schema 或 OpenAPI 中，PRD 与工程说明只记产品决策或架构总览并附链接；仅为开发顺序服务的 Phase 留在同一 `work/` 内，只有可独立排期/取消的版本才进 `plans/`。

## 3. 激活、推进、收口与防冲突清扫

- **激活与推进**：实施 `plans/<slug>/` 时直接**移动**目录到 `docs/work/<slug>/`，补齐 `TODO.md` 并同步 `docs/index.md`。推进期间实时勾选 `TODO.md`、刷新「下一步」；需求变更直接覆写 `PRD.md` 为当前有效结论，不留删除线流水账。
- **两类自动收口（无需等口令，防止僵尸 `work/`）**：
  1. **全量收口**：① 进行中 PRD 范围全部完成；② 相关测试或验证已通过；③ 关联用户文档/配置已同步；④ `TODO.md` 全部完成且无阻塞。
  2. **阶段性拆封收口**：当主体范围已完成并验证上线、仅剩可独立排期的远期尾项时，严禁把整个 `work/<slug>/` 长期挂起——立即将已上线决策合入现行 PRD、把剩余远期项剥离回 `docs/plans/`，随后删除该 `work/<slug>/`。
- **反向冲突清扫与下游联动**：
  - 收口大需求、下线旧功能或修改架构/非目标时，**必须全仓检索被替代或废止的核心术语与能力名**，同步清理所有受影响的 `docs/PRD.md`（尤其是「范围与非目标」）、其他 `docs/prd/*.md` 与关联 `README` 中的旧描述，绝不「只改新文档、不管旧打架」。
  - 同步复核 `docs/plans/`：整份计划已上线则转正为现行 PRD 并删除计划目录；部分条目已上线则从计划中剥离已落地项，仅保留真正未动工的内容。
- **清理空目录**：删除本轮已完成的 `docs/work/<slug>/` 后，若 `docs/work/` 或 `docs/plans/` 已变空，一并移除空目录并刷新 `docs/index.md`（已建立的 `docs/index.md` 不删除）。

## 4. 拆分、合并、辅助文档保质期与全仓巡检

- **拆合兼顾 + 400 行软上限**：有独立产品边界的模块可提前拆入 `prd/<topic>.md`。每个 PRD 正文保持在 **400 物理行**以内（`TODO.md`、`index.md` 不计；已装 `file-line-audit` 时优先用它扫 `docs` 并排除 `index.md`、`TODO.md`）；接近或超标时**先删重复与施工流水账减脂**，仍超标则按完整产品主题拆分，严禁按 `part-1`/`part-2` 机械截断。反之，当两份现行 PRD 职责长期重叠或互有冲突时，主动合并为单一模块并删除冗余文件。
- **辅助文档保质期（防只生不死）**：
  - **调研文档（如 `docs/research/`）**：一次性选型/对比调研在结论已沉淀进 PRD 或代码后，默认随收口一并删除，避免淘汰方案持续误导后续 AI；仅保留仍持续指导未来设计的长期参考。
  - **工程与接口细则（如 `docs/backend/`）**：不与代码/Schema/OpenAPI 双写同一套字段或错误码表；过时细则直接删除，只留简短架构总览与代码单一真相源链接。
- **全仓文档巡检与裁剪模式（用户显式要求或长期迭代后触发）**：
  1. 对照当前代码与配置，并行盘点 `docs/work/`（已上线未收口的僵尸目录）、`docs/plans/`（整份或部分已上线）、`docs/prd/` 与 `docs/PRD.md`（过时、重复、冲突与非目标漂移）以及 `docs/research/` / 工程文档。
  2. 非本轮遗留目录的删除、重叠模块合并及模糊边界调整，**汇总为简短分组确认项（附推荐方案）**，获用户明确授权后批量执行，绝不擅自删除历史非本轮目录。
- **收口与整理必检项（硬验收）**：每次删除、合并、大改或全仓巡检完成后，必须核验：① 受影响 PRD 正文均 `< 400` 行；② `docs/` 与关联 `README` 零相对断链；③ 无遗留空目录；④ 已废止的核心术语不再以现行规则形式残留在文档中。

## 按需读取模板

- 新建、收口或巡检各层文档时，参考 [各层文档与交接看板模板](references/templates.md)。
