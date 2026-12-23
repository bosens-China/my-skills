# npm CLI 优先配置与 CI 字段映射

## 目录

- CLI 优先策略（`npm trust` + 浏览器授权）
- npmjs.com 网页入口（字段对照与专属项兜底）
- GitHub Actions 字段映射
- GitLab CI/CD 字段映射
- CircleCI 字段映射
- `npm trust` 命令映射
- Publishing access
- `package.json`
- `.npmrc` 与 CI secrets

## CLI 优先策略（`npm trust` + 浏览器授权）

对每个已经存在于 registry 的包，**默认优先通过 `npm trust` CLI 配置 Trusted Publisher**，不要默认让用户手动打开 npmjs.com 网页逐项填表：

1. 先满足前置条件：npm `>=11.15.0`、当前用户对包有 write 权限、账户已开 2FA、包至少发布过一个版本、使用受支持的 cloud-hosted CI runner。
2. 先运行 `npm whoami` 检查本地会话；若未登录或会话过期，运行 `npm login`（默认 `--auth-type=web`），把终端输出的浏览器授权链接提供给用户点击确认。
3. 在用户确认命令后，直接执行下方的 `npm trust github/gitlab/circleci` 命令；当 CLI 触发 Web 2FA 验证链接时，由用户在浏览器点击确认放行即可。
4. **仅在 CLI 无法覆盖时使用网页后台兜底**：例如需要勾选网页端独立的 **Allow npm dist-tag**、当前 CLI 版本对同一包新增第 2~10 条连接报错，或需开启网页专属的 `disallow tokens` 细分开关时，再给出精确网页链接指导用户点选该单项。

## npmjs.com 网页入口（字段对照与专属项兜底）

如需核对字段或在网页补齐 CLI 未覆盖的单项，进入：`https://www.npmjs.com/package/<package>/access`（即 `npmjs.com → Packages → <package> → Settings → Trusted publishing`）。

每个包最多可同时保留 **10 个** Trusted Publisher 连接（例如区分正式发布、预发布或不同 CI 平台）。已创建的连接不可直接修改；需要变更字段时，删除旧连接后新建。

**Allowed actions（2026-09-03 起的网页默认行为）**：

- `npm stage publish` 默认始终允许。
- 可按需独立勾选是否允许直接执行 `npm publish`。
- 可按需独立勾选 **Allow npm dist-tag**（允许 OIDC 运行 `npm dist-tag ls/add/rm`，需 npm `>=11.21.0` 或 `>=12.2.0`）。

**48 小时首次 CI 验证期限**：新建的 Trusted Publisher 必须在 **2 天（48 小时）内由绑定的 CI Workflow 实际跑通一次 OIDC 发布**（`npm publish` 或 `npm stage publish`）以绑定仓库不可变身份——**让 CI 再次触发一次发布流程发版（如合并 Release PR、推新 Tag 或 `gh workflow run` 触发 `workflow_dispatch`）即算完成激活**；本地手动 `npm publish` 不算。超时未验证会自动过期失效，只能通过 `npm trust revoke`（或网页删除）后重建。

## GitHub Actions 字段映射

假设仓库为 `acme/widgets`，入口 workflow 为 `.github/workflows/release.yml`，发布 job 使用 GitHub Environment `npm`：

| npm 网站字段 | 填写示例 | 对应来源 | 填写规则 |
|---|---|---|---|
| Provider | `GitHub Actions` | workflow 所在平台 | 选择 GitHub Actions |
| Organization or user | `acme` | `github.repository_owner` | 只填 owner，不带 `@` |
| Repository | `widgets` | `github.event.repository.name` | 只填仓库名，不填 `acme/widgets` 或 URL |
| Workflow filename | `release.yml` | `.github/workflows/release.yml` | 只填文件名；保留 `.yml`/`.yaml`；大小写完全一致 |
| Environment name | `npm` | `jobs.publish.environment` | 可选；使用时两边完全一致，不使用就留空 |
| Allowed actions | `npm stage publish`（默认允许） | workflow 中的 `npm stage publish` | 网页新建配置默认允许；先暂存、再由维护者 2FA 审批 |
| Allowed actions | `npm publish`（可选） | workflow 中的 `npm publish` | 允许直接上线时勾选 |
| Allowed actions | `Allow npm dist-tag`（可选） | workflow 中的 `npm dist-tag` | 允许管理 dist-tag 时勾选（独立权限，需 npm `>=11.21.0` 或 `>=12.2.0`） |

对应 workflow：

```yaml
permissions:
  contents: read
  id-token: write

jobs:
  publish:
    runs-on: ubuntu-latest
    environment: npm
    steps:
      - uses: actions/checkout@v6
      - uses: actions/setup-node@v6
        with:
          node-version: "24"
          registry-url: "https://registry.npmjs.org"
          package-manager-cache: false
      - run: npm ci
      - run: npm publish
```

必须对应：

