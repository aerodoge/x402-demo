package model

import (
	"encoding/json"
	"time"
)

// PaymentRequired 402响应的支付要求
type PaymentRequired struct {
	Version      string               `json:"version"`      // x402协议版本，例如 "1.0"
	Requirements []PaymentRequirement `json:"requirements"` // 支付要求数组
	Error        string               `json:"error,omitempty"`
}

// PaymentRequirement 单个支付要求
type PaymentRequirement struct {
	Scheme        string `json:"scheme"`         // 支付方案: exact, upto
	Network       string `json:"network"`        // 区块链网络: ethereum, base, polygon, solana
	MaxAmount     string `json:"max_amount"`     // 最大支付金额
	ResourceURL   string `json:"resource_url"`   // 资源URL
	Description   string `json:"description"`    // 资源描述
	RecipientAddr string `json:"recipient_addr"` // 接收地址
	AssetContract string `json:"asset_contract"` // 代币合约地址（如USDC）
	Timeout       int64  `json:"timeout"`        // 超时时间（秒）
}

// PaymentPayload 客户端支付负载（Base64编码后放入X-PAYMENT头）
type PaymentPayload struct {
	Version   string          `json:"version"`   // 协议版本
	Scheme    string          `json:"scheme"`    // 选择的支付方案
	Network   string          `json:"network"`   // 选择的网络
	Payload   json.RawMessage `json:"payload"`   // 方案特定的负载数据
	Signature string          `json:"signature"` // 客户端钱包签名
}

// ExactSchemePayload "exact"方案的负载数据
type ExactSchemePayload struct {
	From          string `json:"from"`           // 支付方地址
	To            string `json:"to"`             // 接收方地址
	Amount        string `json:"amount"`         // 精确金额
	AssetContract string `json:"asset_contract"` // 代币合约
	Nonce         string `json:"nonce"`          // 随机数，防止重放
	Timestamp     int64  `json:"timestamp"`      // 时间戳
}

// PaymentResponse 支付响应（放入X-PAYMENT-RESPONSE头）
type PaymentResponse struct {
	Status      string `json:"status"`       // success, failed, pending
	TxHash      string `json:"tx_hash"`      // 交易哈希
	Message     string `json:"message"`      // 消息
	VerifiedAt  int64  `json:"verified_at"`  // 验证时间戳
	ConfirmedAt int64  `json:"confirmed_at"` // 确认时间戳
}

// VerifyRequest facilitator验证请求
type VerifyRequest struct {
	PaymentPayload PaymentPayload     `json:"payment_payload"`
	Requirement    PaymentRequirement `json:"requirement"`
}

// VerifyResponse facilitator验证响应
type VerifyResponse struct {
	Valid   bool   `json:"valid"`
	Message string `json:"message"`
	TxHash  string `json:"tx_hash,omitempty"`
}

// SettleRequest facilitator结算请求
type SettleRequest struct {
	PaymentPayload PaymentPayload     `json:"payment_payload"`
	Requirement    PaymentRequirement `json:"requirement"`
}

// SettleResponse facilitator结算响应
type SettleResponse struct {
	Success     bool   `json:"success"`
	TxHash      string `json:"tx_hash"`
	Message     string `json:"message"`
	ConfirmedAt int64  `json:"confirmed_at"`
}

// NewPaymentRequired 创建402支付要求响应
func NewPaymentRequired(version string, requirements []PaymentRequirement) *PaymentRequired {
	return &PaymentRequired{
		Version:      version,
		Requirements: requirements,
	}
}

// NewPaymentRequirement 创建单个支付要求
func NewPaymentRequirement(scheme, network, maxAmount, resourceURL, description, recipientAddr, assetContract string, timeout time.Duration) PaymentRequirement {
	return PaymentRequirement{
		Scheme:        scheme,
		Network:       network,
		MaxAmount:     maxAmount,
		ResourceURL:   resourceURL,
		Description:   description,
		RecipientAddr: recipientAddr,
		AssetContract: assetContract,
		Timeout:       int64(timeout.Seconds()),
	}
}

// NewPaymentResponse 创建支付响应
func NewPaymentResponse(status, txHash, message string) *PaymentResponse {
	return &PaymentResponse{
		Status:      status,
		TxHash:      txHash,
		Message:     message,
		VerifiedAt:  time.Now().Unix(),
		ConfirmedAt: time.Now().Unix(),
	}
}
