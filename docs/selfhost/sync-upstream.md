# 同步 upstream 指南（fork 维护 SOP）

fork: `CUinspace233/multica` ← upstream: `multica-ai/multica`

本文档记录 fork 相对 upstream 的全部改动位置（"改动地图"）、防冲突约定，
以及每次同步的操作流程。遵循这些约定后，同步的冲突面收敛到少数几处
**几行的锚点**，而不是几百行的功能文件。

最后全面核对：2026-12-16，同步到 upstream v0.16.0（e0adbc702）。

## 一、防冲突约定（改代码前先读这节）

1. **fork 新功能全部放 fork 自己的文件**。upstream 拥有的文件只允许
   "锚点级"改动（几行注册/接线代码），并在下方改动地图登记。
2. **fork 数据库迁移一律用五位的 90000 段编号**（`90001_*` 起，
   目前用到 90001–90004），内容必须幂等（`IF NOT EXISTS`），因为改号后
   旧库的 `schema_migrations` 里留着旧编号记录，runner 会按新编号重放。
   - **不要再改号。** runner 和 sqlc 都按**字符串**顺序排文件，不是按
     数值。90001 开头的编号排在所有 upstream 迁移之后（唯一的例外是
     某个 upstream 迁移号恰好是 fork 编号的前缀，如 900、9000，它会排到
     fork 之后；只要它不改写 `user` 表就无影响）。
   - 以前的 2001 段是错的：`"2001_..."` 字符串序落在 200 和 201 之间，
     全新库上会插在 upstream 序列中间；而且 upstream 的迁移号实际是
     **每天约 4 个**（572 @ 2026-10-14 → 762 @ 2026-12-02 → 832 @
     2026-12-15），一年左右就会撞上 2001。到 90001 约需 49 年。
   - **upstream 的迁移 lint（2026-12-09 起，`internal/migrations`
     的测试会挂）**：114 以后的迁移不能有外键 / `REFERENCES` / 级联
     （关系放在应用层维护）；每个 `CREATE INDEX` 必须
     `CONCURRENTLY`，且**独占一个单语句文件**；每个并发建索引的迁移
     还要在 `server/cmd/migrate/main.go` 的 `concurrentIndexCleanups`
     登记——fork 的条目加在 map **末尾**（upstream 在开头插入新条目）。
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
| `server/migrations/90001_user_is_admin_and_disabled.*` | user.is_admin / disabled_at（只加列） |
| `server/migrations/90005_drop_runtime_allowlist.*` | 删除已下线的注册允许名单表（见第三节"注册闸门"）。编号 90002 已空出，不要复用 |
| `server/migrations/90003_user_is_admin_idx.*`、`90004_user_disabled_at_idx.*` | 两个 `CONCURRENTLY` 索引，各占一个单语句文件 |
| `server/internal/middleware/claims_fork.go` | JWT claims 上下文辅助函数（`ClaimsFromContext` / `IsAdminFromContext` / `UserIDFromContext`） |
| `apps/web/app/(admin)/**` | /admin 页面（layout 守卫、三个 Tab、状态条） |
| `apps/web/lib/api/admin.ts` | admin API 类型封装 |
| `docs/selfhost/deploy/github-actions.md` | CI 部署文档 |
| `docs/selfhost/deploy/nginx-realtime.md` | nginx WS/SSE 配置文档 |
| `docs/selfhost/sync-upstream.md` | 本文档 |
| `docker-compose.fork-build.yml` | 本地构建镜像的 compose 覆盖 |
| `.github/workflows/deploy-selfhost.yml` | main push → SSH reload |

### upstream 文件上的锚点（同步时冲突几乎只发生在这里）

