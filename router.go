package llmrouter

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Router LLM 路由器
// 根据模型名自动选择 Provider，支持多 Provider 配置
type Router struct {
	config      *Config
	clients     map[string]*Client // provider_key -> client
	clientsMu   sync.RWMutex
	transformer ModelTransformer
	timeout     time.Duration
	referer     string
}

// Option 配置选项
type Option func(*Router)

// WithTransformer 设置模型名转换器
func WithTransformer(t ModelTransformer) Option {
	return func(r *Router) {
		r.transformer = t
	}
}

// WithTimeout 设置超时时间
func WithTimeout(d time.Duration) Option {
	return func(r *Router) {
		r.timeout = d
	}
}

// WithReferer 设置 HTTP Referer
func WithReferer(referer string) Option {
	return func(r *Router) {
		r.referer = referer
	}
}

// New 创建路由器
func New(config *Config, opts ...Option) *Router {
	r := &Router{
		config:      config,
		clients:     make(map[string]*Client),
		transformer: NewDefaultTransformer(),
		timeout:     time.Duration(config.Defaults.Timeout) * time.Second,
	}

	for _, opt := range opts {
		opt(r)
	}

	return r
}

// NewFromFile 从配置文件创建路由器
func NewFromFile(path string, opts ...Option) (*Router, error) {
	config, err := LoadConfig(path)
	if err != nil {
		return nil, err
	}
	return New(config, opts...), nil
}

// NewFromYAML 从 YAML 字符串创建路由器
func NewFromYAML(yamlData []byte, opts ...Option) (*Router, error) {
	config, err := ParseConfig(yamlData)
	if err != nil {
		return nil, err
	}
	return New(config, opts...), nil
}

// getClient 获取或创建 Provider 客户端
func (r *Router) getClient(providerKey string) (*Client, error) {
	r.clientsMu.RLock()
	client, exists := r.clients[providerKey]
	r.clientsMu.RUnlock()

	if exists {
		return client, nil
	}

	r.clientsMu.Lock()
	defer r.clientsMu.Unlock()

	// 双重检查
	if client, exists := r.clients[providerKey]; exists {
		return client, nil
	}

	provider, ok := r.config.Providers[providerKey]
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", providerKey)
	}

	if !provider.Enabled {
		return nil, fmt.Errorf("provider disabled: %s", providerKey)
	}

	if provider.APIKey == "" {
		return nil, fmt.Errorf("API key not set for provider: %s", providerKey)
	}

	client = NewClient(provider.BaseURL, provider.APIKey, r.timeout)
	if r.referer != "" {
		client.SetReferer(r.referer)
	}
	r.clients[providerKey] = client

	return client, nil
}

// Route 路由模型，返回 (providerKey, actualModelID, client, error)
func (r *Router) Route(modelID string) (string, string, *Client, error) {
	providerKey, err := r.config.routeModel(modelID)
	if err != nil {
		return "", "", nil, err
	}

	client, err := r.getClient(providerKey)
	if err != nil {
		return "", "", nil, err
	}

	// 转换模型名
	actualModelID := r.transformer.Transform(providerKey, modelID)

	return providerKey, actualModelID, client, nil
}

// Chat 发送聊天请求（自动路由）
func (r *Router) Chat(ctx context.Context, messages []Message, modelID string) (*ChatResponse, error) {
	return r.ChatWithOptions(ctx, messages, modelID, nil, 0, 0)
}

// ChatWithOptions 发送聊天请求（带选项）
func (r *Router) ChatWithOptions(ctx context.Context, messages []Message, modelID string, tools []Tool, temperature float64, maxTokens int) (*ChatResponse, error) {
	_, actualModel, client, err := r.Route(modelID)
	if err != nil {
		return nil, fmt.Errorf("route model '%s': %w", modelID, err)
	}

	if temperature == 0 {
		temperature = r.config.Defaults.Temperature
	}
	if maxTokens == 0 {
		maxTokens = r.config.Defaults.MaxTokens
	}

	req := &ChatRequest{
		Model:       actualModel,
		Messages:    messages,
		Tools:       tools,
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}

	return client.Chat(ctx, req)
}

// ChatStream 流式聊天请求（自动路由）
func (r *Router) ChatStream(ctx context.Context, messages []Message, modelID string, callback StreamCallback) (*ChatResponse, error) {
	return r.ChatStreamWithOptions(ctx, messages, modelID, nil, 0, 0, callback)
}

// ChatStreamWithOptions 流式聊天请求（带选项）
func (r *Router) ChatStreamWithOptions(ctx context.Context, messages []Message, modelID string, tools []Tool, temperature float64, maxTokens int, callback StreamCallback) (*ChatResponse, error) {
	_, actualModel, client, err := r.Route(modelID)
	if err != nil {
		return nil, fmt.Errorf("route model '%s': %w", modelID, err)
	}

	if temperature == 0 {
		temperature = r.config.Defaults.Temperature
	}
	if maxTokens == 0 {
		maxTokens = r.config.Defaults.MaxTokens
	}

	req := &ChatRequest{
		Model:       actualModel,
		Messages:    messages,
		Tools:       tools,
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}

	return client.ChatStream(ctx, req, callback)
}

// GetConfig 获取配置
func (r *Router) GetConfig() *Config {
	return r.config
}

// GetProviderForModel 获取模型对应的 Provider key
func (r *Router) GetProviderForModel(modelID string) (string, error) {
	return r.config.routeModel(modelID)
}
