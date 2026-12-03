# SyncHub V1 开发计划

V1 指 SyncHub 的第一个可交付版本，即此前讨论的 v0.1。项目在 WSL Ubuntu 24.04 的 `~/projects/SyncHub` 中开发。Go、Node.js、Docker Compose 和 Make 已就绪。项目目录当前为空，从 SPEC-00 开始。

## 1. 交付目标

在单节点自托管部署中，Alice 和 Bob 能分别登录同一工作区，加入频道，发送、编辑、删除消息和共享附件。在线时，其他成员无需刷新即可看到变化。断线重连后，客户端补齐离线期间的变化。频道权限同时约束历史、增量、实时订阅和附件下载。

V1 采用一个工作区、管理员创建账号、频道负责人管理成员。每个开发阶段结束时保留可运行的版本。多节点通知和跨实例共享频道分别进入 V2 和 V3。

## 2. 架构与技术选型

```mermaid
flowchart LR
    Web["React Web"] -->|"REST 读写与补拉"| API["Go HTTP API"]
    API --> App["App 业务与授权"]
    App --> Store["PostgreSQL Store"]
    Store --> DB[("PostgreSQL")]
    App --> Files["附件持久卷"]
    App -->|"事务提交后通知"| Hub["WebSocket Hub"]
    Hub -->|"频道变更通知"| Web
```

- **部署。** 单仓库、一个 Go 服务和一个 PostgreSQL 实例。开发时在 WSL 运行 Go 与 Vite，由 Compose 启动 PostgreSQL，Vite 代理 API 和 WebSocket。交付时 Go 同源提供构建后的 Web、REST 和 WebSocket，Compose 管理服务和持久卷。
- **后端。** `net/http` 负责路由，`app` 负责业务和权限，`store/postgres` 持有 SQL 与事务。业务查询使用 `pgxpool`，迁移用 Goose 和 pgx 的 `database/sql` 适配层。登录使用 Argon2id 密码哈希和 PostgreSQL 会话，WebSocket 服务端使用 Gorilla WebSocket。
- **前端。** React、TypeScript、Vite、React Router、Redux Toolkit 和 React Redux。HTTP 使用浏览器 `fetch`，实时连接使用原生 `WebSocket`。消息状态包含待发送、已确认和失败可重试。
- **测试。** Go `testing` 和 `httptest` 覆盖业务与 HTTP，Testcontainers 提供真实 PostgreSQL，Vitest 和 Testing Library 覆盖前端状态与交互，Playwright 用独立浏览器上下文模拟两位用户。

```text
SyncHub/
├── server/
│   ├── cmd/synchub/               Go 程序入口、依赖组装与退出
│   └── internal/
│       ├── api/                  路由、中间件、请求与响应
│       ├── app/                  会话、频道、消息与附件的业务规则
│       ├── model/                业务数据结构
│       ├── store/postgres/        查询、事务、SQL 迁移
│       ├── realtime/             Hub、订阅、连接发送队列
│       └── filestore/            附件文件访问
├── webapp/                       React 应用和浏览器测试
├── infra/                        Compose 配置
├── docs/                         开发与部署文档
├── Makefile
└── README.md
```

