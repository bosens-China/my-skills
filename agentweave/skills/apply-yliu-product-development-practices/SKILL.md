---
name: apply-yliu-product-development-practices
description: "Apply Yliu's product development conventions when creating or updating applications: default stack choices (pnpm, React/Vue 3, Vite, TanStack, shadcn/ui, Hono, SQLite/PostgreSQL, Vitest, Docker Compose), local dev/CI/release-please setup, API/response/time/logging contracts, and minimalist READMEs. Use for new projects, feature development, refactoring, and incremental work in existing projects (新建项目、产品开发、功能开发、代码重构、技术选型、前后端实现、页面交互、测试与验证)."
---

# Apply Yliu Product Development Practices

在应用与产品研发中套用 Yliu 的默认技术选型与工程约定。只约束个人偏好与团队契约，不重复通用编码常识。

## 决策优先级

1. **用户本次明确要求**（最高优先级）。
2. **项目已稳定使用的既有方案**（旧项目默认沿用，不擅自做无关全仓迁移、全仓格式化或换行改造；仅新代码、顺手改到的局部路由，或用户明确授权重构的范围按规范落地）。
3. **本技能默认偏好**（新项目直接采用）。

## 默认技术栈速览（新项目）

- **工程基座**：`pnpm`（Monorepo 用 `pnpm workspace`，确需构建编排与缓存再引入 Turborepo）+ **Vite**（尽早配清晰路径别名；Node 项目优先原生 `imports` / `exports`）+ **Vitest**。
- **前端**：**React**（`shadcn/ui` + `Tailwind CSS` + `TanStack Router` + `TanStack Query` + `ahooks`）或 **Vue 3**（`Element Plus` + `Tailwind CSS` / `UnoCSS` + `VueUse`）。
- **后端与数据**：**Hono**（同构优先 `Hono RPC hc` + **Zod** 共享类型与校验；分离前端可用 Axios）+ **SQLite**（单机/低并发）或 **PostgreSQL**（多用户/并发）+ 成熟 ORM + **Docker Compose**。

## 通用底线偏好

- **默认不搭独立文档站**：不主动引入 Rspress、VitePress、Docusaurus、Fumadocs 等文档站框架（除非用户明确要求，或公开 UI 组件库等强依赖网页预览且经用户确认），优先用精简 `README.md`、`SKILL.md` 与按需 `docs/PRD.md`。
- **源码体积与验证节奏**：人工维护源码以 **400 行**为软提醒线（生成文件、Migration、大型静态数据例外）；开发调试与修复循环期间只跑受影响的定向快检，把耗时的全量构建/测试留到提交前统一跑 1 次，并如实说明已验证与未验证项。

## 按需读取约定

普通任务只加载相关文件，不必一次读完：

- 涉及产品前置确认、本地端口与 IPv4、Lint/Pre-commit/`.gitattributes`、GitHub Rebase 策略、`release-please` 发版避坑或 `README.md` 规范时，读取 [project-and-release.md](references/project-and-release.md)。
- 涉及前端接口组织、路由、局部 Loading 与样式选型，或后端数据库、UTC 时间、统一响应、OpenAPI、环境变量、日志与生产编排时，读取 [fullstack-conventions.md](references/fullstack-conventions.md)。