- `permissions.id-token: write` 允许 GitHub 签发 OIDC token。
- `environment: npm` 对应 npm 网站的 Environment name；若网站留空，workflow 不必设置 environment。
- `repository.url` 精确指向 `acme/widgets`。
- 使用 `workflow_call` 或 `workflow_dispatch` 时，npm 会校验入口/calling workflow。填写调用入口文件名，并让父子 workflow 都有 `id-token: write`。
- workflow 文件必须位于 `.github/workflows/`。

## GitLab CI/CD 字段映射

假设项目为 `acme/platform/widgets`，顶层 CI 文件为 `.gitlab-ci.yml`，environment 为 `npm`：

| npm 网站字段 | 填写示例 | 对应来源 | 填写规则 |
|---|---|---|---|
| Provider | `GitLab CI/CD` | pipeline 所在平台 | 选择 GitLab CI/CD |
| Namespace | `acme/platform` | GitLab project namespace | 填用户、group 或 subgroup 路径，不含项目名 |
| Project name | `widgets` | GitLab project name/path | 只填项目名 |
| Top-level CI file path | `.gitlab-ci.yml` | 项目实际顶层 CI 配置 | 填完整相对路径，必须以 `.yml` 结尾 |
| Environment name | `npm` | publish job 的 `environment.name` | 可选；使用时完全一致 |
| Allowed actions | `npm stage publish`（默认） / `npm publish` / `Allow npm dist-tag` | publish job 命令 | `npm stage publish` 默认允许，其余按需独立勾选 |

对应 publish job：

```yaml
publish:
  stage: publish
  image: node:24
  environment:
    name: npm
  id_tokens:
    NPM_ID_TOKEN:
      aud: "npm:registry.npmjs.org"
    SIGSTORE_ID_TOKEN:
      aud: sigstore
  script:
    - npm ci
    - npm run build --if-present
    - npm publish
  only:
    - tags
```

必须对应：

- `NPM_ID_TOKEN.aud` 精确为 `npm:registry.npmjs.org`。
- `SIGSTORE_ID_TOKEN.aud` 为 `sigstore`，供受支持的 provenance 流程使用。
- 使用 GitLab.com shared runner；self-hosted runner 当前不受支持。
- Top-level CI file path 对应顶层配置，不是被 include 的子文件。

## CircleCI 字段映射

| npm 网站字段 | 填写内容 | 获取位置 | 填写规则 |
|---|---|---|---|
| Provider | `CircleCI` | pipeline 所在平台 | 选择 CircleCI |
| Organization ID | UUID | CircleCI Organization Settings Overview | 填 organization UUID，不填名称 |
| Project ID | UUID | CircleCI Project Settings | 填 project UUID |
| Pipeline definition ID | UUID | Project Settings → Project Setup | 填 pipeline definition UUID |
| VCS origin | `github.com/acme/widgets` | 项目的 VCS origin | 不带 `https://`，与项目来源一致 |
| Context IDs | 一个或多个 UUID | Organization Settings → Contexts | 可选；用于限制只有指定 context 的 job 能发布 |
| Allowed actions | `npm stage publish`（默认） / `npm publish` / `Allow npm dist-tag` | publish job 命令 | `npm stage publish` 默认允许，其余按需独立勾选 |

publish 步骤必须产生 `NPM_ID_TOKEN`：

```yaml
- run:
    name: Publish to npm with OIDC
    command: |
      export NPM_ID_TOKEN=$(circleci run oidc get --claims '{"aud":"npm:registry.npmjs.org"}')
      npm publish
```

使用 CircleCI cloud。CircleCI Trusted Publishing 当前不生成 npm provenance。

## `npm trust` 命令映射

使用 npm `>=11.15.0`，从已登录且启用 2FA 的维护者环境执行。`npm trust` 不接受启用 Bypass 2FA 的 granular access token，也不接受旧式用户名/密码 basic auth。

CLI 创建配置时需显式传入至少一个权限参数（`--allow-publish` 或 `--allow-stage-publish`）；若需开启 `Allow npm dist-tag` 或管理多条配置，请以 `npm trust <provider> --help` 或 npmjs.com 网站为准。

### GitHub

```bash
npm trust github @acme/widgets \
  --repo acme/widgets \
  --file release.yml \
  --env npm \
  --allow-publish
```

| CLI 参数 | npm 网站字段 |
|---|---|
| package 参数 | 当前 npm 包 |
| `--repo acme/widgets` | Organization or user + Repository |
| `--file release.yml` | Workflow filename |
| `--env npm` | Environment name |
| `--allow-publish` | Allowed actions: `npm publish` |
| `--allow-stage-publish` | Allowed actions: `npm stage publish` |
| `--registry` | npm registry；默认 `https://registry.npmjs.org/` |
| `--yes` | 跳过 CLI 确认，不改变权限含义 |

### GitLab

```bash
npm trust gitlab @acme/widgets \
  --project acme/platform/widgets \
  --file .gitlab-ci.yml \
  --env npm \
  --allow-publish
```

