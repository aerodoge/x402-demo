package handler

import (
	"encoding/json"
	"net/http"
	"time"
	"x402-demo/logger"
	"x402-demo/model"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// DemoHandler demo API处理器
type DemoHandler struct{}

// NewDemoHandler 创建新的demo处理器
func NewDemoHandler() *DemoHandler {
	return &DemoHandler{}
}

// FreeEndpoint 免费端点，不需要支付
func (h *DemoHandler) FreeEndpoint(c *gin.Context) {
	logger.Info("Free endpoint accessed", zap.String("path", c.Request.URL.Path))

	c.JSON(http.StatusOK, gin.H{
		"message": "This is a free endpoint, no payment required!",
		"data": gin.H{
			"timestamp": time.Now().Unix(),
			"tip":       "Try accessing /api/premium for paid content",
		},
	})
}

// PremiumEndpoint 付费端点，需要x402支付
func (h *DemoHandler) PremiumEndpoint(c *gin.Context) {
	// 检查支付是否已验证（由x402中间件设置）
	paymentVerified, exists := c.Get("payment_verified")
	if !exists || !paymentVerified.(bool) {
		// 这个情况理论上不应该发生，因为中间件会拦截
		c.JSON(http.StatusPaymentRequired, gin.H{
			"error": "Payment required",
		})
		return
	}

	// 获取支付信息
	paymentPayload, _ := c.Get("payment_payload")

	logger.Info("Premium endpoint accessed with valid payment",
		zap.String("path", c.Request.URL.Path),
		zap.Any("payment", paymentPayload))

	c.JSON(http.StatusOK, gin.H{
		"message": "Welcome to premium content!",
		"data": gin.H{
			"content":      "This is exclusive premium content that requires payment.",
			"timestamp":    time.Now().Unix(),
			"paid":         true,
			"payment_info": paymentPayload,
		},
	})
}

// ExpensiveAPIEndpoint 昂贵的API调用
func (h *DemoHandler) ExpensiveAPIEndpoint(c *gin.Context) {
	paymentVerified, exists := c.Get("payment_verified")
	if !exists || !paymentVerified.(bool) {
		c.JSON(http.StatusPaymentRequired, gin.H{
			"error": "Payment required",
		})
		return
	}

	logger.Info("Expensive API endpoint accessed",
		zap.String("path", c.Request.URL.Path))

	// 模拟一个计算密集型操作
	time.Sleep(100 * time.Millisecond)

	c.JSON(http.StatusOK, gin.H{
		"message": "Computation completed successfully",
		"data": gin.H{
			"result":    "42",
			"timestamp": time.Now().Unix(),
			"cost":      "0.05 USDC",
		},
	})
}

// DataQueryEndpoint 数据查询端点
func (h *DemoHandler) DataQueryEndpoint(c *gin.Context) {
	paymentVerified, exists := c.Get("payment_verified")
	if !exists || !paymentVerified.(bool) {
		c.JSON(http.StatusPaymentRequired, gin.H{
			"error": "Payment required",
		})
		return
	}

	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Missing query parameter 'q'",
		})
		return
	}

	logger.Info("Data query endpoint accessed",
		zap.String("query", query))

	c.JSON(http.StatusOK, gin.H{
		"message": "Query executed successfully",
		"data": gin.H{
			"query":     query,
			"results":   []string{"result1", "result2", "result3"},
			"count":     3,
			"timestamp": time.Now().Unix(),
		},
	})
}

// HealthCheck 健康检查端点
func (h *DemoHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"version":   "1.0.0",
	})
}

// PaymentInfo 获取支付信息
func (h *DemoHandler) PaymentInfo(c *gin.Context) {
	info := gin.H{
		"protocol": "x402",
		"version":  "1.0",
		"endpoints": []gin.H{
			{
				"path":        "/api/premium",
				"price":       "0.01 USDC",
				"description": "Premium content endpoint",
			},
			{
				"path":        "/api/expensive",
				"price":       "0.05 USDC",
				"description": "Expensive computation endpoint",
			},
			{
				"path":        "/api/query",
				"price":       "0.02 USDC",
				"description": "Data query endpoint",
			},
		},
		"supported_networks": []string{"base-sepolia", "polygon-amoy"},
		"supported_tokens":   []string{"USDC"},
	}

	c.JSON(http.StatusOK, info)
}

// MockPaymentPayload 模拟支付负载生成（用于测试）
func (h *DemoHandler) MockPaymentPayload(c *gin.Context) {
	scheme := c.DefaultQuery("scheme", "exact")
	network := c.DefaultQuery("network", "base-sepolia")
	amount := c.DefaultQuery("amount", "0.01")

	// 创建模拟的支付负载
	exactPayload := model.ExactSchemePayload{
		From:          "0x1234567890123456789012345678901234567890",
		To:            "0x0987654321098765432109876543210987654321",
		Amount:        amount,
		AssetContract: "0x036CbD53842c5426634e7929541eC2318f3dCF7e",
		Nonce:         "random-nonce-12345",
		Timestamp:     time.Now().Unix(),
	}

	payloadJSON, _ := json.Marshal(exactPayload)

	mockPayload := model.PaymentPayload{
		Version:   "1.0",
		Scheme:    scheme,
		Network:   network,
		Payload:   payloadJSON,
		Signature: "mock-signature-for-testing-purposes",
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Mock payment payload generated (for testing only)",
		"payload": mockPayload,
		"note":    "In production, this would be generated and signed by the client's wallet",
	})
}
