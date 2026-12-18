# Go HTTP 全栈模板

前后端同仓库模板，后端提供用户认证与持久化会话，主题支持浅色、深色与跟随系统。开发时 Vite 代理 API；生产时 Go 同时提供 API 和前端构建产物。后端 Todo 功能已移除；前端任务相关代码暂时保留，但不再有对应 API。

## 技术栈

- 后端：Go 1.25.5、Huma v2（net/http）、GORM、SQLite、Zap、rotisserie/eris（内部错误）、samber/oops（服务入口）、SCS、Argon2id。
- 前端：Bun、React、TypeScript、Vite、TanStack Router、TanStack Query、Tailwind CSS v4。
- shadcn/ui 组件源码保存在前端工程中，可直接修改。

## 环境要求

- Go 1.25.5 或兼容版本。
- Bun 1.4.2 或兼容版本（锁文件格式 v2）。
- GCC 与 CGO：GORM SQLite 驱动使用 `go-sqlite3`，构建需要 C 编译器；不需要独立 SQLite 服务。
- Make；容器部署另需 Docker Engine 与 Compose 插件。

确保 `go` 和 `bun` 在 `PATH` 中。使用 Go 调试配置需要 VS Code Go 扩展与 Delve。

## 快速开始

```bash
make install
```

本地 HTTP 开发需要设置进程环境变量 `COOKIE_SECURE=false`（PowerShell：`$env:COOKIE_SECURE = "false"`）。默认值为 `true`，用于生产 HTTPS；仅修改 `.env` 不会影响 Go 进程。

同时启动前后端：

```bash
make dev
```

也可分别在两个终端启动：

```bash
make dev-api
```

```bash
make dev-web
```

打开 http://localhost:5173。前端 `/api` 请求代理到 `http://127.0.0.1:8080`，不需要配置 CORS。

生产构建与本地运行：

```bash
make build
```

打开 http://localhost:8080。请在项目根目录运行；分发时一并提供 `bin/server` 和 `web/dist`，或通过 `WEB_DIR` 指定构建产物位置。

## 配置

后端从进程环境变量读取配置，**不会自动加载 `.env`**；配置示例见 [.env.example](./.env.example)。

| 变量 | 默认值 | 用途 |
|---|---|---|
| `HTTP_ADDR` | `:8080` | HTTP 监听地址 |
| `DB_PATH` | `data/app.db` | SQLite 文件路径，父目录自动创建 |
| `WEB_DIR` | `web/dist` | 前端构建产物目录 |
| `DEBUG` | `false` | 设为 `true` 时开放 OpenAPI、交互文档和 JSON Schema 路由 |
| `COOKIE_SECURE` | `true` | 会话 Cookie 仅通过 HTTPS 发送；本地 HTTP 显式设为 `false` |
| `SESSION_LIFETIME` | `168h` | 会话绝对有效期，必须为正时长 |
| `SESSION_IDLE_TIMEOUT` | `24h` | 空闲有效期，必须为正且不超过绝对有效期 |
| `AUTH_TRUSTED_ORIGINS` | 空 | 逗号分隔的可信 Origin；同源部署不需要填写 |

启动时，Goose 按版本执行编译进服务的 SQL 迁移，并在 `goose_db_version` 中记录版本。初始迁移创建用户表、会话表及索引，兼容原模板已创建的表，不删除已有数据。迁移失败时服务不启动。

修改表结构时，在 `internal/db/migrations/` 新增递增编号的 SQL 文件（如 `00002_add_user_status.sql`），以 `-- +goose Up` 开头，重新构建并启动服务。不要修改已发布的迁移。仅修改 GORM 模型不会更新数据库。

SQLite 文件不应提交到版本控制；升级前停止服务并备份数据库文件。修改后端监听端口时，也需调整前端 Vite 代理目标。

## 认证

