# 项目与架构

开发前需要确认产品范围、处理跨平台差异、初始化项目或选择技术方案时，使用本规范。

## 确认产品上下文

先从任务和项目中寻找答案。只有信息未知，而且答案会影响实现时，才询问用户。用户已经说明过的内容不要重复询问。

- 新建或大幅调整界面时，先确认目标用户。地区、语言和使用习惯都会影响界面设计。
- 如果尺寸范围不明确，确认需要支持 PC、平板和 H5 中的哪些设备。
- 如果主题范围不明确，确认是否同时支持 Light 和 Dark 模式。
- 第一次处理 React 项目时，检查项目是否启用了 React Compiler。项目中没有答案时询问一次，后续沿用已经确认的选择。启用后按照对应版本的官方写法实现。

## 处理跨平台差异

- 产品或工具需要支持多个平台时，后续实现应考虑目标平台在系统能力、交互习惯和运行环境上的差异，同时适配实际行为与展示内容，不直接把当前开发平台的行为当作通用规则。
- 例如同时支持 macOS 和 Windows 时，快捷键绑定和界面显示的快捷键文案都应匹配用户当前平台，并保持一致。

## 配置开发环境

- Docker Compose、Hono 等服务需要显式配置端口。创建项目时，选择一个当前未占用的冷门端口，例如 `10107`。
- 端口选定后写入项目配置，后续保持不变。不要在每次启动时重新生成端口。
- Vite 会在端口冲突时自动递增，因此不需要单独分配随机端口。
- **本地开发服务显式指定 IPv4 监听地址**：新建项目配置 Vite、webpack-dev-server 或 Node HTTP 本地开发服务时，单机开发默认显式设为 `host: '127.0.0.1'`（需要局域网、手机真机或容器/WSL 跨层访问时用 `0.0.0.0` / `host: true`），避免使用 `'localhost'` 在 Windows + Node 17+（默认 `verbatim`）下仅监听 IPv6 `::1` 导致本地或代理环境无法访问；若需调整 Node DNS 优先级强制回 IPv4，使用 `ipv4first`（不要误用 `verbatim`）。旧项目仅在排查本地访问异常时按需调整。
- 默认使用 **pnpm**。Monorepo 使用 **pnpm workspace** 管理包。
- 多个构建、测试或发布流程确实需要编排和缓存时，再引入 Turborepo。
- 前端构建默认使用 **Vite**，并尽早配置清晰的路径别名。Node.js 项目优先使用原生的 `imports` 和 `exports`，避免大量深层相对路径。
- 初始化或接手项目时（如 TypeScript、Python 等语言栈），检查项目是否已配齐**代码格式化、静态 Lint 与类型检查**工具；若未配置，选用对应语言的社区主流方案补齐配置与脚本（如 TS 选 Prettier + ESLint + `tsc --noEmit`，Python 选 Ruff + Pyright/mypy）。新项目直接落地，旧项目发现缺失时先提醒或在授权后补齐，不擅自对无关历史文件做全仓格式化。

## 统一 Git 提交与换行

- **所有新项目**默认配置由仓库管理的跨平台 pre-commit hook，并让项目的安装或初始化流程自动启用它。不要依赖未入库的 `.git/hooks` 文件或只能在某一操作系统运行的脚本。
- hook 使用项目技术栈已采用或适合的成熟方案，只格式化本次提交的适用文件，并把格式化结果安全带入当前提交。必须保留部分暂存状态，不能顺带提交用户未暂存的改动。
- pre-commit hook、格式化工具和 Lint 须在忽略配置中排除系统或工具自动生成目录（如 `.agents/`）及 CI 自动推送的记录文件（如 `CHANGELOG.md`、提交变更列表）、lockfile、构建产物和代码生成文件，避免误格式化或触发 CI 检查失败。
- **所有新项目**在仓库根目录维护 `.gitattributes`。根据项目实际使用的语言和文件类型，将源码文件明确设为 `text eol=lf`；不要为仓库中不存在的技术栈堆砌规则。
- 对确实要求 CRLF 的 Windows 脚本单独设置 `eol=crlf`，并将图片、字体等二进制文件标记为 `-text`。规则以仓库的实际文件为准。
- 为旧项目新增或修改换行规则时，先检查它会影响哪些已跟踪文件。除非用户明确要求，不要顺手对全仓库执行换行归一化；确实需要时，将机械性换行改动与功能改动分开。
- 新建或托管在 GitHub 的个人项目仓库，默认将 PR 合并策略设为仅启用 **Rebase 变基合并**（关闭 Merge commit 与 Squash merge），保持线性提交历史；多人协作的已有仓库不擅自修改，按需提醒。

## 版本管理与 PR 发版