| 文件 | 锚点内容 |
| --- | --- |
| `server/cmd/server/router.go` | `/api/admin/*` 路由组挂载（约 25 行）。其中 `SignupOpen` 按 `ALLOW_SIGNUP` 加名单计算：配了名单时状态条的"注册"显示为关闭 |
| `server/internal/handler/auth.go` | `UserResponse` 的 is_admin/disabled/disabled_at 三字段；`issueJWT` 的两个 claims；`GetMe` 的防御性 JWT 刷新块 |
| `server/internal/auth/session.go` | `RenewSessionToken` 保留 is_admin/disabled claims（约 10 行） |
| `server/internal/middleware/auth.go` | `Auth` 函数里的 disabled 拒绝块，加一行 `r = r.WithContext(context.WithValue(r.Context(), claimsContextKey{}, claims))`。辅助函数已移到 fork 自己的 `claims_fork.go`——不要再往本文件末尾追加，upstream 也在文件末尾追加，必然冲突（2026-12-16 实际发生） |
| `server/cmd/migrate/main.go` | `concurrentIndexCleanups` map **末尾**的 90003 / 90004 两行（upstream 在 map 开头插入新条目，互不相扰）。fork 新增任何 `CREATE INDEX CONCURRENTLY` 迁移都必须在这里登记，否则 `TestEveryConcurrentUpBuildHasCleanup` 会挂 |
| `server/cmd/server/private_project_routes_test.go` | `routeParamsOutsideProjects` map 末尾的 `users/{id}` 一行。upstream 用这个测试清点所有路由参数：fork 新增任何带路径参数的接口都要在这里（或 `projectScopedRouteParams`）归类，否则 CI 的 backend-tests 挂 |
| `packages/core/types/workspace.ts` | `User.is_admin?/disabled?/disabled_at?` 三字段 |
| `packages/core/workspace/queries.ts` | `workspaceListOptions` 的 `staleTime` + `placeholderData`（防列表缓存清空闪屏，约 10 行） |
| `packages/views/layout/account-menu.tsx` | ShieldCheck import + `{user?.is_admin && (...)}` 菜单项（约 15 行） |
| `packages/views/i18n/resources-types.ts` | admin.json import + `I18nResources.admin` 条目 |
| `packages/views/locales/<locale>.ts` × 9 | admin.json import + `admin:` 条目（各 2 行） |
| `apps/web/package.json` | `"sonner": "catalog:"` 一行。必须走 catalog，钉版本号会被 `check-dependency-catalog` 拒绝 |
| `pnpm-lock.yaml` | 由 sonner 引入的差异，合并后先试 `pnpm install --frozen-lockfile`，报锁文件过期再 `--no-frozen-lockfile` 重新生成 |
| `server/pkg/db/generated/models.go`、`user.sql.go` | **不要手工合并**：取 upstream 版本后用 sqlc 重新生成。与 upstream 的差异应当只有 fork 的列（`is_admin` / `disabled_at`）和 `RuntimeAllowlist` 结构体，差异变大说明生成器版本或迁移有问题 |

### 已放弃的 fork 改动（upstream 已内置等价物，勿再打补丁）

- `Dockerfile.web` 的 `ENV NODE_OPTIONS=--max-old-space-size=5120` ——
  upstream 自己给 web 构建加了 `RUN NODE_OPTIONS=--max-old-space-size=6144`
  （17f0be3af，2026-12-08），fork 的那行已多余，2026-12-16 删除。
  `Dockerfile.web` 现在与 upstream 完全一致，宿主机的构建 swap 仍然需要
  （见下"构建资源"）。
- `apps/web/public/images/feature-bg-3.webp` 的 fork 压缩版 —— upstream
  已把该图当孤儿资源删除（72d37ea06），没有任何引用，跟随删除。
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
# 先确认 upstream 的 Makefile 里 `make sqlc` 钉的版本没变，再用同一版本：
cd server && /opt/go/bin/go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate
git add -A && git commit   # merge commit
```

merge commit 只放冲突解决。fork 侧为适配 upstream 新规则而做的改动
（2026-12-16 是迁移重编号 + claims 辅助函数外移）单独提交，便于单独
review 和回滚。

验证清单（全部通过再 push）：

```bash
# Go
cd server && /opt/go/bin/go build ./... && /opt/go/bin/go vet ./...
# internal/migrations 是 upstream 的迁移 lint：fork 的迁移不符合新规则会在这里挂
IS_SANDBOX=1 /opt/go/bin/go test ./internal/migrations/ ./cmd/migrate/ \
  ./internal/middleware/ ./internal/auth/ ./cmd/server/ ./internal/handler/ -count=1