Mattermost 对照阅读顺序为 [发帖 API](https://github.com/mattermost/mattermost/blob/master/server/channels/api4/post.go)、[业务层](https://github.com/mattermost/mattermost/blob/master/server/channels/app/post.go)、[SQL Store](https://github.com/mattermost/mattermost/blob/master/server/channels/store/sqlstore/post_store.go)、[WebSocket Hub](https://github.com/mattermost/mattermost/blob/master/server/channels/app/platform/web_hub.go)。SyncHub 采用相同的职责边界，实时事件协议按下文实现。

## 3. 核心开发契约

### 数据与权限

| 表 | 关键数据和约束 |
|---|---|
| `users`、`sessions` | 用户标识唯一，会话可过期和撤销 |
| `workspaces`、`workspace_members` | 工作区成员及管理角色 |
| `channels`、`channel_members` | 频道、成员角色和频道事件序号 |
| `messages` | 正文、作者、频道、版本和删除时间。以 `(channel_id, author_id, client_message_id)` 约束发送去重 |
| `channel_events` | 频道序号、事件类型、消息 ID。主键为 `(channel_id, seq)` |
| `attachments` | 所属频道、上传者、文件状态和存储键 |

- 频道成员身份约束消息历史、增量、订阅和附件下载。频道负责人管理成员，消息作者编辑和删除自己的消息。
- HTTP 与 WebSocket 使用同一套授权规则。会话失效后关闭连接。移除成员时撤销服务端订阅，并通知客户端清理视图。后续历史、增量和文件请求均重新鉴权。
- 浏览器使用同源会话 Cookie。配置 `HttpOnly` 和 `SameSite`，HTTPS 部署使用 `Secure`，写请求和 WebSocket 握手校验来源。WebSocket 来源检查与会话校验分别执行。
- 发帖绑定附件时校验上传者和频道，下载时读取当前成员权限。附件通过应用下载接口提供。

### 最小接口

下列业务路径以 `/api/v1` 为前缀，健康检查使用根路径。

| 阶段 | 接口 |
|---|---|
| SPEC-00 | `GET /healthz`、`GET /readyz` |
| SPEC-01 | `POST /sessions`、`DELETE /sessions/current`、`GET /me`、`GET /channels`、`POST /channels`、频道成员添加和移除 |
| SPEC-02 | `POST /channels/{id}/messages`、`GET /channels/{id}/messages?before_seq=…`、`PATCH /messages/{id}`、`DELETE /messages/{id}?version=…` |
| SPEC-03～04 | `GET /ws`（WebSocket 升级）、`GET /channels/{id}/changes?after_seq=…` |
| SPEC-05 | `POST /channels/{id}/attachments`、`GET /attachments/{id}` |

### 写入、实时通知与补拉

1. **发送幂等。** 前端生成 `client_message_id` 并显示待发送消息。相同 ID 和相同原始请求重试时返回同一条消息的标识。同 ID 但原始请求不同返回 `409`。编辑和删除提交预期版本，版本冲突返回 `409`。
2. **事务与顺序。** 发帖、编辑和删除各自用一个事务更新 `messages` 和追加 `channel_events`。事务锁定频道行分配递增的 `seq`。读取历史按发帖时的序号分页，编辑和删除在变更流里取得新序号。
3. **在线更新。** 提交后 Hub 向已授权的订阅者发送 `channel.changed`，包含频道 ID 和序号。客户端合并多个通知，再从已应用的游标补拉。若发送队列满，关闭慢连接并让客户端重连。
4. **首次打开。** 客户端等到频道订阅确认后获取最近消息。消息列表和 `through_seq` 使用同一数据库快照。加载期间收到的通知保留至快照应用完成，随后继续补拉。
5. **断线恢复。** 重连后重新鉴权和订阅，从最后成功应用的 `seq` 分页补拉到最新状态。增量响应返回事件范围内的当前消息或删除标记。客户端按消息 ID 和版本合并，游标只推进到已消费的最后一条事件。请求失败保持原游标，重新建立连接后继续。

## 4. 开发顺序与验收

### SPEC-00 · 初始化工程

- [x] 初始化 Git、Go module 和 Vite React TypeScript 应用。
- [x] 配置 Compose PostgreSQL、环境变量示例、持久卷和迁移入口。
- [x] 实现 `/healthz` 和 `/readyz`，配置 Vite 的 API 与 WebSocket 代理。
- [x] 提供 Makefile 和 README，记录启动、迁移、测试和关闭方式。

**验收。** 浏览器页面经 Vite 代理请求 Go API。数据库正常时 `/readyz` 返回 `200`，断开时返回 `503`，恢复后重新返回 `200`。`/healthz` 反映 Go 进程存活。

### SPEC-01 · 会话、工作区与频道

- [ ] 增加用户、会话、工作区和频道成员迁移。
- [ ] 提供创建初始管理员和测试用户的开发入口，完成登录、退出和会话读取。
- [ ] 完成频道列表、创建频道、添加及移除成员，实现共享的频道权限检查。

**验收。** Alice 和 Bob 在独立会话登录。Bob 加入频道后可以进入，移除后服务端拒绝对该频道的访问。退出后旧会话失效。

### SPEC-02 · 消息持久化

- [ ] 增加消息、事件表与索引。
- [ ] 实现发帖、历史游标分页、编辑、删除、发送去重和版本校验。
- [ ] 完成频道页面、编辑器、临时消息和失败重试。
- [ ] 用真实 PostgreSQL 测试事务回滚、并发同键提交和频道内排序。

**验收。** 刷新仍可读取消息。同键并发提交只创建一条消息和一条创建事件。事务失败时两表均无残留。旧版本编辑返回 `409`，非作者编辑被拒绝。

### SPEC-03 · WebSocket 实时通知

- [ ] 实现 WebSocket 握手、会话校验、频道订阅、心跳与有界发送队列。
- [ ] 消息事务提交后发送 `channel.changed`，实现增量接口及在线通知后的补拉。
- [ ] 接入成员移除后的订阅撤销及退出后的连接关闭。

**验收。** Alice 发帖后 Bob 无需刷新即可看到。非成员无法订阅。移除成员后其连接不再收到后续频道事件。慢连接达到上限时，其他连接仍可收到通知。

### SPEC-04 · 重连恢复

- [ ] 实现包含 `through_seq` 的初始快照和分页增量游标。
- [ ] 完成重连后重新订阅、补齐消息变化，以及重复和乱序通知的合并。
- [ ] 增加两个账号的端到端测试，覆盖断网、快照与通知并发、服务重启。

**验收。** Bob 离线时，Alice 新发、编辑和删除消息。Bob 重连后能获取全部变化，重复通知仍只显示一条消息，旧响应不会覆盖新版本，服务端重启后仍可补拉。

### SPEC-05 · 附件、自托管与发布

- [ ] 完成附件上传、大小限制、消息关联、鉴权下载和未关联文件清理。
- [ ] 提供 Go 服务与前端构建的容器产物，使用 Compose 启动完整服务。
- [ ] 编写环境变量说明、数据库和附件备份恢复说明、部署与验证步骤。
- [ ] 建立构建、Go 测试、前端测试和 Playwright 双用户验收流程。

**验收。** 从干净环境启动完整应用，两位用户完成发帖、编辑、删除、附件共享和断线恢复。成员被移除后无法下载文件。重启后消息和附件仍可读取，并验证一次备份恢复。

## 5. V1 发布门槛

- [ ] README 的启动步骤在全新数据库上可重复执行。
- [ ] 后端与前端构建、测试和双用户端到端验收全部通过。
- [ ] 发帖重试、消息版本冲突、断线恢复和权限撤销均有自动化测试。
- [ ] Compose 重启和备份恢复后，消息与附件仍可访问。

**当前起点为 SPEC-00。** 第一条可验收的链路是 `浏览器 → Vite 代理 → Go /readyz → PostgreSQL`。
