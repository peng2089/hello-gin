# hello-gin 项目模板

基于 **Go + Gin + MySQL** 的可复用 Web 项目模板，已实现用户登录、注册功能作为示例，采用分层架构，便于在此基础上快速扩展新业务模块。

## 技术栈

- 语言：Go
- Web 框架：Gin
- 数据库：MySQL
- 密码加密：bcrypt
- 配置：YAML + 环境变量

## 项目结构

```
hello-gin/
├── main.go                     # 入口：加载配置、初始化、优雅关闭
├── config.yaml                 # 配置文件（数据库、端口、运行模式）
├── .env.example                # 环境变量示例
├── config/
│   └── config.go               # 配置加载（yaml + 环境变量覆盖 + 默认值）
├── internal/                   # 私有业务代码
│   ├── model/                  # 持久化模型（仅数据库字段，无 json tag）
│   │   └── user.go
│   ├── dto/                    # 对外协议结构（请求/响应，含校验与字段白名单）
│   │   └── user.go
│   ├── repository/              # 数据访问层（接口 + 实现）
│   │   └── user.go
│   ├── service/                # 业务逻辑层
│   │   ├── user.go             # 注册/登录业务
│   │   └── errors.go           # 业务错误码定义
│   ├── handler/                # HTTP 处理器层（参数绑定、调用 service）
│   │   └── user.go
│   ├── middleware/             # 中间件层
│   │   ├── request_id.go       # Request ID 生成与透传
│   │   ├── logger.go           # 访问日志
│   │   ├── recovery.go         # panic 捕获
│   │   └── auth.go             # JWT 签发、解析与鉴权
│   ├── router/                 # 路由装配（依赖注入）
│   │   └── router.go
│   ├── database/               # 数据库连接与迁移
│   │   ├── db.go
│   │   └── migrate.go
│   └── pkg/                    # 通用基础设施
│       ├── response/           # 统一响应
│       └── errs/               # 错误类型
└── go.mod
```

## 分层架构说明

```
请求 → handler（参数绑定/校验）→ service（业务逻辑）→ repository（数据访问）→ MySQL
```

| 层 | 职责 | 依赖 |
|----|------|------|
| handler | 绑定 dto 请求参数、调用 service、将 model 转为 dto 响应 | service 接口、dto、model |
| service | 业务逻辑、事务编排、密码加密 | repository 接口、model |
| repository | 数据库 CRUD | model |
| model | 持久化模型定义（不对外暴露） | 无 |
| dto | 对外请求/响应协议定义 | model（仅响应转换） |
| middleware | RequestID、日志、panic 恢复、JWT 鉴权 | pkg/response、pkg/errs |

> 通过接口解耦：handler 依赖 service 接口、service 依赖 repository 接口，便于单元测试与替换实现。
>
> 上下文约定：`handler → service → repository` 的调用方法首参统一为 `ctx context.Context`，handler 传入 `c.Request.Context()`，service 原样透传，用于超时控制、链路追踪与取消信号。

## 快速开始

### 1. 准备数据库

确保 MySQL 已创建数据库 `demo`（连接信息见 `config.yaml`）。

### 2. 安装依赖

```bash
# 配置proxy
go env -w GOPROXY=https://goproxy.cn,direct

go mod tidy
```

### 3. 启动

```bash
# 使用默认配置（读取 config.yaml）
go run .

# 指定端口（命令行参数优先于配置文件）
go run . -port 18080

# 指定配置文件
go run . -config /path/to/config.yaml
```

## 中间件与鉴权

全局中间件顺序：`RequestID` → `Logger` → `Recovery`（每个响应带 `X-Request-ID` 头，日志与 panic 堆栈均关联该 ID）。

JWT 鉴权：

- 签发：`middleware.GenerateToken(secret, ttl, userID, username)`
- 鉴权中间件：`middleware.Auth(secret)`，校验 `Authorization: Bearer <token>`，通过后可通过 `middleware.GetUserID(c)` / `middleware.GetUsername(c)` 获取用户信息
- 登录接口 `/api/v1/login` 成功后返回 `data.token`，后续请求携带 `Authorization: Bearer <token>`
- 受保护路由组已在 `internal/router/router.go` 中启用：

