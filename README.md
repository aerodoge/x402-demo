# x402-demo

一个基于 x402 协议的 HTTP 支付 demo 项目，演示如何使用区块链支付为 API 端点进行货币化。

## x402 协议简介

x402 是一个开放标准的、HTTP 原生的支付协议，它复活了长期沉睡的 HTTP 状态码 **402 "Payment Required"**，使得区块链支付可以直接集成到 HTTP 请求-响应循环中。

### 核心特性

- **HTTP 原生**: 使用标准 HTTP 头部无缝集成
- **链和代币无关**: 支持多条区块链（Ethereum、Solana、Base、Polygon 等）
- **最小化信任**: 非托管设计，facilitator 无法超出客户意图转移资金
- **用户友好**: 对客户端和服务器隐藏区块链复杂性
- **微支付友好**: 零百分比费用，仅区块链 gas 费用

## 项目结构

```
x402-demo/
├── config/           # 配置管理
│   └── config.go
├── handler/          # HTTP 处理器
│   └── demo.go
├── logger/           # 日志管理
│   └── logger.go
├── middleware/       # 中间件
│   └── x402.go       # x402 支付中间件
├── model/            # 数据模型
│   └── x402.go
├── utils/            # 工具函数
├── config.yaml       # 配置文件
├── main.go           # 主程序入口
└── README.md
```

## 技术栈

