# 推荐最小示例

## 目录

- 前置假设
- package.json
- 绑定 Trusted Publisher（CLI + 浏览器授权优先）
- GitHub Actions workflow
- 首次发布（CLI 发起 + 浏览器授权）
- Staged Publishing
- 其他 package manager

## 前置假设

本示例假设：

- 包已经完成首次发布。
- npm 包已绑定 GitHub Actions Trusted Publisher。
- 发布 job 使用 GitHub-hosted runner。
- 仓库使用 npm lockfile。

## package.json

```json
{
  "name": "@acme/example",
  "version": "1.0.0",
  "files": ["dist"],
  "repository": {
    "type": "git",
    "url": "git+https://github.com/acme/example.git"
  },
  "publishConfig": {
    "access": "public",
    "registry": "https://registry.npmjs.org/"
  }
}
```

## 绑定 Trusted Publisher（CLI + 浏览器授权优先）

在已登录（`npm whoami` 有效，否则先跑 `npm login` 让用户在浏览器点击授权）且包已存在于 registry 的前提下，直接通过 CLI 创建绑定，由用户在弹出的浏览器 2FA 链接中点击确认：

```bash
npm trust github @acme/example \
  --repo acme/example \
  --file publish.yml \
  --allow-publish \
  --yes
```

（若需开启 `Allow npm dist-tag` 等网页专属项，对应 npmjs.com 页面的 `@acme/example → Settings → Trusted publishing` 字段映射为：Provider `GitHub Actions`、Organization/user `acme`、Repository `example`、Workflow filename `publish.yml`、Environment name 留空、Allowed actions `npm publish`。）

> **48 小时首次 CI 发布激活提示**：新建配置后必须在 **2 天（48 小时）内由绑定的 CI Workflow 实际完成一次成功 OIDC 发布** 才算激活绑定（本地手动 `npm publish` 不算；**通过推新版本 Tag、合并 Release PR 或 `gh workflow run` 让 CI 再次触发一次发布流程跑通即算完成验证**），超时未跑过 CI 发布会自动过期。

## `.github/workflows/publish.yml`

```yaml
name: Publish package

on:
  push:
    tags:
      - "v*"

permissions:
  contents: read
  id-token: write

jobs:
  publish:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6

      - uses: actions/setup-node@v6
        with:
          node-version: "24"
          registry-url: "https://registry.npmjs.org"
          package-manager-cache: false

      - run: npm ci
      - run: npm run build --if-present
      - run: npm run test --if-present
      - run: npm pack --dry-run
      - run: npm publish
```

不要给最后一步传 `NPM_TOKEN` 或 `NODE_AUTH_TOKEN`。

> **与 Release PR（如 `release-please`）衔接**：若使用默认 `GITHUB_TOKEN` 在 `release-please` 合并 Release PR 后打 Tag，GitHub 不会自动触发独立的 `on: push: tags` workflow。此时应把 `publish` job 放在同一个 `release-please.yml` 中，通过 `needs: release-please` 与 `if: needs.release-please.outputs.release_created == 'true'` 衔接，并为该 job 显式授予 `id-token: write`（以及 `contents: read`），同时在 npm Trusted Publisher 中将 Workflow filename 填为该合并后的 workflow 文件名。

## 首次发布（CLI 发起 + 浏览器授权）

Trusted Publisher 不能绑定尚不存在的包。对全新公共 scoped 包，由 CLI 依次发起并在终端输出浏览器授权/2FA 链接供用户点击放行：

```bash
npm whoami || npm login   # 默认 --auth-type=web，浏览器点击确认拿 2 小时会话
npm pack --dry-run
npm publish --access public
```

首发成功后即可紧接着运行上面的 `npm trust github ...` 绑定 workflow，并提醒用户在 **48 小时内触发一次 CI 发布流程**完成首次 OIDC 验证激活。私有包将 `public` 改为 `restricted`，并确保账户或 organization 已启用付费私有包。

## Staged Publishing 变体

希望发布前人工审批时：

1. npm Allowed actions 保持默认的 `npm stage publish`，**不要勾选** `npm publish`。
2. workflow 最后一步改为：

```yaml
- run: npm stage publish
```

3. 维护者优先通过 CLI 查看并审批（`npm stage list`、`npm stage approve <stage-id>`，浏览器点击 2FA 放行），也可在 npmjs.com 的 **Staged Packages** 页批量批准。

## 其他 package manager

pnpm/Yarn 仓库继续使用原 package manager 安装和构建。确保最终发布由支持 OIDC 的 npm CLI 执行，或在采用现有发布工具前核对其 Trusted Publishing 支持；不要因为发布流程擅自替换 lockfile。
