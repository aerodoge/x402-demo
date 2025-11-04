package middleware

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"x402-demo/config"
	"x402-demo/logger"
	"x402-demo/model"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	HeaderPayment         = "X-PAYMENT"
	HeaderPaymentResponse = "X-PAYMENT-RESPONSE"
	HeaderPaymentRequired = "X-PAYMENT-REQUIRED"
	X402Version           = "1.0"
)

// X402Config x402中间件配置
type X402Config struct {
	Enabled        bool
	FacilitatorURL string
	Network        string
	TokenContract  string
	RecipientAddr  string
	Scheme         string
	PriceAmount    string                                                       // 价格金额
	ResourceDesc   string                                                       // 资源描述
	Timeout        time.Duration                                                // 超时时间
	VerifyFunc     func(*model.PaymentPayload, *model.PaymentRequirement) error // 自定义验证函数
}

// X402Middleware x402支付中间件
func X402Middleware(cfg *config.Config, opts X402Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 如果x402未启用，直接跳过
		if !cfg.X402.Enabled {
			c.Next()
			return
		}

		// 检查是否存在支付头
		paymentHeader := c.GetHeader(HeaderPayment)

		// 如果没有支付头，返回402 Payment Required
		if paymentHeader == "" {
			handlePaymentRequired(c, cfg, opts)
			return
		}

		// 解析支付负载
		paymentPayload, err := parsePaymentPayload(paymentHeader)
		if err != nil {
			logger.Warn("Failed to parse payment payload",
				zap.Error(err),
				zap.String("payment_header", paymentHeader))
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment payload"})
			c.Abort()
			return
		}

		// 创建支付要求（用于验证）
		requirement := createPaymentRequirement(c, cfg, opts)

		// 验证支付
		if err := verifyPayment(cfg, paymentPayload, requirement, opts.VerifyFunc); err != nil {
			logger.Warn("Payment verification failed",
				zap.Error(err),
				zap.Any("payload", paymentPayload))

			response := model.NewPaymentResponse("failed", "", err.Error())
			responseJSON, _ := json.Marshal(response)
			c.Header(HeaderPaymentResponse, base64.StdEncoding.EncodeToString(responseJSON))

			c.JSON(http.StatusPaymentRequired, gin.H{"error": "Payment verification failed", "message": err.Error()})
			c.Abort()
			return
		}

		// 支付验证成功，继续处理请求
		logger.Info("Payment verified successfully",
			zap.String("scheme", paymentPayload.Scheme),
			zap.String("network", paymentPayload.Network))

		// 设置支付信息到上下文
		c.Set("payment_verified", true)
		c.Set("payment_payload", paymentPayload)

		c.Next()

		// 在响应中添加支付响应头
		if c.Writer.Status() == http.StatusOK {
			response := model.NewPaymentResponse("success", "0x123abc...", "Payment processed successfully")
			responseJSON, _ := json.Marshal(response)
			c.Header(HeaderPaymentResponse, base64.StdEncoding.EncodeToString(responseJSON))
		}
	}
}

