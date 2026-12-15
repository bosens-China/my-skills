---
name: chinese-article-writing
description: "Create, rewrite, polish, and proofread Chinese articles, technical blogs, documentation, READMEs, technical talks, and product/UI copy (messages, prompts, error/status notices). Enforces clean Chinese typography, terminology consistency, natural human prose without AI cliches, and clear tone. Use when writing or polishing Chinese technical content, documentation, or UI/CLI copy and messages, fixing tone inconsistency, or proofreading typos/punctuation/spacing — not for product requirement lifecycle or PRD planning management (写技术文章、润色中文博客、校对错别字和排版、统一术语与语气、去 AI 味、润色中文界面文案/提示/message)."
---

# 中文文章书写助手

用于创作、重写、润色与校对中文技术文章、博客、技术分享、说明文档，以及产品界面文案、交互提示和错误/状态 message。按任务读取对应参考文件，不要默认加载全部 references。

## 两种工作模式

### 1. 创作或重写模式

1. 明确文章类型（技术复盘、方案演进、教程、文档）与目标读者。
2. 写技术文章、博客或需要贴近作者风格时，读取 [个人写作风格与范例](./references/style-and-examples.md)。
3. 按需参考 [中文排版与校对速查](./references/formatting-rules.md)；项目文档默认不搭建 Rspress、VitePress 等文档站（优先用精简 `README.md` 与 `SKILL.md`），编写或改写 `README.md`、整套软件手册或知识库时读取 [文档体系与命名](./references/doc-structure.md)。
4. 先立骨架再展开：用真实场景或问题切入，讲清方案取舍与收益，结尾克制务实。

### 2. 润色与校对模式

1. 先通读全文或目标段落，判断作者原有语气（技术理性 / 分享叙述 / 教学说明）。
2. 读取 [中文排版与校对速查](./references/formatting-rules.md)，在不改变原意、不抹平作者声音的前提下，修复：
   - 错别字、语序拗口与重复冗余
   - 语气前后割裂（口语与书面语混用、情绪化夸张）
   - 英文大小写与缩写不统一（如 API、HTTP、i18n）、中英文空格与标点混用
   - 同一概念术语前后不一致
3. 校对完成后，简明列出主要修改类别，方便作者核对。

## 核心写作红线

- **先保原意，再提质感**：清晰、准确、克制、一致，不为显得“正式”而改写作者核心观点。
- **坚决去 AI 味**：
  - 少用空洞过渡词与套话（如「值得注意的是」「总而言之」「显而易见」「不仅……而且……」「赋能/抓手/闭环」）。
  - 避免机械的三段式排比和堆砌形容词；直说结论、给具体例子或真实取舍。
  - 不用感叹号烘托情绪，技术文章默认平静、陈述、主动语态。
- **术语与格式一致**：同一概念全文只用一种叫法（首次出现可注全称或中文，后续用简称）；中英文间距、数字格式和标点风格全文统一。

## 按需读取参考文件

- [个人写作风格与范例](./references/style-and-examples.md)：写技术博客、长文或技术分享，需要参考作者结构节奏与叙述语气时读取。
- [中文排版与校对速查](./references/formatting-rules.md)：润色、校对或检查标题、空格、句子、段落、数字与标点规范时读取。
- [文档体系与命名](./references/doc-structure.md)：编写或改写项目 `README.md`，或规划整套软件手册、知识库目录与文档命名时读取。
