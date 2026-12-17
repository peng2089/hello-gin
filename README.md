# hello-gin 项目模板

基于 **Go + Gin + MySQL** 的多应用 Web 项目模板：同一仓库内包含 **mini-api**（C 端小程序 API）与 **admin-api**（后台管理 API）两个独立可执行入口，共享 `internal/domain` 领域层与 `internal/infra` 基础设施层，内置 JWT 鉴权、统一响应、日志/RequestID/Recovery、自动迁移、Docker 多阶段构建与 Nginx 分流编排。

## 技术栈

- 语言：Go 1.21
- Web 框架：Gin
- 数据库：MySQL（`database/sql` + go-sql-driver/mysql）
- 密码加密：bcrypt
- 鉴权：HS256 JWT（mini / admin 独立密钥 + role 隔离）
- 配置：YAML / 环境变量 / env 文件（优先级：环境变量 > env 文件 > YAML > 默认值）
- 部署：Docker 多阶段构建 + docker-compose（Nginx + 双 API + MySQL）

## 项目结构

```
hello-gin/
├── Makefile                        # 多入口构建、测试、Lint、运行、镜像构建
├── Dockerfile                      # 多阶段构建（--build-arg SERVICE=mini-api|admin-api）
├── docker-compose.yml              # 本地/单机编排（Nginx + 双 API + MySQL）
├── go.mod / go.sum
│
├── cmd/                            # 可执行入口层：只做装配、配置加载、启停与优雅退出
│   ├── mini-api/main.go            # C 端小程序 API 入口（默认 :8080）
│   └── admin-api/main.go           # 后台管理 API 入口（默认 :8081）
│
├── internal/
│   ├── interfaces/                 # 端侧接口/协议层：路由、Handler、DTO、端侧鉴权
│   │   ├── mini/                   # 小程序 API（/api/v1）
│   │   │   ├── router.go
│   │   │   ├── middleware/auth.go  # 校验 Bearer token 且 role=mini
│   │   │   ├── handler/
│   │   │   │   ├── auth.go         # 注册 / 登录（签发 mini token）
│   │   │   │   └── user.go         # 当前用户资料
│   │   │   └── dto/
│   │   │       ├── auth.go
│   │   │       └── user.go
│   │   └── admin/                  # 后台管理 API（/admin/api/v1）
│   │       ├── router.go
│   │       ├── middleware/
│   │       │   ├── auth.go         # 校验 Bearer token 且 role=admin
│   │       │   └── audit.go        # 敏感写操作审计日志
│   │       ├── handler/
│   │       │   ├── auth.go         # 管理员登录（签发 admin token）
│   │       │   └── user.go         # 用户分页列表
│   │       └── dto/
│   │           ├── auth.go
│   │           └── user.go
│   │
│   ├── domain/                     # 核心业务领域层：供 mini 与 admin 共享调用
│   │   └── user/
│   │       ├── entity.go           # 领域实体（无 json tag）
│   │       ├── service.go          # 注册/登录/资料/分页列表业务编排
│   │       ├── repo.go             # 仓储接口定义（依赖倒置）
│   │       └── errors.go           # 领域错误码（实现 HTTPStatus/BizCode 供统一映射）
│   │
│   └── infra/                      # 基础设施层：外部依赖与通用技术能力
│       ├── config/                 # 配置加载（YAML + 环境变量 + env 文件）
│       ├── persistence/            # 数据库连接池、自动迁移、仓储实现
│       │   ├── db.go
│       │   ├── migrate.go
│       │   └── user_repo.go
│       ├── security/               # JWT 签发/解析与角色常量
│       ├── observability/          # RequestID、访问日志、panic Recovery
│       ├── httpx/                  # 统一响应、错误码映射、CORS
│       └── cache/                  # 预留：Redis/缓存/限流封装
│
└── deploy/                         # 部署与网关配置
    ├── nginx/default.conf          # /api -> mini-api，/admin/ -> admin-api
    └── env/
        ├── mini-api.env            # mini-api 运行参数（端口、连接池、JWT）
        └── admin-api.env           # admin-api 运行参数（端口、连接池、管理员 JWT/账号）
```

## 分层与依赖规则

