---
name: add-business-module
description: 在 hello-gin 多应用模板（mini-api / admin-api）中扩展新的业务模块（如 article/order）。用于新增 CRUD 或登录鉴权类接口，按 domain → persistence → interfaces(mini/admin) → router → tests 的顺序落地，并遵守分层、context 透传、统一响应/错误码与测试约定。
---

# 扩展新业务模块（hello-gin）

项目为多应用结构：`cmd/mini-api`（C 端，默认 `:8080`，路由前缀 `/api/v1`）与 `cmd/admin-api`（后台，默认 `:8081`，路由前缀 `/admin/api/v1`）共享 `internal/domain` 与 `internal/infra`，端侧协议/鉴权/路由分别位于 `internal/interfaces/mini` 与 `internal/interfaces/admin`。

开始前先阅读对照文件：

- 领域：`internal/domain/user/{entity.go,repo.go,errors.go,service.go}`
- 基础设施：`internal/infra/persistence/{db.go,migrate.go,user_repo.go}`、`internal/infra/httpx/{response.go,errors.go}`、`internal/infra/security/jwt.go`、`internal/infra/config/config.go`
- 端侧：`internal/interfaces/mini/{router.go,middleware/auth.go,handler/auth.go,handler/user.go,dto/*}`、`internal/interfaces/admin/{router.go,middleware/auth.go,middleware/audit.go,handler/auth.go,handler/user.go,dto/*}`
- 入口装配：`cmd/mini-api/main.go`、`cmd/admin-api/main.go`
- 响应/错误码文档：`README.md`

## 分层约定（必须遵守）

1. **domain**（`internal/domain/<name>/`）：
   - `entity.go`：领域实体，只放业务/持久化字段，**不加 json tag**，不直接对外序列化。
   - `repo.go`：仓储接口，所有方法首参 `ctx context.Context`。
   - `errors.go`：领域错误。参考 `domain/user/errors.go`，定义 `Error`（含 `Error()/BizCode()/HTTPStatus()`）或复用同风格结构，供 `httpx.Error` 自动映射。
   - `service.go`：`Service` 接口 + 私有实现 + `NewService(repo)`；入参字段较多用 `<Name>Params` 结构体，**不直接复用端侧 dto**；校验写私有 `validateXxx`；需要密码哈希用 `golang.org/x/crypto/bcrypt`；业务错误定义在 `errors.go`。
   - domain **不 import** `interfaces`、`infra`（保持领域纯洁）。
2. **infra/persistence**（`internal/infra/persistence/<name>_repo.go`）：
   - 实现 domain 的 Repository 接口，构造函数 `New<Name>Repository(db *sql.DB, tablePrefix string) <domain>.<Name>Repository`。
   - 所有方法使用 `ExecContext`/`QueryContext`/`QueryRowContext`；表名带反引号并拼接前缀，例：`` "`" + r.tablePrefix + "<table>`" ``。
   - `sql.ErrNoRows` 返回 `(nil, nil)`；分页查询注意 `rows.Err()`。
   - 在 `internal/infra/persistence/migrate.go` 的 `statements` 追加 `CREATE TABLE IF NOT EXISTS`；时间字段用 `INT` Unix 秒（与 user 表一致）；表名同样带前缀。
   - 同步更新 `README.md` 表/结构说明（如有）。
3. **interfaces 端侧**（按端分别落地，禁止跨端复用响应 DTO）：
   - `internal/interfaces/mini/` 与 `internal/interfaces/admin/` 各自有 `dto/`、`handler/`。
   - **dto**：请求结构体带 `json` + `binding` tag；响应结构体使用显式字段白名单（参考 `mini/dto/user.go`、`admin/dto/user.go`），并提供 `New<Name>Response(e *<domain>.<Name>) *<Name>Response`（处理 nil）。禁止把 domain 实体直接返回给接口，敏感字段（密码等）绝不出现。
   - admin 列表接口建议返回分页元信息：`items/total/limit/offset`，并在 handler 中夹紧 limit 上限（参考 `admin/handler/user.go`）。
   - **handler**：在自己的包声明本端所需 service 接口（依赖抽象，便于 mock）。方法签名 `func (h *<Name>Handler) Xxx(c *gin.Context)`：
     - `c.ShouldBindJSON(&req)` 失败 → `httpx.BindError(c, &req, err)`（输出字段级中文明细）。
     - 调用 service 传 `c.Request.Context()`；domain 参数结构体映射来自 dto。
     - service 出错 → `httpx.Error(c, err)`；成功 → `httpx.Success` / `httpx.SuccessWithMessage` + `dto.New<Name>Response(result)`。
     - 取当前用户：mini 用 `mini/middleware.GetUserID(c)` / `GetUsername(c)`；admin 用 `admin/middleware.GetAdminID(c)` / `GetAdminUsername(c)`。
   - **router**：在对应端 `router.go` 的 `SetupRouter(...)` 中按 `repository → domain service → handler` 装配（需要新增依赖时同步修改该函数签名与 `cmd/*/main.go` 的调用），公共端点放端前缀组，需要登录的路由放入 `Group("")` 并 `Use(middleware.Auth(jwtSecret))`；admin 受保护组还需 `middleware.Audit()`。
