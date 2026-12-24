---
name: chinese-article-writing
description: "Create, rewrite, polish, and proofread Chinese technical articles, blogs, READMEs, documentation, talks, and substantial user-facing copy. Enforces clean Chinese typography, terminology consistency, natural prose without AI cliches, and author tone. Trigger on explicit Chinese writing/polishing requests, or selectively during the commit-time check when pending changes include substantive Chinese docs/articles/READMEs or long user-facing copy — skip during routine coding edits or for trivial short UI labels (写技术文章、润色中文博客、提交前智能润色中文文档与长文案、校对排版标点、去 AI 味)."
---

# 中文文章书写助手

用于创作、重写、润色与校对中文技术文章、博客、技术分享、正式说明文档、`README.md` 及大段面向用户的产品文案。

## 触发与智能跳过边界

1. **显式写作/润色任务**：用户要求写文章、改文档、润色中文文案时直接启用。
2. **提交代码前智能检查**（日常写业务代码时不自动打断）：
   - **介入场景**：待提交改动包含**实质性中文长文或对外核心文档**（技术文章、博客、`README.md`、正式产品文档，或包含完整句段、面向用户的长提示/引导文案）。
   - **静默跳过**：纯代码逻辑、几个字的常规按钮/表头/短状态词（如“保存成功”“加载中”）、非中文内容、配置文件或内部 `TODO` 草稿，直接跳过，不机械加载 references。

## 工作方式

- **创作或重写**：写技术文章、博客或技术分享时，先读 [个人写作风格与范例](./references/style-and-examples.md) 对齐叙事骨架与语气；规划 `README.md` 或手册目录时按需读 [文档体系与命名](./references/doc-structure.md)。
- **润色与校对**（含提交前检查）：按需对照 [中文排版与标点速查](./references/formatting-rules.md)，在不改变原意、不抹平作者声音的前提下修复拗口冗余、语气割裂、术语/大小写不一及中英间距与标点混用；涉及 `README.md` 时一并对照 [文档体系与命名](./references/doc-structure.md) 核对极简结构。

## 核心写作红线

- **先保原意，再提质感**：清晰、准确、克制，不为显得“正式”而改写核心观点。
- **坚决去 AI 味**：
  - 剔除空洞过渡词与黑话套话（如「值得注意的是」「总而言之」「显而易见」「不仅……而且……」「赋能 / 抓手 / 闭环 / 心智」）。
  - 避免机械的三段式排比与形容词堆砌；直给结论、真实场景或具体取舍。
  - 技术内容默认平静陈述语气，慎用感叹号烘托情绪。
- **术语与格式全文一致**：同一概念只用一种叫法（首次出现可注全称或中文，后续统一简称）；中英间距与标点风格保持一致。
