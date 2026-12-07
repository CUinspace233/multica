# 同步 upstream 指南（fork 维护 SOP）

fork: `CUinspace233/multica` ← upstream: `multica-ai/multica`

本文档记录 fork 相对 upstream 的全部改动位置（"改动地图"）、防冲突约定，
以及每次同步的操作流程。遵循这些约定后，同步的冲突面收敛到少数几处
**几行的锚点**，而不是几百行的功能文件。

最后全面核对：2026-12-03，同步到 upstream v0.14.0（30d2aff58）。

## 一、防冲突约定（改代码前先读这节）

1. **fork 新功能全部放 fork 自己的文件**。upstream 拥有的文件只允许
   "锚点级"改动（几行注册/接线代码），并在下方改动地图登记。
2. **fork 数据库迁移一律用 2000+ 编号**（`server/migrations/2001_*` 起）。
   upstream 的迁移序号 2026-12 时到 762，每年增长约 100；2000 段够用
   十年以上。迁移内容必须幂等（`IF NOT EXISTS`），因为历史上改过号，
   旧库的 `schema_migrations` 里留着多个旧编号记录，runner 会重放。
3. **fork 的 sqlc 查询只写进 `server/pkg/db/queries/admin.sql`**，
   生成的代码在 `generated/admin.sql.go`。不要往 `user.sql` /
   `runtime.sql` / `workspace.sql` 等 upstream 文件里追加查询。
   重新生成必须用 CI 固定的版本：`make sqlc`（sqlc v1.31.1）。
   本机 `sqlc` 命令（v1.27.0）与 CI 不一致，不要直接用。
4. **fork 前端 API 调用走 upstream 提供的 `api.request()`**
   （`packages/core/api/client.ts`），不要改 client.ts 本身。
5. **i18n：`packages/views/locales/<locale>/admin.json` 必须九个语言
   全部存在**（en / zh-Hans / zh-Hant / ko / ja / ru / fr / es / pt-BR），
   且在对应 `<locale>.ts` 里注册。否则 `parity.test.ts` 和
   `copy-hygiene.test.ts` 会挂。CJK 语言用 `_other` 复数即可。
6. 同步后本地 typecheck 前先跑 `pnpm exec next typegen`（apps/web/ 里），
   否则 `next-env.d.ts`（untracked）缺失会导致 svg/png 模块声明报错——
   这是环境产物问题，不是代码问题。

## 二、fork 改动地图（同步时的冲突排查清单）

### fork 自己的文件（不会和 upstream 冲突，除非同名文件撞车）