4. **响应与错误码约定**（当前方案 A）：
   - 成功业务码 `code: 0`，HTTP 成功状态统一 `200`；响应包含 `request_id`。
   - 错误码分段：`10xxx` 用户域、`20xxx` 管理端/鉴权、`30xxx+` 其他业务域（按模块取未占用号段）、`40xxx` 通用客户端错误（`40001` 参数、`40101` 未授权、`40301` 禁止、`40401` 不存在、`40501` 方法不允许、`40901` 冲突）、`50xxx` 服务端错误（`50000` 内部错误）。
   - HTTP Status 表达协议语义，`body.code` 表达业务语义；未知错误自动脱敏为 `50000` 并在服务端记录 `[error]` 日志。
   - 需要字段明细时用 `httpx.ErrorWithDetails(c, err, map[string]string{...})`；请求体校验一律用 `httpx.BindError(c, &req, err)`。
   - `httpx` 不可 import `observability`（避免循环依赖），`httpx` 自身提供 `GetRequestID`；`observability.RequestID()` 复用 `httpx` 常量。
5. **鉴权与安全**：
   - JWT 逻辑在 `internal/infra/security/jwt.go`，角色常量 `RoleMini` / `RoleAdmin`；mini 与 admin 使用不同密钥（`JWT_SECRET` / `ADMIN_JWT_SECRET`）与不同有效期。
   - 新增端侧中间件放在对应 `interfaces/<端>/middleware/`；token 缺失/非法/过期返回 `401/40101`，签名合法但角色不匹配返回 `403/40301`。
   - admin 写操作会被 `Audit()` 记录 `[audit]` 日志，无需重复实现。
6. **配置**：`internal/infra/config/config.go`（YAML + 环境变量 + env 文件）；默认运行参数在 `deploy/env/mini-api.env`、`deploy/env/admin-api.env`。新增配置项需同时更新 `applyEnv`、默认值、README 与 env 示例（如涉及）。

## 新增模块步骤

以 `<name>`（小写，如 `order`）为例：

1. `internal/domain/<name>/entity.go`：定义 `<Name>` 领域实体及字段注释，`CreatedAt`/`UpdatedAt` 用 `int64`。
2. `internal/domain/<name>/errors.go`：定义模块错误码（选择未占用号段）并实现 `Error()/BizCode()/HTTPStatus()`。
3. `internal/domain/<name>/repo.go`：仓储接口（`Create/FindByID/List/Count/...`，全部首参 `ctx`）。
4. `internal/domain/<name>/service.go`：`<Name>Params`、`<Name>Service` 接口、实现、构造函数与私有 `validateXxx`。
5. `internal/infra/persistence/<name>_repo.go`：实现仓储接口；`migrate.go` 追加建表语句。
6. `internal/interfaces/mini/{dto,handler}` 与/或 `internal/interfaces/admin/{dto,handler}`：按端定义协议与处理器。
7. 在对应端 `router.go` 注册路由并装配依赖；需要时同步更新 `cmd/mini-api/main.go`、`cmd/admin-api/main.go` 的 `setupRouter`。
8. 测试（见下节）。
9. 如需文档同步：更新 `README.md` 的接口说明、目录结构、错误码表与扩展指引。

## 测试要求

每个新模块至少补齐以下单测，风格参考现有 `*_test.go`：

- **domain service / entity**（`internal/domain/<name>/*_test.go`）：
  - 定义实现 Repository 接口的 mock（记录 `lastCtx`），覆盖校验失败、重复/不存在、成功路径、repo 错误；
  - 用 `context.WithValue` 断言 `ctx` 原样透传到 repository；
  - 实体字段与错误接口（`BizCode/HTTPStatus`）测试。
- **infra persistence**（`internal/infra/persistence/<name>_repo_test.go`）：
  - 仿照 `user_repo_test.go`，自建轻量 fake `database/sql/driver`（`driver.ExecerContext`/`QueryerContext` + `driver.Rows`，驱动名用 `atomic` 计数保证唯一）；
  - 验证表名前缀、SQL、参数、扫描与错误分支，无需真实 MySQL。
- **interfaces dto**：`New<Name>Response` 的 nil 与正常转换；断言 JSON 不含敏感字段；列表响应含 `items/total/limit/offset`（如适用）。
- **interfaces handler**：定义实现本端 service 接口的 mock；用 `gin.TestMode` + `httptest` 覆盖：
  - 绑定失败 → `400/40001` + `details` 字段明细（`httpx.BindError`）；
  - 业务错误 → 对应 HTTP 状态码/业务错误码；
  - 成功响应结构（`code:0`、`data` 字段）；
  - 敏感字段不出现；
  - `c.Request.Context()` 透传到 service；
  - 鉴权/用户上下文场景（若涉及）。
- **interfaces middleware/auth**：受保护接口可补 `Authorization` 缺失/非法/过期/角色不匹配（403）/成功场景。
- **router**：对应端 `SetupRouter(...)` 冒烟测试（health、404/405 JSON、受保护路由 401、登录/注册绑定失败等），不依赖真实 DB 的路径可用 `nil`/stub service。
- **cmd**：若修改了入口的配置加载/装配逻辑，需补 `cmd/*/main_test.go`（flags、配置优先级、setupRouter 冒烟）。

## 上下文约定

`handler → domain service → repository` 所有业务方法首参统一为 `ctx context.Context`；handler 传 `c.Request.Context()`，service 原样透传，不要用 `context.Background()`/`context.TODO()`。

## 校验命令

完成后必须执行并全部通过：

```bash
make lint   # gofmt 检查 + go vet
make test   # go test ./... -count=1
make build  # 编译 bin/mini-api 与 bin/admin-api
```

遇到 `go: No such file or directory` 时使用 `make test GO=/path/to/go`，Makefile 已内置默认路径探测。