- **适用范围**：面向有版本号概念的产品或项目（如开源工具、插件、npm 包、CLI、GitHub Release 产物等），默认接入自动化版本管理与 PR 发版流程。没有版本概念的内部服务不强加此流程；旧项目已稳定使用 Changesets、`semantic-release` 等方案时继续沿用，不擅自迁移。
- **默认采用 `release-please`（提交前缀算版本 + Release PR 发版）**：
  - 使用 `googleapis/release-please-action`，按 Conventional Commits 提交前缀自动计算新版本号，将版本号与 `CHANGELOG.md` 写回仓库并维护对应的 **Release PR**：
    - `fix:`（及按配置纳入的 `perf:`）→ **补丁版（Patch）**，如 `1.2.3` → `1.2.4`；
    - `feat:` → **次版本（Minor）**，如 `1.2.3` → `1.3.0`；
    - `feat!:` / `fix!:` 或提交正文含 `BREAKING CHANGE:` → **主/大版本（Major）**，如 `1.2.3` → `2.0.0`（注意：`0.x` 阶段若启用了 `bump-minor-pre-major` / `bump-patch-for-minor-pre-major`，`feat!:` 会升次版本、`feat:` 会升补丁版，正式升 `1.0.0` 前需知晓该配置影响）；
    - `docs:` / `chore:` / `refactor:` / `test:` / `ci:` / `style:` / `build:` → **默认不触发新版本**。
  - **破坏性变更与面向用户的核心改动必须用对前缀**：删除/改名公开 API、调整不兼容配置或 CLI 参数等破坏性改动必须显式加 `!` 或 `BREAKING CHANGE:`；以规则/Skill/模板本身作为发布产物的仓库，修改生效能力时也应使用 `feat:` / `fix:` 而非 `docs:`，避免漏发版或升错版本。
  - **通过合并 Release PR 触发发版**：合并 Release PR 后，由 `release-please` 自动打 Git Tag 并创建 GitHub Release；下游发布任务（如 npm OIDC 发包、插件打包上传、构建产物附加到 Release）应放在**同一个 workflow** 中，依据 `release-please` step 的 `release_created` / `tag_name` outputs 条件触发，避免默认 `GITHUB_TOKEN` 无法触发二次 workflow。
- **区分单包仓库与 Monorepo**：
  - **单包 / 单产物仓库**：维护根目录单一版本（`release-please-config.json` 中配置 `"."`）与单一 Release PR。
  - **Monorepo（如 `pnpm workspace`）**：在 `release-please-config.json` 与 `.release-please-manifest.json` 中按子包路径逐一声明可发布包，按业务需要选择各包独立版本或配置联动插件（如 `linked-versions`），确保只为有实质改动的包升版发版，不把未改动包一并误升版本。
- **默认杜绝 `github-actions[bot]` Release PR 产生 `Action required` 过期红叉**：
  - GitHub 会对 `github-actions[bot]`（默认 `GITHUB_TOKEN`）发起的 PR 触发的 `on: pull_request` workflow 启用维护者审批门禁；直接合并未审批的 Release PR 会让待审批 run 立刻过期并留下红叉（`This workflow run required approval but was not approved before it expired.`）。job 级 `if:` 过滤和 `on.pull_request.branches-ignore`（只匹配 base 分支）都无法拦截该门禁。
  - **默认配置原则（禁止留下“默认 `GITHUB_TOKEN` + 裸 `on: pull_request`”的半成品组合）**：
    - **零额外 Secret（默认使用 `GITHUB_TOKEN`）**：个人仓库或主要直推主分支的项目，**默认 `ci.yml` 仅在 `push`（如 `main`）触发**，不加裸 `on: pull_request`，从源头避免任何 `Action required` 与过期红叉；Release PR 合并入 `main` 后仍会触发完整 CI。
    - **需要 `on: pull_request` CI（如开放外部 PR 或启用分支保护）**：配套为 `release-please` 配置最小权限（`contents: write`、`pull-requests: write`）的 GitHub App Token 或 Fine-grained PAT（如 `secrets.RELEASE_PLEASE_TOKEN`），让 Release PR 上的 CI 自动跑绿；若已有仓库暂未配专属 Token，合并 Release PR 前须先批准并等待 `action_required` run 跑绿再合并（网页点 Approve and run，或调用 `gh api -X POST repos/{owner}/{repo}/actions/runs/{run_id}/approve`）。

## 选择架构和依赖

- 主力默认方向为 **TypeScript 全栈**：包管理用 **pnpm**，前端用 **React** 或 **Vue 3** + **Vite**，后端优先 **Hono**；可用 Monorepo 复用类型、验证规则和公共代码。
- 同一种语言和 Monorepo 只是默认方向。如果业务、团队或用户指定了其他技术，服从实际约束。
- 实现功能前，先检查项目中是否已有实现或依赖；没有合适方案时，优先调研成熟工具与社区生态，避免手写大量重复代码或自行造轮子。
- 选择社区方案时，不要只看 Star。还要看需求是否匹配、最近更新时间、维护活跃度、类型支持、许可证、依赖成本和技术栈兼容性。
- 只有社区方案确实比自行实现更合适，而且不会带来不合理成本时，才增加依赖。
- **默认禁止引入文档站框架**（如 Rspress、VitePress、Docusaurus、Fumadocs 等），初始化项目或 Monorepo 时不要顺手创建文档站子包，平时无需主动询问用户。
- 仅在用户明确要求时才搭建文档站；若用户提及编写文档但未说明形式，或项目强依赖人类网页交互预览（如公开 UI 组件库在线 Demo、面向非开发者的公开产品手册），在动手前先向用户确认是否需要。