认证完全由 Go 提供，不需要 Better Auth 或额外的 Node.js 认证服务。前端使用统一 fetch 客户端及 TanStack Query 管理会话，保留原有登录、注册和 Dashboard 页面。

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/auth/register` | `{name,email,password}`；201，注册并自动登录 |
| POST | `/api/auth/login` | `{email,password}`；200，登录 |
| GET | `/api/auth/me` | 200，`data: {id,name,email}`；未登录时返回 401 |
| POST | `/api/auth/logout` | 200，销毁当前会话并删除 Cookie |

认证相关错误码：`login_required` 未登录（401）、`invalid_credentials` 邮箱或密码错误（401）、`email_taken` 邮箱冲突（409）、`forbidden` 来源不允许（403）、`rate_limited` 请求过于频繁（429）、`invalid_registration` 注册信息格式无效（400）。

密码使用带随机盐的 Argon2id 哈希；邮箱去除首尾空白并统一小写。Session ID 在登录时轮换，会话保存在 SQLite，服务重启后仍有效。Cookie 使用 HttpOnly、SameSite=Lax，生产保持 Secure。Session 数据提交成功后才发布 API 响应，存储故障不会返回成功 JSON。

写接口通过 Go 标准库 CrossOriginProtection 检查浏览器来源。Vite 代理保留 Host，同源开发无需关闭检查。登录和注册共享每 IP 每分钟 10 次限制，单进程同时最多执行 2 个认证请求；多实例生产部署应在网关补充统一限流，并正确配置可信反向代理，不能直接信任任意转发 IP。

前端在登录、退出和会话失效时更新缓存与路由，退出清理私有查询。新增私有 API 时通过 `middleware.RequireAuth(api, sessions, authService)` 挂到 Huma 操作上；前端路由守卫不能替代服务端授权。

测试覆盖注册、登录、重复邮箱、凭证错误、Session ID 轮换、重启恢复、退出撤销、过期、CSRF、限流和存储故障。Go 测试需要 CGO 与 C 编译器。

## 常用命令

| 命令 | 说明 |
|---|---|
| `make help` | 显示所有可用命令及说明 |
| `make install` | 下载 Go 依赖并按 Bun 锁文件安装前端依赖 |
| `make dev` | 并行启动后端与 Vite 开发服务 |
| `make dev-api` | 启动后端 |
| `make dev-web` | 启动 Vite 开发服务 |
| `make build` | TypeScript 检查、前端生产构建、Go 构建 |
| `make test` | 执行 Go 测试，包括认证集成测试 |
| `make check` | Go vet 与前端类型检查、构建 |
| `make clean` | 删除构建产物，不删除数据库 |
| `make docker-build` | 构建 Docker 镜像，默认标签为 `go-http-template:latest` |
| `make docker-test` | 构建并后台启动测试环境 |
| `make docker-prod` | 构建并后台启动生产环境 |

也可通过 `make GO=/path/to/go BUN=/path/to/bun build` 指定工具路径。
使用 `make docker-build IMAGE=my-app:v1` 自定义镜像名称和标签；该命令仅构建镜像，不启动容器。

## API

当前提供的接口见上方认证表。原 `/api/todos` 及其子路径均返回路由不存在（404）。
JSON API 成功响应由 `dto.Success(data)` 构造，固定包含 `data`、`code: "success"` 和 `message: ""`。仅 `/api` 和 `/api/` 下的错误响应统一为 JSON，仅包含字符串 `code` 和公开的字符串 `message`，不包含 `data`。公共错误码定义在 `internal/pkg/response`，业务错误码由对应 controller 定义，不替代 HTTP 状态码。

- 未登录访问 `/api/auth/me`：HTTP 401，`{"code":"login_required","message":"Please log in first"}`。
- 错误示例：HTTP 404，`{"code":"route_not_found","message":"Route not found"}`。

| 错误码 | 含义 | HTTP 状态 |
|---|---|---|
| `internal_error` | 内部错误 | 500 |
| `invalid_request` | 请求格式错误、超时、请求体过大、媒体类型不支持或参数校验失败 | 400、408、413、415、422 |
| `route_not_found` | 路由不存在 | 404 |

`internal/dto` 使用具名 `Input`，有请求体时用内联 `Body struct` 声明，无请求参数时使用空结构体。成功响应通过类型别名复用 `Output[T]`（如 `type SignInOutput = Output[UserResponse]`），由 `T` 指定 `data` 类型，统一包含 `code` 和 `message`，不直接返回 GORM 模型。HTML 和静态资源使用标准库默认响应。

## OpenAPI 文档

Huma 根据 `internal/router` 的路由注册和控制器的输入、输出类型，在运行时生成 OpenAPI 3.1 文档，无需生成或提交静态文件。

```bash
DEBUG=true make dev-api
```

从后端端口访问 [交互文档](http://localhost:8080/api/docs)、[OpenAPI JSON](http://localhost:8080/api/openapi.json) 或 [OpenAPI YAML](http://localhost:8080/api/openapi.yaml)。Schema 位于 `/api/schemas/{schema}`。

文档路由默认关闭，关闭时返回 API 的 JSON 404 响应。生产环境保持关闭；如需开放，应通过网关限制访问。开关只控制路由注册，不提供认证。

## 目录结构

```text
.
├── cmd/server/           # 依赖组装、启动与优雅退出
├── internal/
│   ├── config/           # 环境变量配置
│   ├── controller/       # HTTP 入参、响应与错误映射
│   ├── db/               # SQLite 连接和 Goose 版本化 SQL 迁移
│   ├── middleware/       # 请求 ID、日志与 panic 恢复、鉴权、CSRF 和限流
│   ├── pkg/ratelimit/    # 按键计次与全局并发控制
│   ├── dto/              # 业务请求与响应
│   ├── pkg/response/     # 通用 JSON 响应协议
│   ├── model/            # 用户模型
│   ├── repository/       # GORM 数据访问
│   ├── router/           # API 路由与静态资源
│   └── service/          # 业务规则及数据访问接口
├── web/                  # React 前端、Vite 与 Bun 锁文件
├── docker/               # 前后端多阶段镜像构建
├── deploy/test/          # 测试环境 Compose
├── deploy/prod/          # 生产环境 Compose
├── .vscode/launch.json   # Go 与浏览器调试配置
├── Makefile
└── go.mod
```

### 前端结构

```text
web/src/
├── components/
│   ├── ui/                  # shadcn/ui 基础组件
│   └── common/              # 加载、空状态、错误与重试
├── features/todos/
│   ├── components/          # 任务面板与交互
│   ├── hooks/               # 查询缓存与变更
│   ├── api.ts               # Todo 接口
│   └── types.ts             # Todo 类型
├── hooks/                   # 通用媒体查询 Hook
├── layouts/                 # 应用布局与导航
├── lib/                     # HTTP 请求、通用工具
├── pages/                   # dashboard、todos、settings、not-found
├── router/                  # 浏览器路由配置
├── stores/                  # Zustand 客户端共享状态与主题持久化
├── types/                   # 共享 API 响应协议
├── App.tsx                  # Provider 与路由入口
├── index.css                # Tailwind 与浅色/深色主题
└── main.tsx
```

路由：`/` 为概览，`/todos` 为任务管理，`/settings` 为外观设置，其余页面地址显示未找到页面。Go 对非 API、文档、静态资源的无扩展名 GET/HEAD 路径提供 SPA 入口，支持子页面直接访问和刷新；未知 API 仍返回 JSON 404。

页面组合业务模块，业务模块依赖通用组件和请求工具，通用层不反向依赖业务。TanStack Query 统一管理任务缓存、加载及错误状态；增删改成功后失效并刷新共享查询，概览与任务页复用同一份数据。查询默认缓存新鲜期 30 秒、失败不自动重试，界面提供手动重试。

认证与服务端会话由 TanStack Query 管理，局部状态保留在组件内；Dashboard 主题通过 Context 和 `localStorage` 管理。当前支持邮箱密码注册、登录和退出，尚未提供 OAuth、邮箱验证、密码找回或角色权限管理。前端任务模块暂时保留，其请求因后端接口移除而返回 404。资源目录在有实际资源时再创建，不预建空目录。

调用关系：HTTP → controller → service → repository → SQLite。数据访问接口定义在使用方 service 中。repository 原样返回 GORM 错误，不依赖 service；由 service 将数据库错误映射为业务错误。

## 请求日志

基础 Zap Logger 由 `internal/pkg/logger.New()` 显式初始化，进程结束时统一 `Sync()`。

主路由仅将 `/api` 和 `/api/` 交给 `sessions.LoadAndSave(apiMux)`，由 SCS 负责加载会话、提交和更新 Cookie。业务接口及未匹配的 API 请求执行 Huma 中间件 `RequestID → Logging → CSRF`，登录和注册再执行共享限流。调试文档经过 SCS，但不执行业务中间件。页面和静态资源不加载会话。

RequestID 只负责生成随机 ID，通过 `internal/pkg/requestid` 写入标准请求 context，并设置 `X-Request-ID` 响应头；不依赖 Logger，也不沿用客户端传入的 ID。Logging 从 context 读取 request ID，派生带 `request_id` 的子 Logger 并写回请求 context，然后在请求结束时记录访问日志。

controller、service、repository 继续传递同一个 `context.Context`，需要日志时调用 `logger.FromContext(ctx)`。没有注入 Logger 的上下文返回无输出 Logger。`internal` 使用 `eris.New` 创建错误，跨层传递时按需用 `eris.Wrapf` 补充操作上下文，用 `eris.Is` 判断业务错误。controller 统一记录内部错误，避免重复日志。Logging 捕获 panic 并使用请求 Logger 记录堆栈。

`db.WithContext(ctx)` 保留上下文，但不会自动将 GORM SQL 日志接入 Zap；当前不增加 SQL 日志适配。

## 容器部署

```bash
make docker-test
# 查看日志
docker compose -f deploy/test/compose.yaml logs -f
# 停止，保留数据库卷
docker compose -f deploy/test/compose.yaml down
```

镜像包含前后端产物，以非 root 用户运行。测试和生产使用各自命名的 SQLite 数据卷；不要用 `down -v` 停止需要保留数据的环境。

测试环境暴露 `8080`；生产环境仅绑定宿主机 `127.0.0.1:8080`，需要自行配置 HTTPS 反向代理。两个环境默认使用相同宿主机端口，不能同时启动。

本项目没有认证和权限功能，只用于最小模板演示；不要未经扩展直接作为公开的多用户应用部署。
