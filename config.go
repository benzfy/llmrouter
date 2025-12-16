// Package llmrouter 提供 LLM 模型路由功能
// 支持多 Provider 配置，自动根据模型名路由到对应的 API
package llmrouter

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config 完整配置结构
type Config struct {
	Providers   map[string]ProviderConfig `yaml:"providers"`
	ModelRoutes map[string]string         `yaml:"model_routes"` // model_pattern -> provider_key
	Defaults    DefaultsConfig            `yaml:"defaults"`
}

// ProviderConfig Provider 配置
type ProviderConfig struct {
	Name    string        `yaml:"name"`
	BaseURL string        `yaml:"base_url"`
	APIKey  string        `yaml:"api_key"`
	Enabled bool          `yaml:"enabled"`
	Models  []ModelConfig `yaml:"models,omitempty"` // 可选，用于文档/验证
}

// ModelConfig 模型配置（可选，主要用于文档）
type ModelConfig struct {
	ID   string `yaml:"id"`
	Name string `yaml:"name"`
}

// DefaultsConfig 默认配置
type DefaultsConfig struct {
	Temperature float64 `yaml:"temperature"`
	MaxTokens   int     `yaml:"max_tokens"`
	Timeout     int     `yaml:"timeout"` // 秒
}

// LoadConfig 从 YAML 文件加载配置
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	return ParseConfig(data)
}

// ParseConfig 解析 YAML 配置
func ParseConfig(data []byte) (*Config, error) {
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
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
	for pattern, providerKey := range config.ModelRoutes {
		provider, ok := config.Providers[providerKey]
		if !ok {
			errors = append(errors, fmt.Sprintf("model_route '%s': provider '%s' not found", pattern, providerKey))
			continue
		}
		if !provider.Enabled {
			errors = append(errors, fmt.Sprintf("model_route '%s': provider '%s' is disabled", pattern, providerKey))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("config validation errors:\n  - %s", strings.Join(errors, "\n  - "))
	}

	return nil
}

// routeModel 根据模型名匹配路由规则，返回 provider key
func (c *Config) routeModel(modelID string) (string, error) {
	// 按规则匹配
	for pattern, providerKey := range c.ModelRoutes {
		if matchPattern(pattern, modelID) {
			return providerKey, nil
		}
	}

	// 默认路由
	if defaultProvider, ok := c.ModelRoutes["*"]; ok {
		return defaultProvider, nil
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
