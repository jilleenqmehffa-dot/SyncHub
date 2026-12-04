# SyncHub

SyncHub 的 SPEC-00 工程起点：React 页面通过 Vite 代理请求 Go 的 `/readyz`，Go 每次请求均探测 PostgreSQL。后续功能按 [开发计划](docs/v1-development-plan.md) 逐步实现。

## 环境要求

- Go 1.24+、Node.js 20.19+、npm、Docker Compose、Make
- 首次安装依赖需要能访问 Go module 与 npm registry

## 启动

在仓库根目录执行：

```sh
cp .env.example .env
make db-up
make migrate
make dev-seed
cd webapp && npm install && cd ..
```

再开两个终端，分别运行 `make api` 和 `make web`。访问 <http://127.0.0.1:5173>，页面应显示“数据库连接：正常”。`make db-up` 等待 PostgreSQL 的健康检查通过；迁移命令在 `server/migrations/` 运行 Goose SQL 迁移。SPEC-01 的首条迁移创建用户、会话、工作区、频道及其成员表。表结构参考 Mattermost 的 Users、Sessions、Teams、TeamMembers、Channels 和 ChannelMembers；SyncHub 使用工作区命名、蛇形字段名和 PostgreSQL 时间类型，不直接导入 Mattermost 实例数据。

`.env.example` 的凭据仅供本地开发。改动 `POSTGRES_USER`、`POSTGRES_PASSWORD` 或 `POSTGRES_DB` 时，也要同步改动 `DATABASE_URL`。数据库端口仅绑定本机。数据保存于 Compose 命名卷 `postgres_data`，`make db-down` 不删除该卷。

开发账号为 `admin`、`alice`、`bob`，密码分别取自 `.env` 的 `SYNCHUB_ADMIN_PASSWORD`、`SYNCHUB_ALICE_PASSWORD`、`SYNCHUB_BOB_PASSWORD`。`make dev-seed` 可重复运行，已有账号密码不会被重置。登录、读取会话和退出分别使用 `POST /api/v1/sessions`、`GET /api/v1/me`、`DELETE /api/v1/sessions/current`。HTTPS 代理部署时设置 `COOKIE_SECURE=true`。

## 验收健康检查

Go 服务运行时：

```sh
curl -i http://127.0.0.1:8080/healthz
curl -i http://127.0.0.1:8080/readyz
curl -i http://127.0.0.1:5173/readyz
```

三者初始应返回 `200`，其中最后一个请求经 Vite 代理。保持 Go 和 Vite 运行，执行 `make db-stop`：`/readyz` 应在约一秒内变为 `503`，页面显示“不可用”，`/healthz` 仍为 `200`。再执行 `make db-up`，`/readyz` 应恢复 `200`，页面自动恢复“正常”。停止 Go 进程后，`/healthz` 无法连接；这表示进程不再存活。

## 迁移、测试与关闭

```sh
make migrate       # 应用未执行的迁移
make migrate-down  # 回退最后一个迁移
make test          # Go 单元测试和前端 TypeScript/构建检查
make build         # 编译 Go 命令并构建前端
make db-down       # 停止并移除数据库容器，保留数据卷
```

Go 与 Vite 进程在各自终端按 `Ctrl-C` 退出。若确需删除本地数据库数据，可执行 `docker compose --env-file .env -f infra/compose.yaml down -v`。

## 路径约定

Go 服务位于 `server/`；健康检查使用根路径。未来业务 HTTP 路径使用 `/api/v1`，WebSocket 入口使用 `/ws`。Vite 已代理 `/api`、`/healthz`、`/readyz` 和 WebSocket `/ws` 到 Go 服务。
