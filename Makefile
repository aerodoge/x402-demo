.PHONY: build run daemon stop clean test help

# 项目名称和构建输出目录
BINARY_NAME=x402-demo
BUILD_DIR=build
CONFIG_FILE=config.yaml
PID_FILE=$(BUILD_DIR)/$(BINARY_NAME).pid

# Go 相关变量
GOBASE=$(shell pwd)
GOBIN=$(GOBASE)/$(BUILD_DIR)
GOFILES=$(wildcard *.go)

# 构建标志
LDFLAGS=-ldflags "-s -w"

## help: 显示帮助信息
help:
	@echo "可用命令:"
	@echo "  make build   - 编译项目到 build 目录"
	@echo "  make run     - 直接运行项目（前台）"
	@echo "  make daemon  - 以守护进程模式运行"
	@echo "  make stop    - 停止守护进程"
	@echo "  make test    - 运行测试"
	@echo "  make clean   - 清理构建文件"
	@echo "  make deps    - 安装/更新依赖"
	@echo "  make fmt     - 格式化代码"
	@echo "  make lint    - 运行代码检查"
	@echo "  make all     - 清理、格式化、构建"

## all: 执行清理、格式化和构建
all: clean fmt build

## build: 编译项目
build:
	@echo "正在编译项目..."
	@mkdir -p $(BUILD_DIR)
	@go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) .
	@echo "编译完成: $(BUILD_DIR)/$(BINARY_NAME)"

## run: 直接运行项目（前台）
run: build
	@echo "启动服务器（前台模式）..."
	@$(BUILD_DIR)/$(BINARY_NAME)

## daemon: 以守护进程模式运行
daemon: build
	@echo "启动服务器（守护进程模式）..."
	@if [ -f $(PID_FILE) ]; then \
		echo "服务器似乎已在运行，PID: $$(cat $(PID_FILE))"; \
		echo "如需重启，请先运行 'make stop'"; \
		exit 1; \
	fi
	@nohup $(BUILD_DIR)/$(BINARY_NAME) > $(BUILD_DIR)/server.log 2>&1 & echo $$! > $(PID_FILE)
	@sleep 1
	@if [ -f $(PID_FILE) ] && kill -0 $$(cat $(PID_FILE)) 2>/dev/null; then \
		echo "服务器已启动，PID: $$(cat $(PID_FILE))"; \
		echo "日志文件: $(BUILD_DIR)/server.log"; \
		echo "使用 'make stop' 停止服务器"; \
	else \
		echo "服务器启动失败，请查看日志: $(BUILD_DIR)/server.log"; \
		rm -f $(PID_FILE); \
		exit 1; \
	fi

## stop: 停止守护进程
stop:
	@if [ -f $(PID_FILE) ]; then \
		echo "正在停止服务器，PID: $$(cat $(PID_FILE))..."; \
		kill $$(cat $(PID_FILE)) 2>/dev/null || true; \
		rm -f $(PID_FILE); \
		echo "服务器已停止"; \
	else \
		echo "没有找到运行中的服务器"; \
	fi

## status: 查看服务器状态
status:
	@if [ -f $(PID_FILE) ]; then \
		PID=$$(cat $(PID_FILE)); \
		if kill -0 $$PID 2>/dev/null; then \
			echo "服务器正在运行，PID: $$PID"; \
			echo "日志文件: $(BUILD_DIR)/server.log"; \
		else \
			echo "PID 文件存在但进程不在运行"; \
			rm -f $(PID_FILE); \
		fi \
	else \
		echo "服务器未运行"; \
	fi

## restart: 重启服务器
restart: stop daemon

## clean: 清理构建文件
clean:
	@echo "清理构建文件..."
	@rm -rf $(BUILD_DIR)
	@rm -f $(BINARY_NAME)
	@echo "清理完成"

## test: 运行测试
test:
	@echo "运行测试..."
	@go test -v ./...

## test-coverage: 运行测试并生成覆盖率报告
test-coverage:
	@echo "运行测试并生成覆盖率报告..."
	@mkdir -p $(BUILD_DIR)
	@go test -v -coverprofile=$(BUILD_DIR)/coverage.out ./...
	@go tool cover -html=$(BUILD_DIR)/coverage.out -o $(BUILD_DIR)/coverage.html
	@echo "覆盖率报告: $(BUILD_DIR)/coverage.html"

## deps: 安装/更新依赖
deps:
	@echo "安装/更新依赖..."
	@go mod download
	@go mod tidy
	@echo "依赖安装完成"

## fmt: 格式化代码
fmt:
	@echo "格式化代码..."
	@go fmt ./...
	@echo "代码格式化完成"

## lint: 运行代码检查（需要安装 golangci-lint）
lint:
	@echo "运行代码检查..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint 未安装，跳过..."; \
		echo "安装命令: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

## vet: 运行 go vet
vet:
	@echo "运行 go vet..."
	@go vet ./...

## check: 运行所有检查（fmt, vet, lint）
check: fmt vet lint

## dev: 开发模式（自动重启）- 需要安装 air
dev:
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "air 未安装，使用普通运行模式..."; \
		echo "安装 air: go install github.com/cosmtrek/air@latest"; \
		$(MAKE) run; \
	fi

## install: 安装到系统（需要 sudo）
install: build
	@echo "安装到系统..."
	@sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/
	@echo "安装完成: /usr/local/bin/$(BINARY_NAME)"

## uninstall: 从系统卸载（需要 sudo）
uninstall:
	@echo "从系统卸载..."
	@sudo rm -f /usr/local/bin/$(BINARY_NAME)
	@echo "卸载完成"

## docker-build: 构建 Docker 镜像
docker-build:
	@echo "构建 Docker 镜像..."
	@docker build -t $(BINARY_NAME):latest .
	@echo "Docker 镜像构建完成: $(BINARY_NAME):latest"

## docker-run: 运行 Docker 容器
docker-run:
	@echo "运行 Docker 容器..."
	@docker run -d -p 8080:8080 --name $(BINARY_NAME) $(BINARY_NAME):latest
	@echo "Docker 容器已启动"

## logs: 查看日志（守护进程模式）
logs:
	@if [ -f $(BUILD_DIR)/server.log ]; then \
		tail -f $(BUILD_DIR)/server.log; \
	else \
		echo "日志文件不存在: $(BUILD_DIR)/server.log"; \
	fi

## logs-tail: 查看最后50行日志
logs-tail:
	@if [ -f $(BUILD_DIR)/server.log ]; then \
		tail -n 50 $(BUILD_DIR)/server.log; \
	else \
		echo "日志文件不存在: $(BUILD_DIR)/server.log"; \
	fi
