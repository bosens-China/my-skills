---
name: git-diff-review
description: Smart, risk-adaptive read-only subagent review of uncommitted Git changes (staged, unstaged, and untracked files) right before committing or when explicitly requested. Dynamically scales from skipping trivial/peripheral edits, to a single focused read-only subagent for routine changes, up to parallel specialized read-only subagents (by module or risk lens) for large or multi-domain changes. Do NOT trigger automatically after routine edits, finishing implementation, or PRD closing; reports prioritized findings without modifying or committing files in standalone mode, or auto-fixes clear defects before committing in pre-commit mode while pausing only on high-risk red lines (智能提交前审查、派单或多个子智能体并行检查未提交的 Git 改动).
---

# Git Diff Review

在用户明确要求提交前（或显式要求审查未提交改动时），对工作区改动（未暂存、已暂存与未跟踪文件）执行**按风险智能分级**的只读子智能体（Subagent / 多 Subagents）审查。日常编码与阶段收尾时不自动触发。

## 1. 智能分级与单 / 多 Subagents 调度

先用一条只读命令查看 `git status --short`、`git diff --stat` 与 `git diff --cached --stat`（无改动直接说明并结束），再结合**仓库核心交付物性质**（代码仓的源码/配置/CI；或 Skill/规则/知识库仓的生效规则与核心文档）及**改动规模与风险**动态选择策略：

1. **免派 Subagent（主 Agent 快速自检）**
   - 本轮已审过当前改动且之后无新的实质修改（除非用户明确要求复审）；
   - 仅涉及外围非核心文件（代码仓的纯 `README`/注释/非运行微调；文档或 Skill 仓的外围错别字/纯排版；**若改了 `README.md`，仍按第 2 节顺手核对极简红线**）；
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
- **回归与同步遗漏**：公开接口、CLI 参数、路由、构建/发版脚本或生效规则变更后，关联调用方、测试、类型或已有 `docs/PRD.md` 体系的对应 PRD 未同步更新，以及遗留的调试代码。
- **`README.md` 同步与极简核对（顺手必查）**：无论本次 diff 是否直接改了 `README.md`，只要改了 `README.md` 或调整了对外能力、产品定位、CLI/配置契约、安装方式或协议，即顺手读一眼 `README.md`（若存在），核对内容是否已同步且未踩极简红线（禁工程目录树、禁本地 clone/开发启动说明、禁内部 PRD/接口链接、禁易过时精确计数、协议区不写作者名；无 `README.md` 或纯内部微调跳过，多人协作旧仓不擅自要求大改未动过的 `README.md`）。主 Agent 跳过 Subagent 做快速自检时，命中上述条件同样顺手核对。
- **测试耗时与价值密度**：审查新增或修改的测试及本地实测耗时，警惕拖慢 AI 本地验证与 CI 的低性价比写法（如硬编码 `sleep`/过长等待超时、每条用例重复启动服务/编译/建库而不复用，或未经要求新引入笨重的浏览器 E2E 测试文件——页面交互优先用 Agent 内置浏览器实测，测试文件聚焦高价值的单测、核心逻辑与契约边界）。

## 3. 汇总结论与闭环处理

主 Agent 汇总（并去重）所有 Subagents 的发现，按 `严重 / 中等 / 提示` 排序，给出结论：`可提交`（无问题或仅存纯 `提示`）、`建议先修再提` 或 `存在阻塞问题`。

- **单独审查模式（用户未要求提交）**：直接输出结论与精简问题清单（`文件路径:行号` + 触发问题 + 最小修复建议），**不修改文件、不执行提交**。
- **提交前门禁模式（用户要求提交 / 提交并推送）**：
  - **`可提交`**：按需完成提交前验证后直接进入 `git-step-commit`（纯 `提示` 项在最终回复顺带列出，不阻断提交）。
  - **存在明确可修缺陷且未触碰暂停红线**：
    1. 由主 Agent 直接动手修复，并只跑受影响模块的定向快检；
    2. 简单确定性修复（如删残留调试代码、补单点判空、补遗漏同步）主 Agent 自核通过即放行；涉及核心逻辑或跨模块高风险联动的修复，执行**靶向增量复审**（单次提交最多不超过 2 轮）：主 Agent 直接传入「上轮问题 + 修改文件/行号与改前改后片段」，**禁止 Reviewer 重跑全仓 `git diff` 或对未改动区域二次发散挑刺**，只核对问题是否修净及修复本身是否引入新缺陷；
    3. 修复完成后统一跑 1 次完整必要验证，进入 `git-step-commit` 完成提交，并在最终回复中透明附上「审查发现 → 自动修复 → 验证与提交结果」摘要。
  - **暂停红线（立即停止提交并请用户拍板）**：疑似凭据/密钥泄露；归属不明的未跟踪文件需确认去留；涉及产品需求、架构方向或破坏性大版本取舍；或达 2 轮复审上限/修复后仍无法通过验证。
