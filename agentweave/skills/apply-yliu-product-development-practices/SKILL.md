---
name: apply-yliu-product-development-practices
description: "Apply Yliu's product development practices when creating or changing applications across product clarification, project setup, architecture, frontend (React/Vue 3/Vite/TanStack/shadcn), backend (Hono/Node), data, UI, testing (Vitest), deployment, and validation. Use for new projects, feature development, refactoring, and incremental work in existing projects (新建项目、产品开发、功能开发、代码重构、技术选型、前后端实现、页面交互、测试与验证)."
---

# Apply Yliu Product Development Practices

使用 Yliu 的方法完成产品开发。它覆盖开发前确认、项目初始化、技术选型、前后端实现、页面交互、测试和交付前验证。

这套方法提供默认选择，但**用户要求始终高于本规则**，不会强迫旧项目全面迁移。

## 决策顺序

遇到不同做法时，按以下顺序决定：

1. **用户本次明确要求**（最高优先级）。
2. **项目已稳定使用的方案**（旧项目默认沿用，拿不准时先询问用户，等待用户指定）。
3. **本技能默认做法**（新项目直接采用）。

- **新项目**：直接按本技能的标准写法和默认技术栈落地。
- **旧项目**：默认沿用旧方案或先询问用户确认；新代码或本次顺手改到的局部可按规范优化（如路由改造），不擅自做无关的全仓迁移。只有用户明确说明处于开发阶段、从零实现某功能或授权重构时，才在指定范围内直接按最佳实践重构、不保留旧兼容。

## 工作流程

1. 先查看任务、现有代码、依赖、脚本和配置，理解目标、约束和项目当前做法，明确可验证的完成结果。
2. 能从项目确认的信息直接确认，不重复询问；只澄清会影响方向的关键歧义，低风险细节自行判断并简明说明假设。
3. 按任务范围读取下方对应规范。复杂任务先给简要步骤和验证方式；简单任务直接执行。
4. 写代码前先看项目内能否复用，再优先考虑成熟社区生态，选择满足当前需求的最简单方案；发现更简方案时主动提出。
5. 旧项目严格控制改动范围；新项目按标准写法实现；授权重构按授权范围执行。
6. 按改动风险验证结果，失败则继续定位修正；完成时说明已验证和尚未验证的部分。

## 按需读取规范

- 涉及目标用户、设备与主题、跨平台差异、项目初始化、端口、包管理、Monorepo、Git hook、`.gitattributes`、版本管理与 PR 发版、主力技术栈或社区选型时，读取 [project-and-architecture.md](references/project-and-architecture.md)。
- 涉及 TypeScript、修改范围与根因修复、类型/Lint 屏蔽约束、单一事实来源、结构化文本解析、代码清理、注释、Hook/Composable/组件抽象、目录组织或 README/文档形态时，读取 [implementation-practices.md](references/implementation-practices.md)。
- 涉及接口、请求、TanStack 生态、路由、Loading、错误反馈、危险操作或组件库/原子化样式时，读取 [requests-routing-and-ui.md](references/requests-routing-and-ui.md)。
- 涉及数据库、ORM、数据验证、统一响应、OpenAPI/Swagger、时间、环境变量、后端日志或生产编排时，读取 [backend-data-and-runtime.md](references/backend-data-and-runtime.md)。
- 涉及测试存放、测试框架、用例取舍、测试耗时优化、Lint、格式化、构建或验证时，读取 [testing-and-validation.md](references/testing-and-validation.md)。

一个任务涉及多个方面时，读取所有相关规范；普通任务不必一次加载全部文件。

## 核心原则

- 用户大于规则：新项目直接用标准做法，旧项目沿用既有方案或等待用户指定。
- 优先复用项目已有能力与成熟社区生态（如 TanStack、VueUse、ahooks、shadcn/ui），不重复造轮子。
- 修复缺陷与收敛边界时直击根因、对齐行业成熟做法，不打特判、拍脑袋阈值等表层补丁；同一套规则、类型与数据保持单一事实来源。
- 主力方向为 TS 全栈（pnpm + React / Vue 3 + Hono + Vite），同构项目优先复用类型与校验。
- 页面只管理自己的请求，核心定位状态优先放 URL。
- 请求失败必进错误流；Loading 优先局部大于全局，清晰反映各区块状态。
- 单个目录直接文件超过 6 个时，考虑新建子目录并按工程最佳实践归类，不继续平铺（细则见 `implementation-practices.md`）。
- 不加未要求的功能或假想抽象；只测重要稳定的行为，并持续控制测试耗时。
- 默认不引入 Rspress、VitePress、Docusaurus 等文档站框架，优先用精简 `README.md`、`SKILL.md` 和 `docs/PRD.md` 替代。
