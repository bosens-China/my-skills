# PRD 行数审计、拆分与旧 Phase 迁移

## 审计并按语义拆分 PRD

把单个 PRD 正文文件的 **400 物理行** 作为必须审计的软上限（不作为拆分的唯一触发条件；语义独立且可单独演进的模块可提前拆分）。

1. 修改 PRD 后检查相关正文文件的物理行数（`TODO.md` 和 `index.md` 不扫描也不拆分）。
2. 接近或达到 400 行时进行全量 PRD 行数扫描：
   - 若环境中已安装 `file-line-audit` 技能，优先调用其二进制扫描 `docs` 下的 PRD 正文，例如：
     ```bash
     <line-audit-bin> docs --ext md --exclude index.md --exclude TODO.md --threshold 400
     ```
   - 若未安装 `file-line-audit`，直接使用常规行数统计命令（如 `wc -l`）检查 `docs/PRD.md`、`docs/prd/**/*.md`、`docs/plans/**/PRD.md`、`docs/plans/**/prd/**/*.md`、`docs/work/**/PRD.md`、`docs/work/**/prd/**/*.md`。
3. **先减脂再拆分**：删除重复描述、过时方案、已完成施工过程和属于用户文档/代码的细节。
4. 精简后仍超过 400 行时，按领域或完整产品主题拆分，严禁按固定行号切分或命名 `PRD-part-1.md`、`requirements-part-2.md`：
   - 现行 PRD：模块文件放入 `docs/prd/<topic>.md`，根 `docs/PRD.md` 保留产品地图和跨模块决策。
   - 未来计划与进行中需求：子主题文件放入同级 `prd/<topic>.md`，根 `PRD.md` 保留概览和内部导航。
5. 拆分完成后重新检查行数，确认所有 PRD 正文文件均未超过 400 行，且所有内部链接有效。

## 迁移旧 Phase / 历史 PRD 文档

仅在取得用户明确授权后执行，不得擅自拼接或删除历史目录：

1. 将当前仍成立的行为、原因和边界合入现行 PRD（`docs/PRD.md` 或 `docs/prd/`）。
2. 将已成型但未开始的有效需求移入 `docs/plans/<slug>/`；将正在实施的需求移入 `docs/work/<slug>/` 并补齐交接型 `TODO.md`。
3. 将 API、配置和操作步骤移至权威用户文档，PRD 中仅保留链接。
4. 清理已完成任务、验收快照、临时 Spike、过时需求和被替代方案。
5. 对代码仍存在但产品承诺不明确的历史行为，逐项向用户确认后再决定去留，绝不无声丢弃。
6. 确认 `docs/index.md`、模块导航、计划依赖与所有链接无误后，删除已被吸收的旧阶段目录。
