---
description: Ensure the apply-yliu-product-development-practices skill is proactively invoked for product development tasks.
---

# Yliu 产品开发规范触发规则

在执行应用/产品研发相关任务时——包括但不限于**新建项目、项目初始化、技术选型、架构与目录组织、前端开发（React / Vue 3 / Vite / TanStack / shadcn）、后端开发（Hono / Node / 数据库 / OpenAPI）、页面状态与错误/Loading 交互、测试（Vitest）与交付前验证**——必须主动加载并遵循 `apply-yliu-product-development-practices` 技能，按任务涉及范围读取其对应的 `references/*.md` 规范文件。

## 快速决策底线

1. **优先级**：用户本次明确要求 > 项目已稳定使用的既有方案 > 技能默认做法（新项目直接采用，旧项目不擅自做无关全仓迁移）。
2. **选型与实现**：优先复用项目已有能力与成熟社区生态，选择满足当前需求的最简方案，不加未要求的功能或假想抽象。
3. **验证交付**：按改动风险运行必要验证（类型检查、Lint、测试或构建），完成时明确说明已验证和未验证的部分。