# 全量测试在本机（root）会有一批 agent 运行时测试失败，属环境限制
# （claude CLI 拒绝 root 下 bypassPermissions），加 IS_SANDBOX=1 可过；
# execenv 的 TestMigrateHermesTaskMemoriesFailureKeepsSource 在 root 下必挂
IS_SANDBOX=1 /opt/go/bin/go test ./... -count=1
# 带数据库的测试在没设 DATABASE_URL 时会被静默跳过，本地全绿不代表 CI 会绿
# （2026-12-16 就这样漏了一个路由清点测试）。本机跑法：postgres 端口没发布到
# 宿主机，先起一个只绑 127.0.0.1 的临时转发，再用仓库根 .env 里的
# DATABASE_URL——它必须指向 multica_test，不是生产库：
socat TCP-LISTEN:5432,bind=127.0.0.1,reuseaddr,fork TCP:<postgres 容器 IP>:5432 &
export DATABASE_URL="$(grep -E '^DATABASE_URL=' .env | cut -d= -f2-)"
(cd server && /opt/go/bin/go run ./cmd/migrate up)      # 先把测试库迁到当前版本
IS_SANDBOX=1 /opt/go/bin/go test ./... -count=1         # 跑完 kill 掉 socat
# 前端
pnpm install --frozen-lockfile        # 能冻结安装就不用重新生成锁文件
cd apps/web && pnpm exec next typegen && pnpm exec tsc --noEmit
cd ../packages/views && pnpm exec tsc --noEmit && pnpm exec vitest run locales/
```

**同步后必须对 fork 自己的前端文件跑 lint 和脚本检查。** upstream 的规则
一直在加，fork 的文件隔一段时间就会撞上新规则，而 tsc 发现不了：

```bash
# apps/web 下：pnpm exec eslint "app/(admin)" lib/api/admin.ts
# packages/views 下：pnpm exec eslint layout/account-menu.tsx i18n/resources-types.ts locales/*.ts
pnpm test:scripts && pnpm knip
for s in check-ui-wildcard-exports check-ui-radius-tokens check-ui-visual-tokens \
         check-ui-reduced-motion check-ui-transition-properties check-ui-focus-outlines \
         check-test-cache-inputs check-dependency-catalog; do node scripts/$s.mjs; done
```

2026-12-16 的教训：upstream 删掉了 `lucide-react` 这个直接依赖并禁止导入，
fork 的 admin 页面还在用。tsc 和构建都不会报错——`.npmrc` 的
`shamefully-hoist=true` 把别的依赖间接带进来的 `lucide-react@1.61.0`
提升到了根 `node_modules`，所以照样能解析到，靠这个解析很脆弱——只有
eslint 会红。图标只能从 `@multica/ui/icons` 导入，缺的就近选一个现有的，
不要引入图标库。

Push 与 PR（开到 fork 自己的 main，不是 upstream）：

```bash
git push fork sync/upstream-YYYYMMDD
gh pr create --repo CUinspace233/multica --base main \
  --head sync/upstream-YYYYMMDD --title "sync upstream vX.Y.Z" --body "..."
git checkout main      # 部署脚本会在 /opt/multica-src 里 reset --hard fork/main
```

动了迁移时，部署前在演练库上跑一遍真实 runner（对 live 库只读，所有写入
都在临时库；v0.16.0 同步时克隆库升级、空库全新安装、fork 迁移 down → up
往返三步都过）：

```bash
pq() { docker exec multica-postgres-1 psql -U multica "$@"; }
pq -d postgres -c "CREATE DATABASE mc_rehearsal_live;" -c "CREATE DATABASE mc_rehearsal_fresh;"
docker exec multica-postgres-1 pg_dump -U multica -Fc multica \
  | docker exec -i multica-postgres-1 pg_restore -U multica -d mc_rehearsal_live --no-owner --no-privileges
