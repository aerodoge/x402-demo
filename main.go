package main

import (
	"fmt"
	"os"
	"time"
	"x402-demo/config"
	"x402-demo/handler"
	"x402-demo/logger"
	"x402-demo/middleware"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// 加载配置
	cfg, err := config.Load("config.yaml")
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	if err := logger.Init(cfg.Logger); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting x402-demo server",
		zap.String("host", cfg.Server.Host),
		zap.Int("port", cfg.Server.Port),
		zap.String("mode", cfg.Server.Mode))

	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 创建Gin引擎
	r := gin.New()

	// 添加全局中间件
	r.Use(gin.Recovery())
	r.Use(loggerMiddleware())
	r.Use(corsMiddleware())

	// 创建handler
	demoHandler := handler.NewDemoHandler()

	// 公开路由（不需要支付）
	public := r.Group("/")
	{
		public.GET("/health", demoHandler.HealthCheck)
		public.GET("/", homeHandler)
		public.GET("/api/free", demoHandler.FreeEndpoint)
		public.GET("/payment-info", demoHandler.PaymentInfo)
		public.GET("/mock-payment", demoHandler.MockPaymentPayload)
	}

	// 付费路由（需要x402支付）
	paid := r.Group("/api")
	{
		// Premium端点 - 0.01 USDC
		paid.GET("/premium", middleware.X402Middleware(cfg, middleware.X402Config{
			Enabled:      cfg.X402.Enabled,
			PriceAmount:  "10000", // 0.01 USDC (假设6位小数)
			ResourceDesc: "Premium content access",
			Timeout:      300 * time.Second,
		}), demoHandler.PremiumEndpoint)

		// Expensive API端点 - 0.05 USDC
		paid.GET("/expensive", middleware.X402Middleware(cfg, middleware.X402Config{
			Enabled:      cfg.X402.Enabled,
			PriceAmount:  "50000", // 0.05 USDC
			ResourceDesc: "Expensive computation API",
			Timeout:      300 * time.Second,
		}), demoHandler.ExpensiveAPIEndpoint)

		// Query端点 - 0.02 USDC
		paid.GET("/query", middleware.X402Middleware(cfg, middleware.X402Config{
			Enabled:      cfg.X402.Enabled,
			PriceAmount:  "20000", // 0.02 USDC
			ResourceDesc: "Data query API",
			Timeout:      300 * time.Second,
		}), demoHandler.DataQueryEndpoint)
	}

	// 启动服务器
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	logger.Info("Server is ready to handle requests", zap.String("address", addr))

	if err := r.Run(addr); err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
}

// homeHandler 首页处理器
func homeHandler(c *gin.Context) {
	c.JSON(200, gin.H{
		"message":  "Welcome to x402-demo API",
		"version":  "1.0.0",
		"protocol": "x402 v1.0",
		"endpoints": gin.H{
			"free": []string{
				"GET /health - Health check",
				"GET / - Home page",
				"GET /api/free - Free endpoint",
				"GET /payment-info - Payment information",
				"GET /mock-payment - Generate mock payment payload",
			},
			"paid": []string{
				"GET /api/premium - Premium content (0.01 USDC)",
				"GET /api/expensive - Expensive API (0.05 USDC)",
				"GET /api/query - Data query API (0.02 USDC)",
			},
		},
		"documentation": "See README.md for usage instructions",
	})
}

// loggerMiddleware 日志中间件
func loggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()

		logger.Info("Request handled",
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.Int("status", statusCode),
			zap.Duration("latency", latency),
			zap.String("ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
		)
	}
}

// corsMiddleware CORS中间件
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, X-PAYMENT, X-PAYMENT-REQUIRED, X-PAYMENT-RESPONSE")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Expose-Headers", "X-PAYMENT-REQUIRED, X-PAYMENT-RESPONSE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