```
请求 → 端侧 router（全局治理中间件 + 端侧鉴权）
     → interfaces/<端>/handler（参数绑定/校验）
     → domain/<域>/service（业务逻辑）
     → domain/<域>/repo 接口
     → infra/persistence 实现 → MySQL
```

| 层 | 职责 | 依赖 |
|----|------|------|
| `cmd/*` | 加载配置、初始化 DB/迁移、装配依赖、优雅启停 | interfaces、domain、infra |
| `interfaces/*` | 路由、端侧中间件、DTO、Handler | domain、infra |
| `domain/*` | 实体、领域错误、业务编排、仓储接口 | 仅标准库与第三方领域无关库 |
| `infra/*` | 配置、持久化、JWT、日志/观测、HTTP 响应封装 | 可依赖 domain 实现仓储接口 |

约定：

- `handler → service → repository` 方法首参统一为 `ctx context.Context`，handler 传 `c.Request.Context()`，service 原样透传。
- DTO 按端隔离：`interfaces/mini/dto` 与 `interfaces/admin/dto` 各自维护字段白名单，**禁止复用对方的响应结构**。
- 领域错误实现 `HTTPStatus() int` 与 `BizCode() int`，`httpx.Error` 自动映射为统一响应；未知错误统一脱敏为 `50000`，并在服务端日志记录原始错误（含 `request_id`）。
- 表名统一带配置前缀并加反引号，例如 `table_prefix="tbl_"` 时用户表为 `` `tbl_user` ``。

## 快速开始

### 1. 准备数据库

确保 MySQL 已创建数据库 `demo`，连接信息可通过 `deploy/env/*.env` 或环境变量调整。

### 2. 安装依赖

```bash
go env -w GOPROXY=https://goproxy.cn,direct
go mod download
```

### 3. 启动服务

```bash
# 启动 mini-api（读取 deploy/env/mini-api.env，默认 :8080）
make run-mini-api

# 启动 admin-api（读取 deploy/env/admin-api.env，默认 :8081）
make run-admin-api

# 或直接运行并覆盖端口/指定 YAML 配置
go run ./cmd/mini-api -env deploy/env/mini-api.env -port 18080
go run ./cmd/admin-api -env deploy/env/admin-api.env -config /path/to/config.yaml
```

两个进程启动时会自动执行 `CREATE TABLE IF NOT EXISTS` 迁移（幂等），无需手动建表。

### 4. 容器化启动

```bash
# 构建镜像（通过 SERVICE 参数选择入口）
make docker-build

# 或直接使用 compose 启动 Nginx(:80) + mini-api + admin-api + MySQL
make up
make down
```

## 中间件与鉴权

每个应用都会装配全局治理中间件：`RequestID` → `Logger` → `Recovery`（响应头与响应体 `request_id` 均携带请求 ID，日志与 panic 堆栈也关联该 ID）；并统一处理 `NoRoute`（404）与 `NoMethod`（405）为 JSON 响应。

JWT 设计：

- mini-api 使用 `JWT_SECRET` / `JWT_EXPIRE_HOURS` 签发并校验 `role=mini` 的 token。
- admin-api 使用 `ADMIN_JWT_SECRET` / `ADMIN_JWT_EXPIRE_HOURS` 签发并校验 `role=admin` 的 token。
- 两端密钥与 role 双重隔离：即使配置误用同一密钥，mini token 也无法访问 admin 接口，反之亦然。
- 鉴权头格式：`Authorization: Bearer <token>`；token 缺失/非法/过期返回 `401`，token 合法但角色与当前端不匹配返回 `403`。
- admin 路由组挂载 `middleware.Audit()`，对 POST/PUT/PATCH/DELETE 写操作记录 `[audit]` 日志（管理员、方法、路径、状态码、IP）。

## 配置说明

优先级：**环境变量 > env 文件（`-env` 指定的文件不会覆盖已存在的环境变量） > YAML（`-config` 可选） > 默认值**。

