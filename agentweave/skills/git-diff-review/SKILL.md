---
name: git-diff-review
description: Smart, risk-adaptive read-only subagent review of uncommitted Git changes (staged, unstaged, and untracked files) right before committing or when explicitly requested. Dynamically scales from skipping trivial/peripheral edits, to a single focused read-only subagent for routine changes, up to parallel specialized read-only subagents (by module or risk lens) for large or multi-domain changes. Reports prioritized findings in standalone mode, or auto-fixes clear defects before committing in pre-commit mode while pausing only on high-risk red lines (智能提交前审查、派单或多个子智能体并行检查未提交的 Git 改动).
---

# Git Diff Review

在提交代码前（或用户显式要求审查未提交改动时），对工作区改动（未暂存、已暂存与未跟踪文件）执行**按风险智能分级**的只读子智能体（Subagent / 多 Subagents）审查。日常编码过程中不自动触发。

## 1. 智能分级与单 / 多 Subagents 调度

先用一条只读命令查看 `git status --short`、`git diff --stat` 与 `git diff --cached --stat`（无改动直接说明并结束），再结合**仓库核心交付物性质**（代码仓的源码/配置/CI；或 Skill/规则/知识库仓的生效规则与核心文档）及**改动规模与风险**动态选择策略：

1. **直接跳过（免派 Subagent）**
   - 本轮已审过当前改动且之后无新的实质修改（除非用户明确要求复审）；
   - 仅涉及外围非核心文件（代码仓的纯 `README`/注释/非运行微调；文档或 Skill 仓的外围错别字/纯排版）；
   - 改动极小、意图一目了然且无任何逻辑、安全或契约破坏风险（主 Agent 提交前快速自检即可）。
2. **单只读 Subagent 聚焦快审**
   - 常规中小型核心交付物变更（单模块功能/修复、常规配置调整，或单一生效规则修改）。委派 **1 个独立只读 Subagent** 结合关联上下文快速排查硬伤。
3. **多只读 Subagents 并行分工审查**
   - 当未提交改动**体量较大、横跨多个独立模块/子包**，或**同时触及多个高风险维度**（如复杂业务逻辑/并发状态 + 安全鉴权/敏感配置 + 构建发版流程/跨文件规则契约）时，**并行委派多个只读 Subagents 分工把关**，避免单一 Reviewer 注意力稀释：
     - **按模块/子包分片**：例如前端、后端、插件构建配置各自派 1 个只读 Subagent 精审；
     - **按风险视角分工**：例如 Subagent A 专审核心逻辑、边界条件与上下游调用回归，Subagent B 专审安全凭据、构建发版契约与关联文件同步。
   - 若当前环境不提供 Subagent 工具，显式切换独立审查视角完成同等核查。

## 2. 审查重点（少而准，重上下文）

向每个只读 Subagent 说明仓库性质、任务目标及其负责的文件/视角范围。Reviewer 保持**纯只读**，按需阅读关联实现与调用方，只抓真实风险、不挑刺主观风格：

- **逻辑与契约缺陷**：空值/异常分支、并发竞态、错误吞没；或规则/Skill 文档中的触发条件冲突、前后矛盾与边界漏判。
- **安全与脏文件**：疑似密钥/Token、硬编码凭据、权限/路径漏洞，或误混入的 `.env`、本地缓存、临时构建产物。
- **回归与同步遗漏**：公开接口、CLI 参数、路由、构建/发版脚本或生效规则变更后，关联调用方、测试、类型或核心说明未同步更新，以及遗留的调试代码。

## 3. 汇总结论与闭环处理

主 Agent 汇总（并去重）所有 Subagents 的发现，按 `严重 / 中等 / 提示` 排序，给出结论：`可提交`（无问题或仅存纯 `提示`）、`建议先修再提` 或 `存在阻塞问题`。

- **单独审查模式（用户未要求提交）**：直接输出结论与精简问题清单（`文件路径:行号` + 触发问题 + 最小修复建议），不修改文件。
- **提交前门禁模式（用户要求提交 / 提交并推送）**：
  - **`可提交`**：按需完成收口验证后直接进入 `git-step-commit`（纯 `提示` 项在最终回复顺带列出，不阻断提交）。
  - **存在明确可修缺陷且未触碰暂停红线**：
    1. 由主 Agent 直接动手修复，并只跑受影响模块的定向快检；
    2. 简单确定性修复（如删残留调试代码、补单点判空、补遗漏同步）主 Agent 自核通过即放行；涉及核心逻辑或跨模块高风险联动的修复，可按需让只读 Subagent 对修复部位做一次轻量复核（单次提交最多不超过 2 轮）；
    3. 收口后统一跑 1 次完整必要验证，进入 `git-step-commit` 完成提交，并在最终回复中透明附上「审查发现 → 自动修复 → 验证与提交结果」摘要。
  - **暂停红线（立即停止提交并请用户拍板）**：疑似凭据/密钥泄露；归属不明的未跟踪文件需确认去留；涉及产品需求、架构方向或破坏性大版本取舍；或达 2 轮复审上限/修复后仍无法通过验证。
