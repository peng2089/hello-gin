# Plan

## 架构

多可执行入口（cmd/mini-api 与 cmd/admin-api）+ 共享领域/基础设施库（或抽离核心领域服务）+ 网关/反向代理独立路由与安全策略 + 优雅启停与全链路治理。

## 最佳目录结构
在 cmd/ 下拆出两个独立进程入口，各自拥有独立的配置加载、端口/健康检查和启动生命周期，同时复用 internal/ 下的共享组件与业务逻辑：
```
app-platform/
├── Makefile                        # 多入口构建、测试、Lint、镜像构建快捷命令
├── Dockerfile                      # 多阶段构建（支持 SERVICE=mini-api / admin-api）
├── docker-compose.yml              # 本地/单机容器编排（Nginx + 双 API + 依赖服务）
├── go.mod
├── go.sum
│
├── cmd/                            # 1. 可执行入口层：只做装配、配置加载、启停与优雅退出
│   ├── mini-api/
│   │   └── main.go
│   └── admin-api/
│       └── main.go
│
├── internal/
│   ├── interfaces/                 # 2. 端侧接口/协议层：HTTP 路由、Handler、DTO、端侧鉴权
│   │   ├── mini/                   # 前台小程序 API（高并发、C 端协议、轻量化字段）
│   │   │   ├── router.go
│   │   │   ├── middleware/
│   │   │   │   └── auth.go         # 小程序会话/Token 校验、C 端风控/限流
│   │   │   ├── handler/
│   │   │   │   ├── auth.go
│   │   │   │   ├── user.go
│   │   │   │   └── order.go
│   │   │   └── dto/
│   │   │       ├── auth.go
│   │   │       ├── user.go
│   │   │       └── order.go
│   │   │
│   │   └── admin/                  # 后台管理 API（强鉴权、RBAC、审计、复杂筛选/导出）
│   │       ├── router.go
│   │       ├── middleware/
│   │       │   ├── auth.go         # 管理员身份、RBAC 权限校验
│   │       │   └── audit.go        # 敏感写操作审计日志
│   │       ├── handler/
│   │       │   ├── auth.go
│   │       │   ├── user.go
│   │       │   └── order.go
│   │       └── dto/
│   │           ├── auth.go
│   │           ├── user.go
│   │           └── order.go
│   │
│   ├── domain/                     # 3. 核心业务领域层：按业务域自治，供 mini 与 admin 调用
│   │   ├── user/
│   │   │   ├── entity.go           # 核心领域实体与业务状态规则
│   │   │   ├── service.go          # 领域用例/业务编排
│   │   │   ├── repo.go             # 仓储接口定义（依赖倒置，不直接绑死 ORM 细节）
│   │   │   └── errors.go           # 领域内聚错误定义
│   │   └── order/
│   │       ├── entity.go
│   │       ├── service.go
│   │       ├── repo.go
│   │       └── errors.go
│   │
│   └── infra/                      # 4. 基础设施层：外部依赖实现与通用技术能力
│       ├── config/                 # 配置加载与按服务名/环境变量覆盖
│       ├── persistence/            # 数据库与仓储具体实现（按域或按连接池区分）
│       │   ├── db.go               # 支持按服务配置连接池上限与超时
│       │   ├── migrate.go
│       │   ├── user_repo.go
│       │   └── order_repo.go
│       ├── cache/                  # Redis 客户端、分布式锁、限流/缓存封装
│       ├── observability/          # 结构化日志、Metrics、Trace、RequestID、Recovery
│       └── httpx/                  # 通用 HTTP 响应封装、CORS、错误码映射
│
└── deploy/                         # 部署与网关配置（与代码演进解耦）
    ├── nginx/
    │   └── default.conf            # 域名/路径分流、后台白名单/超时隔离
    └── env/
        ├── mini-api.env            # mini-api 运行参数（端口、连接池、限流）
        └── admin-api.env           # admin-api 运行参数（端口、连接池、超时）
```

规模期关键细节：虽然共用 internal/domain，但数据库连接池上限、读写超时、Redis 前缀/连接池、限流阈值建议按 mini 和 admin 分别配置，避免后台慢查询或大导出把小程序连接池占满。

## 附录
- 当前的用户注册、登录放到mini-api下