### 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `SERVER_PORT` | 服务监听端口 | `8080`（admin-api 的 env 文件设为 `8081`） |
| `GIN_MODE` | gin 运行模式（debug/release） | `debug` |
| `MYSQL_HOST` / `MYSQL_PORT` | MySQL 地址/端口 | `localhost` / `3306` |
| `MYSQL_USER` / `MYSQL_PASSWORD` | MySQL 账号/密码 | `root` / `123456` |
| `MYSQL_DBNAME` | 数据库名 | `demo` |
| `MYSQL_TABLE_PREFIX` | 表前缀，如 `tp_` → `tp_user` | 空 |
| `MYSQL_MAX_OPEN_CONNS` | 最大连接数（按服务独立配置） | `100` |
| `MYSQL_MAX_IDLE_CONNS` | 最大空闲连接数 | `10` |
| `MYSQL_CONN_MAX_LIFETIME_SECONDS` | 连接最长存活时间（秒） | `300` |
| `JWT_SECRET` | mini-api JWT 密钥 | `change-me-in-production` |
| `JWT_EXPIRE_HOURS` | mini-api token 有效期（小时） | `24` |
| `ADMIN_JWT_SECRET` | admin-api JWT 密钥 | `change-me-admin-in-production` |
| `ADMIN_JWT_EXPIRE_HOURS` | admin-api token 有效期（小时） | `4` |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` | 后台引导管理员账号 | `admin` / `admin123456` |

> 生产环境务必通过部署环境注入并替换默认密钥与管理员密码；mini 与 admin 建议使用不同数据库账号并独立设置连接池上限，避免后台慢查询占用 C 端连接池。

### YAML 配置（可选）

`-config` 指向的 YAML 与 `internal/infra/config.Config` 结构一致：

```yaml
server:
  port: "8080"
  mode: "debug"
mysql:
  host: "localhost"
  port: "3306"
  user: "root"
  password: "123456"
  dbname: "demo"
  table_prefix: ""
  max_open_conns: 100
  max_idle_conns: 10
  conn_max_lifetime_seconds: 300
jwt:
  secret: "mini-secret"
  expire_hours: 24
  admin_secret: "admin-secret"
  admin_expire_hours: 4
admin:
  username: "admin"
  password: "admin123456"
```

## 接口说明

### mini-api（默认 :8080，经 Nginx 暴露 `/api/`）

| 接口 | 方法 | 请求体 / 头 | 说明 |
|------|------|-------------|------|
| `/health` | GET | - | 健康检查（统一响应 `code:0`，`data:{"status":"ok"}`） |
| `/api/v1/register` | POST | `{"username","password","email"}` | 用户注册 |
| `/api/v1/login` | POST | `{"username","password"}` | 用户登录，返回 `data.token` |
| `/api/v1/profile` | GET | `Authorization: Bearer <mini-token>` | 当前登录用户信息 |

### admin-api（默认 :8081，经 Nginx 暴露 `/admin/`）

| 接口 | 方法 | 请求体 / 头 | 说明 |
|------|------|-------------|------|
| `/health` | GET | - | 健康检查（统一响应 `code:0`，`data:{"status":"ok"}`） |
| `/admin/api/v1/login` | POST | `{"username","password"}` | 管理员登录，返回 `data.token` |
| `/admin/api/v1/users` | GET | `Authorization: Bearer <admin-token>`，可选 `?limit=20&offset=0` | 用户分页列表（limit 上限 100） |

### 请求示例

```bash
# 注册
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{"username":"test","password":"123456","email":"test@example.com"}'

# mini 登录并获取资料
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"username":"test","password":"123456"}' | sed -E 's/.*"token":"([^"]+)".*/\1/')
curl http://localhost:8080/api/v1/profile -H "Authorization: Bearer $TOKEN"