`--project` 使用完整 `group/subgroup/project`；网站将其拆成 Namespace 和 Project name。

### CircleCI

```bash
npm trust circleci @acme/widgets \
  --org-id <organization-uuid> \
  --project-id <project-uuid> \
  --pipeline-definition-id <pipeline-uuid> \
  --vcs-origin github.com/acme/widgets \
  --context-id <context-uuid> \
  --allow-publish
```

查看和替换配置：

```bash
npm trust list @acme/widgets
npm trust revoke @acme/widgets --id <trust-id>
```

删除配置会立即改变后续发布认证；没有用户明确授权不要执行 revoke。

## Publishing access

先通过 CI 验证一次 OIDC 发布完成 48 小时绑定激活，再收紧传统凭据权限：

1. 可先用 CLI 将包设为发布强制交互式 2FA（拒绝 bypass 2FA automation token）：
   ```bash
   npm access set mfa=publish @acme/widgets
   ```
2. 若需进一步彻底禁用一切传统 token 发布（网页专属增强项），引导用户打开 `https://www.npmjs.com/package/@acme/widgets/access`（`Package → Settings → Publishing access`），勾选：
   ```text
   Require two-factor authentication and disallow tokens
   ```

此设置禁止传统 token 发布，但不会阻止 Trusted Publisher。更严格时同时：

- Trusted Publisher 不勾选直发 `npm publish`（仅保留默认的 `npm stage publish`）。
- CI 执行 `npm stage publish`。
- 维护者通过 npmjs.com 或 CLI 使用 2FA 审批。

## 使用 OIDC 管理 `dist-tag`

当 CI 需要在不配置长期 token 的情况下调整 dist-tag（如把版本提升到 `latest` 或维护 `next`/`beta`）时：

1. 在包的 Trusted Publisher 设置中勾选 **Allow npm dist-tag**（默认关闭，与 `npm publish` 权限独立）。
2. 确保发布环境使用 npm `>=11.21.0`（v11）或 `>=12.2.0`（v12）。
3. 直接在对应 workflow 中运行 `npm dist-tag ls/add/rm`，无需传 `NODE_AUTH_TOKEN`。读取私有包的 dist-tag 同样需要此权限。

## `package.json`

推荐逐包核对：

| 字段 | 示例 | 用途与规则 |
|---|---|---|
| `name` | `@acme/widgets` | 组织包必须使用 organization scope |
| `version` | `1.2.3` | `name@version` 必须从未发布过 |
| `files` | `["dist"]` | 限制 tarball 内容 |
| `repository.type` | `"git"` | 使用 Git 仓库 |
| `repository.url` | `"git+https://github.com/acme/widgets.git"` | 必须与 Trusted Publisher 仓库精确对应 |
| `repository.directory` | `"packages/widgets"` | monorepo 包填写 package 所在相对目录 |
| `private` | `true` | 阻止发布；不要用它表示 npm 私有包 |
| `publishConfig.registry` | `"https://registry.npmjs.org/"` | 锁定发布 registry |
| `publishConfig.access` | `"public"` / `"restricted"` | 公共包/私有包 |
| `publishConfig.tag` | `"latest"` / `"next"` | 可选；控制 dist-tag |
| `publishConfig.provenance` | `false` | 仅在明确需要关闭 provenance 时使用；OIDC 默认不要设置 |

公共包示例：

```json
{
  "name": "@acme/widgets",
  "version": "1.0.0",
  "files": ["dist"],
  "repository": {
    "type": "git",
    "url": "git+https://github.com/acme/widgets.git"
  },
  "publishConfig": {
    "access": "public",
    "registry": "https://registry.npmjs.org/"
  }
}
```

私有 npm 包使用 `access: "restricted"`，不要设置 `"private": true`。

## `.npmrc` 与 CI secrets

仓库需要明确 registry 时，只写非敏感配置：

```ini
registry=https://registry.npmjs.org/
@acme:registry=https://registry.npmjs.org/
```

规则：

- 不要提交 `//registry.npmjs.org/:_authToken=...`。
- 不要全局设置 `access=public`；它可能影响其他 scope。优先逐包使用 `publishConfig.access`。
- 不要为 Trusted Publishing 添加 `NPM_TOKEN` 或 `NODE_AUTH_TOKEN`。
- 私有依赖使用只读 granular token，并只放在读取步骤：

```yaml
- run: npm ci
  env:
    NODE_AUTH_TOKEN: ${{ secrets.NPM_READ_TOKEN }}

- run: npm publish
```

发布步骤不继承该 token。

## 官方来源

- [Trusted Publishing](https://docs.npmjs.com/trusted-publishers/)
- [Staged Publishing](https://docs.npmjs.com/staged-publishing)
- [`npm trust`](https://docs.npmjs.com/cli/v12/commands/npm-trust/)
- [`package.json`](https://docs.npmjs.com/cli/configuring-npm/package-json/)
- [npm config](https://docs.npmjs.com/cli/using-npm/config/)
