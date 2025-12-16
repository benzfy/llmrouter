// Package config 处理配置加载和解析
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// RouteRule 路由规则
type RouteRule struct {
	Pattern  string `json:"pattern"`  // 模式，如 "gemini-*" 或 "*"
	Provider string `json:"provider"` // 目标 provider key
}

// Config 完整配置结构
type Config struct {
	Providers   map[string]ProviderConfig `json:"providers"`
	ModelRoutes []RouteRule               `json:"model_routes"` // 有序路由规则
	Defaults    DefaultsConfig            `json:"defaults"`
}

// ProviderConfig Provider 配置
type ProviderConfig struct {
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
	APIKey  string `json:"api_key"`
	Enabled bool   `json:"enabled"`
}

// DefaultsConfig 默认配置
type DefaultsConfig struct {
	Temperature float64 `json:"temperature"`
	MaxTokens   int     `json:"max_tokens"`
	Timeout     int     `json:"timeout"` // 秒
}

// LoadConfig 从 JSON 文件加载配置
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	return ParseConfig(data)
}

// ParseConfig 解析 JSON 配置
func ParseConfig(data []byte) (*Config, error) {
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// 展开环境变量
	expandEnvInConfig(&config)

	// 设置默认值
	setDefaults(&config)

	// 验证配置
	if err := validateConfig(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// expandEnvInConfig 展开配置中的环境变量
func expandEnvInConfig(config *Config) {
	for key, provider := range config.Providers {
		provider.BaseURL = os.ExpandEnv(provider.BaseURL)
		provider.APIKey = os.ExpandEnv(provider.APIKey)
		config.Providers[key] = provider
	}
}

// setDefaults 设置默认值
func setDefaults(config *Config) {
	if config.Defaults.Temperature == 0 {
		config.Defaults.Temperature = 0.7
	}
	if config.Defaults.MaxTokens == 0 {
		config.Defaults.MaxTokens = 4096
	}
	if config.Defaults.Timeout == 0 {
		config.Defaults.Timeout = 120
	}
}

// validateConfig 验证配置
func validateConfig(config *Config) error {
	var errors []string

	// 检查是否有启用的 provider
	hasEnabled := false
	for _, provider := range config.Providers {
		if provider.Enabled {
			hasEnabled = true
			break
		}
	}
	if !hasEnabled {
		errors = append(errors, "no enabled providers")
	}

	// 验证 model_routes 中的 provider 是否存在
	for _, rule := range config.ModelRoutes {
		provider, ok := config.Providers[rule.Provider]
		if !ok {
			errors = append(errors, fmt.Sprintf("model_route '%s': provider '%s' not found", rule.Pattern, rule.Provider))
			continue
		}
		if !provider.Enabled {
			errors = append(errors, fmt.Sprintf("model_route '%s': provider '%s' is disabled", rule.Pattern, rule.Provider))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("config validation errors:\n  - %s", strings.Join(errors, "\n  - "))
	}

	return nil
}

// RouteModel 根据模型名匹配路由规则，返回 provider key
// 按配置顺序匹配，第一个匹配的规则胜出
func (c *Config) RouteModel(modelID string) (string, error) {
	for _, rule := range c.ModelRoutes {
		if matchPattern(rule.Pattern, modelID) {
			return rule.Provider, nil
		}
	}

	return "", fmt.Errorf("no route found for model: %s", modelID)
}

// matchPattern 简单的通配符匹配
func matchPattern(pattern, value string) bool {
	if pattern == "*" {
		return true
	}
	if strings.HasSuffix(pattern, "*") {
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(value, prefix)
	}
	return pattern == value
}

