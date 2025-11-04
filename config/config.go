package config

import (
	"fmt"
	"github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
	Server ServerConfig `mapstructure:"server"`
	Logger LoggerConfig `mapstructure:"logger"`
	X402   X402Config   `mapstructure:"x402"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"` // debug, release, test
}

// LoggerConfig 日志配置
type LoggerConfig struct {
	Level      string `mapstructure:"level"`       // debug, info, warn, error
	OutputPath string `mapstructure:"output_path"` // stdout, file path
	Format     string `mapstructure:"format"`      // json, console
}

// X402Config x402协议配置
type X402Config struct {
	Enabled        bool   `mapstructure:"enabled"`
	FacilitatorURL string `mapstructure:"facilitator_url"`
	Network        string `mapstructure:"network"`        // ethereum, base, polygon, solana
	TokenContract  string `mapstructure:"token_contract"` // USDC or other token contract address
	RecipientAddr  string `mapstructure:"recipient_addr"` // 接收支付的地址
	Scheme         string `mapstructure:"scheme"`         // exact, upto
}

// Load 从配置文件加载配置
func Load(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.AutomaticEnv()

	// 设置默认值
	setDefaults()

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &config, nil
}

// setDefaults 设置默认配置值
func setDefaults() {
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.mode", "debug")

	viper.SetDefault("logger.level", "info")
	viper.SetDefault("logger.output_path", "stdout")
	viper.SetDefault("logger.format", "console")

	viper.SetDefault("x402.enabled", true)
	viper.SetDefault("x402.scheme", "exact")
	viper.SetDefault("x402.network", "base-sepolia") // 默认使用测试网
}
