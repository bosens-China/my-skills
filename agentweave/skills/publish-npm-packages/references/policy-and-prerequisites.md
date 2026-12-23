# 政策、版本、token 与执行边界

## 执行边界

- 把检查和修改发布配置视为可执行工作；远端注册表操作优先由 Agent 通过 `npm` CLI 发起，并把终端输出的浏览器授权/2FA 链接交给用户点击确认，尽量避免让用户手动去 npmjs.com 后台翻页填表。
- 只有用户明确要求实际发布或变更远端状态时，才运行 `npm publish`、`npm stage publish`、`npm access` 或 `npm trust` 创建/撤销。
- 发布前展示包名、版本、registry、访问级别和实际命令。
- 不要读取、输出、记录或提交 token。不要把真实 token 写进 `.npmrc`、workflow 或仓库文件。

## 每次重新核对

发布政策会变化。修改配置前查询 npm 官方文档：

- [Trusted Publishing](https://docs.npmjs.com/trusted-publishers/)
- [Staged Publishing](https://docs.npmjs.com/staged-publishing)
- [`npm trust`](https://docs.npmjs.com/cli/v12/commands/npm-trust/)
- [`npm stage`](https://docs.npmjs.com/cli/v12/commands/npm-stage/)
- [`npm publish`](https://docs.npmjs.com/cli/publish/)
- [Creating and viewing access tokens](https://docs.npmjs.com/creating-and-viewing-access-tokens)
- [npm authentication changes](https://github.blog/changelog/2025-12-09-npm-classic-tokens-revoked-session-based-auth-and-cli-token-management-now-available/)

以下基线核对于 2026-12-07：

- Trusted Publishing 要求 npm `>=11.5.1`、Node.js `>=22.14.0`。
- `npm trust` 和 Staged Publishing 要求 npm `>=11.15.0`。
- 通过 OIDC 管理 `npm dist-tag` 要求 npm `>=11.21.0`（v11）或 `>=12.2.0`（v12），且需在包设置中单独启用 **Allow npm dist-tag**。
- GitHub Actions GitHub-hosted runners、GitLab.com shared runners 和 CircleCI cloud 支持 Trusted Publishing。
- Self-hosted runners 当前不受支持；不要假设企业或自建 runner 可以使用 npm OIDC。
- 每个 npm 包最多可同时配置 **10 个** Trusted Publisher；但已创建的连接不可直接编辑，修改字段需删除后重建。
- 新建的 Trusted Publisher 必须在 **2 天（48 小时）内由绑定的 CI Workflow 实际完成首次成功 OIDC 发布**（`npm publish` 或 `npm stage publish`）以绑定仓库不可变身份——**让该 CI 再次触发一次发布流程跑通（如合并 Release PR、推新版本 Tag 或 `workflow_dispatch`）即算完成验证**；本地手动 `npm publish` 或 `--dry-run` 不算。超时未验证会过期失效，无法使用或编辑，只能删除/撤销后重建。
- Trusted Publisher 只能为已经存在于 registry 的包配置。

## 为什么推荐 Node.js 24

OIDC 能否工作取决于 npm CLI，而不只取决于 Node.js：

- Node.js 24（以及 Node.js 26）默认自带满足基础 OIDC 要求的 npm 11，官方示例目前使用 Node 24。
- Node.js 22 虽满足最低 Node 要求，但常自带 npm 10；npm 10 不会执行 Trusted Publishing 的 OIDC exchange。
- 使用 Node 22 时，显式安装 npm `>=11.5.1`；若使用 `npm trust` 或 Staged Publishing，安装 npm `>=11.15.0`；若使用 OIDC `npm dist-tag`，安装 npm `>=11.21.0`（或 `>=12.2.0`）。
- 若显式升级到 npm 12，注意 npm 12 收紧了安装安全默认行为（例如默认禁用生命周期脚本），在 CI 中升级前需确认对 `npm ci` 和构建步骤无影响。
- 不存在能让 npm 10 支持 Trusted Publishing 的兼容 env。给旧 npm 设置 `NODE_AUTH_TOKEN` 只是改用 token 认证。

推荐发布 job 使用：

```yaml
- uses: actions/setup-node@v6
  with:
    node-version: "24"
    registry-url: "https://registry.npmjs.org"
    package-manager-cache: false
```

必须使用 Node 22（或需要更高 npm 版本）时：

```yaml
- uses: actions/setup-node@v6
  with:
    node-version: "22.14"
    registry-url: "https://registry.npmjs.org"
    package-manager-cache: false

- run: npm install --global npm@^11.21.0
- run: node --version && npm --version
```

## Token 政策

准确区分：

- **Classic npm token**：已于 2025-12-09 永久撤销，不能恢复、继续使用或重新生成。
- **Granular access token（写权限）**：仍受支持，写 token 最长 90 天，包含两种写权限级别：
  - **Read and write (stage only)**：只能执行 `npm stage publish`，不能直接发布上线；在不支持 Trusted Publishing 的 CI 中优先作为后备方案。
  - **Read and write (publish and stage)**：可直接发布，可按需开启 Bypass 2FA（但自 2026 年 8 月起，Bypass 2FA 不再适用于账号身份或账号治理操作）。仅在既不能用 OIDC 也不能用 stage-only 时作为最后后备方案。
- **只读 granular token**：允许用于安装或查询私有包；限制到必要 package/scope，并只传给读取步骤。
- **`npm login` session（默认 `--auth-type=web` 浏览器授权）**：Agent 在本地执行 `npm login` 后，将终端打印的 npmjs.com 登录/2FA 链接交给用户在浏览器点击授权，即可产生约两小时本地会话，适合首次发布、`npm trust` 配置或交互式管理（不适合作为长期 CI secret）。

不要写“所有 npm token 都已废弃”。应写：

> npm classic token 已永久撤销；granular token 仍存在，但 CI 写 token 需要轮换且暴露面更大。支持的平台优先使用绑定具体 workflow 的 OIDC Trusted Publishing；若无法使用 OIDC，优先选用 stage-only granular token 配合人工 2FA 审批。

## OIDC 的权限范围

OIDC 支持：

- `npm publish`（需在 Trusted Publisher 中启用直发权限）
- `npm stage publish`（2026-09-03 后新建的网页配置默认允许）
- `npm dist-tag`（`ls` / `add` / `rm`，需单独开启 **Allow npm dist-tag** 且使用 npm `>=11.21.0` 或 `>=12.2.0`；读取私有包 tag 也需要该权限）

OIDC 不替代以下操作的普通认证：

- `npm install` / `npm ci` 读取私有依赖
- `npm view` / `npm access`
- `npm whoami`（不能用来验证 OIDC 配置是否生效）
- `npm stage list/view/download/approve/reject`（审批与拒绝需要维护者交互式 2FA）

私有依赖只给读取步骤只读 token；发布步骤不要传 token。