- **Web 框架**: [Gin](https://github.com/gin-gonic/gin)
- **日志库**: [Zap](https://github.com/uber-go/zap)
- **配置管理**: [Viper](https://github.com/spf13/viper)
- **协议**: x402 v1.0

## 快速开始

### 1. 安装依赖

```bash
go mod download
# 或使用 Makefile
make deps
```

### 2. 配置

编辑 `config.yaml` 文件，设置你的配置：

```yaml
server:
  host: 0.0.0.0
  port: 8080
  mode: debug

x402:
  enabled: true
  network: base-sepolia
  token_contract: "0x036CbD53842c5426634e7929541eC2318f3dCF7e"  # USDC on Base Sepolia
  recipient_addr: "YOUR_WALLET_ADDRESS"  # 替换为你的接收地址
  scheme: exact
```

### 3. 运行

使用 Makefile（推荐）：

```bash
# 查看所有可用命令
make help

# 编译项目（输出到 build/ 目录）
make build

# 前台运行
make run

# 守护进程模式运行
make daemon

# 停止守护进程
make stop

# 查看服务器状态
make status

# 重启服务器
make restart

# 查看日志
make logs
```

或者直接运行：

```bash
go run main.go
```

服务器将在 `http://localhost:8080` 启动。

## Makefile 命令说明

项目包含了完整的 Makefile，提供以下命令：

### 基本命令

- `make build` - 编译项目到 build 目录
- `make run` - 直接运行项目（前台）
- `make daemon` - 以守护进程模式运行
- `make stop` - 停止守护进程
- `make restart` - 重启服务器
- `make status` - 查看服务器状态
- `make clean` - 清理构建文件

### 开发命令

- `make deps` - 安装/更新依赖
- `make fmt` - 格式化代码
- `make vet` - 运行 go vet 检查
- `make lint` - 运行代码检查（需要 golangci-lint）
- `make check` - 运行所有检查（fmt, vet, lint）
- `make test` - 运行测试
- `make test-coverage` - 运行测试并生成覆盖率报告
- `make dev` - 开发模式（自动重启，需要 air）

### 日志管理

- `make logs` - 实时查看日志（类似 tail -f）
- `make logs-tail` - 查看最后 50 行日志

### 其他命令

- `make all` - 清理、格式化、构建
- `make install` - 安装到系统（需要 sudo）
- `make uninstall` - 从系统卸载（需要 sudo）
- `make docker-build` - 构建 Docker 镜像
- `make docker-run` - 运行 Docker 容器
- `make help` - 显示帮助信息

### 使用示例

```bash
# 完整的开发流程
make deps          # 安装依赖
make fmt           # 格式化代码
make build         # 编译
make daemon        # 启动守护进程
make status        # 检查状态
make logs-tail     # 查看日志
make stop          # 停止服务

# 测试和部署
make test          # 运行测试
make all           # 清理、格式化、构建
make daemon        # 启动服务
```

## API 端点

### 免费端点（无需支付）

#### `GET /`
主页，显示所有可用端点。

```bash
curl http://localhost:8080/
```

#### `GET /health`
健康检查。

```bash
curl http://localhost:8080/health
```

#### `GET /api/free`
免费的 API 端点示例。

```bash
curl http://localhost:8080/api/free
```

#### `GET /payment-info`
获取支付信息和价格。

```bash
curl http://localhost:8080/payment-info
```

#### `GET /mock-payment`
生成模拟的支付负载（用于测试）。

```bash
curl http://localhost:8080/mock-payment?amount=0.01
```

### 付费端点（需要 x402 支付）

#### `GET /api/premium`
高级内容端点 - **0.01 USDC**

不带支付头的请求会返回 402 状态码：

```bash
curl -i http://localhost:8080/api/premium
```

响应：
```
HTTP/1.1 402 Payment Required
X-PAYMENT-REQUIRED: <base64-encoded-payment-requirements>
Content-Type: application/json

{
  "version": "1.0",
  "requirements": [
    {
      "scheme": "exact",
      "network": "base-sepolia",
      "max_amount": "10000",
      "resource_url": "http://localhost:8080/api/premium",
      ...
    }
  ]
}
```

带支付头的请求：

```bash
curl -i http://localhost:8080/api/premium \
  -H "X-PAYMENT: <base64-encoded-payment-payload>"
```

#### `GET /api/expensive`
昂贵的计算 API - **0.05 USDC**

```bash
curl -i http://localhost:8080/api/expensive \
  -H "X-PAYMENT: <base64-encoded-payment-payload>"
```

#### `GET /api/query?q=<query>`
数据查询 API - **0.02 USDC**

```bash
curl -i http://localhost:8080/api/query?q=example \
  -H "X-PAYMENT: <base64-encoded-payment-payload>"
```

## x402 支付流程

### 1. 客户端请求资源（无支付）

```bash
curl -i http://localhost:8080/api/premium
```

### 2. 服务器返回 402 Payment Required

响应包含 `X-PAYMENT-REQUIRED` 头，其中包含支付要求的 Base64 编码 JSON：

```json
{
  "version": "1.0",
  "requirements": [
    {
      "scheme": "exact",
      "network": "base-sepolia",
      "max_amount": "10000",
      "resource_url": "http://localhost:8080/api/premium",
      "description": "Premium content access",
      "recipient_addr": "0x...",
      "asset_contract": "0x036CbD53842c5426634e7929541eC2318f3dCF7e",
      "timeout": 300
    }
  ]
}
```

### 3. 客户端创建支付负载

客户端根据支付要求创建支付负载，使用钱包签名：

```json
{
  "version": "1.0",
  "scheme": "exact",
  "network": "base-sepolia",
  "payload": {
    "from": "0x...",
    "to": "0x...",
    "amount": "10000",
    "asset_contract": "0x036CbD53842c5426634e7929541eC2318f3dCF7e",
    "nonce": "random-nonce",
    "timestamp": 1234567890
  },
  "signature": "0x..."
}
```

### 4. 客户端发送带支付头的请求

将支付负载 Base64 编码后放入 `X-PAYMENT` 头：

```bash
curl -i http://localhost:8080/api/premium \
  -H "X-PAYMENT: <base64-encoded-payment-payload>"
```

### 5. 服务器验证并返回资源

如果支付验证通过，服务器返回 200 OK，响应包含 `X-PAYMENT-RESPONSE` 头：

```json
{
  "status": "success",
  "tx_hash": "0x...",
  "message": "Payment processed successfully",
  "verified_at": 1234567890,
  "confirmed_at": 1234567890
}
```

## 测试

### 测试免费端点

```bash
# 健康检查
curl http://localhost:8080/health

# 免费端点
curl http://localhost:8080/api/free

# 支付信息
curl http://localhost:8080/payment-info
```

### 测试付费端点（无支付）

```bash
# 应该返回 402 Payment Required
curl -i http://localhost:8080/api/premium
curl -i http://localhost:8080/api/expensive
curl -i http://localhost:8080/api/query?q=test
```

### 测试付费端点（带模拟支付）

在实际生产环境中，客户端需要使用真实的钱包签名。在这个 demo 中，我们实现了简化的验证：

```bash
# 1. 获取模拟支付负载
PAYLOAD=$(curl -s http://localhost:8080/mock-payment?amount=0.01 | jq -r '.payload | @base64')

# 2. 使用模拟支付负载访问付费端点
curl -i http://localhost:8080/api/premium \
  -H "X-PAYMENT: $PAYLOAD"
```

**注意**: 这个 demo 使用简化的本地验证。在生产环境中，应该：
1. 配置真实的 facilitator URL
2. 实现完整的签名验证
3. 检查区块链交易状态
4. 防止重放攻击

## 配置说明

### 服务器配置

- `server.host`: 监听地址（默认: 0.0.0.0）
- `server.port`: 监听端口（默认: 8080）
- `server.mode`: Gin 模式（debug, release, test）

### 日志配置

- `logger.level`: 日志级别（debug, info, warn, error）
- `logger.output_path`: 输出路径（stdout 或文件路径）
- `logger.format`: 日志格式（json, console）

### x402 配置

- `x402.enabled`: 是否启用 x402 支付（true/false）
- `x402.facilitator_url`: Facilitator 服务地址（可选）
- `x402.network`: 区块链网络（base-sepolia, polygon-amoy 等）
- `x402.token_contract`: 代币合约地址（如 USDC）
- `x402.recipient_addr`: 接收支付的钱包地址
- `x402.scheme`: 支付方案（exact, upto）

## 中间件使用

在你的代码中使用 x402 中间件：

```go
import "x402-demo/middleware"

// 为路由添加 x402 支付中间件
r.GET("/api/premium", middleware.X402Middleware(cfg, middleware.X402Config{
    Enabled:      true,
    PriceAmount:  "10000",        // 0.01 USDC (假设 6 位小数)
    ResourceDesc: "Premium content",
    Timeout:      300 * time.Second,
}), handler.PremiumEndpoint)
```

## 生产部署建议

1. **使用真实的 Facilitator**: 配置可靠的 x402 facilitator 服务
2. **启用 HTTPS**: 在生产环境中使用 TLS/SSL
3. **实现完整验证**: 验证区块链签名和交易状态
4. **防止重放攻击**: 实现 nonce 检查和时间戳验证
5. **监控和日志**: 启用生产级别的日志和监控
6. **速率限制**: 添加 API 速率限制防止滥用
7. **数据库**: 记录支付历史到数据库

## 支持的网络和代币

### 测试网
- Base Sepolia
- Polygon Amoy
- Avalanche Fuji
- Solana Devnet

### 主网
- Ethereum
- Base
- Polygon
- Avalanche C-Chain
- Solana

### 支持的代币
- USDC (推荐)
- USDT
- DAI
- 原生代币（ETH, MATIC, AVAX, SOL 等）

## 相关资源

- [x402 官方仓库](https://github.com/coinbase/x402)
- [x402 规范文档](https://github.com/coinbase/x402/blob/main/SPEC.md)
- [Gin 框架文档](https://gin-gonic.com/docs/)
- [Zap 日志文档](https://pkg.go.dev/go.uber.org/zap)
- [Viper 配置文档](https://github.com/spf13/viper)

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！

## 问题反馈

如有问题，请提交 Issue 或联系维护者。