(cd server && CGO_ENABLED=0 /opt/go/bin/go build -o /tmp/mc-rehearsal/migrate ./cmd/migrate)
# DATABASE_URL 从 /opt/multica/.env 取并把库名换成演练库，不要打印出来
docker run --rm --network multica_default --entrypoint /app/migrate \
  -v /tmp/mc-rehearsal/migrate:/app/migrate:ro \
  -v "$PWD/server/migrations:/app/migrations:ro" \
  -e DATABASE_URL="$URL" -w /app multica-backend:dev up     # 两个库各跑一次
pq -d mc_rehearsal_live -tAc "SELECT version FROM schema_migrations WHERE version ~ '^900';"
pq -d postgres -c "DROP DATABASE mc_rehearsal_live;" -c "DROP DATABASE mc_rehearsal_fresh;"
```

PR 上的 CI 会真跑（Actions 已恢复，见第四节）。红了先看是不是 fork
自己的文件引起的，再合并。

PR 合并（merge，不用 squash/rebase）后，GitHub Actions
（`deploy-selfhost.yml`）会 SSH 到服务器跑
`multica-build-and-reload.sh` 重建镜像并重启 backend/frontend，迁移在
backend 启动时自动执行。**合并前先按第五节同步部署目录的 compose 模板**
（自动部署用的就是那份副本）。手动等价操作：
`sudo /opt/multica/bin/deploy.sh`。

**Deploy selfhost 需要手动批准**：2026-12-07 起 `selfhost` 环境加了
required reviewer（CUinspace233），合并后的 run 会停在 waiting，要到
Actions → 该 run → Review deployments 里点批准才开始。注意两点：

- 这个 workflow 的并发组是 `selfhost-deploy`、`cancel-in-progress: false`，
  同一时刻只允许一个 run 处于 waiting / running。如果有旧 run 一直没人
  批准，新 run 会永远 pending。合并前先看有没有残留：
  `gh run list --workflow deploy-selfhost.yml --limit 5`，把过时的
  waiting / pending run 取消掉（`gh run cancel <id>`）。
- 部署脚本执行时才 `reset --hard fork/main`，所以批准一个旧 run 部署的
  也是当时的 main，不是那个 run 自己的 commit。

**部署后重编服务器上的 daemon。** `/usr/local/bin/multica` 不在镜像里，
deploy.sh 和自动部署都不会更新它。先确认 `agent_task_queue` 里没有
queued / dispatched / running 的任务，再按 `Dockerfile` 的方式构建：

```bash
cd server && CGO_ENABLED=0 /opt/go/bin/go build \
  -ldflags "-s -w -X main.version=$(git describe --tags --match 'v[0-9]*' --always) \
  -X main.commit=$(git rev-parse --short HEAD) -X main.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o /tmp/multica-new ./cmd/multica
