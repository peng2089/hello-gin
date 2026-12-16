# 若当前环境未把 go 加入 PATH（常见于 IDE/非登录 shell），自动追加默认安装目录；
# 也可手动指定：make test GO=/path/to/go
ifeq ($(shell command -v go 2>/dev/null),)
GO_DEFAULT_DIR := /usr/local/go/bin
ifneq ($(wildcard $(GO_DEFAULT_DIR)/go),)
export PATH := $(GO_DEFAULT_DIR):$(PATH)
endif
endif

GO       ?= go
GOFMT    ?= gofmt
APP_NAME := hello-gin
BIN_DIR  := bin
BIN      := $(BIN_DIR)/$(APP_NAME)
CONFIG   := config.yaml
PORT     :=

# 可选：指定构建时的版本信息
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: help test test-cover lint fmt vet build run clean tidy all

help: ## 显示可用命令
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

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

build: ## 编译二进制到 bin/hello-gin
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) .

run: ## 运行服务（可传 CONFIG=... PORT=...）
	$(GO) run . -config $(CONFIG) $(if $(PORT),-port $(PORT),)

clean: ## 清理构建产物与覆盖率文件
	rm -rf $(BIN_DIR) coverage.out

tidy: ## 整理依赖
	$(GO) mod tidy

all: lint test build ## 依次执行 lint、test、build