# 管理员登录并查询用户列表
ADMIN_TOKEN=$(curl -s -X POST http://localhost:8081/admin/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123456"}' | sed -E 's/.*"token":"([^"]+)".*/\1/')
curl "http://localhost:8081/admin/api/v1/users?limit=10&offset=0" \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

## 测试与常用命令

```bash
make lint       # gofmt 检查 + go vet
make test       # go test ./... -count=1
make test-cover # 生成覆盖率报告
make build      # 编译 bin/mini-api 与 bin/admin-api
make run-mini-api / make run-admin-api
make docker-build / make up / make down
make clean / make tidy
```

## 扩展新业务模块

按现有 `user` 域模式扩展（以 `order` 为例）：

1. `internal/domain/order/`：`entity.go`、`repo.go`、`errors.go`、`service.go`。
2. `internal/infra/persistence/order_repo.go`：实现仓储接口，并在 `migrate.go` 中追加建表语句。
3. `internal/interfaces/mini/{dto,handler}` 与/或 `internal/interfaces/admin/{dto,handler}`：按端定义协议与处理器。
4. 在对应 `router.go` 注册路由（需登录的放入 `middleware.Auth` 受保护组）。
5. 按现有测试风格补齐 service / repository / handler / dto / router 单测。

## 响应约定

| 场景 | 响应 |
|------|------|
| 成功 | `{"code":0,"message":"ok","data":{...},"request_id":"..."}` |
| 注册成功 | `{"code":0,"message":"注册成功","data":{...},"request_id":"..."}` |
| 统一响应结构 | `{"code":0,"message":"ok","data":{...},"request_id":"..."}` |
| 登录成功（mini） | `{"code":0,"message":"登录成功","data":{"token":"...","expires_at":1700000000,"user":{"id":1,"username":"alice",...}}}` |
| 登录成功（admin） | `{"code":0,"message":"登录成功","data":{"token":"...","expires_at":1700000000,"admin":{"username":"admin"}}}` |
| 重复注册 | `{"code":10103,"message":"用户名已存在","request_id":"..."}` |
| 凭证错误 | `{"code":10102,"message":"用户名或密码错误","request_id":"..."}` |
| 管理员登录失败 | `{"code":20101,"message":"管理员账号或密码错误","request_id":"..."}` |
| 未授权/Token 非法或过期 | `{"code":40101,"message":"未授权","request_id":"..."}` |
| 角色不匹配（跨端 token） | `{"code":40301,"message":"禁止访问","request_id":"..."}` |
| 参数绑定失败 | `{"code":40001,"message":"请求参数错误","details":{"username":"不能为空"},"request_id":"..."}` |
| 请求体格式非法 | `{"code":40001,"message":"请求参数错误","details":{"body":"请求体格式错误"},"request_id":"..."}` |
| query 参数非法 | `{"code":40001,"message":"请求参数错误","details":{"limit":"必须为正整数"},"request_id":"..."}` |
| 邮箱格式错误 | `{"code":10106,"message":"邮箱格式不正确","request_id":"..."}` |
| 路由不存在 / 方法不允许 | `40401` / `40501` |
| 未知错误 | `{"code":50000,"message":"服务器内部错误","request_id":"..."}` |

## 错误码规范（方案 A）

- 成功业务码统一为 `0`，HTTP 成功状态统一为 `200`（包括注册/登录）。
- HTTP Status 表达协议语义，`body.code` 表达业务语义，两者解耦并集中登记：
  - `10xxx` 用户域：`10101` 用户不存在（404）、`10102` 凭证错误（401）、`10103` 用户名冲突（409）、`10104~10106` 参数校验（400）、`10107~10108` 必填校验（400）。
  - `20xxx` 管理端/鉴权：`20101` 管理员登录失败（401）。
  - `40xxx` 通用客户端错误：`40001` 参数错误、`40101` 未授权、`40301` 禁止访问、`40401` 资源不存在、`40501` 方法不允许、`40901` 冲突。
  - `50xxx` 服务端错误：`50000` 内部错误。
- `httpx.Error` 使用 `errors.As`，支持包装后的领域错误；`5xx`/未知错误会记录 `[error]` 日志（含 `request_id`、方法、路径、原始错误），响应体统一脱敏为 `50000`，不泄露内部细节。
- `httpx.BindError(c, req, err)` 按请求结构体的 `json` tag 输出字段路径（支持嵌套，如 `address.city_name`），并将校验规则转换为可读中文提示（必填、邮箱格式、长度范围等）；query/path 参数错误也通过 `ErrorWithDetails` 返回字段明细。
- 列表响应返回实际生效的分页参数：`{"items":[...],"total":1,"limit":20,"offset":0}`（limit 上限 100）。
