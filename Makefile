# 若当前环境未把 go 加入 PATH（常见于 IDE/非登录 shell），自动追加默认安装目录；
# 也可手动指定：make test GO=/path/to/go
ifeq ($(shell command -v go 2>/dev/null),)
GO_DEFAULT_DIR := /usr/local/go/bin
ifneq ($(wildcard $(GO_DEFAULT_DIR)/go),)
export PATH := $(GO_DEFAULT_DIR):$(PATH)
endif
endif

GO          ?= go
GOFMT       ?= gofmt
BIN_DIR     := bin
MINI_BIN    := $(BIN_DIR)/mini-api
ADMIN_BIN   := $(BIN_DIR)/admin-api
MINI_ENV    ?= deploy/env/mini-api.env
ADMIN_ENV   ?= deploy/env/admin-api.env
CONFIG      ?=
VERSION     := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS     := -s -w -X main.version=$(VERSION)

.PHONY: help test test-cover lint fmt vet build build-mini-api build-admin-api \
        run-mini-api run-admin-api docker-build docker-build-mini docker-build-admin \
        up down clean tidy all

help: ## 显示可用命令
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

test: ## 运行单元测试
	$(GO) test ./... -count=1

test-cover: ## 运行测试并生成覆盖率报告 coverage.out
	$(GO) test ./... -coverprofile=coverage.out
	$(GO) tool cover -func=coverage.out | tail -n 1

lint: fmt vet ## 代码检查（格式检查 + go vet）

fmt: ## 检查代码格式（gofmt）
	@files="$$($(GOFMT) -l .)"; \
	if [ -n "$$files" ]; then \
		echo "以下文件未通过 gofmt 检查："; echo "$$files"; \
		echo "请执行 gofmt -w . 修复"; exit 1; \
	fi
	@echo "gofmt 检查通过"

vet: ## 运行 go vet
	$(GO) vet ./...

build: build-mini-api build-admin-api ## 编译两个应用入口到 bin/

build-mini-api: ## 编译 mini-api
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(MINI_BIN) ./cmd/mini-api

build-admin-api: ## 编译 admin-api
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(ADMIN_BIN) ./cmd/admin-api

run-mini-api: ## 运行 mini-api（可传 PORT=... CONFIG=...）
	$(GO) run ./cmd/mini-api -env $(MINI_ENV) $(if $(CONFIG),-config $(CONFIG),) $(if $(PORT),-port $(PORT),)

run-admin-api: ## 运行 admin-api（可传 PORT=... CONFIG=...）
	$(GO) run ./cmd/admin-api -env $(ADMIN_ENV) $(if $(CONFIG),-config $(CONFIG),) $(if $(PORT),-port $(PORT),)

docker-build-mini: ## 构建 mini-api 镜像
	docker build --build-arg SERVICE=mini-api -t hello-gin/mini-api .

docker-build-admin: ## 构建 admin-api 镜像
	docker build --build-arg SERVICE=admin-api -t hello-gin/admin-api .

docker-build: docker-build-mini docker-build-admin ## 构建两个应用镜像

up: ## 通过 docker-compose 启动单机编排（Nginx + 双 API + MySQL）
	docker compose up -d --build

down: ## 停止 docker-compose 编排
	docker compose down

clean: ## 清理构建产物与覆盖率文件
	rm -rf $(BIN_DIR) coverage.out

tidy: ## 整理依赖
	$(GO) mod tidy

all: lint test build ## 依次执行 lint、test、build