```go
v1Auth := v1.Group("")
v1Auth.Use(middleware.Auth(jwtSecret))
{
    v1Auth.GET("/profile", userHandler.Profile)
}
```

配置项 `jwt.secret`、`jwt.expire_hours`（环境变量 `JWT_SECRET`、`JWT_EXPIRE_HOURS`）。生产环境务必替换默认 secret。

程序启动时会**自动建表**（默认创建 `users` 表，可通过 `table_prefix` 配置表前缀），无需手动建表。

## 配置说明

配置优先级：**命令行参数 > 环境变量 > config.yaml > 默认值**。

### config.yaml

```yaml
server:
  port: "8080"     # 监听端口
  mode: "debug"    # debug / release

mysql:
  host: "localhost"
  port: "3306"
  user: "root"
  password: "123456"
  dbname: "demo"
  table_prefix: ""   # 数据表前缀，如 tp_ 则用户表为 tp_users
```

### 环境变量（部署时推荐使用，避免敏感信息入库）

| 变量 | 说明 |
|------|------|
| `SERVER_PORT` | 监听端口 |
| `GIN_MODE` | 运行模式 |
| `MYSQL_HOST` | 数据库地址 |
| `MYSQL_PORT` | 数据库端口 |
| `MYSQL_USER` | 数据库账号 |
| `MYSQL_PASSWORD` | 数据库密码 |
| `MYSQL_DBNAME` | 数据库名 |
| `MYSQL_TABLE_PREFIX` | 数据表前缀 |
| `JWT_SECRET` | JWT 签名密钥 |
| `JWT_EXPIRE_HOURS` | JWT 有效期（小时） |

## 接口说明

| 接口 | 方法 | 请求体 | 说明 |
|------|------|--------|------|
| `/health` | GET | - | 健康检查 |
| `/api/v1/register` | POST | `{"username","password","email"}` | 用户注册 |
| `/api/v1/login` | POST | `{"username","password"}` | 用户登录（返回 `token`） |
| `/api/v1/profile` | GET | -（需 `Authorization: Bearer <token>`） | 当前登录用户信息 |

### 请求示例

注册：

```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"123456","email":"alice@example.com"}'
```

登录：

```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"123456"}'
```

获取用户信息:

```bash
curl -X GET http://localhost:8080/api/v1/profile \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjEsInVzZXJuYW1lIjoiYWxpY2UiLCJpYXQiOjE3OTc0NzgwNzgsImV4cCI6MTc5NzU2NDQ3OH0.DNZNmd-TgEen1QzNIoJzeZOZtrNqo-J6_Y7v45sYKUc"
```

## 测试结果

| 场景 | 响应 |
|------|------|
| 健康检查 | `{"status":"ok"}` |
| 注册成功 | `{"code":200,"message":"注册成功","data":{...}}` |
| 重复注册 | `{"code":1003,"message":"用户名已存在"}` |
| 登录成功 | `{"code":200,"message":"登录成功","data":{...}}` |
| 密码错误 | `{"code":1002,"message":"用户名或密码错误"}` |
| 缺失参数 | `{"code":400,"message":"请求参数错误"}` |
| 邮箱格式错误 | `{"code":1006,"message":"邮箱格式不正确"}` |

## 如何扩展新业务模块

以添加「文章（article）」为例：

1. **model**：在 `internal/model/` 新建 `article.go` 定义持久化结构体。
2. **dto**：在 `internal/dto/` 新建 `article.go` 定义请求/响应结构体及 model 到响应的转换函数。
3. **repository**：在 `internal/repository/` 新建 `article.go`，定义 `ArticleRepository` 接口并实现。
4. **service**：在 `internal/service/` 新建 `article.go`，定义业务逻辑；错误码加到 `errors.go`。
5. **handler**：在 `internal/handler/` 新建 `article.go`，绑定 dto 请求参数并调用 service。
6. **router**：在 `internal/router/router.go` 中装配依赖并注册路由。

## 注意事项

1. **数据库准备**：请确保已创建对应数据库（默认 `demo`）。
2. **密码安全**：密码使用 bcrypt 加密存储。
3. **自动建表**：启动时自动执行迁移，创建所需表。
4. **端口占用**：若 8080 被占用，用 `-port` 参数指定其他端口。
5. **配置安全**：生产环境请用环境变量注入数据库密码，不要把敏感信息提交到 `config.yaml`。
