---
name: file-line-audit
description: Audit oversized source files in a repository for interactive reviews, post-change / pre-commit self-checks, and CI gates. Supports intuitive directory/file targets with extension filters, advanced include globs, .gitignore + extra exclude rules, JSON config files, and markdown/json/github outputs with optional non-zero CI exit codes. Use after completing a development stage or larger code changes, before committing, or when asked to find long files, review file-length distribution, identify split/refactor candidates, analyze technical debt, or set up a CI file-length check (阶段完成/提交前检查变更文件行数、扫描超长文件、统计代码行数、找大文件拆分、配置 CI 行数卡点).
license: MIT
compatibility: Requires a bundled binary from scripts/ matching the host OS and CPU architecture (Windows amd64, Linux amd64, Linux arm64, macOS amd64, macOS arm64). Does not require git to be installed.
metadata:
  author: github.com/bosens-China
---

# File Line Audit

审计仓库中的超长源码文件，只返回物理行数大于等于阈值的文件。默认适合 Agent 交互式排查（退出码 `0`），加上 `--fail` 即可直接用于 CI 卡点（超标退出码 `2`）。

## 二进制选择

从当前 skill 目录的 `scripts/` 下选择匹配宿主系统的可执行文件（下文中 `<bin>` 指代该二进制的绝对路径）：

- Windows amd64: `scripts/line-audit-windows-amd64.exe`
- Linux amd64: `scripts/line-audit-linux-amd64`
- Linux arm64: `scripts/line-audit-linux-arm64`
- macOS amd64: `scripts/line-audit-darwin-amd64`
- macOS arm64: `scripts/line-audit-darwin-arm64`

Linux / macOS 首次运行前确保具备执行权限：

```bash
chmod +x <bin>
```

## 执行步骤

1. 先查看目标仓库的目录结构、语言栈，以及是否已有 `.line-audit.json` 等配置文件。
2. 优先使用直观的位置路径 + `--ext` 限定扫描范围（例如 `src apps --ext ts,tsx`）；涉及复杂路径通配时再使用 `--include`。
3. 如未处在仓库根目录，传 `--root <repo_dir>`，确保仓库 `.gitignore` 和相对路径正确生效。
4. 仅在 `.gitignore` 未覆盖时补充 `--exclude`（如 `dist/`、`*.generated.ts`）。
5. Agent 日常分析直接运行（默认 `markdown` 输出、退出码 `0`）；需要脚本处理时用 `--format json`；为仓库配置 CI 卡点时加 `--fail`（GitHub Actions 可配 `--format github`）。

## 常用示例

### Agent 交互式排查

```bash
# 扫描指定目录的 ts / tsx（默认阈值 400）
<bin> src apps --ext ts,tsx

# 指定阈值并额外排除测试文件
<bin> src/components --ext tsx --threshold 300 --exclude "*.test.tsx"

# 不指定目录，按后缀扫描整个仓库
<bin> --ext go --threshold 500

# 使用高级 glob（兼容原有方式）
<bin> --include "packages/*/src/**/*.{ts,tsx}" --exclude "dist/"

# 复用项目配置文件，但临时只查单个子目录
<bin> --config .line-audit.json src/auth

# 阶段完成或提交前自查：仅检查本次新增/修改的非测试源码文件（400 行提醒线，不动历史老文件）
<bin> src/a.ts src/b.tsx --threshold 400 --exclude "*.test.*" --exclude "*.spec.*"
```

### CI 卡点用法

```bash
# 命令行直接卡点，并在 GitHub PR 页面行内标红
<bin> src apps --ext ts,tsx --threshold 400 --fail --format github

# 配合仓库根目录 .line-audit.json 使用
<bin> --config .line-audit.json --fail

# 只检查指定文件列表（如 PR 变更文件）
<bin> src/a.ts src/b.tsx --ext ts,tsx --threshold 400 --fail
```

### 配置文件示例（`.line-audit.json`）

```json
{
  "threshold": 400,
  "paths": ["src", "apps"],
  "ext": ["ts", "tsx"],
  "exclude": ["dist/", "**/*.generated.ts"]
}
```

也支持用 `--json '{...}'` 传入同样的内联 JSON 对象。

## 参数说明

所有带值参数均支持 `--flag value` 和 `--flag=value` 两种写法。

| 参数 | 简写 | 说明 |
|---|---|---|
| `[paths...]` | — | 要扫描的目录或文件（相对仓库根目录，可传多个） |
| `--ext <exts>` | `-x` | 扩展名过滤，支持逗号分隔或重复传入（写 `ts,tsx` 或 `.ts` 均可） |
| `--include <glob>` | `-i` | 高级 glob 规则（可重复，与位置路径组合时取并集） |
| `--exclude <rule>` | `-e` | 额外忽略规则，`.gitignore` 语法（可重复；与配置文件叠加） |
| `--threshold <n>` | `-t` | 物理行数阈值，默认 `400` |
| `--fail` | — | 开启 CI 卡点：存在超标文件时以退出码 `2` 结束 |
| `--format <type>` | — | 输出格式：`markdown`（默认）、`json`、`github` |
| `--root <dir>` | `-r` | 仓库根目录，默认当前目录 `.` |
| `--config <file>` | `-c` | 从 JSON 文件读取配置；命令行单值与范围参数覆盖配置，`--exclude` 叠加 |
| `--json <object>` | `-j` | 内联 JSON 配置 |
| `--help` | `-h` | 显示帮助 |

范围组合规则：
- `paths` + `--ext`：只扫目标路径下匹配后缀的文件。
- `--include` + `--ext`：只扫匹配 glob 且符合后缀的文件。
- 仅 `paths`：扫目标路径下全部非二进制、未被忽略的文本文件。
- 仅 `--ext`：扫整个仓库中匹配后缀的文件。
- `paths`、`--ext`、`--include` 至少提供一种；显式传入的目标路径不存在时会直接报错。

## 退出码与输出格式

- **退出码**：`0` 正常（未超标，或未启用 `--fail`）；`1` 参数/配置/运行错误；`2` 启用 `--fail` 且存在超标文件。
- **`markdown`（默认）**：
  ```text
  # File Line Audit

  ## Files Over Threshold (>= 400 lines)

  - src/example.ts 512
  ```
- **`json`**：`{"threshold": 400, "count": 1, "files": [{"path": "src/example.ts", "lines": 512}]}`
- **`github`**：`::error file=src/example.ts,line=1::src/example.ts has 512 lines (threshold: 400)`（无超标时无输出）

## 行为与限制

- 只统计物理行数（不区分代码、注释和空行）；末尾没有换行符的最后一行也会计入。
- 内置纯 Go `.gitignore` 解析（支持根目录与嵌套 `.gitignore`），不依赖本机安装 `git`。
- 自动跳过 `.git/` 目录和二进制文件。
