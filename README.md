# PixLink · 图片托管与短链服务

> 基于 Go 构建的图片上传、对象存储与短链服务，独立复刻 MediaHub 的后端链路与工程化部署。

![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-1.12-008CDD?logo=gin&logoColor=white)
![gRPC](https://img.shields.io/badge/gRPC-1.86-244c5a?logo=grpc)
![MySQL](https://img.shields.io/badge/MySQL-8.4-4479A1?logo=mysql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-7.4-DC382D?logo=redis&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)
![CI](https://github.com/dinghen/PixLink/actions/workflows/ci.yml/badge.svg)
![Deploy](https://github.com/dinghen/PixLink/actions/workflows/deploy.yml/badge.svg)

## 项目简介

PixLink 是一个面向图片托管场景的 Go 后端项目：用户登录后上传图片，服务完成图片格式校验、MD5 摘要计算、对象存储上传，并通过内部短链服务生成公开或私有短链；访问短链时优先读取 Redis 缓存，未命中再回查 MySQL，最终返回 302 跳转到原始图片地址。

项目采用 HTTP API + gRPC 短链服务 + 内置用户中心的分层结构，覆盖了从接口开发、鉴权、登录、数据持久化、缓存、容器化到自动化部署的完整链路，用于系统化实践 Go 后端工程能力。

## 功能特性

- **图片上传**：`multipart/form-data` 接收 `file` 字段，校验 GIF/JPEG/PNG 真实图片格式，按 MD5 生成文件名与对象路径。
- **对象存储抽象**：通过 `storage.Storage` / `StorageFactory` 接口对接腾讯云 COS，上传时携带 `Content-MD5`，返回 CDN 或 Bucket 地址。
- **短链生成与解析**：短码为自增 ID 的 Base62 编码；支持公开短链与用户私有短链两套映射、域名和 Redis key 命名空间。
- **数据库设计**：`url_map` / `url_map_user` 两张表通过唯一索引约束 `short_key`、`original_url`（用户维度增加 `user_id`）；创建映射使用事务，遇到并发唯一键冲突时回查已有记录。
- **缓存优先读取**：Redis cache-aside 模式，key 为 `shorturl_<short_key>` / `shorturl_user_<short_key>`，value 为原始长链 URL，带 TTL；Redis 异常与缓存 miss 区分处理。
- **用户中心与登录**：
  - 内置 `user-center` 服务，提供用户名密码登录与登录态校验；
  - 首次使用已通过校验的用户名登录时自动创建账号，密码使用 bcrypt 存储；
  - 登录成功签发 HS256 JWT，写入 `sso_0voice_access_token` cookie（15 天有效期）；
  - 前端提供独立登录页 `/login`。
- **鉴权**：
  - 无 `Authorization: Bearer` 时按匿名请求放行；携带 Bearer Token 时向用户中心校验身份；
  - 非 `Bearer` 格式的鉴权头返回 `401`；用户中心不可用时 `GET`/`HEAD` 降级为匿名，写操作返回 `503`；
  - gRPC 服务通过 Unary/Stream Server Interceptor 校验 `authorization: Bearer <token>` metadata，gRPC Health Check 方法豁免；
  - gRPC 客户端通过 Unary Client Interceptor 统一注入 Bearer Token。
- **服务可靠性**：统一错误模型、Logrus 日志封装与轮转、请求超时、HTTP/gRPC 优雅退出、启动时配置校验与 MySQL/Redis 连通性检查。
- **可测试入口**：路由、存储、短链客户端、用户中心存储与处理器均通过接口/依赖注入装配，支持本地替身和离线验收。
- **容器化部署**：运行时分阶段 Dockerfile、非 root 运行用户、Compose 编排 API / 短链服务 / 用户中心 / MySQL / Redis / Nginx 前端，带健康检查与数据卷。

## 系统架构

```mermaid
flowchart LR
    B[Browser] --> N[Nginx :80]
    N -->|/api/v1/login/*| UC[user-center :8082]
    N -->|/api/*| A[API :8080]
    N -->|/p/* /u/*| S[shorturl HTTP :8081]
    N -->|/login 与静态资源| W[Vue 前端]

    A -->|登录态校验| UC
    A -->|PUT 图片| C[(腾讯云 COS)]
    A -->|gRPC GetShortUrl| G[shorturl gRPC :50052]

    S --> SVC[ShortURL Service]
    G --> SVC
    SVC --> R[(Redis)]
    SVC --> M[(MySQL)]
    UC --> M
```

- **API 服务**（`cmd/main.go`）：Gin HTTP 服务，提供首页数据、图片上传、鉴权中间件和静态资源处理；上传成功后通过 gRPC 调用短链服务获取短链。
- **短链服务**（`cmd/shorturl-server/main.go`）：同时提供 gRPC 接口（短链生成/解析）与 HTTP 跳转接口（`/p/{short_key}`、`/u/{user_id}/{short_key}`），内置 gRPC Health 服务。
- **用户中心**（`cmd/user-center/main.go`）：Gin HTTP 服务，提供密码登录和登录态校验，账号数据存入 MySQL `user` 表。
- **MySQL**：存储短链映射、访问计数与用户账号；**Redis**：缓存短链到原始 URL 的映射。
- **外部依赖**：腾讯云 COS 与真实凭据由部署环境提供；Compose 中缺失必需配置会直接拒绝启动。

## 短链设计

### 公开与私有短链

| 类型 | 条件 | MySQL 表 | Redis key（含前缀） | 返回短链 |
| --- | --- | --- | --- | --- |
| 公开 | `isPublic=true && userID=0` | `url_map` | `shorturl_<short_key>` | `<shortDomain>/<short_key>` |
| 私有 | `userID != 0` | `url_map_user` | `shorturl_user_<short_key>` | `<userShortDomain>/<userID>/<short_key>` |

- 公开短链切换域名时只改配置；私有短链在 URL 路径中携带 `user_id`，并在 SQL 层按 `user_id` 隔离读写。
- Redis 中保存的是**原始长链 URL**（不是完整短链）；完整短链由配置域名与短码拼接得到。
- 短链解析流程：`Base62 解码 → 查 Redis → 命中则刷新/返回；未命中则查询 MySQL → 回填 Redis → 更新访问次数 → 302 跳转`。

### 数据库表

- `mediahub.url_map`：`id`、`short_key`、`original_url`、`times`、`create_at`、`update_at`。
- `mediahub.url_map_user`：额外包含 `user_id`。
- `mediahub.user`：`id`、`username`、`name`、`avatar_url`、`pwd`、`state`、`create_at` 等字段，`username` 唯一。
- 初始化脚本：`sql/create_db.sql`、`sql/user_center.sql`；已有旧库升级唯一索引前请先按 `sql/migrations/001_url_map_unique_indexes.sql` 的注释检查重复数据。

### 登录与登录态

- 登录页：`/login`，提交用户名与密码到 `POST /api/v1/login/password`。
- 用户名规则：3 到 32 位，允许字母、数字、下划线、点和短横线；密码长度 8 到 72 字节。
- 首次登录一个不存在的合法用户名会自动注册；已存在账号则校验 bcrypt 密码。
- 登录成功返回 `{"redirect_url":"/"}` 并写入 `sso_0voice_access_token` cookie。
- 登录态校验接口：`GET /api/v1/login/check/auth?access_token=<token>`，成功返回 `{"id":...,"name":"...","avatar_url":"..."}`。
- JWT 使用 HS256 签名，密钥优先读取 `PIXLINK_JWT_HASH_KEY`；未配置时从 `SHORTURL_ACCESS_TOKEN` 派生。

## 技术栈

| 类别 | 技术 |
| --- | --- |
| 语言与框架 | Go 1.27、Gin、gRPC / Protobuf |
| 存储 | MySQL 8.4（`database/sql` + go-sql-driver/mysql）、Redis 7.4（go-redis/v9） |
| 配置与日志 | Viper（YAML + 环境变量覆盖）、Logrus + lumberjack 轮转 |
| 认证 | JWT HS256（golang-jwt/jwt/v5）、bcrypt |
| 对象存储 | 腾讯云 COS Go SDK（通过 `Storage` 接口可替换） |
| 前端 | Vue 3、TypeScript、Vite、Element Plus、Nginx |
| 部署 | Docker 多阶段构建、Docker Compose、Nginx 反向代理、GitHub Actions |
| 测试辅助 | Go `testing`、go-sqlmock、miniredis、bufconn |

## 目录结构

```text
.
├── cmd/
│   ├── main.go                  # MediaHub HTTP API 入口
│   ├── shorturl-server/main.go  # 短链 gRPC + HTTP 服务入口
│   └── user-center/main.go      # 用户中心 HTTP 入口
├── controller/                  # 首页、上传处理器
├── middleware/                  # CORS、用户鉴权中间件
├── pkg/
│   ├── config/                  # 配置加载、环境变量覆盖
│   ├── db/                      # MySQL / Redis 客户端构造
│   ├── log/                     # 日志接口与轮转输出
│   ├── router/                  # Gin 路由装配
│   ├── storage/                 # 存储接口与 COS 实现
│   ├── utils/                   # 图片校验、MD5、URL/Base62 工具
│   └── zerror/                  # 统一错误模型
├── services/
│   ├── shorturl/
│   │   ├── proto/               # 短链 gRPC 协议
│   │   ├── client.go            # gRPC 客户端（拦截器注入 Token）
│   │   └── server/
│   │       ├── server.go        # 短链业务实现
│   │       ├── http.go          # 短链 HTTP 跳转入口
│   │       ├── cache/           # Redis 缓存适配器
│   │       ├── data/            # MySQL 数据访问层
│   │       └── interceptor/     # gRPC 鉴权拦截器
│   └── usercenter/              # 用户中心处理器、JWT、MySQL 存储
├── sql/
│   ├── create_db.sql            # 初始化短链表结构
│   ├── user_center.sql          # 初始化用户表结构
│   └── migrations/              # 旧库唯一索引迁移脚本
├── deploy/
│   ├── compose.yaml             # 本地/服务器 Compose 编排
│   ├── compose.release.yaml     # CI 发布覆盖文件（复用预编译产物）
│   ├── Dockerfile.*             # 本地完整构建镜像
│   ├── Dockerfile.*.deploy      # CI 运行时镜像
│   ├── config/                  # 容器配置模板（凭据留空，由环境变量覆盖）
│   └── .env.example             # 环境变量示例（复制为 .env 使用）
├── mediahub-web/                # Vue 3 前端与 Nginx 配置
├── .github/workflows/           # CI 与自动部署流水线
└── testdata/                    # 本地离线验收用例（不参与普通 go test）
```

## 快速开始

### 方式一：Docker Compose（推荐）

前置条件：Linux 服务器或本机安装 Docker Engine 与 Compose 插件，并准备：

- 腾讯云 COS 的 API SecretId / SecretKey / Bucket URL；
- 短链服务共用的 Bearer Token；
- 可选的独立 JWT 密钥（不设置时自动派生）。

```sh
cp deploy/.env.example deploy/.env
# 编辑 deploy/.env，填入 MySQL、Redis、Token 和 COS 配置
docker compose --env-file deploy/.env -f deploy/compose.yaml config --quiet
docker compose --env-file deploy/.env -f deploy/compose.yaml up -d --build
docker compose --env-file deploy/.env -f deploy/compose.yaml ps
```

启动后：

- 浏览器访问 `http://<服务器地址>:<WEB_PORT>`（默认 `WEB_PORT=25800`），登录页为 `/login`；
- HTTP 探活：`curl -f http://<服务器地址>:<WEB_PORT>/health`（经 Nginx 转发到 API）；
- 短链服务探活：`docker compose --env-file deploy/.env -f deploy/compose.yaml exec shorturl /app/shorturl-server -healthcheck -listen 127.0.0.1:50052`；
- 查看日志：`docker compose --env-file deploy/.env -f deploy/compose.yaml logs -f api shorturl user-center`；
- 停止服务：使用 `down`，不要使用 `down -v`（避免删除 MySQL/Redis 数据卷）。

`deploy/.env` 中主要变量：

| 变量 | 说明 |
| --- | --- |
| `MYSQL_ROOT_PASSWORD` / `MYSQL_APP_PASSWORD` | MySQL root 与应用账号密码（必需） |
| `MYSQL_APP_USER` | MySQL 应用账号，默认 `mediahub` |
| `REDIS_PASSWORD` | Redis 密码（必需） |
| `SHORTURL_ACCESS_TOKEN` | API、短链服务与用户中心共用的 Bearer Token（必需） |
| `PUBLIC_SHORT_DOMAIN` | 公开短链前缀，以 `/p` 结尾，如 `http://<host>:25800/p` |
| `USER_SHORT_DOMAIN` | 私有短链前缀，以 `/u` 结尾，如 `http://<host>:25800/u` |
| `COS_SECRET_ID` / `COS_SECRET_KEY` / `COS_BUCKET_URL` | COS API 凭据与桶地址（必需，不能使用网页控制台登录密码） |
| `COS_CDN_DOMAIN` | 可选 CDN 域名 |
| `JWT_HASH_KEY` | 可选 JWT 签名密钥；留空时从 `SHORTURL_ACCESS_TOKEN` 派生 |
| `WEB_PORT` | Nginx 对外发布端口，默认 `25800` |

> Compose 内部已将 API 的用户中心地址固定为 `http://user-center:8082`，不需要在 `.env` 中配置外部用户中心。首次启动时 MySQL 容器会执行 `sql/create_db.sql` 与 `sql/user_center.sql` 初始化库表；已有数据卷不会重复初始化。旧库升级请先处理重复短码/重复 URL，再按 `sql/migrations/001_url_map_unique_indexes.sql` 迁移。

### 方式二：本地运行

前置条件：Go 1.27+、MySQL 8、Redis 7、Node.js 22（仅前端构建需要）。

1. 初始化数据库并启动 MySQL、Redis：

```sh
mysql -uroot -p < sql/create_db.sql
mysql -uroot -p < sql/user_center.sql
```

2. 复制配置模板并填写本地值（本地配置文件已被 `.gitignore` 忽略，不会提交）：

```sh
cp deploy/config/shorturl.yaml shorturl.config.yaml
cp deploy/config/mediahub.yaml dev.config.yaml
```

3. 启动短链服务、用户中心与 API（用户中心需要与 API 使用不同端口）：

```sh
go run ./cmd/shorturl-server -config shorturl.config.yaml
PIXLINK_HTTP_PORT=8082 PIXLINK_MYSQL_DSN='<local-dsn>' go run ./cmd/user-center -config dev.config.yaml
PIXLINK_DEPENDON_USER_ADDRESS=http://127.0.0.1:8082 go run ./cmd -config dev.config.yaml
```

本地配置也支持通过 `PIXLINK_*` 环境变量覆盖关键字段（如 `PIXLINK_MYSQL_DSN`、`PIXLINK_REDIS_HOST`、`PIXLINK_REDIS_PORT`、`PIXLINK_REDIS_PASSWORD`、`PIXLINK_SHORTURL_ACCESS_TOKEN`、`PIXLINK_DEPENDON_USER_ADDRESS`、`PIXLINK_DEPENDON_SHORTURL_ADDRESS`、`PIXLINK_JWT_HASH_KEY`、`PIXLINK_COS_*` 等），详见 `pkg/config/config.go`。

4. 前端构建（可选）：

```sh
cd mediahub-web
npm ci
npm run build
```

## API 概览

| 入口 | 方法 | 说明 |
| --- | --- | --- |
| `/health` | GET | 探活，返回 200 空响应体（经 API 或 Nginx 转发） |
| `/api/v1/home` | GET | 首页轮播与图片列表数据 |
| `/api/v1/file/upload` | POST | 上传图片，`multipart/form-data` 字段 `file`；匿名上传生成公开短链，携带有效 Bearer Token 生成用户私有短链 |
| `/api/v1/login/password` | POST | 用户名密码登录；首次登录合法用户名自动注册；成功后写入登录 cookie |
| `/api/v1/login/check/auth` | GET | 校验 `access_token` 查询参数，返回当前用户信息 |
| `/login` | GET | 前端登录页面 |
| `/p/{short_key}` | GET | 公开短链跳转（短链服务 HTTP 端口，经 Nginx `/p/` 转发） |
| `/u/{user_id}/{short_key}` | GET | 私有短链跳转（经 Nginx `/u/` 转发） |
| gRPC `ShortUrl.GetShortUrl` | - | 内部接口，通过 Bearer Token metadata 鉴权 |
| gRPC `ShortUrl.GetOriginalUrl` | - | 内部接口，通过 Bearer Token metadata 鉴权 |
| gRPC `grpc.health.v1.Health/Check` | - | gRPC 健康检查，免除鉴权 |

### 鉴权中间件行为

HTTP API 的鉴权中间件向用户中心发起请求：

```text
GET {USER_SERVICE_ADDRESS}/api/v1/login/check/auth?access_token=<token>
```

- 未携带 Bearer Token：按匿名请求放行；
- 鉴权头存在但不是 `Bearer ` 前缀：返回 `401`；
- 携带 Bearer Token 且用户中心返回 `200` 与 `{"id": 1, "name": "...", "avatar_url": "..."}`：认证通过并注入用户信息；
- 用户中心返回 `401`：API 返回 `401`；
- 用户中心返回其他状态码或响应体无法解析：API 返回 `500`；
- 用户中心地址为空或网络不可用：`GET`/`HEAD` 降级为匿名放行，其他方法返回 `503`。

## 测试与验证

```sh
# Go 编译与测试
go test -mod=readonly ./...

# 前端生产构建
cd mediahub-web && npm ci && npm run build

# Compose 配置校验（需要准备 deploy/.env）
docker compose --env-file deploy/.env -f deploy/compose.yaml config --quiet
```

- 开发阶段配套的离线验收用例保存在 `testdata/`（默认被 `.gitignore` 排除，可按需在本地启用）。
- 已验证范围：Go 包编译、离线验收测试、前端构建、Compose 配置解析、Linux amd64 交叉编译。
- 需要在具备环境的机器上补充验证：Docker 镜像实际构建与启动、真实 COS 凭据下的端到端上传、`go test -race`（需 CGO 工具链）。

## CI/CD 与自动部署

推送到 `main` 即自动部署到腾讯云服务器（2C2G 轻量应用服务器）。构建与部署分离，服务器不承担编译：

```text
git push origin main
   └─ GitHub Actions: Deploy
        1. verify  —— go vet / go test / npm run build（GitHub 云端）
        2. build   —— 交叉编译 linux/amd64 二进制 + vite dist → 上传 artifact（.release/）
        3. deploy  —— rsync 到服务器（保护 .git / deploy/.env / node_modules）
                       → docker compose -f deploy/compose.yaml -f deploy/compose.release.yaml up -d --build
                       → 冒烟测试 https://<your-domain>/health
```

- **CI**（`.github/workflows/ci.yml`）：PR 门禁，只验证不部署。
- **Deploy**（`.github/workflows/deploy.yml`）：push `main` / 手动 `workflow_dispatch` 触发；同一时间只跑一个部署（`concurrency: production`）。
- **发布产物**：`.release/mediahub`、`.release/shorturl-server`、`.release/user-center`、`.release/web-dist/`。
- **运行时镜像**：`deploy/compose.release.yaml` 用 `deploy/Dockerfile.api.deploy`、`deploy/Dockerfile.shorturl.deploy`、`deploy/Dockerfile.user-center.deploy`、`mediahub-web/Dockerfile.deploy` 直接拷入 `.release/` 产物，只拉小体积基础镜像（alpine / nginx），秒级重建。
- **本地开发命令不受影响**：`deploy/compose.yaml` 仍可单独使用（完整多阶段构建）。

### 需要在仓库配置的 Secrets

| Secret | 值 | 说明 |
| --- | --- | --- |
| `SSH_HOST` | `<服务器公网 IP>` | 部署服务器地址 |
| `SSH_USER` | `<部署用户>` | 需对部署目录有写权限，并具备执行 docker compose 的权限 |
| `SSH_PRIVATE_KEY` | 部署专用 ed25519 私钥全文 | 对应公钥已追加到服务器部署用户的 `~/.ssh/authorized_keys` |

### 服务器目录约定

- 部署目录（如 `~/Pixhub`）由 Actions 的 rsync 保持与仓库 `main` 一致（**不要在服务器上手工改代码**）。
- `deploy/.env`（真实数据库密码 / COS 凭据等）只存在服务器上，不入库，rsync 显式 `--exclude` 不会被覆盖。
- MySQL / Redis 数据卷（`mysql_data` / `redis_data`）不受部署影响；**禁止使用 `docker compose down -v`**。

### 回滚

```sh
git revert <bad-commit> && git push origin main   # 或 GitHub 上 Revert 按钮，自动重新部署
```

### 手工执行等价部署

```sh
# 在仓库根目录（已具备 .release/ 产物时）
rsync -az --checksum --delete \
      --exclude '.git' --exclude 'deploy/.env' \
      --exclude 'node_modules' --exclude 'mediahub-web/node_modules' \
      --exclude 'mediahub-web/dist' \
      ./ <deploy-user>@<server>:Pixhub/
ssh <deploy-user>@<server> 'cd ~/Pixhub && \
  sudo docker compose -f deploy/compose.yaml -f deploy/compose.release.yaml --env-file deploy/.env up -d --build'
```

## 已知限制与后续计划

- 已迁移的登录能力为最小实现：用户名密码登录与首次登录自动注册；原项目的第三方 OAuth / 扫码登录未迁移。
- COS 属于外部依赖，仓库不包含真实凭据；本地体验上传需要配置可用的 COS 与用户中心（Compose 已内置用户中心）。
- 当前为单进程 API + 单短链服务实例的 Compose 部署，后续可扩展为多实例、读写分离与监控告警。
- 后续计划：补充仓库内标准单元测试、增加 Prometheus 指标与链路追踪、提供本地对象存储替身以便离线端到端演示。