// handlePaymentRequired 处理402支付要求响应
func handlePaymentRequired(c *gin.Context, cfg *config.Config, opts X402Config) {
	requirement := createPaymentRequirement(c, cfg, opts)

	paymentRequired := model.NewPaymentRequired(X402Version, []model.PaymentRequirement{requirement})

	// 序列化为JSON并Base64编码
	paymentJSON, err := json.Marshal(paymentRequired)
	if err != nil {
		logger.Error("Failed to marshal payment required", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		c.Abort()
		return
	}

	// 设置响应头
	c.Header(HeaderPaymentRequired, base64.StdEncoding.EncodeToString(paymentJSON))
	c.Header("Content-Type", "application/json")

	// 返回402状态码
	c.JSON(http.StatusPaymentRequired, paymentRequired)
	c.Abort()
}

// createPaymentRequirement 创建支付要求
func createPaymentRequirement(c *gin.Context, cfg *config.Config, opts X402Config) model.PaymentRequirement {
	resourceURL := fmt.Sprintf("%s://%s%s", getScheme(c), c.Request.Host, c.Request.URL.Path)

	return model.NewPaymentRequirement(
		opts.Scheme,
		cfg.X402.Network,
		opts.PriceAmount,
		resourceURL,
		opts.ResourceDesc,
		cfg.X402.RecipientAddr,
		cfg.X402.TokenContract,
		opts.Timeout,
	)
}

// parsePaymentPayload 解析支付负载
func parsePaymentPayload(paymentHeader string) (*model.PaymentPayload, error) {
	// Base64解码
	decoded, err := base64.StdEncoding.DecodeString(paymentHeader)
	if err != nil {
		return nil, fmt.Errorf("base64 decode failed: %w", err)
	}

	// JSON解析
	var payload model.PaymentPayload
	if err := json.Unmarshal(decoded, &payload); err != nil {
		return nil, fmt.Errorf("json unmarshal failed: %w", err)
	}

	return &payload, nil
}

// verifyPayment 验证支付
func verifyPayment(cfg *config.Config, payload *model.PaymentPayload, requirement model.PaymentRequirement, customVerify func(*model.PaymentPayload, *model.PaymentRequirement) error) error {
	// 如果提供了自定义验证函数，使用它
	if customVerify != nil {
		return customVerify(payload, &requirement)
	}

	// 否则，如果配置了facilitator，使用facilitator验证
	if cfg.X402.FacilitatorURL != "" {
		return verifyWithFacilitator(cfg.X402.FacilitatorURL, payload, requirement)
	}

	// 默认本地验证（简单验证，用于demo）
	return verifyLocal(payload, requirement)
}

// verifyLocal 本地验证（简化版，用于demo）
func verifyLocal(payload *model.PaymentPayload, requirement model.PaymentRequirement) error {
	// 验证版本
	if payload.Version != X402Version {
		return fmt.Errorf("unsupported protocol version: %s", payload.Version)
	}

	// 验证方案
	if payload.Scheme != requirement.Scheme {
		return fmt.Errorf("scheme mismatch: expected %s, got %s", requirement.Scheme, payload.Scheme)
	}

	// 验证网络
	if payload.Network != requirement.Network {
		return fmt.Errorf("network mismatch: expected %s, got %s", requirement.Network, payload.Network)
	}

	// 验证签名（这里简化处理，实际应该验证区块链签名）
	if payload.Signature == "" {
		return fmt.Errorf("missing signature")
	}

	// 在实际应用中，这里应该：
	// 1. 解析payload.Payload中的方案特定数据
	// 2. 验证金额是否符合要求
	// 3. 验证签名的有效性
	// 4. 检查是否已经支付过（防止重放攻击）

	logger.Info("Local verification passed (simplified)",
		zap.String("scheme", payload.Scheme),
		zap.String("network", payload.Network))

	return nil
}

// verifyWithFacilitator 通过facilitator验证支付
func verifyWithFacilitator(facilitatorURL string, payload *model.PaymentPayload, requirement model.PaymentRequirement) error {
	verifyReq := model.VerifyRequest{
		PaymentPayload: *payload,
		Requirement:    requirement,
	}

	reqBody, err := json.Marshal(verifyReq)
	if err != nil {
		return fmt.Errorf("failed to marshal verify request: %w", err)
	}

	// 发送POST请求到facilitator的/verify端点
	resp, err := http.Post(
		fmt.Sprintf("%s/verify", facilitatorURL),
		"application/json",
		bytes.NewBuffer(reqBody),
	)
	if err != nil {
		return fmt.Errorf("failed to call facilitator: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("facilitator returned error: %s", string(body))
	}

	var verifyResp model.VerifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&verifyResp); err != nil {
		return fmt.Errorf("failed to decode verify response: %w", err)
	}

	if !verifyResp.Valid {
		return fmt.Errorf("facilitator verification failed: %s", verifyResp.Message)
	}

	logger.Info("Facilitator verification passed",
		zap.String("message", verifyResp.Message),
		zap.String("tx_hash", verifyResp.TxHash))

	return nil
}

// getScheme 获取请求协议（http或https）
func getScheme(c *gin.Context) string {
	if c.Request.TLS != nil {
		return "https"
	}
	if scheme := c.GetHeader("X-Forwarded-Proto"); scheme != "" {
		return scheme
	}
	return "http"
}
