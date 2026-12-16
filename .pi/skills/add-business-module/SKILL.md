---
name: add-business-module
description: 在 hello-gin 分层模板中扩展新的业务模块（如 article/order）。用于新增 CRUD 或登录鉴权类接口，按 model → dto → repository → service → handler → router → tests 的顺序落地，并遵守项目分层、context 透传、统一响应与测试约定。
---

# 扩展新业务模块（hello-gin）

按现有 `user` 模块的分层结构新增模块。开始前先阅读目标模块对照文件：`internal/model/user.go`、`internal/dto/user.go`、`internal/repository/user.go`、`internal/service/user.go`、`internal/service/errors.go`、`internal/handler/user.go`、`internal/router/router.go`、`internal/database/migrate.go`。

## 分层约定（必须遵守）

1. **model**（`internal/model/<name>.go`）：只放持久化字段，**不加 json tag**，不直接对外序列化。
2. **dto**（`internal/dto/<name>.go`）：对外协议。请求结构体带 `json` + `binding` tag；响应结构体用显式字段白名单（`UserResponse` 风格），并提供 `New<Name>Response(m *model.<Name>) *<Name>Response` 转换函数（处理 nil）。禁止把 model 直接返回给接口。
3. **repository**（`internal/repository/<name>.go`）：定义接口 + 私有实现 + `New<Name>Repository(db *sql.DB, tablePrefix string)`。所有方法首参 `ctx context.Context`，使用 `ExecContext`/`QueryRowContext`，表名带反引号并拼接 `tablePrefix`，例：`` "`" + r.tablePrefix + "<table>`" ``。
4. **service**（`internal/service/<name>.go`）：定义接口 + 私有实现 + 构造函数。方法首参 `ctx context.Context` 并原样透传给 repository。入参字段较多时使用 `<Name>Params` 参数结构体，**不直接复用 handler 的 dto**。业务错误统一在 `internal/service/errors.go` 用 `errs.New(code, msg, httpStatus)` 定义，新模块取未占用的 1xxx 段号。需要密码哈希用 `golang.org/x/crypto/bcrypt`。
5. **handler**（`internal/handler/<name>.go`）：在自己的包里声明 `<Name>Service` 接口（依赖抽象）。方法签名 `func (h *<Name>Handler) Xxx(c *gin.Context)`，步骤固定：
   - `c.ShouldBindJSON(&req)` 失败 → `response.Error(c, errs.ErrBadRequest)`
   - 调用 service 时传入 `c.Request.Context()`，dto 请求字段映射为 service 参数结构体
   - service 出错 → `response.Error(c, err)`；成功 → `response.SuccessWithMessage(c, "...", dto.New<Name>Response(result))`
6. **router**（`internal/router/router.go`）：在 `SetupRouter` 中按 `repository → service → handler` 装配依赖，并在 `v1` 组注册路由；需要登录态的路由放入 `v1.Group("")` 并 `Use(middleware.Auth(jwtSecret))`，handler 内用 `middleware.GetUserID(c)` / `middleware.GetUsername(c)` 取用户。
7. **database**（`internal/database/migrate.go`）：在 `Migrate` 的 `statements` 中追加 `CREATE TABLE IF NOT EXISTS` 语句，表名使用 `` "`" + tablePrefix + "<table>`" ``；时间字段用 `INT` Unix 秒（与 user 表一致），同时更新 `README.md` 的表说明（如有）。
8. **dto/response/model 边界**：model 不 import dto/handler/service；service 不 import dto/handler；repository 只依赖 model；只有 handler 同时接触 dto 与 model（通过 dto 转换函数）。

## 新增模块步骤

以 `<name>`（小写，如 `article`）为例：

1. `internal/model/<name>.go`：定义 `<Name>` 持久化结构体及字段注释，`CreatedAt`/`UpdatedAt` 用 `int64`。
2. `internal/dto/<name>.go`：定义 `Create<Name>Request` 等请求结构体、`<Name>Response`、`New<Name>Response`。响应字段只暴露必要字段，敏感字段（密码、内部状态等）绝不出现。
3. `internal/repository/<name>.go`：接口（`Create/FindByID/...`，全部首参 `ctx`）+ 实现 + 构造函数；实现中注意时间戳写入、`sql.ErrNoRows` 返回 `(nil, nil)` 的处理。
4. `internal/service/<name>.go`：`<Name>Params`、`<Name>Service` 接口、实现、构造函数；校验逻辑写成私有 `validateXxx` 函数；错误定义在 `internal/service/errors.go`。
5. `internal/handler/<name>.go`：`<Name>Service` 接口、`<Name>Handler`、构造函数与 HTTP 方法；严格遵守上面 handler 步骤。
6. `internal/router/router.go`：装配并注册路由。
7. `internal/database/migrate.go`：追加建表语句。
8. 测试（见下节）。
9. 如需文档同步：更新 `README.md` 的接口说明、目录结构与扩展指引。

## 测试要求

每个新模块至少补齐以下单测，风格参考 `user_test.go`：

- **service**：定义实现 repository 接口的 mock（记录 `lastCtx`），覆盖校验失败、重复/不存在、成功路径、repository 错误；断言 `ctx` 原样透传（用 `context.WithValue` 标记）。
- **handler**：定义实现 `<Name>Service` 接口的 mock；用 `gin.TestMode` + `httptest` 覆盖绑定失败（400）、业务错误（对应状态码/错误码）、成功响应结构、敏感字段不出现，以及 `c.Request.Context()` 透传到 service。
- **dto**：`New<Name>Response` 的 nil 与正常转换，断言响应 JSON 不含敏感字段。
- **repository**：可仿照 `internal/repository/user_test.go` 的自建轻量 fake `database/sql/driver`（`driver.ExecerContext`/`QueryerContext` + `driver.Rows`，驱动名用 `atomic` 计数保证唯一），验证表前缀、SQL、参数、扫描与错误分支，无需真实 MySQL。
- **middleware/auth**：受保护接口可补 `Authorization` 缺失/非法/过期/成功场景。
- **router**：可补新路由的 `SetupRouter(nil, "", "secret")` 冒烟测试。

## 上下文约定

`handler → service → repository` 所有业务方法首参统一为 `ctx context.Context`；handler 传 `c.Request.Context()`，service 透传 `ctx`，不要用 `context.Background()`/`context.TODO()`。

## 校验命令

完成后必须执行并全部通过：

```bash
make lint   # gofmt 检查 + go vet
make test   # go test ./... -count=1
make build  # 可选，验证编译
```

遇到 `go: No such file or directory` 时使用 `make test GO=/path/to/go`，Makefile 已内置默认路径探测。