| 路径 | 内容 |
| --- | --- |
| `server/internal/handler/admin.go` | 全局 admin API（/api/admin/*）+ RequireSuperuser 中间件 |
| `server/pkg/db/queries/admin.sql` | 全部 fork SQL 查询 |
| `server/pkg/db/generated/admin.sql.go` | sqlc 生成物 |
| `server/migrations/2001_user_is_admin_and_disabled.*` | user.is_admin / disabled_at |
| `server/migrations/2002_runtime_allowlist.*` | 注册允许名单表 |
| `apps/web/app/(admin)/**` | /admin 页面（layout 守卫、四个 Tab、状态条） |
| `apps/web/lib/api/admin.ts` | admin API 类型封装 |
| `docs/selfhost/deploy/github-actions.md` | CI 部署文档 |
| `docs/selfhost/deploy/nginx-realtime.md` | nginx WS/SSE 配置文档 |
| `docs/selfhost/sync-upstream.md` | 本文档 |
| `docker-compose.fork-build.yml` | 本地构建镜像的 compose 覆盖 |
| `.github/workflows/deploy-selfhost.yml` | main push → SSH reload |

### upstream 文件上的锚点（同步时冲突几乎只发生在这里）

| 文件 | 锚点内容 |
| --- | --- |
| `server/cmd/server/router.go` | allowlist 预热（`if pool != nil` 块）+ `/api/admin/*` 路由组挂载（两处，各约 30 行） |
| `server/internal/handler/handler.go` | `Handler.Allowlist` 字段（约 6 行） |
| `server/internal/handler/auth.go` | `UserResponse` 的 is_admin/disabled/disabled_at 三字段；`issueJWT` 的两个 claims；`GetMe` 的防御性 JWT 刷新块；`checkSignupAllowed` 的 allowlist 前置检查 |
| `server/internal/auth/session.go` | `RenewSessionToken` 保留 is_admin/disabled claims（约 10 行） |
| `server/internal/middleware/auth.go` | disabled 拒绝 + claims context（claimsContextKey / ClaimsFromContext / IsAdminFromContext / UserIDFromContext，约 60 行，集中在文件尾） |
| `server/cmd/migrate/main.go` | 无 fork 条目（2001/2002 无并发索引）。同步时确认 upstream 自己的条目完整即可 |
| `server/internal/handler/workspace_delete_manifest_test.go` | `"runtime_allowlist": workspaceDeleteKeep` 一行 |
| `packages/core/types/workspace.ts` | `User.is_admin?/disabled?/disabled_at?` 三字段 |
| `packages/core/workspace/queries.ts` | `workspaceListOptions` 的 `staleTime` + `placeholderData`（防列表缓存清空闪屏，约 10 行） |
| `packages/views/layout/account-menu.tsx` | ShieldCheck import + `{user?.is_admin && (...)}` 菜单项（约 15 行） |
| `packages/views/i18n/resources-types.ts` | admin.json import + `I18nResources.admin` 条目 |
| `packages/views/locales/<locale>.ts` × 9 | admin.json import + `admin:` 条目（各 2 行） |
| `apps/web/package.json` | `sonner` 依赖一行 |
| `pnpm-lock.yaml` | 由 sonner 引入的差异，同步后 `pnpm install --no-frozen-lockfile` 重新生成 |

### 已放弃的 fork 改动（upstream 已内置等价物，勿再打补丁）

- `sidebar.tsx` 的 `useSidebarSafe` 补丁 —— upstream 自己实现了。
- `dashboard-layout.tsx` 的 SidebarProvider 外移重构 —— upstream 的
  AppRail 新 shell 结构完全不同，问题如复现需按新结构重新评估。
- `app-sidebar.tsx` 的 admin 入口 —— app-sidebar 已被 upstream 删除，
  入口已搬到 AccountMenu。

## 三、同步流程

```bash
cd /opt/multica-src
git fetch upstream --tags && git fetch fork
git checkout -b sync/upstream-$(date +%Y%m%d) fork/main
git merge upstream/main
# 冲突只应出现在"改动地图"的锚点文件里，逐个处理：
#   - 布局/导航类：跟随 upstream 新结构，把 fork 入口搬到新位置
#   - Go 接口不兼容：以 upstream 新签名为准，改 fork 侧调用
#   - generated/*.go：一律 checkout --theirs，之后 sqlc 重新生成
cd server && /opt/go/bin/go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate
git add -A && git commit   # merge commit
```

验证清单（全部通过再 push）：

```bash
# Go
cd server && /opt/go/bin/go build ./... && /opt/go/bin/go vet ./...
/opt/go/bin/go test ./internal/migrations/ ./cmd/migrate/ ./internal/handler/
# 全量测试在本机（root）会有一批 agent 运行时测试失败，属环境限制
# （claude CLI 拒绝 root 下 bypassPermissions），加 IS_SANDBOX=1 可过：
IS_SANDBOX=1 /opt/go/bin/go test ./... -count=1
# 前端
pnpm install --no-frozen-lockfile
cd apps/web && pnpm exec next typegen && pnpm exec tsc --noEmit
cd ../packages/views && pnpm exec tsc --noEmit && pnpm exec vitest run locales/
```

Push 与 PR（开到 fork 自己的 main，不是 upstream）：

```bash
git push fork sync/upstream-YYYYMMDD
gh pr create --repo CUinspace233/multica --base main \
  --head sync/upstream-YYYYMMDD --title "sync upstream vX.Y.Z" --body "..."
```

PR 合并（merge，不用 squash/rebase）后，GitHub Actions
（`deploy-selfhost.yml`）会自动 SSH 到服务器跑
`multica-build-and-reload.sh` 重建镜像并重启 backend/frontend。
手动等价操作：`sudo /opt/multica/bin/deploy.sh`。

### 数据库注意

- 2001/2002 用 `IF NOT EXISTS` 幂等；旧库 `schema_migrations` 里残留的
  134/135/225/227/273/275/433/434/435 历史编号无害。
- upstream 的 134（DROP CONSTRAINT IF EXISTS + ADD）与 135
  （CREATE INDEX CONCURRENTLY IF NOT EXISTS）重放安全，fresh 编号会
  在下次部署时自动补录，无需手工 SQL。（2026-12-07 v0.14.0 部署实测：
  134/135/2001/2002 全部自动落地。）
- 万一未来某个 upstream 迁移在旧库上重放失败（改号场景）：
  内容已通过旧编号应用过的，手工往 `schema_migrations` 插一行该版本号
  即可跳过。

### 构建资源（2026-12-07 实测）

本机构建器是 7.6GB 内存 VPS。v0.14.0 起 `next build` 的类型检查超过
Node 的 cgroup 派生默认堆，`Dockerfile.web` builder stage 用
`NODE_OPTIONS=--max-old-space-size=5120` 显式放宽；同时宿主机挂了
4GB 构建 swap（`/swapfile-build`，已写入 fstab）。构建前若系统可用
内存 + swap 不足 ~9GB 会再 OOM（特征：`Failed to type check` +
`Ineffective mark-compacts near heap limit`）。

注意 deploy.sh 会 `git reset --hard fork/main`，任何本地改动必须
**先 push 到 fork main 再跑 deploy.sh**，否则会被冲掉。

## 四、自动同步脚本

`/root/.hermes/scripts/sync-multica/sync.sh`（周日 cron）：干净时自动
push 分支 + 开 PR 到 fork；冲突时 abort 并生成报告
`/tmp/multica-sync-report-YYYYMMDD.md`。它不做任何冲突解决——按本文档
第三节手工处理。

### 已知平台问题（2026-12-07）

GitHub 已将本仓库的 Actions 整体挂起（手动 dispatch 报
`HTTP 422: Actions has been disabled for this repository`），因此
PR 合并后 `Deploy selfhost` 不会自动跑，schedule CI 也自 10-22 停了。
需在 Settings → Actions 重新启用；在那之前合并 PR 后手动跑
`sudo /opt/multica/bin/deploy.sh`。

## 五、部署目录的 compose 模板（2026-12-07 教训）

`/opt/multica/docker-compose.selfhost.yml` 是源码模板的**部署副本**，
`deploy.sh` 不会自动同步它。v0.14.0 升级时副本还停在 8 月版本，导致
`MULTICA_WEIXIN_SECRET_KEY` 等新变量不透传（容器里 env 缺失，集成永远
"disabled"，即使 .env 已配置）。每次同步后手动同步模板：

```bash
cp /opt/multica-src/docker-compose.selfhost.yml /opt/multica/docker-compose.selfhost.yml
```

**同步后必须重新加回 redis 服务块**：upstream 新模板删除了 redis 服务
（默认 REDIS_URL 指向外部实例），但本部署的 realtime 走本地 redis
（`REDIS_URL=redis://redis:6379/0`），而 multica-stack 的 ExecStart 带
`--remove-orphans`——模板里没有 redis 服务块的话，下次宿主机重启会把
redis 容器当孤儿删掉，realtime 断线。部署副本里已带标注
"deployment-local addition" 的 redis 块，`grep '^  redis:'` 确认它还在。

新增渠道/功能配置的通用流程：`.env` 加变量（各渠道 key 用
`openssl rand -base64 32`）→ 确认 compose 模板透传该变量 →
`systemctl reload multica-stack` → backend 日志确认
"xx integration enabled"。