cp -p /usr/local/bin/multica /usr/local/bin/multica.bak-<旧版本>
install -m 755 /tmp/multica-new /usr/local/bin/multica.new && mv -f /usr/local/bin/multica.new /usr/local/bin/multica
systemctl restart multica-daemon.service
sudo -u multica env HOME=/home/multica multica daemon status    # 确认版本和连接
```

用户 Mac 上的 daemon 是另一份，要用户自己更新。

### 数据库注意

- 90001、90003、90004 用 `IF NOT EXISTS` 幂等，90005 用 `DROP TABLE IF EXISTS`；
  旧库 `schema_migrations` 里残留的 134/135/225/227/273/275/433/434/435/2001/2002
  历史编号无害。
- 90005 删除 `runtime_allowlist` 表（注册允许名单，已下线，见下）。建它的
  迁移文件已删除，旧库里 90002 的账本行留着无害。
- 2026-12-16 在 live 库的克隆上演练过 v0.14.0 → v0.16.0：upstream
  763–832 和 fork 90001–90004 全部自动落地，数据无损；空库全新安装
  860 个迁移 3 秒跑完；fork 四个迁移 down → up 往返正常。
- 万一未来某个 upstream 迁移在旧库上重放失败（改号场景）：
  内容已通过旧编号应用过的，手工往 `schema_migrations` 插一行该版本号
  即可跳过。

### 注册闸门（2026-12-16 起用 upstream 自带配置）

fork 曾经有一个"访问控制"标签页（`runtime_allowlist` 表、`/api/admin/allowlist`
接口），用来在页面上编辑允许注册的邮箱和域名。它和 upstream 自带的
`ALLOWED_EMAILS` / `ALLOWED_EMAIL_DOMAINS` 做的是同一件事，而且名单非空时会
抢在邀请判断之前拒绝注册：被邀请的人只要不在名单上就拿不到验证码。
2026-12-16 删除，改用 upstream 的方式：

- **谁能注册**：`.env` 里的 `ALLOWED_EMAILS` / `ALLOWED_EMAIL_DOMAINS`，
  以及 `ALLOW_SIGNUP`。改完 `systemctl reload multica-stack` 生效。
- **加人**：直接在工作区发邀请。有有效邀请的人可以注册，不受名单限制。
- **谁能登录**：`ACCESS_ALLOWED_EMAILS`，对已有账号也生效。
- **谁能建工作区**：`DISABLE_WORKSPACE_CREATION` /
  `WORKSPACE_CREATION_ALLOWED_EMAILS`。
- 本部署的 `.env` 里已把原名单的域名写进 `ALLOWED_EMAIL_DOMAINS`。

### 构建资源（2026-12-07 实测）

本机构建器是 7.6GB 内存 VPS。v0.14.0 起 `next build` 的类型检查超过
Node 的 cgroup 派生默认堆。现在由 upstream 自己的 `Dockerfile.web`
（`RUN NODE_OPTIONS=--max-old-space-size=6144 ...`）解决，fork 不再改
这个文件；宿主机保留 4GB 构建 swap（`/swapfile-build`，已写入 fstab）。
构建前若系统可用内存 + swap 不足 ~9GB 会再 OOM（特征：
`Failed to type check` + `Ineffective mark-compacts near heap limit`）。

注意 deploy.sh 会 `git reset --hard fork/main`，任何本地改动必须
**先 push 到 fork main 再跑 deploy.sh**，否则会被冲掉。

## 四、自动同步脚本

`/root/.hermes/scripts/sync-multica/sync.sh`（周日 cron）：干净时自动
push 分支 + 开 PR 到 fork；冲突时 abort 并生成报告
`/tmp/multica-sync-report-YYYYMMDD.md`。它不做任何冲突解决——按本文档
第三节手工处理。

### 已知平台问题

2026-12-07 上午 GitHub 曾把本仓库的 Actions 整体挂起（手动 dispatch 报
`HTTP 422: Actions has been disabled for this repository`，schedule CI
自 10-22 停跑）。**当天下午已恢复**：12 月以来有 12 次运行记录，
push 会触发 CI，fork main 上的 CI 是绿的。合并 sync PR 不再需要手动跑
deploy.sh，但 Deploy run 要批准（见第三节的部署说明）。如果将来 Actions
又被挂起，在 Settings → Actions 重新启用，在那之前合并后手动跑
`sudo /opt/multica/bin/deploy.sh`。

## 五、部署目录的 compose 模板（2026-12-07 教训）

`/opt/multica/docker-compose.selfhost.yml` 是源码模板的**部署副本**，
`deploy.sh` 和自动部署都**不会**同步它，但 reload 用的就是这份副本。
v0.14.0 升级时副本还停在 8 月版本，导致 `MULTICA_WEIXIN_SECRET_KEY` 等
新变量不透传（容器里 env 缺失，集成永远"disabled"，即使 .env 已配置）。
每次同步后手动同步模板。模板只多了几行透传时，直接把那几行加进副本即可
（2026-12-16 同步 v0.16.0：只加了 `MULTICA_CLOUD_SERVICE_TOKEN` 一行，
改前先 `cp` 备份，改后用 `docker compose -f docker-compose.selfhost.yml
config -q` 验证）；差异大时整体覆盖再补回 redis 块：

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
